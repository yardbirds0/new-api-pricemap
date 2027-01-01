package app

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"
	_ "time/tzdata"

	"new-api-pricemap/internal/collectors/kit"
)

type Config struct {
	ListenAddr     string
	DataDir        string
	Sources        string
	PiCommand      string
	NodeCommand    string
	Extension      string
	Origins        string
	Token          string
	WebDir         string
	RequireWebAuth bool
	AllowWebSetup  string
	AdminUser      string
	AdminPass      string
}
type App struct {
	cfg           Config
	store         *Store
	client        *http.Client
	fxProviders   []fxProvider
	ctx           context.Context
	cancel        context.CancelFunc
	mu            sync.Mutex
	jobMu         sync.Mutex
	sourceRefresh sync.Map
	running       map[string]context.CancelFunc
	agentMu       sync.Mutex
	bridges       map[string]string
	wg            sync.WaitGroup
	piMu          sync.Mutex
	piSend        map[string]func(Object) error
	authMu        sync.Mutex
	sessionKey    []byte
	loginMu       sync.Mutex
	loginFailures map[string][]time.Time
	lastCalCheck  time.Time
	prevSnapshot  []Resource
}
type APIError struct {
	Status        int
	Code, Message string
	Details       any
}

func (e *APIError) Error() string { return e.Message }
func bad(msg string) error        { return &APIError{400, "invalid_request", msg, nil} }
func New(cfg Config) (*App, error) {
	if cfg.DataDir == "" {
		cfg.DataDir = "var"
	}
	s, err := openStore(cfg.DataDir)
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithCancel(context.Background())
	transport := &http.Transport{
		MaxIdleConns:        32,
		MaxIdleConnsPerHost: 6,
		IdleConnTimeout:     60 * time.Second,
		Proxy: func(req *http.Request) (*url.URL, error) {
			host := strings.ToLower(req.URL.Hostname())
			if strings.HasSuffix(host, ".cn") || strings.Contains(host, "tencent.com") || strings.Contains(host, "baidu.com") || strings.Contains(host, "aliyun.com") {
				return nil, nil // Direct for domestic origins
			}
			return http.ProxyFromEnvironment(req)
		},
	}
	httpClient := &http.Client{
		Timeout:   45 * time.Second,
		Transport: transport,
	}
	a := &App{cfg: cfg, store: s, ctx: ctx, cancel: cancel, client: httpClient, running: map[string]context.CancelFunc{}, bridges: map[string]string{}, piSend: map[string]func(Object) error{}}
	if err = s.Recover(); err != nil {
		s.db.Close()
		return nil, err
	}
	if err = a.seed(); err != nil {
		s.db.Close()
		return nil, err
	}
	if err = a.reconcileOfficialIsolation(); err != nil {
		s.db.Close()
		return nil, err
	}
	if err = a.ensureServerAdminBootstrapped(); err != nil {
		s.db.Close()
		return nil, err
	}
	return a, nil
}
func (a *App) Close() { a.cancel(); a.wg.Wait(); _ = a.store.db.Close() }
func (a *App) Start(ctx context.Context) {
	a.wg.Add(1)
	go func() {
		defer a.wg.Done()
		if curFX, fxErr := a.getExchangeRate(); fxErr != nil || !boolean(curFX, "manual") {
			_, _ = a.refreshExchangeRate(ctx)
		}
		a.ensureAllCalendarsUpToDate(ctx)
		a.mu.Lock()
		a.lastCalCheck = time.Now()
		a.mu.Unlock()
	}()
	a.wg.Add(1)
	go func() {
		defer a.wg.Done()
		ticker := time.NewTicker(time.Minute)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				a.cancel()
				return
			case <-a.ctx.Done():
				return
			case <-ticker.C:
				a.runSchedules()
				a.mu.Lock()
				due := time.Since(a.lastCalCheck) >= 24*time.Hour
				if due {
					a.lastCalCheck = time.Now()
				}
				a.mu.Unlock()
				if due {
					if curFX, fxErr := a.getExchangeRate(); fxErr != nil || !boolean(curFX, "manual") {
						_, _ = a.refreshExchangeRate(ctx)
					}
					a.ensureAllCalendarsUpToDate(ctx)
				}
			}
		}
	}()
}
func (a *App) seed() error {
	if _, e := a.store.Get("settings", "policy"); e == ErrNotFound {
		_, e = a.store.Put("settings", "policy", Object{"auto_apply": false, "allowed_instances": []string{}, "max_price_change_percent": "25", "require_evidence": true, "agent_budget_usd": "2", "max_tool_calls": 30}, 0)
		if e != nil {
			return e
		}
	}
	if a.cfg.Sources == "" {
		return nil
	}
	b, e := os.ReadFile(a.cfg.Sources)
	if os.IsNotExist(e) {
		return nil
	}
	if e != nil {
		return e
	}
	var seed struct {
		Sources []Object `json:"sources"`
	}
	if e = json.Unmarshal(b, &seed); e != nil {
		return e
	}
	baselineRows := []Resource{}
	for _, d := range seed.Sources {
		id := str(d, "id")
		if id == "" {
			continue
		}
		baselineData := clone(d)
		baselineData["enabled"] = true
		baselineData["status"] = "not_refreshed"
		baselineData["origin"] = "bundled_baseline"
		baselineRows = append(baselineRows, Resource{Kind: "sources", ID: id, Data: baselineData})
		if oldSource, e := a.store.Get("sources", id); e == ErrNotFound {
			d["origin"] = "bundled_baseline"
			d["enabled"] = true
			d["status"] = "not_refreshed"
			if _, e = a.store.Put("sources", id, d, 0); e != nil {
				return e
			}
		} else if e == nil && !boolean(oldSource.Data, "locked") && str(oldSource.Data, "origin") != "local" {
			next := clone(oldSource.Data)
			if _, configured := next["targets"]; !configured && len(array(d, "targets")) > 0 {
				next["targets"] = d["targets"]
			} else if existingTargets := array(next, "targets"); len(existingTargets) > 0 {
				// Strip obsolete empty performance placeholders & per-vendor artificialanalysis targets now handled globally.
				filtered := make([]any, 0, len(existingTargets))
				for _, rawT := range existingTargets {
					tObj, ok := rawT.(map[string]any)
					if !ok {
						continue
					}
					role := str(Object(tObj), "role")
					u := strings.ToLower(strings.TrimSpace(str(Object(tObj), "url")))
					if role == "performance" && (u == "" || strings.Contains(u, "artificialanalysis.ai")) {
						continue
					}
					filtered = append(filtered, rawT)
				}
				next["targets"] = filtered
			}
			if relObj := object(d, "release_dates"); len(relObj) > 0 {
				if nextRel, changed := mergeBundledReleaseDates(object(oldSource.Data, "release_dates"), relObj); changed {
					next["release_dates"] = nextRel
				}
			}
			// Migrate deprecated bundled Mistral .md endpoints (now empty upstream) on non-local sources.
			if id == "mistral" {
				if pURLs := stringsFromField(object(next, "pricing"), "urls"); len(pURLs) == 1 && pURLs[0] == "https://docs.mistral.ai/inference/pricing.md" {
					if bundledP := object(d, "pricing"); len(bundledP) > 0 {
						next["pricing"] = clone(bundledP)
					}
				}
				if rURLs := stringsFromField(object(next, "release_dates"), "urls"); len(rURLs) == 1 && rURLs[0] == "https://docs.mistral.ai/models.md" {
					if bundledR := object(d, "release_dates"); len(bundledR) > 0 {
						next["release_dates"] = clone(bundledR)
					}
				}
				if curTargets := array(next, "targets"); len(curTargets) > 0 {
					for i, rawT := range curTargets {
						if tObj, ok := rawT.(map[string]any); ok && str(Object(tObj), "id") == "model-specs" && str(Object(tObj), "url") == "https://docs.mistral.ai/models.md" {
							tCopy := clone(Object(tObj))
							tCopy["url"] = "https://docs.mistral.ai/inference/pricing"
							curTargets[i] = tCopy
						}
					}
					next["targets"] = curTargets
				}
			}
			// Migrate deprecated bundled xAI docs.x.ai URLs (now redirecting to docs.grok.com) and add voice pricing URL.
			if id == "xai" {
				if pURLs := stringsFromField(object(next, "pricing"), "urls"); len(pURLs) == 1 && (pURLs[0] == "https://docs.x.ai/developers/models" || pURLs[0] == "https://docs.grok.com/developers/models") {
					if bundledP := object(d, "pricing"); len(bundledP) > 0 {
						next["pricing"] = clone(bundledP)
					}
				}
				if rURLs := stringsFromField(object(next, "release_dates"), "urls"); len(rURLs) == 1 && rURLs[0] == "https://docs.x.ai/developers/release-notes.md" {
					if bundledR := object(d, "release_dates"); len(bundledR) > 0 {
						next["release_dates"] = clone(bundledR)
					}
				}
				if curTargets := array(next, "targets"); len(curTargets) > 0 {
					for i, rawT := range curTargets {
						if tObj, ok := rawT.(map[string]any); ok && str(Object(tObj), "id") == "model-specs" {
							tCopy := clone(Object(tObj))
							changed := false
							if str(tCopy, "url") == "https://docs.x.ai/developers/models.md" {
								tCopy["url"] = "https://docs.grok.com/developers/models.md"
								changed = true
							}
							if pObj := object(tCopy, "parser"); str(pObj, "id_pattern") == `^(grok-[A-Za-z0-9.-]+)(?: \([^)]*\))?$` {
								pCopy := clone(pObj)
								pCopy["id_pattern"] = `^(grok-[A-Za-z0-9.-]+)(?:\s*\([^)]*\))*$`
								tCopy["parser"] = pCopy
								changed = true
							}
							if changed {
								curTargets[i] = tCopy
							}
						}
					}
					next["targets"] = curTargets
				}
			}
			// Migrate bundled ByteDance Ark source to include Volcengine Speech (TTS/ASR) pricing doc.
			if id == "bytedance-ark" {
				if pURLs := stringsFromField(object(next, "pricing"), "urls"); len(pURLs) == 1 && strings.Contains(pURLs[0], "docs.volcengine.com/docs/ark/model-pricing") {
					if bundledP := object(d, "pricing"); len(bundledP) > 0 {
						next["pricing"] = clone(bundledP)
					}
					if bundledHosts := stringsFromField(d, "allowed_hosts"); len(bundledHosts) > 0 {
						mergedHosts, _ := mergeUniqueStringList(stringsFromField(next, "allowed_hosts"), bundledHosts)
						if len(mergedHosts) > 0 {
							next["allowed_hosts"] = mergedHosts
						}
					}
				}
			}
			// Migrate Google Gemini model-specs parser from legacy Markdoc {% /section %} syntax to HTML table + Markdoc format.
			if id == "google-gemini" {
				if curTargets := array(next, "targets"); len(curTargets) > 0 {
					var bundledSpec Object
					for _, rawBT := range array(d, "targets") {
						if bt, ok := rawBT.(map[string]any); ok && str(Object(bt), "id") == "model-specs" {
							bundledSpec = Object(bt)
							break
						}
					}
					if len(bundledSpec) > 0 {
						for i, rawT := range curTargets {
							if tObj, ok := rawT.(map[string]any); ok && str(Object(tObj), "id") == "model-specs" {
								idPat := str(object(object(Object(tObj), "parser"), "detail"), "id_pattern")
								if strings.Contains(idPat, "{% /section %}") && !strings.Contains(idPat, "</t[hd]>") {
									curTargets[i] = clone(bundledSpec)
								}
							}
						}
						next["targets"] = curTargets
					}
				}
			}
			if encoded(next) != encoded(oldSource.Data) {
				if _, e = a.store.Put("sources", id, next, oldSource.Version); e != nil && e != ErrConflict {
					return e
				}
			}
		}
	}
	histRows, histUpdatedAt, histCounts, e := a.seedHistoricalPrices(seed.Sources)
	if e != nil {
		return e
	}
	if e = a.backfillFromCatalogSnapshot(); e != nil {
		return e
	}
	capabilityRows, e := a.seedModelCapabilities()
	if e != nil {
		return e
	}
	calendarRows, e := a.seedCalendars()
	if e != nil {
		return e
	}
	if e = a.ensureSeededSourceFetchHistory(seed.Sources, histUpdatedAt, histCounts); e != nil {
		return e
	}
	baselineRows = append(baselineRows, mergeCapabilityBaseline(histRows, capabilityRows)...)
	baselineRows = append(baselineRows, calendarRows...)
	const bundledID = "bundled-2026-11-19"
	if _, e = a.store.Get("baselines", bundledID); e == ErrNotFound {
		if _, e = a.store.Put("baselines", bundledID, Object{"resources": baselineRows, "origin": "bundled_baseline", "version": "2026-11-19", "sha256": hash(baselineRows)}, 0); e != nil {
			return e
		}
	}
	if oldBase, e := a.store.Get("settings", "baseline"); e == ErrNotFound {
		_, e = a.store.Put("settings", "baseline", Object{"baseline_id": bundledID, "origin": "bundled_baseline", "public_repository_configured": false}, 0)
		if e != nil {
			return e
		}
	} else if e == nil && str(oldBase.Data, "origin") == "bundled_baseline" && str(oldBase.Data, "baseline_id") != bundledID {
		nextBase := clone(oldBase.Data)
		nextBase["baseline_id"] = bundledID
		if _, e = a.store.Put("settings", "baseline", nextBase, oldBase.Version); e != nil {
			return e
		}
	}
	return nil
}

func mergeBundledReleaseDates(existing, bundled Object) (Object, bool) {
	if len(bundled) == 0 {
		return existing, false
	}
	if len(existing) == 0 {
		return clone(bundled), true
	}
	next := clone(existing)
	changed := false
	for _, key := range []string{"retrieval", "format", "strategy"} {
		if str(next, key) == "" && str(bundled, key) != "" {
			next[key] = str(bundled, key)
			changed = true
		}
	}
	existingURLs := stringsFromField(next, "urls")
	seen := make(map[string]bool, len(existingURLs))
	for _, u := range existingURLs {
		seen[u] = true
	}
	for _, u := range stringsFromField(bundled, "urls") {
		if u != "" && !seen[u] {
			existingURLs = append(existingURLs, u)
			seen[u] = true
			changed = true
		}
	}
	if len(existingURLs) > 0 && changed {
		urlsAny := make([]any, 0, len(existingURLs))
		for _, u := range existingURLs {
			urlsAny = append(urlsAny, u)
		}
		next["urls"] = urlsAny
	}
	return next, changed
}

func stringsFromField(m Object, k string) []string {
	raw := array(m, k)
	if len(raw) == 0 {
		return nil
	}
	out := make([]string, 0, len(raw))
	for _, item := range raw {
		if s, ok := item.(string); ok {
			out = append(out, s)
		}
	}
	return out
}

func (a *App) reconcileOfficialIsolation() error {
	sources, err := a.store.List("sources")
	if err != nil {
		return err
	}
	for _, s := range sources {
		if boolean(s.Data, "locked") {
			continue
		}
		wantRole := "official"
		if isPureAggregatorSource(s.ID) {
			wantRole = "aggregator"
		}
		if str(s.Data, "source_role") != wantRole {
			next := clone(s.Data)
			next["source_role"] = wantRole
			if _, e := a.store.Put("sources", s.ID, next, s.Version); e != nil && e != ErrConflict {
				return e
			}
		}
	}

	prices, err := a.store.List("prices")
	if err != nil {
		return err
	}
	channelOnly := buildChannelOnlyModelSet(prices)

	models, err := a.store.List("models")
	if err != nil {
		return err
	}
	modelByID := make(map[string]Resource, len(models))
	officialModels := make([]Resource, 0, len(models))
	for _, m := range models {
		isChan := isChannelReferenceModel(m, channelOnly)
		origin := str(m.Data, "origin")
		if !boolean(m.Data, "locked") && (origin == "collector" || origin == "bundled_baseline") {
			wantBasis := "official"
			if isChan {
				wantBasis = "channel"
			}
			inferredDate := ""
			if str(m.Data, "released_at") == "" {
				inferredDate = kit.ExtractDateFromModelID(str(m.Data, "official_id"))
				if inferredDate == "" {
					inferredDate = kit.LookupKnownReleaseDate(str(m.Data, "source_id"), str(m.Data, "official_id"))
				}
			}
			if str(m.Data, "basis") != wantBasis || inferredDate != "" {
				next := clone(m.Data)
				next["basis"] = wantBasis
				if inferredDate != "" {
					next["released_at"] = inferredDate
				}
				if updated, e := a.store.Put("models", m.ID, next, m.Version); e == nil {
					m = updated
				} else if e != ErrConflict {
					return e
				}
			}
		}
		modelByID[m.ID] = m
		if !isChan {
			officialModels = append(officialModels, m)
		}
	}

	offers, err := a.store.List("offerings")
	if err != nil {
		return err
	}
	for _, o := range offers {
		if boolean(o.Data, "locked") {
			continue
		}
		mid := strings.TrimSpace(str(o.Data, "model_id"))
		if mid == "" {
			if str(o.Data, "status") != "unmapped" {
				continue
			}
			exact, _ := matchOfficialExactAndSimilar(str(o.Data, "upstream_model"), str(o.Data, "downstream_model"), officialModels, true)
			if len(exact) != 1 {
				continue
			}
			next := clone(o.Data)
			next["model_id"] = exact[0].ID
			next["status"] = "mapped"
			next["mapping_origin"] = "exact"
			if _, e := a.store.Put("offerings", o.ID, next, o.Version); e != nil && e != ErrConflict {
				return e
			}
			continue
		}
		linked, exists := modelByID[mid]
		if exists && !isChannelReferenceModel(linked, channelOnly) {
			continue
		}
		next := clone(o.Data)
		delete(next, "model_id")
		delete(next, "mapping_origin")
		next["status"] = "unmapped"
		exact, _ := matchOfficialExactAndSimilar(str(o.Data, "upstream_model"), str(o.Data, "downstream_model"), officialModels, true)
		if len(exact) == 1 {
			next["model_id"] = exact[0].ID
			next["status"] = "mapped"
			next["mapping_origin"] = "exact"
		}
		if _, e := a.store.Put("offerings", o.ID, next, o.Version); e != nil && e != ErrConflict {
			return e
		}
	}
	return nil
}
func respond(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(data)
}
func (a *App) fail(w http.ResponseWriter, err error) {
	s, c, m := 500, "internal_error", "服务器内部错误"
	var detail any
	var e *APIError
	switch {
	case errors.As(err, &e):
		s, c, m, detail = e.Status, e.Code, e.Message, e.Details
	case errors.Is(err, ErrNotFound):
		s, c, m = 404, "not_found", "未找到目标资源"
	case errors.Is(err, ErrConflict):
		s, c, m = 409, "version_conflict", "资源已被修改，请刷新后重新预览"
	default:
		m = err.Error()
	}
	respond(w, s, a.store.Redact(Object{"error": Object{"code": c, "message": m, "details": detail}}))
}
func decode(r *http.Request, out any) error {
	defer r.Body.Close()
	d := json.NewDecoder(io.LimitReader(r.Body, 2<<20))
	d.UseNumber()
	if err := d.Decode(out); err != nil {
		return bad("JSON 格式无效：" + err.Error())
	}
	var extra any
	if d.Decode(&extra) != io.EOF {
		return bad("请求体只能包含单个 JSON 对象")
	}
	return nil
}
func (a *App) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, r *http.Request) {
		if e := a.store.Check(r.Context()); e != nil {
			a.fail(w, e)
			return
		}
		respond(w, 200, Object{"status": "ok", "version": "0.1.0"})
	})
	mux.HandleFunc("/api/v1/openapi.json", func(w http.ResponseWriter, r *http.Request) { respond(w, 200, openAPI()) })
	mux.HandleFunc("/api/v1/", a.dispatch)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		origin := r.Header.Get("Origin")
		allowed := false
		for _, o := range strings.Split(a.cfg.Origins, ",") {
			if origin != "" && origin == strings.TrimSpace(o) {
				allowed = true
			}
		}
		if origin != "" {
			u, _ := url.Parse(origin)
			if u != nil && u.Host == r.Host {
				allowed = true
			}
			if !allowed {
				respond(w, 403, Object{"error": Object{"code": "origin_denied", "message": "不允许该来源域名访问"}})
				return
			}
			w.Header().Set("Access-Control-Allow-Origin", origin)
			w.Header().Set("Vary", "Origin")
			w.Header().Set("Access-Control-Allow-Credentials", "true")
			w.Header().Set("Access-Control-Allow-Headers", "Authorization, Content-Type, If-Match, Last-Event-ID, X-CSRF-Token")
			w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")
		}
		if r.Method == "OPTIONS" {
			w.WriteHeader(204)
			return
		}
		w.Header().Set("X-Content-Type-Options", "nosniff")
		if a.serveStaticSPA(w, r) {
			return
		}
		isBridge := strings.HasPrefix(r.URL.Path, "/api/v1/bridge/")
		if r.URL.Path != "/healthz" && !isBridge && !isPublicAuthPath(r.URL.Path) {
			bearerOK := a.cfg.Token != "" && constantTimeEqualStrings(r.Header.Get("Authorization"), "Bearer "+a.cfg.Token)
			if !bearerOK {
				if a.cfg.RequireWebAuth {
					claims, ok := a.verifyRequestSession(r)
					if !ok {
						respond(w, 401, Object{"error": Object{"code": "web_auth_required", "message": "请先登录管理员账号"}})
						return
					}
					if isMutatingMethod(r.Method) && !constantTimeEqualStrings(r.Header.Get("X-CSRF-Token"), claims.CSRF) {
						respond(w, 403, Object{"error": Object{"code": "csrf_invalid", "message": "会话安全校验已失效，请刷新页面重试"}})
						return
					}
				} else if a.cfg.Token != "" {
					respond(w, 401, Object{"error": Object{"code": "unauthorized", "message": "请提供有效的服务访问令牌"}})
					return
				}
			}
		}
		mux.ServeHTTP(w, r)
	})
}

var resourceKinds = map[string]bool{"instances": true, "sources": true, "models": true, "offerings": true, "prices": true, "mappings": true, "agent-configs": true, "schedules": true, "calendars": true, "decisions": true, "settings": true}

func (a *App) dispatch(w http.ResponseWriter, r *http.Request) {
	p := strings.Split(strings.Trim(strings.TrimPrefix(r.URL.Path, "/api/v1/"), "/"), "/")
	if len(p) == 0 {
		a.fail(w, ErrNotFound)
		return
	}
	var result any
	var err error
	status := 200
	switch p[0] {
	case "auth":
		a.handleAuth(w, r, p)
		return
	case "bridge":
		a.bridge(w, r, p)
		return
	case "catalog":
		result, err = a.catalog(r, p)
	case "pricing":
		result, err = a.pricing(r, p)
	case "extensions":
		result, err = a.extensionsRoute(r, p)
	case "changes":
		result, err = a.changeRoute(r, p)
	case "reviews":
		result, err = a.reviewRoute(r, p)
	case "jobs":
		a.jobRoute(w, r, p)
		return
	case "agent-records":
		result, err = a.agentRecordsRoute(r, p)
	case "runtime":
		if r.Method != "GET" {
			err = bad("仅支持 GET 请求")
			break
		}
		result = Object{"pi_configured": a.cfg.PiCommand != "", "pi_command": a.cfg.PiCommand, "extension": a.cfg.Extension, "one_active_agent": true, "protocol": "pi-rpc", "version": "1.5.1", "capabilities": []string{"http_sources", "sqlite", "sse_replay", "remote_readback", "decimal_pricing", "agent_tools"}}
	case "evidence":
		result, err = a.evidenceRoute(r, p)
	default:
		if p[0] == "channels" && r.Method == "GET" && len(p) <= 2 {
			result, err = a.crud(r, p)
			break
		}
		if !resourceKinds[p[0]] {
			err = ErrNotFound
			break
		}
		if len(p) > 2 {
			result, err = a.action(r, p)
		} else {
			result, err = a.crud(r, p)
			if r.Method == "POST" {
				status = 201
			}
		}
	}
	if err != nil {
		a.fail(w, err)
		return
	}
	respond(w, status, a.store.Redact(result))
}
func expected(r *http.Request) (int64, error) {
	v := strings.Trim(r.Header.Get("If-Match"), "\"")
	if v == "" {
		return 0, &APIError{428, "version_required", "缺少资源版本号请求头 If-Match", nil}
	}
	n, e := strconv.ParseInt(v, 10, 64)
	if e != nil || n < 1 {
		return 0, bad("If-Match 版本号格式无效")
	}
	return n, nil
}
func (a *App) crud(r *http.Request, p []string) (any, error) {
	kind := p[0]
	id := ""
	if len(p) > 1 {
		id = p[1]
	}
	if r.Method == "GET" {
		if id != "" {
			return a.store.Get(kind, id)
		}
		all, e := a.store.List(kind)
		if e != nil {
			return nil, e
		}
		filtered := []Resource{}
		q := strings.ToLower(r.URL.Query().Get("q"))
		for _, v := range all {
			match := q == "" || strings.Contains(strings.ToLower(encoded(v.Data)), q)
			for _, k := range []string{"instance_id", "source_id", "model_id", "channel_id", "status", "provider_id", "basis", "publisher_id", "source_role"} {
				if f := r.URL.Query().Get(k); f != "" && fmt.Sprint(v.Data[k]) != f {
					match = false
				}
			}
			if match {
				filtered = append(filtered, v)
			}
		}
		offset, _ := strconv.Atoi(r.URL.Query().Get("offset"))
		limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
		if offset < 0 {
			offset = 0
		}
		if limit < 1 || limit > 50000 {
			limit = 10000
		}
		total := len(filtered)
		if offset > total {
			offset = total
		}
		end := offset + limit
		if end > total {
			end = total
		}
		return Object{"items": filtered[offset:end], "total": total, "offset": offset, "limit": limit}, nil
	}
	if r.Method == "DELETE" {
		if id == "" {
			return nil, bad("请指定要删除的资源 ID")
		}
		v, e := expected(r)
		if e != nil {
			return nil, e
		}
		old, e := a.store.Get(kind, id)
		if e != nil {
			return nil, e
		}
		if boolean(old.Data, "locked") {
			return nil, &APIError{423, "locked", "该资源已锁定，请先解锁后再删除", nil}
		}
		e = a.store.Delete(kind, id, v)
		return Object{"deleted": e == nil}, e
	}
	if r.Method != "POST" && r.Method != "PUT" {
		return nil, &APIError{405, "method_not_allowed", "不支持该请求方法", nil}
	}
	var d Object
	if e := decode(r, &d); e != nil {
		return nil, e
	}
	v := int64(0)
	if r.Method == "POST" {
		if id != "" {
			return nil, bad("新建资源请直接请求集合路径")
		}
		id = str(d, "id")
		delete(d, "id")
		if id == "" {
			id = newID()
		}
	} else {
		if id == "" {
			return nil, bad("请指定要更新的资源 ID")
		}
		var e error
		v, e = expected(r)
		if e != nil {
			return nil, e
		}
	}
	if old, e := a.store.Get(kind, id); e == nil {
		if boolean(old.Data, "locked") && r.Method == "PUT" {
			if !boolean(d, "unlock") {
				return nil, &APIError{423, "locked", "该资源已锁定，请显式传入 unlock=true 后再修改", nil}
			}
		}
		if kind == "instances" {
			for _, k := range []string{"admin_secret_ref", "inference_secret_ref"} {
				if _, ok := d[k]; !ok {
					d[k] = old.Data[k]
				}
			}
		}
		if kind == "sources" {
			if _, present := d["targets"]; !present && old.Data["targets"] != nil {
				d["targets"] = old.Data["targets"]
			}
		}
	}
	if e := a.validate(kind, id, d); e != nil {
		return nil, e
	}
	delete(d, "unlock")
	return a.store.Put(kind, id, d, v)
}
func validURL(raw string) error {
	u, e := url.Parse(raw)
	if e != nil || u.Host == "" || (u.Scheme != "http" && u.Scheme != "https") || u.User != nil {
		return bad("请填写完整的 HTTP(S) 地址（不得包含账号密码）")
	}
	return nil
}
func (a *App) validate(kind, id string, d Object) error {
	switch kind {
	case "instances":
		if e := validURL(str(d, "base_url")); e != nil {
			return e
		}
		d["base_url"] = strings.TrimRight(str(d, "base_url"), "/")
		if boolean(d, "clear_inference_token") {
			delete(d, "inference_secret_ref")
			delete(d, "inference_token_name")
			delete(d, "inference_token_source")
			delete(d, "inference_token_updated_at")
		}
		delete(d, "clear_inference_token")
		for _, key := range []string{"admin_token", "inference_token"} {
			if value := strings.TrimSpace(str(d, key)); value != "" {
				ref := id + ":" + key + ":" + newID()
				if e := a.store.SaveSecret(ref, value); e != nil {
					return e
				}
				d[strings.TrimSuffix(key, "_token")+"_secret_ref"] = ref
				if key == "inference_token" {
					d["inference_token_source"] = "manual"
					d["inference_token_updated_at"] = now()
				}
			}
			delete(d, key)
		}
	case "models":
		if str(d, "official_id") == "" || str(d, "publisher_id") == "" {
			return bad("请填写标准模型标识 official_id 与所属厂商 publisher_id（保留精确大小写）")
		}
	case "prices":
		return validatePrice(d)
	case "sources":
		if str(d, "name") == "" {
			return bad("请填写价格源名称")
		}
		for _, k := range []string{"identity", "pricing", "release_dates"} {
			for _, v := range array(object(d, k), "urls") {
				u, _ := v.(string)
				if e := validURL(u); e != nil {
					return e
				}
			}
		}
		return validateSourceTargets(d)
	case "settings":
		if id == "search" {
			if key := str(d, "api_key"); key != "" {
				ref := "search:" + newID()
				if e := a.store.SaveSecret(ref, key); e != nil {
					return e
				}
				d["api_key_ref"] = ref
			}
			delete(d, "api_key")
		}
	case "agent-configs":
		for _, k := range []string{"instance_id", "channel_id", "model"} {
			if fmt.Sprint(d[k]) == "" || d[k] == nil {
				return bad("缺少必填字段：" + k)
			}
		}
		if _, e := a.store.Get("instances", str(d, "instance_id")); e != nil {
			return e
		}
		d["api"] = "openai-completions"
		if str(d, "model") == "" {
			return bad("请选择模型")
		}
	case "mappings":
		for _, k := range []string{"instance_id", "channel_id", "upstream_model", "model_id"} {
			if d[k] == nil || fmt.Sprint(d[k]) == "" {
				return bad("缺少必填字段：" + k)
			}
		}
		if _, e := a.store.Get("models", str(d, "model_id")); e != nil {
			return e
		}
	case "schedules":
		n := integer(d, "interval_minutes")
		if n < 1 {
			return bad("同步间隔 interval_minutes 必须大于等于 1 分钟")
		}
		switch str(d, "type") {
		case "", "refresh_source":
			if str(d, "source_id") == "" {
				return bad("请指定价格源 source_id")
			}
		case "sync_channels":
			if str(d, "instance_id") == "" {
				return bad("请指定站点 instance_id")
			}
		default:
			return bad("不支持的定时任务类型")
		}
	case "calendars":
		if _, e := time.LoadLocation(str(d, "timezone")); e != nil {
			return bad("请填写有效的 IANA 时区名称")
		}
		for _, field := range []string{"coverage_from", "coverage_to"} {
			if raw := str(d, field); raw != "" {
				if _, e := time.Parse("2006-01-02", raw); e != nil {
					return bad(field + " 必须使用 YYYY-MM-DD 格式")
				}
			}
		}
		for _, field := range []string{"holidays", "makeup_workdays"} {
			for _, x := range array(d, field) {
				s, _ := x.(string)
				if _, e := time.Parse("2006-01-02", s); e != nil {
					return bad("节假日/调休日期必须使用 YYYY-MM-DD 格式")
				}
			}
		}
	}
	return nil
}
func (a *App) action(r *http.Request, p []string) (any, error) {
	if p[0] == "sources" && p[2] == "targets" {
		return a.sourceTargetAction(r, p)
	}
	if r.Method == "GET" && p[2] == "history" {
		return a.store.History(p[0], p[1])
	}
	if r.Method == "GET" && len(p) == 3 && p[0] == "sources" && p[2] == "fetch-history" {
		return a.getSourceFetchHistory(p[1])
	}
	if r.Method == "GET" && len(p) == 3 && p[0] == "instances" && p[2] == "site-pricing" {
		return a.sitePricing(r.Context(), p[1])
	}
	if r.Method != "POST" {
		return nil, &APIError{405, "method_not_allowed", "仅支持 POST 请求", nil}
	}
	switch p[0] + "/" + p[2] {
	case "instances/probe":
		return a.probeInstance(r.Context(), p[1])
	case "instances/sync":
		return a.startJob("sync_channels", Object{"instance_id": p[1]})
	case "instances/inference-token":
		d := Object{}
		if r.Body != nil && r.ContentLength != 0 {
			if e := decode(r, &d); e != nil {
				return nil, e
			}
		}
		return a.provisionInferenceToken(r.Context(), p[1], d)
	case "sources/refresh":
		return a.startJob("refresh_source", Object{"source_id": p[1]})
	case "agent-configs/test":
		return a.testAgentConfig(r.Context(), p[1])
	case "sources/discover":
		return a.discover(r.Context(), p[1])
	case "sources/openrouter-fallback":
		d := Object{}
		if r.Body != nil && r.ContentLength != 0 {
			if e := decode(r, &d); e != nil {
				return nil, e
			}
		}
		return a.applyOpenRouterFallback(r.Context(), p[1], d)
	case "calendars/refresh":
		return a.refreshCalendar(r.Context(), p[1])
	}
	if p[0] == "instances" && p[2] == "channels" {
		return a.channelAction(r, p)
	}
	return nil, ErrNotFound
}
func (a *App) evidenceRoute(r *http.Request, p []string) (any, error) {
	if r.Method != "GET" || len(p) != 2 {
		return nil, ErrNotFound
	}
	var u, sha, at, ct string
	var body []byte
	e := a.store.db.QueryRow("SELECT url,sha256,checked_at,content_type,body FROM evidence WHERE id=?", p[1]).Scan(&u, &sha, &at, &ct, &body)
	if e != nil {
		return nil, ErrNotFound
	}
	return Object{"id": p[1], "url": u, "sha256": sha, "checked_at": at, "content_type": ct, "text": string(body)}, nil
}
func (a *App) runSchedules() {
	list, e := a.store.List("schedules")
	if e != nil {
		return
	}
	for _, v := range list {
		if !boolean(v.Data, "enabled") {
			continue
		}
		last, _ := time.Parse(time.RFC3339Nano, str(v.Data, "last_started_at"))
		if time.Since(last) < time.Duration(integer(v.Data, "interval_minutes"))*time.Minute {
			continue
		}
		v.Data["last_started_at"] = now()
		if _, e = a.store.Put(v.Kind, v.ID, v.Data, v.Version); e == nil {
			if str(v.Data, "type") == "sync_channels" {
				_, _ = a.startJob("sync_channels", Object{"instance_id": str(v.Data, "instance_id"), "schedule_id": v.ID})
			} else {
				_, _ = a.startJob("refresh_source", Object{"source_id": str(v.Data, "source_id"), "schedule_id": v.ID})
			}
		}
	}
}
func (a *App) localPath(parts ...string) string {
	return filepath.Join(append([]string{a.cfg.DataDir}, parts...)...)
}
