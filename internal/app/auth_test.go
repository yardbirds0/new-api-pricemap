package app

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func authReq(t *testing.T, h http.Handler, method, path string, body any, cookie *http.Cookie, csrf string) *httptest.ResponseRecorder {
	t.Helper()
	var buf *bytes.Buffer
	if body != nil {
		buf = bytes.NewBufferString(encoded(body))
	} else {
		buf = bytes.NewBuffer(nil)
	}
	r := httptest.NewRequest(method, path, buf)
	r.RemoteAddr = "127.0.0.1:43210"
	if body != nil {
		r.Header.Set("Content-Type", "application/json")
	}
	if cookie != nil {
		r.AddCookie(cookie)
	}
	if csrf != "" {
		r.Header.Set("X-CSRF-Token", csrf)
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	return w
}

func sessionCookieFrom(w *httptest.ResponseRecorder) *http.Cookie {
	for _, c := range w.Result().Cookies() {
		if c.Name == webSessionCookie {
			return c
		}
	}
	return nil
}

func TestWebAdminAuthSetupLoginPasswordAndLogout(t *testing.T) {
	a, err := New(Config{
		DataDir:        t.TempDir(),
		Origins:        "http://localhost:5173",
		RequireWebAuth: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(a.Close)
	h := a.Handler()

	// 1. Healthz is public, business API requires login
	if w := authReq(t, h, "GET", "/healthz", nil, nil, ""); w.Code != 200 {
		t.Fatalf("healthz expected 200, got %d", w.Code)
	}
	if w := authReq(t, h, "GET", "/api/v1/sources", nil, nil, ""); w.Code != 401 || !strings.Contains(w.Body.String(), "web_auth_required") {
		t.Fatalf("expected 401 web_auth_required, got %d %s", w.Code, w.Body.String())
	}

	// 2. /api/v1/auth/me reports needs_setup=true before initialization
	wMe := authReq(t, h, "GET", "/api/v1/auth/me", nil, nil, "")
	if wMe.Code != 200 {
		t.Fatalf("auth/me expected 200, got %d", wMe.Code)
	}
	var me Object
	_ = json.Unmarshal(wMe.Body.Bytes(), &me)
	if boolean(me, "authenticated") || !boolean(me, "needs_setup") || !boolean(me, "auth_enabled") {
		t.Fatalf("unexpected initial auth/me: %v", me)
	}

	// 3. Initial setup creates admin account and signs cookie
	wSetup := authReq(t, h, "POST", "/api/v1/auth/setup", Object{"username": "admin", "password": "strong-password-1"}, nil, "")
	if wSetup.Code != 200 {
		t.Fatalf("setup expected 200, got %d %s", wSetup.Code, wSetup.Body.String())
	}
	cookie1 := sessionCookieFrom(wSetup)
	if cookie1 == nil || cookie1.Value == "" || !cookie1.HttpOnly {
		t.Fatalf("expected HttpOnly session cookie, got %+v", cookie1)
	}
	var setupRes Object
	_ = json.Unmarshal(wSetup.Body.Bytes(), &setupRes)
	csrf1 := str(setupRes, "csrf_token")
	if csrf1 == "" || str(setupRes, "username") != "admin" {
		t.Fatalf("unexpected setup response: %v", setupRes)
	}

	// Duplicate setup is rejected with 409
	if wDup := authReq(t, h, "POST", "/api/v1/auth/setup", Object{"username": "admin2", "password": "strong-password-2"}, nil, ""); wDup.Code != 409 {
		t.Fatalf("duplicate setup expected 409, got %d", wDup.Code)
	}

	// 4. Authenticated GET succeeds; POST without CSRF fails with 403; POST with CSRF succeeds
	if wGet := authReq(t, h, "GET", "/api/v1/sources", nil, cookie1, ""); wGet.Code != 200 {
		t.Fatalf("authenticated GET expected 200, got %d %s", wGet.Code, wGet.Body.String())
	}
	if wNoCSRF := authReq(t, h, "POST", "/api/v1/sources", Object{"id": "custom-src", "name": "Custom"}, cookie1, ""); wNoCSRF.Code != 403 {
		t.Fatalf("POST without CSRF expected 403, got %d %s", wNoCSRF.Code, wNoCSRF.Body.String())
	}
	if wWithCSRF := authReq(t, h, "POST", "/api/v1/sources", Object{"id": "custom-src", "name": "Custom"}, cookie1, csrf1); wWithCSRF.Code != 201 {
		t.Fatalf("POST with CSRF expected 201, got %d %s", wWithCSRF.Code, wWithCSRF.Body.String())
	}

	// 5. Change password rotates session generation and invalidates old cookie
	wPass := authReq(t, h, "POST", "/api/v1/auth/password", Object{
		"current_password": "strong-password-1",
		"new_password":     "updated-password-2",
	}, cookie1, csrf1)
	if wPass.Code != 200 {
		t.Fatalf("password update expected 200, got %d %s", wPass.Code, wPass.Body.String())
	}
	cookie2 := sessionCookieFrom(wPass)
	var passRes Object
	_ = json.Unmarshal(wPass.Body.Bytes(), &passRes)
	csrf2 := str(passRes, "csrf_token")

	if wOld := authReq(t, h, "GET", "/api/v1/sources", nil, cookie1, ""); wOld.Code != 401 {
		t.Fatalf("old cookie after password rotation should be 401, got %d", wOld.Code)
	}
	if wNew := authReq(t, h, "GET", "/api/v1/sources", nil, cookie2, ""); wNew.Code != 200 {
		t.Fatalf("new cookie after password rotation expected 200, got %d", wNew.Code)
	}

	// 6. Logout clears cookie, re-login with new password succeeds
	wLogout := authReq(t, h, "POST", "/api/v1/auth/logout", Object{}, cookie2, csrf2)
	if wLogout.Code != 200 {
		t.Fatalf("logout expected 200, got %d", wLogout.Code)
	}
	cleared := sessionCookieFrom(wLogout)
	if cleared == nil || cleared.MaxAge >= 0 {
		t.Fatalf("expected cleared cookie on logout, got %+v", cleared)
	}

	if wBadLogin := authReq(t, h, "POST", "/api/v1/auth/login", Object{"username": "admin", "password": "strong-password-1"}, nil, ""); wBadLogin.Code != 401 {
		t.Fatalf("old password login expected 401, got %d", wBadLogin.Code)
	}
	wLogin := authReq(t, h, "POST", "/api/v1/auth/login", Object{"username": "admin", "password": "updated-password-2"}, nil, "")
	if wLogin.Code != 200 {
		t.Fatalf("new password login expected 200, got %d %s", wLogin.Code, wLogin.Body.String())
	}
}

func TestWebAdminEnvManagedAndRateLimit(t *testing.T) {
	a, err := New(Config{
		DataDir:        t.TempDir(),
		RequireWebAuth: true,
		AdminUser:      "ops-admin",
		AdminPass:      "env-secret-999",
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(a.Close)
	h := a.Handler()

	wMe := authReq(t, h, "GET", "/api/v1/auth/me", nil, nil, "")
	var me Object
	_ = json.Unmarshal(wMe.Body.Bytes(), &me)
	if boolean(me, "needs_setup") || !boolean(me, "env_managed") {
		t.Fatalf("expected env_managed=true and needs_setup=false, got %v", me)
	}

	for i := 0; i < loginMaxFailures; i++ {
		w := authReq(t, h, "POST", "/api/v1/auth/login", Object{"username": "ops-admin", "password": "wrong"}, nil, "")
		if w.Code != 401 {
			t.Fatalf("attempt %d expected 401, got %d", i+1, w.Code)
		}
	}
	if wRate := authReq(t, h, "POST", "/api/v1/auth/login", Object{"username": "ops-admin", "password": "env-secret-999"}, nil, ""); wRate.Code != 429 {
		t.Fatalf("expected 429 after max failures, got %d %s", wRate.Code, wRate.Body.String())
	}
}

func TestStaticSPAServingAndFallback(t *testing.T) {
	webRoot := t.TempDir()
	if err := os.MkdirAll(filepath.Join(webRoot, "assets"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(webRoot, "index.html"), []byte("<!doctype html><title>PriceMap</title>"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(webRoot, "assets", "app.js"), []byte("console.log('pricemap')"), 0644); err != nil {
		t.Fatal(err)
	}

	a, err := New(Config{
		DataDir:        t.TempDir(),
		WebDir:         webRoot,
		RequireWebAuth: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(a.Close)
	h := a.Handler()

	// Root & SPA client routes are served publicly so AuthGate can load in browser
	for _, p := range []string{"/", "/sources", "/agent"} {
		w := authReq(t, h, "GET", p, nil, nil, "")
		if w.Code != 200 || !strings.Contains(w.Body.String(), "<title>PriceMap</title>") {
			t.Fatalf("SPA route %s expected index.html 200, got %d %s", p, w.Code, w.Body.String())
		}
	}

	// Hashed static asset gets immutable cache header
	wAsset := authReq(t, h, "GET", "/assets/app.js", nil, nil, "")
	if wAsset.Code != 200 || !strings.Contains(wAsset.Header().Get("Cache-Control"), "immutable") {
		t.Fatalf("asset expected 200 immutable, got %d %q", wAsset.Code, wAsset.Header().Get("Cache-Control"))
	}

	// Missing static asset returns 404 instead of HTML fallback
	if wMissing := authReq(t, h, "GET", "/assets/missing.js", nil, nil, ""); wMissing.Code != 404 {
		t.Fatalf("missing asset expected 404, got %d", wMissing.Code)
	}

	// API stays protected behind WebAuth
	if wAPI := authReq(t, h, "GET", "/api/v1/models", nil, nil, ""); wAPI.Code != 401 {
		t.Fatalf("API expected 401, got %d", wAPI.Code)
	}
}

func TestServerModeBlocksBrowserTakeoverAndReverseProxySetup(t *testing.T) {
	// 1. Non-loopback listen (e.g. Docker / Linux server 0.0.0.0:8787) without AdminPass:
	// auto-bootstraps initial credentials into local vault and disables /api/v1/auth/setup.
	serverApp, err := New(Config{
		ListenAddr:     "0.0.0.0:8787",
		DataDir:        t.TempDir(),
		RequireWebAuth: true,
		AdminUser:      "server-admin",
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(serverApp.Close)
	serverHandler := serverApp.Handler()

	rec, err := serverApp.loadStoredAdmin()
	if err != nil || rec == nil || rec.Username != "server-admin" {
		t.Fatalf("expected auto-bootstrapped server-admin in vault, got rec=%+v err=%v", rec, err)
	}

	wMe := authReq(t, serverHandler, "GET", "/api/v1/auth/me", nil, nil, "")
	var me Object
	_ = json.Unmarshal(wMe.Body.Bytes(), &me)
	if boolean(me, "needs_setup") {
		t.Fatalf("expected needs_setup=false on 0.0.0.0 server mode, got %v", me)
	}

	wHijack := authReq(t, serverHandler, "POST", "/api/v1/auth/setup", Object{
		"username": "scanner",
		"password": "scanner-password",
	}, nil, "")
	if wHijack.Code != 403 || !strings.Contains(wHijack.Body.String(), "web_setup_disabled") {
		t.Fatalf("expected 403 web_setup_disabled on 0.0.0.0 setup attempt, got %d %s", wHijack.Code, wHijack.Body.String())
	}

	// 2. Loopback listen (127.0.0.1:8787) blocks remote scanner arriving via reverse proxy X-Forwarded-For,
	// while still allowing genuine local 127.0.0.1 browser setup.
	localApp, err := New(Config{
		ListenAddr:     "127.0.0.1:8787",
		DataDir:        t.TempDir(),
		RequireWebAuth: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(localApp.Close)
	localHandler := localApp.Handler()

	proxyReq := httptest.NewRequest("POST", "/api/v1/auth/setup", bytes.NewBufferString(encoded(Object{
		"username": "scanner",
		"password": "scanner-password",
	})))
	proxyReq.RemoteAddr = "127.0.0.1:54321"
	proxyReq.Header.Set("Content-Type", "application/json")
	proxyReq.Header.Set("X-Forwarded-For", "203.0.113.99")
	wProxy := httptest.NewRecorder()
	localHandler.ServeHTTP(wProxy, proxyReq)
	if wProxy.Code != 403 {
		t.Fatalf("expected 403 for reverse-proxied remote setup, got %d %s", wProxy.Code, wProxy.Body.String())
	}

	wLocal := authReq(t, localHandler, "POST", "/api/v1/auth/setup", Object{
		"username": "local-owner",
		"password": "local-password-123",
	}, nil, "")
	if wLocal.Code != 200 {
		t.Fatalf("expected 200 for genuine local 127.0.0.1 setup, got %d %s", wLocal.Code, wLocal.Body.String())
	}
}
