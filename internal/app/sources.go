package app

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"golang.org/x/net/html"
	"io"
	"net"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"

	"new-api-pricemap/internal/collectors"
	"new-api-pricemap/internal/collectors/kit"
	_ "new-api-pricemap/internal/collectors/providers"
)

func targetPricingURLs(source Resource) []string {
	out := []string{}
	seen := map[string]bool{}
	add := func(s string) {
		s = strings.TrimSpace(s)
		if s != "" && !seen[s] {
			out = append(out, s)
			seen[s] = true
		}
	}
	// 1. Explicit configured pricing URLs
	for _, x := range array(object(source.Data, "pricing"), "urls") {
		if s, ok := x.(string); ok {
			add(s)
		}
	}
	if pURL := str(object(source.Data, "parser"), "url"); pURL != "" {
		add(pURL)
	}
	// 2. Default provider URLs (fallback when source has no explicit pricing URLs)
	if len(out) == 0 {
		if p, ok := collectors.Get(source.ID); ok {
			for _, u := range p.DefaultURLs() {
				add(u)
			}
		}
	}
	// 3. Fallback to identity URLs if empty
	if len(out) == 0 {
		for _, x := range array(object(source.Data, "identity"), "urls") {
			if s, ok := x.(string); ok {
				add(s)
			}
		}
	}
	return out
}

func targetReleaseDateURLs(source Resource) []string {
	out := []string{}
	seen := map[string]bool{}
	add := func(s string) {
		s = strings.TrimSpace(s)
		if s != "" && !seen[s] {
			out = append(out, s)
			seen[s] = true
		}
	}
	if _, hasExplicit := source.Data["release_dates"]; hasExplicit {
		for _, x := range array(object(source.Data, "release_dates"), "urls") {
			if s, ok := x.(string); ok {
				add(s)
			}
		}
		return out
	}
	if p, ok := collectors.Get(source.ID); ok {
		if rdp, ok2 := p.(collectors.ReleaseDateProvider); ok2 {
			for _, u := range rdp.DefaultReleaseURLs() {
				add(u)
			}
		}
	}
	return out
}

func sourceURLs(d Object) []string {
	out := []string{}
	seen := map[string]bool{}
	for _, kind := range []string{"identity", "pricing", "release_dates"} {
		for _, field := range []string{"urls", "optional_urls"} {
			for _, x := range array(object(d, kind), field) {
				s, _ := x.(string)
				if s != "" && !seen[s] {
					out = append(out, s)
					seen[s] = true
				}
			}
		}
	}
	for _, target := range array(d, "targets") {
		if row, ok := target.(map[string]any); ok && str(row, "url") != "" {
			out = append(out, str(row, "url"))
		}
	}
	return out
}
func allowedSourceURL(d Object, raw string) bool {
	u, e := url.Parse(raw)
	if e != nil || u.User != nil || (u.Scheme != "https" && u.Scheme != "http") {
		return false
	}
	for _, p := range collectors.All() {
		for _, host := range p.AllowedHosts() {
			if strings.EqualFold(host, u.Host) {
				return true
			}
		}
	}
	for _, v := range sourceURLs(d) {
		base, _ := url.Parse(v)
		if base != nil && strings.EqualFold(base.Host, u.Host) {
			return true
		}
	}
	return false
}
func (a *App) fetchEvidence(ctx context.Context, source Resource, raw string) (Object, error) {
	return a.fetchSourceEvidence(ctx, source, raw, nil)
}

func isRetryableFetchError(ctx context.Context, err error) bool {
	if err == nil || ctx.Err() != nil {
		return false
	}
	var apiErr *APIError
	if errors.As(err, &apiErr) {
		return false
	}
	var netErr net.Error
	if errors.As(err, &netErr) && netErr.Timeout() {
		return true
	}
	if errors.Is(err, io.EOF) || errors.Is(err, io.ErrUnexpectedEOF) {
		return true
	}
	msg := strings.ToLower(err.Error())
	return strings.Contains(msg, "timeout") ||
		strings.Contains(msg, "connection reset") ||
		strings.Contains(msg, "eof")
}

func canRetryFetch(ctx context.Context, rawURL string) (time.Duration, bool) {
	if ctx.Err() != nil {
		return 0, false
	}
	backoff := 1500 * time.Millisecond
	if isLoopbackURLList([]string{rawURL}) {
		backoff = 50 * time.Millisecond
	}
	if deadline, ok := ctx.Deadline(); ok {
		minRemaining := 10 * time.Second
		if isLoopbackURLList([]string{rawURL}) {
			minRemaining = 200 * time.Millisecond
		}
		if time.Until(deadline) < minRemaining {
			return 0, false
		}
	}
	return backoff, true
}

func (a *App) fetchSourceEvidence(ctx context.Context, source Resource, raw string, target Object) (Object, error) {
	if !allowedSourceURL(source.Data, raw) {
		return nil, bad("目标 URL 域名不属于该价格源配置的官方安全域名")
	}
	var secret string
	if auth := str(object(target, "auth"), "type"); auth != "" {
		parsedRaw, parseErr := url.Parse(raw)
		if parseErr != nil {
			return nil, parseErr
		}
		base, _ := url.Parse(str(target, "url"))
		if parsedRaw.Scheme != "https" || base == nil || !strings.EqualFold(parsedRaw.Host, base.Host) {
			return nil, bad("带凭据的抓取只能访问配置的 HTTPS 主机")
		}
		var secErr error
		secret, secErr = a.store.Secret(sourceTargetSecretRef(source.ID, target))
		if secErr != nil {
			return nil, bad("该采集入口尚未保存凭据")
		}
	}
	buildReq := func() (*http.Request, error) {
		req, e := http.NewRequestWithContext(ctx, "GET", raw, nil)
		if e != nil {
			return nil, e
		}
		req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/124.0.0.0 Safari/537.36")
		hostLower := strings.ToLower(req.URL.Host)
		pricingFmt := strings.ToLower(strings.TrimSpace(str(object(source.Data, "pricing"), "format")))
		if !strings.Contains(hostLower, "tencent.com") {
			if strings.Contains(hostLower, "prices.azure.com") {
				req.Header.Set("Accept", "application/json")
			} else if pricingFmt == "markdown" ||
				strings.Contains(hostLower, "elevenlabs.io") ||
				strings.Contains(hostLower, "deepgram.com") ||
				strings.Contains(hostLower, "assemblyai.com") ||
				strings.Contains(hostLower, "cartesia.ai") ||
				strings.Contains(hostLower, "gladia.io") ||
				strings.Contains(hostLower, "mixedbread.com") ||
				strings.Contains(hostLower, "speechmatics.com") {
				req.Header.Set("Accept", "text/markdown,text/html;q=0.9,*/*;q=0.8")
			} else {
				req.Header.Set("Accept", "text/html,application/xhtml+xml,application/xml;q=0.9,*/*;q=0.8")
			}
			if strings.HasSuffix(hostLower, ".cn") || strings.Contains(hostLower, "volcengine.com") || strings.Contains(hostLower, "aliyun.com") || strings.Contains(hostLower, "baidu.com") {
				req.Header.Set("Accept-Language", "zh-CN,zh;q=0.9,en;q=0.8")
			} else {
				req.Header.Set("Accept-Language", "en-US,en;q=0.9")
			}
		}
		if auth := str(object(target, "auth"), "type"); auth != "" {
			if auth == "bearer" {
				req.Header.Set("Authorization", "Bearer "+secret)
			} else {
				req.Header.Set(auth, secret)
			}
			if version := str(target, "anthropic_version"); version != "" {
				req.Header.Set("anthropic-version", version)
			}
		}
		if (str(object(source.Data, "parser"), "type") == "kimi_static_tables" || strings.Contains(raw, "platform.kimi.")) && strings.HasSuffix(raw, "/pricing/chat") {
			req.Header.Set("Accept", "text/html")
		}
		return req, nil
	}
	client := *a.client
	client.CheckRedirect = func(req *http.Request, via []*http.Request) error {
		if len(via) > 5 || !allowedSourceURL(source.Data, req.URL.String()) ||
			(secret != "" && (req.URL.Scheme != "https" || !strings.EqualFold(req.URL.Host, via[0].URL.Host) ||
				!validTargetURL(req.URL.String()) || strings.Contains(req.URL.String(), secret) || strings.Contains(req.URL.String(), url.QueryEscape(secret)))) {
			return bad("网页重定向跳出了该价格源允许的官方域名范围")
		}
		return nil
	}
	var resp *http.Response
	var reqErr error
	for attempt := 0; attempt < 2; attempt++ {
		req, e := buildReq()
		if e != nil {
			return nil, e
		}
		resp, reqErr = client.Do(req)
		if reqErr == nil && (resp.StatusCode == 429 || resp.StatusCode == 502 || resp.StatusCode == 503 || resp.StatusCode == 504) && attempt == 0 {
			if wait, ok := canRetryFetch(ctx, raw); ok {
				skipRetry := false
				if resp.StatusCode == 429 {
					if strings.EqualFold(strings.TrimSpace(resp.Header.Get("X-Vercel-Mitigated")), "challenge") ||
						strings.EqualFold(strings.TrimSpace(resp.Header.Get("Cf-Mitigated")), "challenge") {
						skipRetry = true
					}
					for _, hdr := range []string{"Retry-After", "x-ms-ratelimit-retailPrices-retry-after"} {
						if skipRetry {
							break
						}
						if ra := strings.TrimSpace(resp.Header.Get(hdr)); ra != "" {
							if sec, sErr := strconv.Atoi(ra); sErr == nil {
								if sec > 10 {
									skipRetry = true
								} else if sec > 0 {
									wait = time.Duration(sec) * time.Second
								}
							}
							break
						}
					}
				}
				if !skipRetry {
					_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 4096))
					resp.Body.Close()
					timer := time.NewTimer(wait)
					select {
					case <-ctx.Done():
						timer.Stop()
						return nil, ctx.Err()
					case <-timer.C:
					}
					continue
				}
			}
		}
		if reqErr != nil && attempt == 0 && isRetryableFetchError(ctx, reqErr) {
			if wait, ok := canRetryFetch(ctx, raw); ok {
				timer := time.NewTimer(wait)
				select {
				case <-ctx.Done():
					timer.Stop()
					return nil, ctx.Err()
				case <-timer.C:
				}
				continue
			}
		}
		break
	}
	if reqErr != nil {
		if secret != "" {
			if requestError, ok := reqErr.(*url.Error); ok {
				return nil, fmt.Errorf("采集入口请求失败：%s", strings.ReplaceAll(requestError.Err.Error(), secret, "[REDACTED]"))
			}
		}
		return nil, reqErr
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("价格源请求返回 HTTP %d：%s", resp.StatusCode, raw)
	}
	maxBytes := integer(source.Data, "max_bytes")
	if maxBytes <= 0 {
		maxBytes = 8 << 20
	}
	if maxBytes > 128<<20 {
		maxBytes = 128 << 20
	}
	body, e := io.ReadAll(io.LimitReader(resp.Body, maxBytes+1))
	if e != nil {
		return nil, e
	}
	if len(body) == 0 || int64(len(body)) > maxBytes {
		return nil, bad("价格源响应内容为空或超出单页大小上限")
	}
	if secret != "" {
		text := strings.ReplaceAll(string(body), secret, "[REDACTED]")
		escaped := encoded(secret)
		body = []byte(strings.ReplaceAll(text, escaped[1:len(escaped)-1], "[REDACTED]"))
	}
	ct := resp.Header.Get("Content-Type")
	if strings.Contains(ct, "image/") || strings.Contains(ct, "application/pdf") {
		return nil, bad("暂不支持直接解析图片或 PDF 二进制文件，请使用结构化网页或文本接口")
	}
	sha := sha256.Sum256(body)
	shaString := hex.EncodeToString(sha[:])
	id := hash(Object{"url": resp.Request.URL.String(), "sha256": shaString})
	at := now()
	_, e = a.store.db.Exec("INSERT INTO evidence(id,url,sha256,checked_at,content_type,body) VALUES(?,?,?,?,?,?) ON CONFLICT(id) DO UPDATE SET checked_at=excluded.checked_at", id, resp.Request.URL.String(), shaString, at, ct, body)
	if e != nil {
		return nil, e
	}
	return Object{"id": id, "url": raw, "sha256": shaString, "checked_at": at, "content_type": ct, "bytes": len(body), "body": string(body), "source_id": source.ID}, nil
}
func lookup(v any, path string) any {
	for _, k := range strings.Split(path, ".") {
		if k == "" {
			continue
		}
		m, ok := v.(map[string]any)
		if !ok {
			return nil
		}
		v = m[k]
	}
	return v
}
func (a *App) refreshSource(ctx context.Context, job, id string) (any, error) {
	return a.refreshSourceTarget(ctx, job, id, "")
}

func (a *App) refreshSourceTarget(ctx context.Context, job, id, targetID string) (any, error) {
	slot, _ := a.sourceRefresh.LoadOrStore(id, make(chan struct{}, 1))
	gate := slot.(chan struct{})
	select {
	case gate <- struct{}{}:
		defer func() { <-gate }()
	case <-ctx.Done():
		return nil, ctx.Err()
	}
	source, e := a.store.Get("sources", id)
	if e != nil {
		return nil, e
	}
	if !boolean(source.Data, "enabled") {
		return nil, bad("该价格源当前已停用")
	}
	if targetID != "" {
		target, e := a.refreshableTarget(id, targetID)
		if e != nil {
			return nil, e
		}
		return a.runSourceTarget(ctx, job, source, target)
	}
	return a.refreshLegacySource(ctx, job, source, sourceURLsForRole(source, "pricing"), sourceURLsForRole(source, "release_dates"), true, nil)
}

func (a *App) refreshLegacySource(ctx context.Context, job string, source Resource, urls, releaseURLs []string, full bool, priceParser Object) (any, error) {
	id := source.ID
	parser := object(source.Data, "parser")
	overridePriceParser := len(priceParser) > 0
	if overridePriceParser {
		parser = priceParser
	}
	if full && len(urls) > 0 {
		previous, e := a.store.List("prices")
		if e != nil {
			return nil, e
		}
		for _, old := range previous {
			if str(old.Data, "source_id") == id && str(old.Data, "origin") == "collector" && !boolean(old.Data, "locked") {
				old.Data["stale"] = true
				old.Data["stale_reason"] = "尚未在最近一次价格源抓取中确认"
				if _, e = a.store.Put(old.Kind, old.ID, old.Data, old.Version); e != nil {
					return nil, e
				}
			}
		}
	}
	existingModelsBefore := map[string]bool{}
	if full {
		if allM, mErr := a.store.List("models"); mErr == nil {
			for _, m := range allM {
				if str(m.Data, "source_id") == id {
					existingModelsBefore[m.ID] = true
				}
			}
		}
	}
	evidence := []Object{}
	errors := []string{}
	normalized := 0
	visited := map[string]bool{}
	seenDocModels := map[string]bool{}
	fetchedBodies := map[string]string{}
	fetchedEvByURL := map[string]Object{}
	releaseEvByURL := map[string]Object{}
	for index := 0; index < len(urls); index++ {
		raw := urls[index]
		if visited[raw] {
			continue
		}
		visited[raw] = true
		if len(visited) > 500 {
			errors = append(errors, "source pagination exceeds 500 pages")
			break
		}
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		ev, fe := a.fetchEvidence(ctx, source, raw)
		if fe != nil {
			errors = append(errors, fe.Error())
			_, _ = a.store.Event(job, "source.fetch.failed", Object{"url": raw, "role": "pricing", "error": fe.Error()})
			continue
		}
		body := str(ev, "body")
		delete(ev, "body")
		ev["role"] = "pricing"
		fetchedBodies[raw] = body
		fetchedEvByURL[raw] = ev
		evidence = append(evidence, ev)
		_, _ = a.store.Event(job, "source.fetched", ev)

		// 1. Registered dedicated provider collector
		if prov, isRegistered := collectors.Get(source.ID); isRegistered && !overridePriceParser {
			discoveredLinks := 0
			if ld, ok := prov.(collectors.LinkDiscoverer); ok {
				for _, nextURL := range ld.DiscoverPricingURLs(body, raw) {
					nextURL = strings.TrimSpace(nextURL)
					if nextURL != "" && !visited[nextURL] && allowedSourceURL(source.Data, nextURL) {
						urls = append(urls, nextURL)
						discoveredLinks++
					}
				}
			}
			n, pe := a.parseDocumentPrices(source, ev, body, seenDocModels)
			normalized += n
			if pe != nil {
				// Index pages that successfully discovered child model pricing URLs do not need direct models.
				if discoveredLinks == 0 {
					errors = append(errors, pe.Error())
				}
			} else if source.ID == "openrouter" && n > 0 {
				_, _ = a.enrichCapabilitiesFromOpenRouterBody(body, raw, str(ev, "id"))
				_ = a.reconcileOpenRouterStandardEndpoints(ctx, source, raw, nil)
			}
			continue
		}

		// 2. Generic json_models recipe
		parserType := str(parser, "type")
		matchesPage := str(parser, "url") == "" || str(parser, "url") == raw
		if !matchesPage && str(parser, "next_path") != "" {
			base, _ := url.Parse(str(parser, "url"))
			current, _ := url.Parse(raw)
			matchesPage = base != nil && current != nil && base.Host == current.Host && base.Path == current.Path
		}
		if parserType == "json_models" && matchesPage {
			n, pe := a.parseJSONModels(source, ev, body, parser)
			if pe != nil {
				errors = append(errors, pe.Error())
			} else {
				normalized += n
			}
			if nextPath := str(parser, "next_path"); nextPath != "" {
				var root any
				_ = json.Unmarshal([]byte(body), &root)
				if next, ok := lookup(root, nextPath).(string); ok && next != "" {
					base, _ := url.Parse(raw)
					rel, pe := url.Parse(next)
					if pe != nil {
						errors = append(errors, "invalid next page URL")
					} else {
						nextURL := base.ResolveReference(rel).String()
						if !allowedSourceURL(source.Data, nextURL) || visited[nextURL] {
							errors = append(errors, "invalid or repeated next page URL")
						} else {
							urls = append(urls, nextURL)
						}
					}
				}
			}
		} else if parserType == "kimi_static_tables" {
			n, pe := a.parseKimi(ctx, source, ev, body)
			if pe != nil {
				errors = append(errors, pe.Error())
			} else {
				normalized += n
			}
		}
	}

	// Best-effort supplemental pricing URLs (e.g. rate-limited REST feeds like prices.azure.com).
	// Parsed normally when reachable; rate-limit / transient errors are recorded in events without
	// degrading a healthy primary scrape to partial_failure.
	if full {
		for _, optRaw := range stringsFromField(object(source.Data, "pricing"), "optional_urls") {
			optRaw = strings.TrimSpace(optRaw)
			if optRaw == "" || visited[optRaw] || !allowedSourceURL(source.Data, optRaw) {
				continue
			}
			visited[optRaw] = true
			if ctx.Err() != nil {
				return nil, ctx.Err()
			}
			ev, fe := a.fetchEvidence(ctx, source, optRaw)
			if fe != nil {
				_, _ = a.store.Event(job, "source.optional_fetch.skipped", Object{"url": optRaw, "role": "pricing_optional", "error": fe.Error()})
				if normalized == 0 {
					errors = append(errors, fe.Error())
				}
				continue
			}
			body := str(ev, "body")
			delete(ev, "body")
			ev["role"] = "pricing_optional"
			fetchedBodies[optRaw] = body
			fetchedEvByURL[optRaw] = ev
			evidence = append(evidence, ev)
			_, _ = a.store.Event(job, "source.fetched", ev)
			if _, isRegistered := collectors.Get(source.ID); isRegistered && !overridePriceParser {
				n, pe := a.parseDocumentPrices(source, ev, body, seenDocModels)
				normalized += n
				if pe != nil {
					_, _ = a.store.Event(job, "source.optional_parse.skipped", Object{"url": optRaw, "role": "pricing_optional", "error": pe.Error()})
				}
			}
		}
	}

	releaseDates := map[string]string{}
	releaseEvIDs := []string{}
	if len(releaseURLs) > 0 {
		knownIDs := a.knownModelIDsForSource(id)
		relVisited := map[string]bool{}
		for _, rawRel := range releaseURLs {
			rawRel = strings.TrimSpace(rawRel)
			if rawRel == "" || relVisited[rawRel] {
				continue
			}
			relVisited[rawRel] = true
			if ctx.Err() != nil {
				return nil, ctx.Err()
			}
			var relBody string
			var relEvID string
			if cachedBody, ok := fetchedBodies[rawRel]; ok {
				relBody = cachedBody
				if cachedEv, ok2 := fetchedEvByURL[rawRel]; ok2 {
					relEvID = str(cachedEv, "id")
					releaseEvByURL[rawRel] = cachedEv
				}
			} else {
				ev, fe := a.fetchEvidence(ctx, source, rawRel)
				if fe != nil {
					errors = append(errors, fe.Error())
					_, _ = a.store.Event(job, "source.fetch.failed", Object{"url": rawRel, "role": "release_dates", "error": fe.Error()})
					continue
				}
				relBody = str(ev, "body")
				delete(ev, "body")
				ev["role"] = "release_dates"
				relEvID = str(ev, "id")
				releaseEvByURL[rawRel] = ev
				evidence = append(evidence, ev)
				_, _ = a.store.Event(job, "source.fetched", ev)
			}
			if relEvID != "" {
				releaseEvIDs = append(releaseEvIDs, relEvID)
			}
			var parsed map[string]string
			var rErr error
			if prov, ok := collectors.Get(source.ID); ok {
				if rdp, ok2 := prov.(collectors.ReleaseDateProvider); ok2 {
					parsed, rErr = rdp.ParseReleaseDates(relBody, rawRel)
				}
			}
			if parsed == nil && rErr == nil {
				parsed = kit.ParseChangelogForModelIDs(relBody, knownIDs)
			}
			if rErr != nil {
				errors = append(errors, rErr.Error())
			}
			for midKey, dt := range parsed {
				norm := kit.NormalizeReleaseDate(dt)
				if norm == "" {
					continue
				}
				lowerKey := strings.ToLower(strings.TrimSpace(midKey))
				releaseDates[midKey] = kit.MergeReleaseDate(releaseDates[midKey], norm)
				if lowerKey != midKey {
					releaseDates[lowerKey] = kit.MergeReleaseDate(releaseDates[lowerKey], norm)
				}
			}
		}
	}
	updatedDates, dateErr := a.applyCollectedReleaseDates(id, releaseDates, releaseEvIDs)
	if dateErr != nil {
		errors = append(errors, dateErr.Error())
	}
	result := Object{"source_id": id, "evidence": evidence, "normalized_models": normalized, "release_dates_updated": updatedDates, "errors": errors, "status": fetchStatus(len(evidence), len(errors), normalized+updatedDates), "retained_previous_data": true}
	if !full {
		return result, nil
	}
	results := []Object{}
	for _, target := range configuredSourceTargets(source) {
		if !sourceTargetEnabled(target) || str(target, "url") == "" {
			continue
		}
		if len(object(target, "auth")) > 0 {
			if _, err := a.store.Secret(sourceTargetSecretRef(id, target)); err != nil {
				continue
			}
		}
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		targetResult, targetErr := a.runSourceTarget(ctx, job, source, target)
		if targetResult != nil {
			results = append(results, targetResult)
		}
		if targetErr != nil && (targetResult == nil || str(targetResult, "status") != "failed") {
			return result, targetErr
		}
		for _, item := range array(targetResult, "evidence") {
			if ev, ok := item.(map[string]any); ok {
				evidence = append(evidence, ev)
			}
		}
		errors = append(errors, stringsFromField(targetResult, "errors")...)
		normalized += int(integer(targetResult, "normalized_models"))
		updatedDates += int(integer(targetResult, "release_dates_updated"))
	}
	result["targets"] = results
	if len(urls) == 0 && len(releaseURLs) == 0 && len(results) == 0 {
		return nil, bad("该厂商没有配置可刷新的 URL")
	}
	result["evidence"], result["errors"] = evidence, errors
	result["normalized_models"], result["release_dates_updated"] = normalized, updatedDates
	newModelsAdded := 0
	if allM, mErr := a.store.List("models"); mErr == nil {
		for _, m := range allM {
			if str(m.Data, "source_id") == id && !existingModelsBefore[m.ID] {
				newModelsAdded++
			}
		}
	}
	result["new_models_added"] = newModelsAdded
	// Missing entries stay stale; a partial scrape must not delete referenced identities.
	current, e := a.store.Get("sources", id)
	if e != nil {
		return nil, e
	}
	checkedAt := now()
	a.syncLegacyTargetStates(current, fetchedEvByURL, releaseEvByURL, normalized, updatedDates, errors, checkedAt)
	current.Data["last_checked_at"] = checkedAt
	current.Data["last_errors"] = errors
	current.Data["latest_evidence"] = evidence
	recordsMatched := 0
	for _, item := range array(result, "targets") {
		recordsMatched += int(integer(asCapabilityObject(item), "records_matched"))
	}
	current.Data["status"] = fetchStatus(len(evidence), len(errors), normalized+updatedDates+recordsMatched)
	if len(evidence) > 0 {
		current.Data["last_success_at"] = checkedAt
	}
	current.Data["normalized_models"] = normalized

	crossCheck, fallback := a.autoHandleOpenRouterOnSourceRefresh(ctx, job, id, urls, normalized, errors, checkedAt)
	if crossCheck != nil {
		current.Data["openrouter_crosscheck"] = crossCheck
		result["openrouter_crosscheck"] = crossCheck
		if prevFB := object(current.Data, "openrouter_fallback"); boolean(prevFB, "active") {
			nextFB := clone(prevFB)
			nextFB["active"] = false
			nextFB["resolved_at"] = checkedAt
			current.Data["openrouter_fallback"] = nextFB
		}
	}
	if fallback != nil {
		current.Data["openrouter_fallback"] = fallback
		result["openrouter_fallback"] = fallback
	}
	if calStatus := a.ensureSourceScheduleCalendars(ctx, id, urls); calStatus != nil {
		current.Data["calendar_status"] = calStatus
		result["calendar_status"] = calStatus
	}

	_, e = a.store.Put(current.Kind, current.ID, current.Data, current.Version)
	if e != nil {
		return nil, e
	}
	primaryURL := ""
	if len(urls) > 0 {
		primaryURL = urls[0]
	} else if len(releaseURLs) > 0 {
		primaryURL = releaseURLs[0]
	} else if len(results) > 0 {
		primaryURL = str(results[0], "url")
	}
	if _, he := a.store.AppendSourceFetchHistory(id, checkedAt, "live_fetch", str(current.Data, "status"), primaryURL, normalized, evidence, errors); he != nil {
		return nil, he
	}
	if len(evidence) == 0 {
		return result, fmt.Errorf("所有价格源页面抓取均失败：%s", strings.Join(errors, "；"))
	}
	result["status"] = current.Data["status"]
	return result, nil
}

func (a *App) getSourceFetchHistory(id string) (any, error) {
	if _, err := a.store.Get("sources", id); err != nil {
		return nil, err
	}
	items, err := a.store.ListSourceFetchHistory(id, 50)
	if err != nil {
		return nil, err
	}
	return Object{
		"source_id": id,
		"items":     items,
		"total":     len(items),
	}, nil
}
func (a *App) parseJSONModels(source Resource, ev Object, body string, parser Object) (int, error) {
	var root any
	d := json.NewDecoder(strings.NewReader(body))
	d.UseNumber()
	if e := d.Decode(&root); e != nil {
		return 0, e
	}
	items, ok := lookup(root, str(parser, "items_path")).([]any)
	if !ok {
		return 0, bad("价格源解析路径 items_path 返回的不是数组")
	}
	if len(items) == 0 {
		return 0, bad("价格源返回的模型列表为空，已保留原有数据")
	}
	if len(items) > 20000 {
		return 0, bad("价格源返回的记录条数超出上限")
	}
	count := 0
	seen := map[string]bool{}
	for _, item := range items {
		id := fmt.Sprint(lookup(item, str(parser, "id_field")))
		if id == "" || id == "<nil>" || seen[id] {
			continue
		}
		seen[id] = true
		publisher := str(source.Data, "publisher_id")
		if field := str(parser, "publisher_field"); field != "" {
			if x, ok := lookup(item, field).(string); ok && x != "" {
				publisher = x
			}
		}
		if publisher == "" {
			publisher = source.ID
		}
		if str(parser, "identity_basis") == "provider_id_only" {
			publisher = "unresolved:" + source.ID
		}
		basis := str(parser, "basis")
		if basis == "" {
			basis = inferPriceBasis(source.ID, str(source.Data, "publisher_id"), publisher)
		}
		mid := hash(Object{"publisher": publisher, "official_id": id})
		m := Object{"official_id": id, "publisher_id": publisher, "source_id": source.ID, "basis": basis, "evidence_ids": []string{str(ev, "id")}, "origin": "collector", "status": "active", "last_seen_at": now()}
		m["identity_status"] = str(parser, "identity_basis")
		if str(parser, "identity_basis") == "provider_id_only" {
			m["provider_model_id"] = id
		}
		releasedAt := kit.ExtractDateFromModelID(id)
		if releasedAt == "" {
			if rawRel := str(Object(map[string]any{"v": lookup(item, "released_at")}), "v"); rawRel != "" {
				releasedAt = kit.NormalizeReleaseDate(rawRel)
			}
		}
		if releasedAt == "" {
			if rawCreated := lookup(item, "created"); rawCreated != nil {
				if jn, ok := rawCreated.(json.Number); ok {
					if ts, err := jn.Int64(); err == nil && ts > 1577836800 && ts < 2524608000 {
						releasedAt = time.Unix(ts, 0).UTC().Format("2006-01-02")
					}
				}
			}
		}
		if releasedAt == "" {
			releasedAt = kit.LookupKnownReleaseDate(source.ID, id)
		}
		if releasedAt != "" {
			m["released_at"] = releasedAt
		}
		if e := a.upsertCollected("models", mid, m); e != nil {
			return count, e
		}
		components := []Object{}
		currency := str(parser, "currency")
		if currency == "" {
			currency = "USD"
		}
		for dim, raw := range object(parser, "prices") {
			ruleMap, ok := raw.(map[string]any)
			if !ok {
				return count, bad("价格提取规则必须为对象")
			}
			rule := Object(ruleMap)
			v := lookup(item, str(rule, "path"))
			n, e := decimal(v)
			if e != nil || n.Sign() < 0 {
				continue
			}
			unit := str(rule, "unit")
			if unit == "" {
				unit = "token"
			}
			size := str(rule, "unit_size")
			if size == "" {
				size = "1"
			}
			components = append(components, Object{"dimension": dim, "amount": amount(n), "unit_size": size, "unit": unit})
		}
		tiered, _ := lookup(item, "is_tiered_billing").(bool)
		if len(components) > 0 && !tiered {
			basis := str(parser, "basis")
			if basis == "" {
				basis = "official"
			}
			price := Object{"model_id": mid, "provider_id": source.ID, "source_id": source.ID, "currency": currency, "basis": basis, "components": components, "evidence_ids": []string{str(ev, "id")}, "status": "verified_structured", "origin": "collector", "observed_at": now()}
			pid := hash(Object{"source": source.ID, "model": mid, "basis": basis, "currency": currency})
			if e := a.upsertCollected("prices", pid, price); e != nil {
				return count, e
			}
		}
		count++
	}
	return count, nil
}
func (a *App) knownModelIDsForSource(sourceID string) []string {
	models, err := a.store.List("models")
	if err != nil {
		return nil
	}
	seen := map[string]bool{}
	var out []string
	for _, m := range models {
		if str(m.Data, "source_id") != sourceID {
			continue
		}
		oid := strings.TrimSpace(str(m.Data, "official_id"))
		if oid != "" && !seen[oid] {
			seen[oid] = true
			out = append(out, oid)
		}
	}
	return out
}

func (a *App) applyCollectedReleaseDates(sourceID string, releaseDates map[string]string, releaseEvIDs []string) (int, error) {
	models, err := a.store.List("models")
	if err != nil {
		return 0, err
	}
	updated := 0
	for _, m := range models {
		if str(m.Data, "source_id") != sourceID {
			continue
		}
		if boolean(m.Data, "locked") || str(m.Data, "origin") == "local" {
			continue
		}
		oid := strings.TrimSpace(str(m.Data, "official_id"))
		if oid == "" {
			continue
		}
		existing := kit.NormalizeReleaseDate(str(m.Data, "released_at"))
		// When an active rolling-alias model (e.g. deepseek-flash -> DeepSeek-V4.1-Flash-1214)
		// carries a concrete checkpoint ID in display_name with a verified release date in the
		// official changelog, adopt the active checkpoint's release date so in-place upgrades
		// surface under their actual release date rather than staying pinned to the alias's first launch.
		// Likewise, when a checkpoint was auto-archived from a rolling alias (archived_from_alias != ""),
		// prefer its own exact changelog release date over an inherited alias launch date.
		var merged string
		if !boolean(m.Data, "legacy") {
			dn := strings.TrimSpace(str(m.Data, "display_name"))
			if dn != "" && !strings.EqualFold(dn, oid) && kit.IsValidModelID(dn) {
				dnCand := releaseDates[dn]
				if dnCand == "" {
					dnCand = releaseDates[strings.ToLower(dn)]
				}
				if dnCand == "" {
					dnCand = kit.ExtractDateFromModelID(dn)
				}
				dnCand = kit.NormalizeReleaseDate(dnCand)
				if dnCand != "" {
					merged = dnCand
				}
			}
		} else if str(m.Data, "archived_from_alias") != "" {
			archCand := releaseDates[oid]
			if archCand == "" {
				archCand = releaseDates[strings.ToLower(oid)]
			}
			if archCand == "" {
				archCand = kit.ExtractDateFromModelID(oid)
			}
			archCand = kit.NormalizeReleaseDate(archCand)
			if archCand != "" {
				merged = archCand
			}
		}
		if merged == "" {
			cand := releaseDates[oid]
			if cand == "" {
				cand = releaseDates[strings.ToLower(oid)]
			}
			if cand == "" {
				cand = kit.ExtractDateFromModelID(oid)
			}
			if cand == "" {
				cand = kit.LookupKnownReleaseDate(sourceID, oid)
			}
			cand = kit.NormalizeReleaseDate(cand)
			if cand == "" {
				continue
			}
			merged = kit.MergeReleaseDate(existing, cand)
		}
		if merged == "" || merged == existing {
			continue
		}
		next := clone(m.Data)
		next["released_at"] = merged
		if len(releaseEvIDs) > 0 {
			evSet := map[string]bool{}
			var evMerged []string
			for _, raw := range array(next, "evidence_ids") {
				if es, ok := raw.(string); ok && es != "" && !evSet[es] {
					evSet[es] = true
					evMerged = append(evMerged, es)
				}
			}
			for _, es := range releaseEvIDs {
				if es != "" && !evSet[es] {
					evSet[es] = true
					evMerged = append(evMerged, es)
				}
			}
			if len(evMerged) > 0 {
				next["evidence_ids"] = evMerged
			}
		}
		if _, putErr := a.store.Put("models", m.ID, next, m.Version); putErr != nil && putErr != ErrConflict {
			return updated, putErr
		}
		updated++
	}
	return updated, nil
}

func hasASCIIDigit(s string) bool {
	for i := 0; i < len(s); i++ {
		if s[i] >= '0' && s[i] <= '9' {
			return true
		}
	}
	return false
}

// isRollingCheckpointUpgrade reports whether a collector refresh replaced one concrete
// versioned checkpoint display_name with another under the same rolling official_id
// (e.g. deepseek-flash: DeepSeek-V4.1-Flash-1017 -> DeepSeek-V4.1-Flash-1214).
func isRollingCheckpointUpgrade(oid, oldDN, newDN string) bool {
	oid = strings.TrimSpace(oid)
	oldDN = strings.TrimSpace(oldDN)
	newDN = strings.TrimSpace(newDN)
	if oid == "" || oldDN == "" || newDN == "" {
		return false
	}
	if strings.ContainsAny(oldDN, " \t\r\n,()/") || strings.ContainsAny(newDN, " \t\r\n,()/") {
		return false
	}
	if !kit.IsValidModelID(oldDN) || !kit.IsValidModelID(newDN) {
		return false
	}
	if strings.EqualFold(oldDN, newDN) || strings.EqualFold(oldDN, oid) || strings.EqualFold(newDN, oid) {
		return false
	}
	// Reject truncated prefixes of the official_id (e.g. ERNIE-5.5-Flash-Preview -> ERNIE-5.5-Flash).
	if strings.HasPrefix(strings.ToLower(oid), strings.ToLower(oldDN)) {
		return false
	}
	return hasASCIIDigit(oldDN) && hasASCIIDigit(newDN)
}

func (a *App) archiveSupersededCheckpoint(old Resource, newDN string) {
	oid := strings.TrimSpace(str(old.Data, "official_id"))
	oldDN := strings.TrimSpace(str(old.Data, "display_name"))
	sourceID := strings.TrimSpace(str(old.Data, "source_id"))
	if oid == "" || oldDN == "" || sourceID == "" {
		return
	}
	pubID := strings.TrimSpace(str(old.Data, "publisher_id"))
	if pubID == "" {
		pubID = sourceID
	}
	archiveOID := strings.ToLower(oldDN)
	archiveMid := hash(Object{"publisher": sourceID, "official_id": archiveOID})
	if archiveMid == old.ID {
		return
	}
	if existing, err := a.store.Get("models", archiveMid); err == nil {
		// Never overwrite an active model, local override, or an already archived checkpoint.
		_ = existing
		return
	} else if err != ErrNotFound {
		return
	}

	note := fmt.Sprintf("原厂滚动别名 %s 此前对应的版本快照（已原地升级为 %s，按当时原厂价自动归档）", oid, strings.TrimSpace(newDN))
	archivedModel := Object{
		"official_id":         archiveOID,
		"display_name":        oldDN,
		"publisher_id":        pubID,
		"source_id":           sourceID,
		"basis":               "official",
		"identity_status":     "verified",
		"origin":              "collector",
		"status":              "legacy",
		"legacy":              true,
		"legacy_note":         note,
		"superseded_by":       oid,
		"archived_from_alias": oid,
		"archived_at":         now(),
	}
	if evIDs := array(old.Data, "evidence_ids"); len(evIDs) > 0 {
		archivedModel["evidence_ids"] = clone(Object{"v": evIDs})["v"]
	}
	if rel := kit.ExtractDateFromModelID(oldDN); rel != "" {
		archivedModel["released_at"] = rel
	} else if oldRel := kit.NormalizeReleaseDate(str(old.Data, "released_at")); oldRel != "" {
		archivedModel["released_at"] = oldRel
	}
	if oldProfiles := object(old.Data, "capability_profiles"); len(oldProfiles) > 0 {
		copiedProfiles := Object{}
		for pk, pv := range oldProfiles {
			if strings.HasPrefix(pk, "performance:") {
				continue
			}
			copiedProfiles[pk] = clone(asCapabilityObject(pv))
		}
		if len(copiedProfiles) > 0 {
			archivedModel["capability_profiles"] = copiedProfiles
		}
	}
	if _, err := a.store.Put("models", archiveMid, archivedModel, 0); err != nil {
		return
	}

	allPrices, err := a.store.List("prices")
	if err != nil {
		return
	}
	for _, p := range allPrices {
		if str(p.Data, "model_id") != old.ID || str(p.Data, "basis") == "channel" {
			continue
		}
		pSource := str(p.Data, "source_id")
		if pSource == "" {
			pSource = sourceID
		}
		currency := str(p.Data, "currency")
		if currency == "" {
			currency = "USD"
		}
		pid := hash(Object{"source": pSource, "model": archiveMid, "basis": "official", "currency": currency})
		if _, gErr := a.store.Get("prices", pid); gErr == nil {
			continue
		}
		pNext := clone(p.Data)
		pNext["model_id"] = archiveMid
		pNext["basis"] = "official"
		pNext["status"] = "historical_reference"
		pNext["legacy"] = true
		pNext["legacy_note"] = note
		pNext["origin"] = "collector"
		pNext["archived_from_alias"] = oid
		delete(pNext, "stale")
		delete(pNext, "stale_since")
		_, _ = a.store.Put("prices", pid, pNext, 0)
	}
}

func priceHasTokenDimensions(d Object) (hasInput, hasOutput bool) {
	for _, raw := range array(d, "components") {
		c := asCapabilityObject(raw)
		if u := strings.ToLower(strings.TrimSpace(str(c, "unit"))); u != "" && u != "token" && u != "tokens" {
			continue
		}
		switch strings.ToLower(strings.TrimSpace(str(c, "dimension"))) {
		case "input":
			hasInput = true
		case "output":
			hasOutput = true
		}
	}
	return hasInput, hasOutput
}

func (a *App) upsertCollected(kind, id string, d Object) error {
	for attempt := 0; attempt < 4; attempt++ {
		next := clone(d)
		old, e := a.store.Get(kind, id)
		version := int64(0)
		var supersededOld *Resource
		var supersededNewDN string
		if e == nil {
			version = old.Version
			if boolean(old.Data, "locked") || str(old.Data, "origin") == "local" {
				return nil
			}
			// Guard against partial upstream HTML glitches dropping the output price of an
			// existing two-way token-priced model (e.g. ERNIE-5.1 losing output rate while
			// keeping input rate): retain the previous complete price marked stale instead
			// of silently overwriting it with an incomplete input-only record.
			if kind == "prices" && !boolean(old.Data, "legacy") && !boolean(next, "legacy") {
				oldIn, oldOut := priceHasTokenDimensions(old.Data)
				newIn, newOut := priceHasTokenDimensions(next)
				if oldIn && oldOut && newIn && !newOut {
					retained := clone(old.Data)
					retained["stale"] = true
					retained["stale_reason"] = "最近一次抓取缺失输出单价，已保留上次完整价目"
					if _, putErr := a.store.Put(kind, id, retained, version); putErr == ErrConflict {
						continue
					} else {
						return putErr
					}
				}
			}
			if oldDN := strings.TrimSpace(str(old.Data, "display_name")); oldDN != "" {
				newDN := strings.TrimSpace(str(next, "display_name"))
				oid := strings.TrimSpace(str(next, "official_id"))
				if newDN == "" || (oid != "" && strings.EqualFold(newDN, oid)) {
					next["display_name"] = oldDN
				} else if kind == "models" && str(old.Data, "basis") != "channel" && !boolean(old.Data, "legacy") && isRollingCheckpointUpgrade(oid, oldDN, newDN) {
					oldCopy := old
					supersededOld = &oldCopy
					supersededNewDN = newDN
				}
			}
			if v, ok := old.Data["notes"]; ok {
				if _, hasNew := next["notes"]; !hasNew {
					next["notes"] = v
				}
			}
			if kind == "models" {
				if profiles, ok := old.Data["capability_profiles"]; ok {
					next["capability_profiles"] = profiles
				}
				if oldMT := str(old.Data, "model_type"); oldMT != "" && str(next, "model_type") == "" {
					next["model_type"] = oldMT
				}
				if merged := kit.MergeReleaseDate(str(old.Data, "released_at"), str(next, "released_at")); merged != "" {
					next["released_at"] = merged
				}
			}
		} else if e != ErrNotFound {
			return e
		}
		if supersededOld != nil {
			a.archiveSupersededCheckpoint(*supersededOld, supersededNewDN)
		}
		if _, e = a.store.Put(kind, id, next, version); e == ErrConflict {
			continue
		} else {
			return e
		}
	}
	return ErrConflict
}
func readable(raw string) string {
	doc, e := html.Parse(strings.NewReader(raw))
	if e != nil {
		return raw
	}
	var b strings.Builder
	var walk func(*html.Node)
	walk = func(n *html.Node) {
		if n.Type == html.ElementNode && (n.Data == "script" || n.Data == "style") {
			return
		}
		if n.Type == html.TextNode {
			b.WriteString(n.Data)
			b.WriteByte(' ')
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			walk(c)
		}
	}
	walk(doc)
	return strings.Join(strings.Fields(b.String()), " ")
}

var markdownLinks = regexp.MustCompile(`\[[^\]]*\]\(([^\s)]+)\)`)

func discoverLinks(body, base string) []string {
	out := []string{}
	seen := map[string]bool{}
	b, _ := url.Parse(base)
	add := func(raw string) {
		u, e := url.Parse(raw)
		if e != nil {
			return
		}
		u = b.ResolveReference(u)
		u.Fragment = ""
		s := u.String()
		if u.Host == b.Host && !seen[s] {
			seen[s] = true
			out = append(out, s)
		}
	}
	for _, m := range markdownLinks.FindAllStringSubmatch(body, -1) {
		add(m[1])
	}
	doc, e := html.Parse(strings.NewReader(body))
	if e == nil {
		var walk func(*html.Node)
		walk = func(n *html.Node) {
			if n.Type == html.ElementNode && n.Data == "a" {
				for _, x := range n.Attr {
					if x.Key == "href" {
						add(x.Val)
					}
				}
			}
			for c := n.FirstChild; c != nil; c = c.NextSibling {
				walk(c)
			}
		}
		walk(doc)
	}
	return out
}
func (a *App) discover(ctx context.Context, id string) (any, error) {
	s, e := a.store.Get("sources", id)
	if e != nil {
		return nil, e
	}
	urls := []string{}
	for _, raw := range sourceURLs(s.Data) {
		ev, e := a.fetchEvidence(ctx, s, raw)
		if e != nil {
			continue
		}
		for _, link := range discoverLinks(str(ev, "body"), raw) {
			lower := strings.ToLower(link)
			if strings.Contains(lower, "model") || strings.Contains(lower, "pric") || strings.Contains(lower, "llms") {
				urls = append(urls, link)
			}
		}
	}
	return Object{"source_id": id, "candidate_urls": urls, "persisted": false}, nil
}
func (a *App) search(ctx context.Context, query string) (any, error) {
	cfg, e := a.store.Get("settings", "search")
	if e != nil || str(cfg.Data, "url_template") == "" {
		return nil, &APIError{503, "search_not_configured", "尚未配置外部网页搜索接口（settings/search），请直接使用 source.refresh 或 source.discover", nil}
	}
	raw := strings.ReplaceAll(str(cfg.Data, "url_template"), "{query}", url.QueryEscape(query))
	if e = validURL(raw); e != nil {
		return nil, e
	}
	req, e := http.NewRequestWithContext(ctx, "GET", raw, nil)
	if e != nil {
		return nil, e
	}
	if ref := str(cfg.Data, "api_key_ref"); ref != "" {
		key, e := a.store.Secret(ref)
		if e != nil {
			return nil, e
		}
		req.Header.Set("Authorization", "Bearer "+key)
	}
	client := *a.client
	client.Timeout = 30 * time.Second
	resp, e := client.Do(req)
	if e != nil {
		return nil, e
	}
	defer resp.Body.Close()
	b, e := io.ReadAll(io.LimitReader(resp.Body, 2<<20))
	if e != nil {
		return nil, e
	}
	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("搜索接口返回 HTTP %d", resp.StatusCode)
	}
	return Object{"query": query, "result": string(b), "evidence": false, "next_step": "请使用 source.fetch 抓取官方原始页面；搜索摘要不可直接作为价格依据"}, nil
}
