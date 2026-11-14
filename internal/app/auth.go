package app

import (
	"crypto/hmac"
	"crypto/pbkdf2"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"database/sql"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"log"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

const (
	adminAuthSecretRef  = "__web_admin_auth__"
	webSessionKeyRef    = "__web_session_key__"
	webSessionCookie    = "pricemap_session"
	pbkdf2Iterations    = 210000
	pbkdf2KeyLen        = 32
	loginRateWindow     = 5 * time.Minute
	loginMaxFailures    = 8
	defaultSessionHours = 24 * 7
	rememberSessionDays = 30
)

type storedAdminRecord struct {
	Username   string `json:"username"`
	SaltHex    string `json:"salt_hex"`
	HashHex    string `json:"hash_hex"`
	Generation int64  `json:"generation"`
	UpdatedAt  string `json:"updated_at"`
}

type webSessionClaims struct {
	Username string `json:"u"`
	Version  string `json:"v"`
	Expires  int64  `json:"exp"`
	CSRF     string `json:"csrf"`
}

func (a *App) sessionSigningKey() ([]byte, error) {
	a.authMu.Lock()
	defer a.authMu.Unlock()
	if len(a.sessionKey) == 32 {
		return a.sessionKey, nil
	}
	rawHex, err := a.store.Secret(webSessionKeyRef)
	if err == nil {
		if decoded, decErr := hex.DecodeString(strings.TrimSpace(rawHex)); decErr == nil && len(decoded) == 32 {
			a.sessionKey = decoded
			return decoded, nil
		}
	} else if !errors.Is(err, sql.ErrNoRows) {
		return nil, err
	}
	key := make([]byte, 32)
	if _, err := rand.Read(key); err != nil {
		return nil, err
	}
	if err := a.store.SaveSecret(webSessionKeyRef, hex.EncodeToString(key)); err != nil {
		return nil, err
	}
	a.sessionKey = key
	return key, nil
}

func (a *App) loadStoredAdmin() (*storedAdminRecord, error) {
	raw, err := a.store.Secret(adminAuthSecretRef)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var rec storedAdminRecord
	if err := json.Unmarshal([]byte(raw), &rec); err != nil {
		return nil, err
	}
	if strings.TrimSpace(rec.Username) == "" || rec.HashHex == "" || rec.SaltHex == "" {
		return nil, nil
	}
	return &rec, nil
}

func (a *App) envAdminCredentials() (username string, pass string, active bool) {
	p := a.cfg.AdminPass
	if p == "" {
		return "", "", false
	}
	u := strings.TrimSpace(a.cfg.AdminUser)
	if u == "" {
		u = "admin"
	}
	return u, p, true
}

// currentAuthTarget returns expected username, session version tag, whether managed by env, and whether configured at all.
func (a *App) currentAuthTarget() (username string, versionTag string, envManaged bool, configured bool, err error) {
	if envUser, envPass, ok := a.envAdminCredentials(); ok {
		sum := sha256.Sum256([]byte(envUser + "\x00" + envPass))
		return envUser, "env:" + hex.EncodeToString(sum[:8]), true, true, nil
	}
	rec, err := a.loadStoredAdmin()
	if err != nil {
		return "", "", false, false, err
	}
	if rec == nil {
		return "", "", false, false, nil
	}
	return rec.Username, "db:" + strconv.FormatInt(rec.Generation, 10) + ":" + rec.Username, false, true, nil
}

func hashAdminPassword(password string, salt []byte) (string, error) {
	dk, err := pbkdf2.Key(sha256.New, password, salt, pbkdf2Iterations, pbkdf2KeyLen)
	if err != nil {
		return "", err
	}
	return hex.EncodeToString(dk), nil
}

func verifyAdminPassword(password, saltHex, expectedHashHex string) bool {
	salt, err := hex.DecodeString(saltHex)
	if err != nil || len(salt) < 8 {
		return false
	}
	expected, err := hex.DecodeString(expectedHashHex)
	if err != nil || len(expected) != pbkdf2KeyLen {
		return false
	}
	dk, err := pbkdf2.Key(sha256.New, password, salt, pbkdf2Iterations, pbkdf2KeyLen)
	if err != nil {
		return false
	}
	return subtle.ConstantTimeCompare(dk, expected) == 1
}

func constantTimeEqualStrings(aStr, bStr string) bool {
	ha := sha256.Sum256([]byte(aStr))
	hb := sha256.Sum256([]byte(bStr))
	return subtle.ConstantTimeCompare(ha[:], hb[:]) == 1 && len(aStr) == len(bStr)
}

func isLoopbackIPString(raw string) bool {
	trimmed := strings.Trim(strings.TrimSpace(raw), "[]")
	if trimmed == "" {
		return false
	}
	if strings.EqualFold(trimmed, "localhost") {
		return true
	}
	ip := net.ParseIP(trimmed)
	return ip != nil && ip.IsLoopback()
}

func isLoopbackListenAddr(addr string) bool {
	trimmed := strings.TrimSpace(addr)
	if trimmed == "" {
		return true
	}
	host, _, err := net.SplitHostPort(trimmed)
	if err != nil {
		host = trimmed
	}
	host = strings.Trim(strings.TrimSpace(host), "[]")
	if host == "" {
		return false
	}
	return isLoopbackIPString(host)
}

func (a *App) allowWebSetupMode() bool {
	switch strings.ToLower(strings.TrimSpace(a.cfg.AllowWebSetup)) {
	case "1", "true", "yes", "on":
		return true
	case "0", "false", "no", "off":
		return false
	default:
		return isLoopbackListenAddr(a.cfg.ListenAddr)
	}
}

func isLocalDirectRequest(r *http.Request) bool {
	if !isLoopbackIPString(clientIPFromRequest(r)) {
		return false
	}
	for _, hdr := range []string{"X-Forwarded-For", "X-Real-IP", "CF-Connecting-IP"} {
		raw := strings.TrimSpace(r.Header.Get(hdr))
		if raw == "" {
			continue
		}
		first := strings.TrimSpace(strings.Split(raw, ",")[0])
		if !isLoopbackIPString(first) {
			return false
		}
	}
	return true
}

func (a *App) canSetupViaBrowser(r *http.Request) bool {
	if !a.allowWebSetupMode() {
		return false
	}
	explicit := strings.ToLower(strings.TrimSpace(a.cfg.AllowWebSetup))
	if explicit == "1" || explicit == "true" || explicit == "yes" || explicit == "on" {
		return true
	}
	return isLocalDirectRequest(r)
}

func generateInitialAdminPassword(length int) (string, error) {
	const alphabet = "ABCDEFGHJKLMNPQRSTUVWXYZabcdefghijkmnopqrstuvwxyz23456789"
	if length < 12 {
		length = 16
	}
	buf := make([]byte, length)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	out := make([]byte, length)
	for i, b := range buf {
		out[i] = alphabet[int(b)%len(alphabet)]
	}
	return string(out), nil
}

// ensureServerAdminBootstrapped initializes a random initial admin password when listening on non-loopback addresses without PRICEMAP_ADMIN_PASS.
func (a *App) ensureServerAdminBootstrapped() error {
	if !a.cfg.RequireWebAuth || a.allowWebSetupMode() {
		return nil
	}
	a.authMu.Lock()
	defer a.authMu.Unlock()
	_, _, envManaged, configured, err := a.currentAuthTarget()
	if err != nil {
		return err
	}
	if configured || envManaged {
		return nil
	}
	username := strings.TrimSpace(a.cfg.AdminUser)
	if username == "" {
		username = "admin"
	}
	initialPass, err := generateInitialAdminPassword(16)
	if err != nil {
		return err
	}
	salt := make([]byte, 16)
	if _, err := rand.Read(salt); err != nil {
		return err
	}
	hashHex, err := hashAdminPassword(initialPass, salt)
	if err != nil {
		return err
	}
	rec := storedAdminRecord{
		Username:   username,
		SaltHex:    hex.EncodeToString(salt),
		HashHex:    hashHex,
		Generation: 1,
		UpdatedAt:  now(),
	}
	if err := a.store.SaveSecret(adminAuthSecretRef, encoded(rec)); err != nil {
		return err
	}
	log.Printf(
		"[PriceMap] Bootstrapped initial admin (%s) -> username: %s | initial password: %s (configure PRICEMAP_ADMIN_USER / PRICEMAP_ADMIN_PASS to override)",
		a.cfg.ListenAddr,
		username,
		initialPass,
	)
	return nil
}

func clientIPFromRequest(r *http.Request) string {
	host, _, err := net.SplitHostPort(strings.TrimSpace(r.RemoteAddr))
	if err == nil && host != "" {
		return host
	}
	return strings.TrimSpace(r.RemoteAddr)
}

func isSecureRequest(r *http.Request) bool {
	if r.TLS != nil {
		return true
	}
	return strings.EqualFold(strings.TrimSpace(r.Header.Get("X-Forwarded-Proto")), "https")
}

func (a *App) checkLoginAllowed(ip string) bool {
	a.loginMu.Lock()
	defer a.loginMu.Unlock()
	if a.loginFailures == nil {
		a.loginFailures = map[string][]time.Time{}
	}
	cutoff := time.Now().Add(-loginRateWindow)
	recent := a.loginFailures[ip][:0]
	for _, ts := range a.loginFailures[ip] {
		if ts.After(cutoff) {
			recent = append(recent, ts)
		}
	}
	if len(recent) == 0 {
		delete(a.loginFailures, ip)
	} else {
		a.loginFailures[ip] = recent
	}
	return len(recent) < loginMaxFailures
}

func (a *App) recordLoginFailure(ip string) {
	a.loginMu.Lock()
	defer a.loginMu.Unlock()
	if a.loginFailures == nil {
		a.loginFailures = map[string][]time.Time{}
	}
	a.loginFailures[ip] = append(a.loginFailures[ip], time.Now())
}

func (a *App) clearLoginFailures(ip string) {
	a.loginMu.Lock()
	defer a.loginMu.Unlock()
	delete(a.loginFailures, ip)
}

func (a *App) signSessionCookie(w http.ResponseWriter, r *http.Request, username, versionTag string, remember bool) (string, error) {
	key, err := a.sessionSigningKey()
	if err != nil {
		return "", err
	}
	csrfBytes := make([]byte, 16)
	if _, err := rand.Read(csrfBytes); err != nil {
		return "", err
	}
	csrf := hex.EncodeToString(csrfBytes)
	ttl := time.Duration(defaultSessionHours) * time.Hour
	if remember {
		ttl = time.Duration(rememberSessionDays*24) * time.Hour
	}
	claims := webSessionClaims{
		Username: username,
		Version:  versionTag,
		Expires:  time.Now().Add(ttl).Unix(),
		CSRF:     csrf,
	}
	rawClaims, err := json.Marshal(claims)
	if err != nil {
		return "", err
	}
	payload := base64.RawURLEncoding.EncodeToString(rawClaims)
	mac := hmac.New(sha256.New, key)
	_, _ = mac.Write([]byte(payload))
	sig := base64.RawURLEncoding.EncodeToString(mac.Sum(nil))

	http.SetCookie(w, &http.Cookie{
		Name:     webSessionCookie,
		Value:    payload + "." + sig,
		Path:     "/",
		HttpOnly: true,
		Secure:   isSecureRequest(r),
		SameSite: http.SameSiteLaxMode,
		MaxAge:   int(ttl.Seconds()),
	})
	return csrf, nil
}

func clearSessionCookie(w http.ResponseWriter, r *http.Request) {
	http.SetCookie(w, &http.Cookie{
		Name:     webSessionCookie,
		Value:    "",
		Path:     "/",
		HttpOnly: true,
		Secure:   isSecureRequest(r),
		SameSite: http.SameSiteLaxMode,
		MaxAge:   -1,
		Expires:  time.Unix(0, 0),
	})
}

func (a *App) verifyRequestSession(r *http.Request) (*webSessionClaims, bool) {
	c, err := r.Cookie(webSessionCookie)
	if err != nil || c == nil || c.Value == "" {
		return nil, false
	}
	parts := strings.Split(c.Value, ".")
	if len(parts) != 2 {
		return nil, false
	}
	key, err := a.sessionSigningKey()
	if err != nil {
		return nil, false
	}
	sig, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return nil, false
	}
	mac := hmac.New(sha256.New, key)
	_, _ = mac.Write([]byte(parts[0]))
	expectedSig := mac.Sum(nil)
	if subtle.ConstantTimeCompare(sig, expectedSig) != 1 {
		return nil, false
	}
	rawClaims, err := base64.RawURLEncoding.DecodeString(parts[0])
	if err != nil {
		return nil, false
	}
	var claims webSessionClaims
	if err := json.Unmarshal(rawClaims, &claims); err != nil {
		return nil, false
	}
	if claims.Expires <= time.Now().Unix() || claims.Username == "" || claims.CSRF == "" {
		return nil, false
	}
	expectedUser, versionTag, _, configured, err := a.currentAuthTarget()
	if err != nil || !configured {
		return nil, false
	}
	if claims.Username != expectedUser || claims.Version != versionTag {
		return nil, false
	}
	return &claims, true
}

func isPublicAuthPath(urlPath string) bool {
	switch strings.TrimSuffix(urlPath, "/") {
	case "/api/v1/auth/me", "/api/v1/auth/login", "/api/v1/auth/setup", "/api/v1/auth/logout":
		return true
	default:
		return false
	}
}

func isMutatingMethod(method string) bool {
	switch method {
	case http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete:
		return true
	default:
		return false
	}
}

func validateAdminInputs(username, password string) error {
	u := strings.TrimSpace(username)
	if len(u) < 2 || len(u) > 40 {
		return bad("管理员账号长度须在 2 到 40 个字符之间")
	}
	if len(password) < 6 || len(password) > 128 {
		return bad("管理员密码长度须在 6 到 128 个字符之间")
	}
	return nil
}

func (a *App) handleAuth(w http.ResponseWriter, r *http.Request, p []string) {
	if len(p) < 2 {
		a.fail(w, ErrNotFound)
		return
	}
	switch p[1] {
	case "me":
		if r.Method != http.MethodGet {
			a.fail(w, &APIError{405, "method_not_allowed", "不支持的请求方法", nil})
			return
		}
		if !a.cfg.RequireWebAuth {
			respond(w, 200, Object{
				"authenticated": true,
				"auth_enabled":  false,
				"needs_setup":   false,
				"username":      "admin",
				"env_managed":   false,
				"csrf_token":    "local",
			})
			return
		}
		_, _, envManaged, configured, err := a.currentAuthTarget()
		if err != nil {
			a.fail(w, err)
			return
		}
		if !configured {
			canSetup := a.canSetupViaBrowser(r)
			respond(w, 200, Object{
				"authenticated": false,
				"auth_enabled":  true,
				"needs_setup":   canSetup,
				"setup_locked":  !canSetup,
				"env_managed":   false,
			})
			return
		}
		if claims, ok := a.verifyRequestSession(r); ok {
			respond(w, 200, Object{
				"authenticated": true,
				"auth_enabled":  true,
				"needs_setup":   false,
				"username":      claims.Username,
				"env_managed":   envManaged,
				"csrf_token":    claims.CSRF,
			})
			return
		}
		respond(w, 200, Object{
			"authenticated": false,
			"auth_enabled":  true,
			"needs_setup":   false,
			"env_managed":   envManaged,
		})

	case "setup":
		if r.Method != http.MethodPost {
			a.fail(w, &APIError{405, "method_not_allowed", "不支持的请求方法", nil})
			return
		}
		if !a.cfg.RequireWebAuth {
			a.fail(w, bad("当前未启用网页登录鉴权"))
			return
		}
		if !a.canSetupViaBrowser(r) {
			a.fail(w, &APIError{
				Status:  403,
				Code:    "web_setup_disabled",
				Message: "当前未启用远端页面初始化，请通过环境变量 PRICEMAP_ADMIN_PASS 配置管理员密码，或通过本机 127.0.0.1 访问完成初始化",
			})
			return
		}
		var body Object
		if err := decode(r, &body); err != nil {
			a.fail(w, err)
			return
		}
		username := strings.TrimSpace(str(body, "username"))
		password := str(body, "password")
		if err := validateAdminInputs(username, password); err != nil {
			a.fail(w, err)
			return
		}
		a.authMu.Lock()
		_, _, envManaged, configured, err := a.currentAuthTarget()
		if err != nil {
			a.authMu.Unlock()
			a.fail(w, err)
			return
		}
		if configured || envManaged {
			a.authMu.Unlock()
			a.fail(w, &APIError{409, "already_configured", "管理员账号已完成初始化，请直接登录", nil})
			return
		}
		salt := make([]byte, 16)
		if _, err := rand.Read(salt); err != nil {
			a.authMu.Unlock()
			a.fail(w, err)
			return
		}
		saltHex := hex.EncodeToString(salt)
		hashHex, err := hashAdminPassword(password, salt)
		if err != nil {
			a.authMu.Unlock()
			a.fail(w, err)
			return
		}
		rec := storedAdminRecord{
			Username:   username,
			SaltHex:    saltHex,
			HashHex:    hashHex,
			Generation: 1,
			UpdatedAt:  now(),
		}
		if err := a.store.SaveSecret(adminAuthSecretRef, encoded(rec)); err != nil {
			a.authMu.Unlock()
			a.fail(w, err)
			return
		}
		a.authMu.Unlock()

		versionTag := "db:1:" + username
		csrf, err := a.signSessionCookie(w, r, username, versionTag, true)
		if err != nil {
			a.fail(w, err)
			return
		}
		respond(w, 200, Object{
			"authenticated": true,
			"auth_enabled":  true,
			"needs_setup":   false,
			"username":      username,
			"env_managed":   false,
			"csrf_token":    csrf,
		})

	case "login":
		if r.Method != http.MethodPost {
			a.fail(w, &APIError{405, "method_not_allowed", "不支持的请求方法", nil})
			return
		}
		ip := clientIPFromRequest(r)
		if !a.checkLoginAllowed(ip) {
			a.fail(w, &APIError{429, "too_many_attempts", "登录尝试过于频繁，请 5 分钟后再试", nil})
			return
		}
		var body Object
		if err := decode(r, &body); err != nil {
			a.fail(w, err)
			return
		}
		inputUser := strings.TrimSpace(str(body, "username"))
		inputPass := str(body, "password")
		remember := true
		if _, hasRemember := body["remember"]; hasRemember {
			remember = boolean(body, "remember")
		}
		if inputUser == "" || inputPass == "" {
			a.fail(w, bad("请输入管理员账号和密码"))
			return
		}

		expectedUser, versionTag, envManaged, configured, err := a.currentAuthTarget()
		if err != nil {
			a.fail(w, err)
			return
		}
		if !configured {
			a.fail(w, &APIError{400, "setup_required", "尚未初始化管理员账号，请先完成首次设置", nil})
			return
		}

		matched := false
		if envManaged {
			_, envPass, _ := a.envAdminCredentials()
			userOK := constantTimeEqualStrings(inputUser, expectedUser)
			passOK := constantTimeEqualStrings(inputPass, envPass)
			matched = userOK && passOK
		} else {
			rec, loadErr := a.loadStoredAdmin()
			if loadErr != nil {
				a.fail(w, loadErr)
				return
			}
			if rec != nil {
				userOK := constantTimeEqualStrings(inputUser, rec.Username)
				passOK := verifyAdminPassword(inputPass, rec.SaltHex, rec.HashHex)
				matched = userOK && passOK
			}
		}

		if !matched {
			a.recordLoginFailure(ip)
			a.fail(w, &APIError{401, "invalid_credentials", "管理员账号或密码错误", nil})
			return
		}

		a.clearLoginFailures(ip)
		csrf, err := a.signSessionCookie(w, r, expectedUser, versionTag, remember)
		if err != nil {
			a.fail(w, err)
			return
		}
		respond(w, 200, Object{
			"authenticated": true,
			"auth_enabled":  true,
			"needs_setup":   false,
			"username":      expectedUser,
			"env_managed":   envManaged,
			"csrf_token":    csrf,
		})

	case "logout":
		if r.Method != http.MethodPost {
			a.fail(w, &APIError{405, "method_not_allowed", "不支持的请求方法", nil})
			return
		}
		clearSessionCookie(w, r)
		respond(w, 200, Object{"ok": true})

	case "password":
		if r.Method != http.MethodPost && r.Method != http.MethodPut {
			a.fail(w, &APIError{405, "method_not_allowed", "不支持的请求方法", nil})
			return
		}
		var body Object
		if err := decode(r, &body); err != nil {
			a.fail(w, err)
			return
		}
		currentPass := str(body, "current_password")
		newPass := str(body, "new_password")
		newUser := strings.TrimSpace(str(body, "username"))

		a.authMu.Lock()
		_, _, envManaged, configured, err := a.currentAuthTarget()
		if err != nil {
			a.authMu.Unlock()
			a.fail(w, err)
			return
		}
		if envManaged {
			a.authMu.Unlock()
			a.fail(w, bad("当前管理员账号由环境变量 PRICEMAP_ADMIN_PASS 托管，请修改环境变量后重启服务"))
			return
		}
		if !configured {
			a.authMu.Unlock()
			a.fail(w, bad("尚未配置管理员账号"))
			return
		}
		rec, err := a.loadStoredAdmin()
		if err != nil || rec == nil {
			a.authMu.Unlock()
			a.fail(w, errors.New("读取管理员凭据失败"))
			return
		}
		if !verifyAdminPassword(currentPass, rec.SaltHex, rec.HashHex) {
			a.authMu.Unlock()
			a.fail(w, &APIError{401, "invalid_credentials", "当前密码不正确", nil})
			return
		}
		if newUser == "" {
			newUser = rec.Username
		}
		if err := validateAdminInputs(newUser, newPass); err != nil {
			a.authMu.Unlock()
			a.fail(w, err)
			return
		}
		salt := make([]byte, 16)
		if _, err := rand.Read(salt); err != nil {
			a.authMu.Unlock()
			a.fail(w, err)
			return
		}
		hashHex, err := hashAdminPassword(newPass, salt)
		if err != nil {
			a.authMu.Unlock()
			a.fail(w, err)
			return
		}
		nextRec := storedAdminRecord{
			Username:   newUser,
			SaltHex:    hex.EncodeToString(salt),
			HashHex:    hashHex,
			Generation: rec.Generation + 1,
			UpdatedAt:  now(),
		}
		if err := a.store.SaveSecret(adminAuthSecretRef, encoded(nextRec)); err != nil {
			a.authMu.Unlock()
			a.fail(w, err)
			return
		}
		a.authMu.Unlock()

		versionTag := "db:" + strconv.FormatInt(nextRec.Generation, 10) + ":" + nextRec.Username
		csrf, err := a.signSessionCookie(w, r, nextRec.Username, versionTag, true)
		if err != nil {
			a.fail(w, err)
			return
		}
		respond(w, 200, Object{
			"authenticated": true,
			"auth_enabled":  true,
			"needs_setup":   false,
			"username":      nextRec.Username,
			"env_managed":   false,
			"csrf_token":    csrf,
		})

	default:
		a.fail(w, ErrNotFound)
	}
}

func hasStaticExtension(urlPath string) bool {
	ext := strings.ToLower(filepath.Ext(urlPath))
	switch ext {
	case ".js", ".mjs", ".css", ".woff", ".woff2", ".ttf", ".otf", ".svg", ".png", ".jpg", ".jpeg", ".gif", ".webp", ".ico", ".map", ".json", ".webmanifest", ".txt":
		return true
	default:
		return false
	}
}

// serveStaticSPA serves built frontend assets from a.cfg.WebDir and falls back to index.html for SPA routes.
func (a *App) serveStaticSPA(w http.ResponseWriter, r *http.Request) bool {
	if a.cfg.WebDir == "" {
		return false
	}
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		return false
	}
	if r.URL.Path == "/healthz" || strings.HasPrefix(r.URL.Path, "/api/") || r.URL.Path == "/api" {
		return false
	}
	root, err := filepath.Abs(a.cfg.WebDir)
	if err != nil {
		return false
	}
	indexFile := filepath.Join(root, "index.html")
	if st, err := os.Stat(indexFile); err != nil || st.IsDir() {
		return false
	}

	cleanRel := strings.TrimPrefix(filepath.Clean(filepath.FromSlash(r.URL.Path)), string(filepath.Separator))
	if cleanRel == "." {
		cleanRel = ""
	}
	candidate := filepath.Join(root, cleanRel)
	relCheck, err := filepath.Rel(root, candidate)
	if err != nil || strings.HasPrefix(relCheck, "..") {
		http.NotFound(w, r)
		return true
	}

	if cleanRel != "" {
		if info, statErr := os.Stat(candidate); statErr == nil && !info.IsDir() {
			if strings.HasPrefix(r.URL.Path, "/assets/") {
				w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
			} else {
				w.Header().Set("Cache-Control", "public, max-age=3600")
			}
			http.ServeFile(w, r, candidate)
			return true
		}
		if hasStaticExtension(r.URL.Path) {
			http.NotFound(w, r)
			return true
		}
	}

	w.Header().Set("Cache-Control", "no-cache")
	http.ServeFile(w, r, indexFile)
	return true
}
