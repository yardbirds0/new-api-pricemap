package app

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"new-api-pricemap/internal/collectors/kit"
)

const (
	defaultArtificialAnalysisURL = "https://artificialanalysis.ai/api/v2/language/models/free"
	artificialAnalysisSettingID  = "artificial_analysis"
	artificialAnalysisSecretRef  = "ext:artificial_analysis:api_key"
)

func (a *App) getArtificialAnalysisConfig() (Object, error) {
	cfg := Object{
		"url":                defaultArtificialAnalysisURL,
		"api_key_configured": false,
	}
	if res, err := a.store.Get("settings", artificialAnalysisSettingID); err == nil {
		if u := strings.TrimSpace(str(res.Data, "url")); u != "" {
			cfg["url"] = u
		}
		for _, k := range []string{"last_synced_at", "records_matched", "models_updated", "last_error", "evidence_id"} {
			if v, ok := res.Data[k]; ok && v != nil {
				cfg[k] = v
			}
		}
	} else if err != ErrNotFound {
		return nil, err
	}
	if _, err := a.store.Secret(artificialAnalysisSecretRef); err == nil {
		cfg["api_key_configured"] = true
	}
	return cfg, nil
}

func (a *App) saveArtificialAnalysisConfig(d Object) (Object, error) {
	current := Object{"url": defaultArtificialAnalysisURL}
	version := int64(0)
	if old, err := a.store.Get("settings", artificialAnalysisSettingID); err == nil {
		current = clone(old.Data)
		version = old.Version
	} else if err != ErrNotFound {
		return nil, err
	}

	if rawURL := strings.TrimSpace(str(d, "url")); rawURL != "" {
		if !validTargetURL(rawURL) {
			return nil, bad("请填写有效的 HTTP(S) 接口地址（不得在 URL 中携带密钥）")
		}
		current["url"] = rawURL
	}
	if strings.TrimSpace(str(current, "url")) == "" {
		current["url"] = defaultArtificialAnalysisURL
	}

	if boolean(d, "clear_api_key") {
		_, _ = a.store.db.Exec("DELETE FROM secrets WHERE ref=?", artificialAnalysisSecretRef)
	} else if apiKey := strings.TrimSpace(str(d, "api_key")); apiKey != "" {
		if len(apiKey) < 4 || len(apiKey) > 8192 || strings.ContainsAny(apiKey, "\r\n") {
			return nil, bad("请提供有效的 Artificial Analysis API Key")
		}
		if err := a.store.SaveSecret(artificialAnalysisSecretRef, apiKey); err != nil {
			return nil, err
		}
	}
	delete(current, "api_key")
	delete(current, "clear_api_key")

	if _, err := a.store.Put("settings", artificialAnalysisSettingID, current, version); err != nil {
		return nil, err
	}
	return a.getArtificialAnalysisConfig()
}

func (a *App) syncArtificialAnalysisGlobal(ctx context.Context) (Object, error) {
	cfg, err := a.getArtificialAnalysisConfig()
	if err != nil {
		return nil, err
	}
	rawURL := strings.TrimSpace(str(cfg, "url"))
	if rawURL == "" {
		rawURL = defaultArtificialAnalysisURL
	}
	secret, err := a.store.Secret(artificialAnalysisSecretRef)
	if err != nil || strings.TrimSpace(secret) == "" {
		return nil, bad("请先在全局扩展数据源中保存 Artificial Analysis API Key")
	}

	u, err := url.Parse(rawURL)
	if err != nil || (u.Scheme != "https" && !isLoopbackURLList([]string{rawURL})) {
		return nil, bad("Artificial Analysis 接口必须使用 HTTPS（本地测试除外）")
	}

	client := *a.client
	client.CheckRedirect = func(r *http.Request, via []*http.Request) error {
		if len(via) > 3 || !strings.EqualFold(r.URL.Host, u.Host) {
			return bad("Artificial Analysis 重定向超出了允许的主机范围")
		}
		return nil
	}

	type aaPagePayload struct {
		Pagination struct {
			Page       int  `json:"page"`
			PageSize   int  `json:"page_size"`
			TotalPages int  `json:"total_pages"`
			HasMore    bool `json:"has_more"`
		} `json:"pagination"`
		Data []map[string]any `json:"data"`
	}

	type aaFetchedRow struct {
		row    map[string]any
		rawURL string
		evID   string
	}

	fetchPage := func(pageURL string) (*aaPagePayload, string, error) {
		req, rErr := http.NewRequestWithContext(ctx, http.MethodGet, pageURL, nil)
		if rErr != nil {
			return nil, "", rErr
		}
		req.Header.Set("User-Agent", "Mozilla/5.0 (compatible; PriceMap/1.0)")
		req.Header.Set("x-api-key", secret)

		resp, dErr := client.Do(req)
		if dErr != nil {
			msg := strings.ReplaceAll(dErr.Error(), secret, "[REDACTED]")
			return nil, "", &APIError{502, "artificial_analysis_fetch_failed", "拉取 Artificial Analysis 数据失败：" + msg, nil}
		}
		defer resp.Body.Close()

		bodyBytes, readErr := io.ReadAll(io.LimitReader(resp.Body, 16<<20))
		if readErr != nil {
			return nil, "", readErr
		}
		if resp.StatusCode != 200 {
			return nil, "", &APIError{502, "artificial_analysis_http_error", fmt.Sprintf("Artificial Analysis 返回 HTTP %d", resp.StatusCode), nil}
		}
		cleanText := strings.ReplaceAll(string(bodyBytes), secret, "[REDACTED]")
		sha := sha256.Sum256([]byte(cleanText))
		shaHex := hex.EncodeToString(sha[:])
		evID := hash(Object{"url": pageURL, "sha256": shaHex})
		_, _ = a.store.db.Exec(
			"INSERT INTO evidence(id,url,sha256,checked_at,content_type,body) VALUES(?,?,?,?,?,?) ON CONFLICT(id) DO UPDATE SET checked_at=excluded.checked_at",
			evID, pageURL, shaHex, now(), resp.Header.Get("Content-Type"), []byte(cleanText),
		)
		var parsed aaPagePayload
		if jErr := json.Unmarshal([]byte(cleanText), &parsed); jErr != nil {
			return nil, evID, bad("Artificial Analysis JSON 解析失败：" + jErr.Error())
		}
		return &parsed, evID, nil
	}

	checkedAt := now()
	firstPage, firstEvID, err := fetchPage(rawURL)
	if err != nil {
		a.recordArtificialAnalysisSyncMeta(firstEvID, 0, 0, err.Error())
		return nil, err
	}

	allRows := make([]aaFetchedRow, 0, len(firstPage.Data)*2)
	for _, r := range firstPage.Data {
		allRows = append(allRows, aaFetchedRow{row: r, rawURL: rawURL, evID: firstEvID})
	}
	pagesFetched := 1
	pageErrors := []string{}

	if firstPage.Pagination.HasMore {
		maxPages := firstPage.Pagination.TotalPages
		if maxPages <= 1 {
			maxPages = 10
		}
		if maxPages > 20 {
			maxPages = 20
		}
		for page := 2; page <= maxPages; page++ {
			if ctx.Err() != nil {
				break
			}
			nextU := *u
			q := nextU.Query()
			q.Set("page", strconv.Itoa(page))
			nextU.RawQuery = q.Encode()
			nextURL := nextU.String()
			pg, evID, pErr := fetchPage(nextURL)
			if pErr != nil {
				pageErrors = append(pageErrors, fmt.Sprintf("page %d: %s", page, pErr.Error()))
				break
			}
			pagesFetched++
			for _, r := range pg.Data {
				allRows = append(allRows, aaFetchedRow{row: r, rawURL: nextURL, evID: evID})
			}
			if !pg.Pagination.HasMore || len(pg.Data) == 0 {
				break
			}
		}
	}

	models, err := a.store.List("models")
	if err != nil {
		return nil, err
	}

	type pubSlugKey struct {
		pub string
		key string
	}
	byPubExact := map[pubSlugKey][]Resource{}
	byPubNorm := map[pubSlugKey][]Resource{}
	byPubDisplay := map[pubSlugKey][]Resource{}
	byExact := map[string][]Resource{}
	byNorm := map[string][]Resource{}
	trackedOfficialPubs := map[string]bool{}
	for _, m := range models {
		srcID := str(m.Data, "source_id")
		if isPureAggregatorSource(srcID) || str(m.Data, "identity_status") == "provider_id_only" {
			continue
		}
		oid := strings.ToLower(strings.TrimSpace(str(m.Data, "official_id")))
		if oid == "" {
			continue
		}
		pub := normalizePublisherKey(str(m.Data, "publisher_id"))
		norm := normalizeAAVersionSlug(oid)
		byExact[oid] = append(byExact[oid], m)
		byNorm[norm] = append(byNorm[norm], m)
		if pub != "" {
			if str(m.Data, "basis") != "channel" {
				trackedOfficialPubs[pub] = true
			}
			byPubExact[pubSlugKey{pub, oid}] = append(byPubExact[pubSlugKey{pub, oid}], m)
			for _, k := range canonicalAASlugKeys(pub, oid) {
				byPubNorm[pubSlugKey{pub, k}] = append(byPubNorm[pubSlugKey{pub, k}], m)
			}
			// Index clean display_name and explicit aliases under the same publisher so official
			// route aliases (e.g. deepseek-flash -> DeepSeek-V4.1-Flash-1017, mistral-small-2603 -> Mistral Small 4,
			// ERNIE-5.5-Flash-Preview -> ERNIE-5.5-Flash) match their exact AA v3 benchmark row.
			if dnSlug := canonicalAADisplaySlug(str(m.Data, "display_name")); dnSlug != "" && dnSlug != oid {
				for _, k := range canonicalAASlugKeys(pub, dnSlug) {
					byPubDisplay[pubSlugKey{pub, k}] = append(byPubDisplay[pubSlugKey{pub, k}], m)
				}
			}
			for _, alias := range stringsFromField(m.Data, "aliases") {
				if aSlug := canonicalAADisplaySlug(alias); aSlug != "" && aSlug != oid {
					for _, k := range canonicalAASlugKeys(pub, aSlug) {
						byPubDisplay[pubSlugKey{pub, k}] = append(byPubDisplay[pubSlugKey{pub, k}], m)
					}
				}
			}
		}
	}

	resolveTargets := func(creatorPub, rawSlug string) []Resource {
		normSlug := normalizeAAVersionSlug(rawSlug)
		var targets []Resource
		if creatorPub != "" {
			if list := byPubExact[pubSlugKey{creatorPub, rawSlug}]; len(list) > 0 {
				targets = append(targets, list...)
			} else {
				for _, k := range canonicalAASlugKeys(creatorPub, rawSlug) {
					if list := byPubNorm[pubSlugKey{creatorPub, k}]; len(list) > 0 {
						targets = append(targets, list...)
						break
					}
				}
			}
			// Always also include official models matched by clean display_name / alias under
			// the same creatorPub so a third-party hosted copy (e.g. Mistral hosting deepseek-v4-1-flash-1017)
			// never shadows the vendor's own official route alias (e.g. DeepSeek deepseek-flash).
			for _, k := range canonicalAASlugKeys(creatorPub, rawSlug) {
				if list := byPubDisplay[pubSlugKey{creatorPub, k}]; len(list) > 0 {
					targets = append(targets, list...)
					break
				}
			}
		}
		if len(targets) == 0 {
			if list := byExact[rawSlug]; len(list) > 0 {
				targets = filterTargetsByCreator(list, creatorPub)
			} else if list := byNorm[normSlug]; len(list) > 0 {
				cand := filterTargetsByCreator(list, creatorPub)
				if sameOfficialID(cand) {
					targets = cand
				}
			}
		}
		return targets
	}

	recordsMatched := 0
	updatedModelSet := map[string]bool{}
	unmatchedTrackedSet := map[string]bool{}
	targetModelsByID := map[string]Resource{}
	variantsByModelID := map[string][]aaVariantRecord{}

	for _, entry := range allRows {
		row := entry.row
		slug := strings.ToLower(strings.TrimSpace(str(Object(row), "slug")))
		if slug == "" {
			slug = strings.ToLower(strings.TrimSpace(str(Object(row), "id")))
		}
		if slug == "" {
			continue
		}

		variant, hasPerf := extractArtificialAnalysisVariant(row, slug, entry.rawURL, entry.evID)
		if !hasPerf {
			continue
		}

		creatorPub := normalizeAACreatorToPublisher(str(object(Object(row), "model_creator"), "name"))
		nameEffortKey, nameEffortLabel := parseAAEffortFromRowName(row)
		rowName := strings.TrimSpace(str(Object(row), "name"))
		if rowName == "" {
			rowName = strings.TrimSpace(str(Object(row), "short_name"))
		}
		normSlug := normalizeAAVersionSlug(slug)
		nameSlug := canonicalAARowNameSlug(row)

		var targets []Resource
		// When AA reuses an unversioned slug for a newer dated checkpoint (e.g. slug="deepseek-v4-1-flash"
		// with name="DeepSeek V4.1 Flash 1214 (Max)"), prefer the more specific checkpoint name so the
		// benchmark binds to the active checkpoint instead of an archived unversioned legacy snapshot.
		if nameSlug != "" && strings.HasPrefix(nameSlug, normSlug+"-") {
			if nameTargets := resolveTargets(creatorPub, nameSlug); len(nameTargets) > 0 {
				targets = nameTargets
				variant.DirectMatch = true
				variant.Effort = nameEffortKey
				variant.Label = nameEffortLabel
			}
		}
		if len(targets) == 0 {
			targets = resolveTargets(creatorPub, slug)
			if len(targets) > 0 {
				variant.DirectMatch = true
				variant.Effort = nameEffortKey
				variant.Label = nameEffortLabel
			} else if baseSlug, sufKey, sufLabel, sufStrict, ok := stripAAEffortSlugSuffix(slug); ok {
				// Guard against falsely collapsing distinct models (e.g. qwen4-max into qwen4):
				// when AA supplies a model name, require parenthetical effort confirmation unless
				// the slug suffix itself is an unambiguous reasoning/effort modifier.
				allowed := false
				if nameEffortKey != "" {
					allowed = true
				} else if !sufStrict && rowName == "" {
					allowed = true
				} else if !sufStrict && isUnambiguousAAEffortSuffix(slug) {
					allowed = true
				}
				if allowed {
					normBase := normalizeAAVersionSlug(baseSlug)
					if nameSlug != "" && strings.HasPrefix(nameSlug, normBase+"-") {
						targets = resolveTargets(creatorPub, nameSlug)
					}
					if len(targets) == 0 {
						targets = resolveTargets(creatorPub, baseSlug)
					}
					if len(targets) > 0 {
						if nameEffortKey != "" {
							variant.Effort = nameEffortKey
							variant.Label = nameEffortLabel
						} else {
							variant.Effort = sufKey
							variant.Label = sufLabel
						}
					}
				}
			}
		}

		if len(targets) == 0 {
			if creatorPub != "" && trackedOfficialPubs[creatorPub] {
				unmatchedTrackedSet[creatorPub+":"+slug] = true
			}
			continue
		}

		recordsMatched++
		seenTargetIDs := map[string]bool{}
		for _, targetModel := range targets {
			if seenTargetIDs[targetModel.ID] {
				continue
			}
			seenTargetIDs[targetModel.ID] = true
			targetModelsByID[targetModel.ID] = targetModel
			variantsByModelID[targetModel.ID] = append(variantsByModelID[targetModel.ID], variant)
		}
	}

	modelIDs := make([]string, 0, len(variantsByModelID))
	for mid := range variantsByModelID {
		modelIDs = append(modelIDs, mid)
	}
	sort.Strings(modelIDs)
	for _, mid := range modelIDs {
		targetModel := targetModelsByID[mid]
		variants := finalizeAAVariants(variantsByModelID[mid])
		if len(variants) == 0 {
			continue
		}
		headline := pickHeadlineAAVariant(variants)
		fields := buildAAFieldsFromVariants(headline, variants, checkedAt)
		if len(fields) == 0 {
			continue
		}
		profiles := Object{
			"performance:artificial-analysis": Object{
				"provider_id": "artificial-analysis",
				"scope":       "performance:artificial-analysis",
				"conditions":  Object{},
				"fields":      fields,
			},
		}
		if _, changed, mErr := a.mergeModelCapabilities(targetModel.ID, targetModel.Data, profiles, false); mErr == nil && changed {
			updatedModelSet[targetModel.ID] = true
		}
	}

	unmatchedTracked := make([]string, 0, len(unmatchedTrackedSet))
	for k := range unmatchedTrackedSet {
		unmatchedTracked = append(unmatchedTracked, k)
	}
	sort.Strings(unmatchedTracked)
	// Balance sample across publishers (up to 3 per creator, max 30 total) so one vendor never hides others.
	unmatchedSample := make([]string, 0, 30)
	perPubCount := map[string]int{}
	for _, entry := range unmatchedTracked {
		pub := entry
		if idx := strings.IndexByte(entry, ':'); idx > 0 {
			pub = entry[:idx]
		}
		if perPubCount[pub] >= 3 {
			continue
		}
		perPubCount[pub]++
		unmatchedSample = append(unmatchedSample, entry)
		if len(unmatchedSample) >= 30 {
			break
		}
	}

	modelsUpdated := len(updatedModelSet)
	lastErr := ""
	if len(pageErrors) > 0 {
		lastErr = strings.Join(pageErrors, "; ")
	}
	a.recordArtificialAnalysisSyncMeta(firstEvID, recordsMatched, modelsUpdated, lastErr)
	res := Object{
		"status":                  "normalized",
		"checked_at":              checkedAt,
		"evidence_id":             firstEvID,
		"pages_fetched":           pagesFetched,
		"total_records":           len(allRows),
		"records_matched":         recordsMatched,
		"models_updated":          modelsUpdated,
		"unmatched_tracked_count": len(unmatchedTracked),
		"unmatched_tracked_sample": unmatchedSample,
	}
	if len(pageErrors) > 0 {
		res["page_errors"] = pageErrors
	}
	return res, nil
}

var (
	reAAClaudeFamVer   = regexp.MustCompile(`^claude-(sonnet|opus|haiku)-(\d+(?:-\d+)?)$`)
	reAAClaudeVerFam   = regexp.MustCompile(`^claude-(\d+(?:-\d+)?)-(sonnet|opus|haiku)$`)
	reAABedrockVerSfx  = regexp.MustCompile(`-v\d+:\d+$`)
	reAANovaShortVer   = regexp.MustCompile(`^nova-(\d+)-(lite|pro|micro|omni|sonic)$`)
	reAASpaceRun       = regexp.MustCompile(`\s+`)
	reAAParamSizeParen = regexp.MustCompile(`\s*\((\d+(?:\.\d+)?b)\)`)
)

// canonicalAADisplaySlug converts a clean single-model display_name or alias (such as
// "DeepSeek-V4.1-Flash-1017", "Mistral Small 4", "Ministral 3 (14B)", "ERNIE-5.5-Flash")
// into a normalized slug candidate while rejecting noisy descriptions or legacy alias labels.
func canonicalAADisplaySlug(raw string) string {
	s := strings.ToLower(strings.TrimSpace(raw))
	if s == "" || len(s) > 64 {
		return ""
	}
	// Unwrap clean parameter-size parens such as "Ministral 3 (14B)" -> "ministral 3 14b".
	s = reAAParamSizeParen.ReplaceAllString(s, " $1")
	if strings.ContainsAny(s, ",()/") || strings.Contains(s, "legacy") || strings.Contains(s, "alias") || strings.Contains(s, " and ") {
		return ""
	}
	return normalizeAAVersionSlug(reAASpaceRun.ReplaceAllString(s, "-"))
}

// canonicalAARowNameSlug derives a normalized model slug from an AA row's display name after
// removing parenthetical effort annotations (e.g. "DeepSeek V4.1 Flash 1214 (Max)" ->
// "deepseek-v4-1-flash-1214"). Non-effort parenthetical notes stay intact and are rejected by
// canonicalAADisplaySlug so unrelated labels are never guessed.
func canonicalAARowNameSlug(row map[string]any) string {
	for _, field := range []string{"name", "short_name"} {
		raw := strings.TrimSpace(str(Object(row), field))
		if raw == "" {
			continue
		}
		cleaned := reAAParenGroup.ReplaceAllStringFunc(raw, func(m string) string {
			inner := strings.TrimSpace(strings.TrimSuffix(strings.TrimPrefix(m, "("), ")"))
			if k, _ := parseAAEffortFromSegment(inner); k != "" {
				return ""
			}
			return m
		})
		if s := canonicalAADisplaySlug(cleaned); s != "" {
			return s
		}
	}
	return ""
}

// canonicalAASlugKeys returns deterministic, exact-same-model slug variants for a given
// publisher + model ID (handling only known vendor packaging/word-order conventions such as
// Anthropic claude-sonnet-4-5 <-> claude-4-5-sonnet, Amazon amazon.nova-2-lite-v1:0 <-> nova-2-0-lite
// and amazon.ergo-1.0 <-> amazon-ergo, Upstage solar-pro-4 <-> solar-pro4, Meta muse-ember-1.0 <-> muse-ember,
// Liquid lfm3-1.7b <-> lfm-3-1-7b, Sakana, ByteDance, Tencent tencent-hy4 <-> hy4, and NVIDIA/Perplexity).
func canonicalAASlugKeys(pub, rawID string) []string {
	seen := map[string]bool{}
	out := []string{}
	add := func(k string) {
		k = strings.TrimSpace(strings.ToLower(k))
		if k != "" && !seen[k] {
			seen[k] = true
			out = append(out, k)
		}
	}
	low := strings.ToLower(strings.TrimSpace(rawID))
	norm := normalizeAAVersionSlug(low)
	add(low)
	add(norm)

	switch pub {
	case "anthropic":
		if m := reAAClaudeFamVer.FindStringSubmatch(norm); len(m) == 3 {
			add("claude-" + m[2] + "-" + m[1])
		}
		if m := reAAClaudeVerFam.FindStringSubmatch(norm); len(m) == 3 {
			add("claude-" + m[2] + "-" + m[1])
		}
	case "amazon-nova":
		s := strings.TrimPrefix(norm, "amazon.")
		s = reAABedrockVerSfx.ReplaceAllString(s, "")
		add(s)
		if strings.HasPrefix(norm, "amazon.") {
			dash := "amazon-" + s
			add(dash)
			if strings.HasSuffix(dash, "-1-0") {
				add(strings.TrimSuffix(dash, "-1-0"))
			}
		}
		if strings.HasSuffix(s, "-1-0") {
			add(strings.TrimSuffix(s, "-1-0"))
		}
		if m := reAANovaShortVer.FindStringSubmatch(s); len(m) == 3 {
			add("nova-" + m[1] + "-0-" + m[2])
		}
	case "bytedance-ark":
		if strings.HasPrefix(norm, "doubao-seed-") {
			add(strings.TrimPrefix(norm, "doubao-"))
		} else if strings.HasPrefix(norm, "seed-") {
			add("doubao-" + norm)
		}
	case "meta":
		if strings.HasSuffix(norm, "-1-0") {
			add(strings.TrimSuffix(norm, "-1-0"))
		}
	case "upstage":
		base := strings.TrimPrefix(norm, "upstage-")
		add(base)
		add("upstage-" + base)
		if m := reORSolarHyphen.FindStringSubmatch(base); len(m) == 3 {
			compact := m[1] + m[2]
			add(compact)
			add("upstage-" + compact)
		}
		if m := reORSolarCompact.FindStringSubmatch(base); len(m) == 3 {
			hyph := m[1] + "-" + m[2]
			add(hyph)
			add("upstage-" + hyph)
		}
	case "liquid":
		if strings.HasPrefix(norm, "lfm-") {
			add("lfm" + strings.TrimPrefix(norm, "lfm-"))
		} else if strings.HasPrefix(norm, "lfm") && len(norm) > 3 && norm[3] != '-' {
			add("lfm-" + norm[3:])
		}
	case "sakana":
		add(strings.TrimSuffix(norm, "-v1-0"))
		add(strings.TrimSuffix(norm, "-0"))
		if strings.HasPrefix(norm, "sakana-") {
			trimmed := strings.TrimPrefix(norm, "sakana-")
			add(trimmed)
			add(strings.TrimSuffix(trimmed, "-v1-0"))
		}
	case "tencent-hunyuan":
		if strings.HasPrefix(norm, "tencent-") {
			add(strings.TrimPrefix(norm, "tencent-"))
		} else {
			add("tencent-" + norm)
		}
	case "nvidia":
		trimmed := strings.TrimPrefix(strings.TrimPrefix(norm, "nvidia/"), "nvidia-")
		add(trimmed)
		add("nvidia-" + trimmed)
	case "mistral":
		if strings.HasPrefix(norm, "mistral-5-0-") {
			add("mistral-5-" + strings.TrimPrefix(norm, "mistral-5-0-"))
		} else if strings.HasPrefix(norm, "mistral-5-") {
			add("mistral-5-0-" + strings.TrimPrefix(norm, "mistral-5-"))
		}
	case "stepfun":
		if norm == "step-3-5-flash-0202" {
			add("step-3-5-flash")
		}
	case "perplexity":
		add(strings.TrimPrefix(norm, "perplexity/"))
	}
	return out
}

func normalizeAAVersionSlug(s string) string {
	out := strings.ToLower(strings.TrimSpace(s))
	// Replace digit.digit repeatedly so 3.5.1 -> 3-5-1.
	for i := 0; i < 3; i++ {
		next := reDigitDotDigit.ReplaceAllString(out, "$1-$2")
		if next == out {
			break
		}
		out = next
	}
	return out
}

func normalizeAACreatorToPublisher(raw string) string {
	s := strings.ToLower(strings.TrimSpace(raw))
	switch s {
	case "openai":
		return "openai"
	case "anthropic":
		return "anthropic"
	case "google":
		return "google-gemini"
	case "xai", "x.ai", "spacexai":
		return "xai"
	case "deepseek":
		return "deepseek"
	case "alibaba", "qwen":
		return "alibaba-qwen"
	case "z ai", "zhipu", "zhipu ai":
		return "zhipu"
	case "moonshot", "moonshot ai", "kimi":
		return "moonshot-kimi"
	case "minimax":
		return "minimax-cn"
	case "bytedance", "bytedance seed", "seed":
		return "bytedance-ark"
	case "mistral", "mistral ai":
		return "mistral"
	case "meta":
		return "meta"
	case "microsoft", "microsoft ai", "microsoft-ai", "azure":
		return "microsoft"
	case "nvidia":
		return "nvidia"
	case "amazon":
		return "amazon-nova"
	case "cohere":
		return "cohere"
	case "perplexity":
		return "perplexity"
	case "inception":
		return "inception"
	case "stepfun":
		return "stepfun"
	case "baidu":
		return "baidu-qianfan"
	case "tencent":
		return "tencent-hunyuan"
	case "xiaomi":
		return "xiaomi-mimo"
	case "meituan", "longcat":
		return "meituan-longcat"
	case "inclusionai", "ant", "ant group":
		return "ant-ling"
	case "thinking machines", "thinking machines lab":
		return "thinkingmachines"
	case "sakana", "sakana ai":
		return "sakana"
	case "reflection":
		return "reflection"
	case "reka", "reka ai":
		return "reka"
	case "ai21", "ai21 labs":
		return "ai21"
	case "upstage", "upstage ai":
		return "upstage"
	case "ibm":
		return "ibm"
	case "allenai", "allen institute for ai":
		return "allenai"
	case "lg", "lg ai research":
		return "lg-exaone"
	case "arcee", "arcee ai":
		return "arcee"
	case "liquid", "liquid ai":
		return "liquid"
	case "elevenlabs":
		return "elevenlabs"
	case "deepgram":
		return "deepgram"
	case "assemblyai":
		return "assemblyai"
	case "fish audio", "fish-audio", "fishaudio":
		return "fish-audio"
	case "cartesia":
		return "cartesia"
	case "speechmatics":
		return "speechmatics"
	case "gladia":
		return "gladia"
	case "inworld", "inworld ai":
		return "inworld"
	case "soniox":
		return "soniox"
	case "rime", "rime ai":
		return "rime"
	case "gradium":
		return "gradium"
	case "smallest", "smallest ai", "smallestai":
		return "smallest"
	case "revai", "rev ai", "rev.ai":
		return "revai"
	case "boson", "boson ai":
		return "boson"
	case "sarvam", "sarvam ai":
		return "sarvam"
	case "mixedbread":
		return "mixedbread"
	case "cloudflare":
		return "cloudflare-workers-ai"
	case "nous research":
		return "nous-research"
	case "writer":
		return "writer"
	default:
		return ""
	}
}

func filterTargetsByCreator(list []Resource, creatorPub string) []Resource {
	if creatorPub == "" {
		return list
	}
	matched := []Resource{}
	for _, m := range list {
		if normalizePublisherKey(str(m.Data, "publisher_id")) == creatorPub {
			matched = append(matched, m)
		}
	}
	return matched
}

func sameOfficialID(list []Resource) bool {
	if len(list) == 0 {
		return false
	}
	first := strings.ToLower(strings.TrimSpace(str(list[0].Data, "official_id")))
	for _, m := range list[1:] {
		if strings.ToLower(strings.TrimSpace(str(m.Data, "official_id"))) != first {
			return false
		}
	}
	return first != ""
}

type aaVariantRecord struct {
	Effort                  string
	Label                   string
	Slug                    string
	Name                    string
	OutputTPS               float64
	FirstTokenSeconds       float64
	FirstAnswerTokenSeconds float64
	MedianE2ESeconds        float64
	RawURL                  string
	EvID                    string
	DirectMatch             bool
}

type aaEffortSuffixRule struct {
	suffix               string
	key                  string
	label                string
	ambiguousWithoutName bool
}

var (
	reAAParenGroup      = regexp.MustCompile(`\(([^()]+)\)`)
	aaEffortSuffixRules = []aaEffortSuffixRule{
		{"-non-reasoning-minimal-effort", "minimal", "Minimal", false},
		{"-non-reasoning-low-effort", "low", "Low", false},
		{"-non-reasoning-medium-effort", "medium", "Medium", false},
		{"-non-reasoning-high-effort", "high", "High", false},
		{"-non-reasoning-xhigh-effort", "xhigh", "Xhigh", false},
		{"-non-reasoning-max-effort", "max", "Max", false},
		{"-reasoning-minimal-effort", "minimal", "Minimal", false},
		{"-reasoning-low-effort", "low", "Low", false},
		{"-reasoning-medium-effort", "medium", "Medium", false},
		{"-reasoning-high-effort", "high", "High", false},
		{"-reasoning-xhigh-effort", "xhigh", "Xhigh", false},
		{"-reasoning-max-effort", "max", "Max", false},
		{"-minimal-effort", "minimal", "Minimal", false},
		{"-low-effort", "low", "Low", false},
		{"-medium-effort", "medium", "Medium", false},
		{"-high-effort", "high", "High", false},
		{"-xhigh-effort", "xhigh", "Xhigh", false},
		{"-max-effort", "max", "Max", false},
		{"-non-reasoning", "non_reasoning", "Non-reasoning", false},
		{"-reasoning-minimal", "minimal", "Minimal", false},
		{"-reasoning-low", "low", "Low", false},
		{"-reasoning-medium", "medium", "Medium", false},
		{"-reasoning-high", "high", "High", false},
		{"-reasoning-xhigh", "xhigh", "Xhigh", false},
		{"-reasoning-max", "max", "Max", false},
		{"-reasoning-none", "non_reasoning", "Non-reasoning", false},
		{"-reasoning-off", "non_reasoning", "Non-reasoning", false},
		{"-reasoning", "reasoning", "Reasoning", false},
		{"-thinking", "reasoning", "Reasoning", false},
		{"-persistent", "persistent", "Persistent", false},
		{"-adaptive", "adaptive", "Adaptive", false},
		{"-minimal", "minimal", "Minimal", false},
		{"-xhigh", "xhigh", "Xhigh", false},
		{"-medium", "medium", "Medium", false},
		{"-high", "high", "High", false},
		{"-low", "low", "Low", false},
		{"-max", "max", "Max", true},
		{"-none", "non_reasoning", "Non-reasoning", true},
		{"-off", "non_reasoning", "Non-reasoning", true},
	}
)

func parseAAEffortToken(raw string) (key, label string, ok bool) {
	s := strings.ToLower(strings.TrimSpace(raw))
	s = strings.ReplaceAll(s, "_", "-")
	s = reAASpaceRun.ReplaceAllString(s, " ")
	switch s {
	case "non-reasoning", "non reasoning", "no reasoning", "no-reasoning", "reasoning off", "reasoning-off", "off", "none":
		return "non_reasoning", "Non-reasoning", true
	case "minimal", "minimal effort", "minimal-effort", "reasoning-minimal", "reasoning minimal", "non-reasoning minimal effort", "non-reasoning-minimal-effort":
		return "minimal", "Minimal", true
	case "low", "low effort", "low-effort", "reasoning-low", "reasoning low", "non-reasoning low effort", "non-reasoning-low-effort":
		return "low", "Low", true
	case "medium", "med", "medium effort", "medium-effort", "reasoning-medium", "reasoning medium", "non-reasoning medium effort", "non-reasoning-medium-effort":
		return "medium", "Medium", true
	case "adaptive":
		return "adaptive", "Adaptive", true
	case "reasoning", "thinking":
		return "reasoning", "Reasoning", true
	case "high", "high effort", "high-effort", "reasoning-high", "reasoning high", "non-reasoning high effort", "non-reasoning-high-effort":
		return "high", "High", true
	case "xhigh", "x-high", "extra high", "extra-high", "xhigh effort", "xhigh-effort", "reasoning-xhigh", "reasoning xhigh":
		return "xhigh", "Xhigh", true
	case "max", "max effort", "max-effort", "reasoning-max", "reasoning max":
		return "max", "Max", true
	case "persistent":
		return "persistent", "Persistent", true
	case "default", "standard":
		return "default", "Default", true
	default:
		return "", "", false
	}
}

func aaEffortSpecificity(key string) int {
	switch key {
	case "minimal", "low", "medium", "adaptive", "high", "xhigh", "max", "persistent":
		return 4
	case "non_reasoning":
		return 3
	case "reasoning":
		return 2
	case "default":
		return 1
	default:
		return 0
	}
}

func aaEffortRank(key string) int {
	switch key {
	case "default":
		return 5
	case "non_reasoning":
		return 10
	case "minimal":
		return 20
	case "low":
		return 30
	case "medium":
		return 40
	case "adaptive":
		return 45
	case "reasoning":
		return 50
	case "high":
		return 60
	case "xhigh":
		return 70
	case "max":
		return 80
	case "persistent":
		return 90
	default:
		return 100
	}
}

func parseAAEffortFromSegment(seg string) (bestKey, bestLabel string) {
	bestSpec := 0
	parts := strings.FieldsFunc(seg, func(r rune) bool {
		return r == ',' || r == '/' || r == ';' || r == '|'
	})
	for _, part := range parts {
		if k, lbl, ok := parseAAEffortToken(part); ok {
			spec := aaEffortSpecificity(k)
			if spec > bestSpec {
				bestSpec = spec
				bestKey = k
				bestLabel = lbl
			}
		}
	}
	return bestKey, bestLabel
}

func parseAAEffortFromRowName(row map[string]any) (string, string) {
	if suf := strings.TrimSpace(str(Object(row), "suffix")); suf != "" {
		if k, lbl := parseAAEffortFromSegment(suf); k != "" {
			return k, lbl
		}
	}
	for _, field := range []string{"name", "short_name"} {
		raw := strings.TrimSpace(str(Object(row), field))
		if raw == "" {
			continue
		}
		matches := reAAParenGroup.FindAllStringSubmatch(raw, -1)
		for i := len(matches) - 1; i >= 0; i-- {
			if k, lbl := parseAAEffortFromSegment(matches[i][1]); k != "" {
				return k, lbl
			}
		}
	}
	return "", ""
}

func stripAAEffortSlugSuffix(slug string) (baseSlug, key, label string, ambiguousWithoutName, ok bool) {
	low := strings.ToLower(strings.TrimSpace(slug))
	for _, rule := range aaEffortSuffixRules {
		if strings.HasSuffix(low, rule.suffix) {
			base := strings.TrimSuffix(low, rule.suffix)
			if len(base) >= 2 {
				return base, rule.key, rule.label, rule.ambiguousWithoutName, true
			}
		}
	}
	return "", "", "", false, false
}

func isUnambiguousAAEffortSuffix(slug string) bool {
	low := strings.ToLower(strings.TrimSpace(slug))
	for _, suf := range []string{
		"-non-reasoning-minimal-effort", "-non-reasoning-low-effort", "-non-reasoning-medium-effort",
		"-non-reasoning-high-effort", "-non-reasoning-xhigh-effort", "-non-reasoning-max-effort",
		"-reasoning-minimal-effort", "-reasoning-low-effort", "-reasoning-medium-effort",
		"-reasoning-high-effort", "-reasoning-xhigh-effort", "-reasoning-max-effort",
		"-minimal-effort", "-low-effort", "-medium-effort", "-high-effort", "-xhigh-effort", "-max-effort",
		"-non-reasoning", "-reasoning-minimal", "-reasoning-low", "-reasoning-medium",
		"-reasoning-high", "-reasoning-xhigh", "-reasoning-max", "-reasoning-none",
		"-reasoning-off", "-reasoning", "-thinking", "-persistent", "-adaptive", "-xhigh",
	} {
		if strings.HasSuffix(low, suf) {
			return true
		}
	}
	return false
}

func floatOrZero(v any) float64 {
	switch n := v.(type) {
	case float64:
		if n > 0 {
			return n
		}
	case int:
		if n > 0 {
			return float64(n)
		}
	case int64:
		if n > 0 {
			return float64(n)
		}
	}
	return 0
}

func extractArtificialAnalysisVariant(row map[string]any, slug, rawURL, evID string) (aaVariantRecord, bool) {
	perf := object(Object(row), "performance")
	perfV3 := object(Object(row), "performance_v3")
	pickFloat := func(candidates ...any) float64 {
		for _, c := range candidates {
			if v := floatOrZero(c); v > 0 {
				return v
			}
		}
		return 0
	}
	// Prefer Artificial Analysis Methodology v3.0 (performance_v3 mean across multi-turn/long-context
	// workloads, matching the current website leaderboard), falling back to legacy performance (v2 median).
	v := aaVariantRecord{
		Slug: slug,
		Name: strings.TrimSpace(str(Object(row), "name")),
		OutputTPS: pickFloat(
			perfV3["mean_output_tokens_per_second"],
			perf["median_output_tokens_per_second"],
			row["median_output_tokens_per_second"],
		),
		FirstTokenSeconds: pickFloat(
			perfV3["mean_time_to_first_token_seconds"],
			perf["median_time_to_first_token_seconds"],
			row["median_time_to_first_token_seconds"],
		),
		FirstAnswerTokenSeconds: pickFloat(
			perfV3["mean_time_to_first_answer_token_seconds"],
			perf["median_time_to_first_answer_token_seconds"],
			perf["median_time_to_first_answer_token"],
			row["median_time_to_first_answer_token_seconds"],
			row["median_time_to_first_answer_token"],
		),
		MedianE2ESeconds: pickFloat(
			perf["median_end_to_end_response_time_seconds"],
			row["median_end_to_end_response_time_seconds"],
		),
		RawURL: rawURL,
		EvID:   evID,
	}
	hasAny := v.OutputTPS > 0 || v.FirstTokenSeconds > 0 || v.FirstAnswerTokenSeconds > 0 || v.MedianE2ESeconds > 0
	return v, hasAny
}

func finalizeAAVariants(raw []aaVariantRecord) []aaVariantRecord {
	if len(raw) == 0 {
		return nil
	}
	byKey := map[string]aaVariantRecord{}
	for _, v := range raw {
		k := v.Effort
		if k == "" {
			k = "slug:" + v.Slug
		}
		if prev, ok := byKey[k]; ok {
			// Prefer direct match or richer/lower-TTFT record if duplicated.
			prevHasTTFT := prev.FirstTokenSeconds > 0
			curHasTTFT := v.FirstTokenSeconds > 0
			replace := false
			if curHasTTFT && !prevHasTTFT {
				replace = true
			} else if curHasTTFT == prevHasTTFT {
				if v.DirectMatch && !prev.DirectMatch {
					replace = true
				} else if v.DirectMatch == prev.DirectMatch && v.OutputTPS > prev.OutputTPS {
					replace = true
				}
			}
			if replace {
				byKey[k] = v
			}
		} else {
			byKey[k] = v
		}
	}
	out := make([]aaVariantRecord, 0, len(byKey))
	for _, v := range byKey {
		out = append(out, v)
	}
	if len(out) > 1 {
		for i := range out {
			if out[i].Effort == "" {
				out[i].Effort = "default"
				out[i].Label = "Default"
			}
		}
	}
	sort.Slice(out, func(i, j int) bool {
		ri, rj := aaEffortRank(out[i].Effort), aaEffortRank(out[j].Effort)
		if ri != rj {
			return ri < rj
		}
		if out[i].FirstTokenSeconds != out[j].FirstTokenSeconds {
			if out[i].FirstTokenSeconds == 0 {
				return false
			}
			if out[j].FirstTokenSeconds == 0 {
				return true
			}
			return out[i].FirstTokenSeconds < out[j].FirstTokenSeconds
		}
		return out[i].Slug < out[j].Slug
	})
	return out
}

// pickHeadlineAAVariant chooses the representative row for the main catalog table:
// lowest positive TTFT wins (so multi-effort models like GPT-6.3 Astra display their
// responsive Low/Medium/Non-reasoning TTFT instead of Max/Persistent thinking time).
func pickHeadlineAAVariant(variants []aaVariantRecord) aaVariantRecord {
	best := variants[0]
	for _, v := range variants[1:] {
		bestTTFT := best.FirstTokenSeconds
		curTTFT := v.FirstTokenSeconds
		if curTTFT > 0 && (bestTTFT <= 0 || curTTFT < bestTTFT) {
			best = v
			continue
		}
		if curTTFT == bestTTFT {
			bestAns := best.FirstAnswerTokenSeconds
			curAns := v.FirstAnswerTokenSeconds
			if curAns > 0 && bestAns > 0 && curAns != bestAns {
				if curAns < bestAns {
					best = v
				}
				continue
			}
			if v.OutputTPS > best.OutputTPS {
				best = v
				continue
			}
			if v.OutputTPS == best.OutputTPS && aaEffortRank(v.Effort) < aaEffortRank(best.Effort) {
				best = v
			}
		}
	}
	return best
}

func buildAAFieldsFromVariants(headline aaVariantRecord, variants []aaVariantRecord, checkedAt string) Object {
	fields := Object{}
	addFact := func(key string, val any, rawURL, evID string) {
		if val == nil {
			return
		}
		fields[key] = Object{
			"value":       val,
			"origin":      "benchmark",
			"url":         rawURL,
			"evidence_id": evID,
			"checked_at":  checkedAt,
		}
	}
	if headline.OutputTPS > 0 {
		addFact("output_tps", headline.OutputTPS, headline.RawURL, headline.EvID)
	}
	if headline.FirstTokenSeconds > 0 {
		addFact("first_token_seconds", headline.FirstTokenSeconds, headline.RawURL, headline.EvID)
	}
	if headline.FirstAnswerTokenSeconds > 0 {
		addFact("first_answer_token_seconds", headline.FirstAnswerTokenSeconds, headline.RawURL, headline.EvID)
	}
	if headline.MedianE2ESeconds > 0 {
		addFact("median_e2e_seconds", headline.MedianE2ESeconds, headline.RawURL, headline.EvID)
	}
	if headline.Effort != "" {
		addFact("effort", headline.Effort, headline.RawURL, headline.EvID)
		if headline.Label != "" {
			addFact("effort_label", headline.Label, headline.RawURL, headline.EvID)
		}
	}
	if headline.Slug != "" {
		addFact("aa_slug", headline.Slug, headline.RawURL, headline.EvID)
	}
	if len(variants) >= 2 {
		effortList := make([]Object, 0, len(variants))
		for _, v := range variants {
			item := Object{
				"effort": v.Effort,
				"label":  v.Label,
				"slug":   v.Slug,
			}
			if v.OutputTPS > 0 {
				item["output_tps"] = v.OutputTPS
			}
			if v.FirstTokenSeconds > 0 {
				item["first_token_seconds"] = v.FirstTokenSeconds
			}
			if v.FirstAnswerTokenSeconds > 0 {
				item["first_answer_token_seconds"] = v.FirstAnswerTokenSeconds
			}
			if v.MedianE2ESeconds > 0 {
				item["median_e2e_seconds"] = v.MedianE2ESeconds
			}
			effortList = append(effortList, item)
		}
		addFact("efforts", effortList, headline.RawURL, headline.EvID)
	}
	return fields
}

func numberOrNil(v any) any {
	switch n := v.(type) {
	case float64:
		if n > 0 {
			return n
		}
	case int:
		if n > 0 {
			return n
		}
	case int64:
		if n > 0 {
			return n
		}
	}
	return nil
}

func (a *App) recordArtificialAnalysisSyncMeta(evID string, matched, updated int, errMsg string) {
	current := Object{"url": defaultArtificialAnalysisURL}
	version := int64(0)
	if old, err := a.store.Get("settings", artificialAnalysisSettingID); err == nil {
		current = clone(old.Data)
		version = old.Version
	}
	current["last_synced_at"] = now()
	current["records_matched"] = matched
	current["models_updated"] = updated
	current["last_error"] = errMsg
	if evID != "" {
		current["evidence_id"] = evID
	}
	_, _ = a.store.Put("settings", artificialAnalysisSettingID, current, version)
}

type openRouterCapPayload struct {
	Data []struct {
		ID            string `json:"id"`
		Created       int64  `json:"created"`
		ContextLength int    `json:"context_length"`
		TopProvider   *struct {
			ContextLength       int `json:"context_length"`
			MaxCompletionTokens int `json:"max_completion_tokens"`
		} `json:"top_provider"`
		Architecture *struct {
			InputModalities  []string `json:"input_modalities"`
			OutputModalities []string `json:"output_modalities"`
		} `json:"architecture"`
		SupportedParameters []string `json:"supported_parameters"`
	} `json:"data"`
}

var (
	reORAmazonColVer = regexp.MustCompile(`:\d+$`)
	reORSolarHyphen  = regexp.MustCompile(`^(solar-(?:pro|mini))-(\d+)$`)
	reORSolarCompact = regexp.MustCompile(`^(solar-(?:pro|mini))(\d+)$`)
)

func canonicalOpenRouterSpecKeys(pub, rawID string) []string {
	seen := map[string]bool{}
	out := []string{}
	add := func(k string) {
		k = strings.TrimSpace(strings.ToLower(k))
		if k != "" && !seen[k] {
			seen[k] = true
			out = append(out, k)
		}
	}
	low := strings.ToLower(strings.TrimSpace(rawID))
	norm := normalizeAAVersionSlug(low)
	add(low)
	add(norm)
	switch pub {
	case "amazon-nova":
		s := strings.TrimPrefix(low, "amazon.")
		s = reORAmazonColVer.ReplaceAllString(s, "")
		add(s)
		add(normalizeAAVersionSlug(s))
	case "bytedance-ark":
		if strings.HasPrefix(norm, "doubao-") {
			add(strings.TrimPrefix(norm, "doubao-"))
		} else if strings.HasPrefix(norm, "seed-") {
			add("doubao-" + norm)
		}
	case "upstage":
		base := strings.TrimPrefix(norm, "upstage-")
		add(base)
		add("upstage-" + base)
		if m := reORSolarHyphen.FindStringSubmatch(base); len(m) == 3 {
			compact := m[1] + m[2]
			add(compact)
			add("upstage-" + compact)
		}
		if m := reORSolarCompact.FindStringSubmatch(base); len(m) == 3 {
			hyph := m[1] + "-" + m[2]
			add(hyph)
			add("upstage-" + hyph)
		}
	case "sakana":
		add(strings.TrimSuffix(low, ".0"))
		add(strings.TrimSuffix(low, "-v1.0"))
		add(strings.TrimSuffix(norm, "-0"))
	case "liquid":
		if strings.HasPrefix(low, "lfm-") {
			add("lfm" + strings.TrimPrefix(low, "lfm-"))
		} else if strings.HasPrefix(low, "lfm") && len(low) > 3 && low[3] != '-' {
			add("lfm-" + low[3:])
		}
	case "meta":
		add(strings.TrimSuffix(low, "-1.0"))
		add(strings.TrimSuffix(norm, "-1-0"))
	case "mistral":
		if strings.HasSuffix(norm, "-0") && len(norm) > 3 && norm[len(norm)-3] >= '0' && norm[len(norm)-3] <= '9' {
			add(strings.TrimSuffix(norm, "-0"))
		}
	}
	return out
}

func (a *App) enrichCapabilitiesFromOpenRouterBody(body, rawURL, evID string) (int, error) {
	var parsed openRouterCapPayload
	if err := json.Unmarshal([]byte(body), &parsed); err != nil || len(parsed.Data) == 0 {
		return 0, err
	}

	models, err := a.store.List("models")
	if err != nil {
		return 0, err
	}

	type pubKey struct {
		pub string
		id  string
	}
	byORExact := map[string][]Resource{}
	byPubExact := map[pubKey][]Resource{}
	byPubCanon := map[pubKey][]Resource{}
	for _, m := range models {
		oid := strings.ToLower(strings.TrimSpace(str(m.Data, "official_id")))
		if oid == "" {
			continue
		}
		if str(m.Data, "source_id") == "openrouter" {
			byORExact[oid] = append(byORExact[oid], m)
			if orID := strings.ToLower(strings.TrimSpace(str(m.Data, "openrouter_model_id"))); orID != "" {
				byORExact[orID] = append(byORExact[orID], m)
			}
		}
		if str(m.Data, "identity_status") == "provider_id_only" {
			continue
		}
		pub := normalizePublisherKey(str(m.Data, "publisher_id"))
		bare := oid
		if strings.Contains(oid, "/") {
			if p2, b2, ok := resolveNamespacedVendorSlug(oid); ok {
				pub = p2
				bare = strings.ToLower(b2)
			} else {
				continue
			}
		}
		if pub == "" || bare == "" {
			continue
		}
		byPubExact[pubKey{pub, bare}] = append(byPubExact[pubKey{pub, bare}], m)
		for _, ck := range canonicalOpenRouterSpecKeys(pub, bare) {
			byPubCanon[pubKey{pub, ck}] = append(byPubCanon[pubKey{pub, ck}], m)
		}
	}

	checkedAt := now()
	updatedIDs := map[string]bool{}
	for _, item := range parsed.Data {
		rawID := strings.TrimSpace(item.ID)
		if rawID == "" || strings.Contains(rawID, ":") || strings.HasPrefix(rawID, "~") || strings.HasPrefix(strings.ToLower(rawID), "openrouter/") {
			continue
		}
		rawLower := strings.ToLower(rawID)
		matched := []Resource{}
		seenTarget := map[string]bool{}
		addTargets := func(list []Resource) {
			for _, m := range list {
				if !seenTarget[m.ID] {
					seenTarget[m.ID] = true
					matched = append(matched, m)
				}
			}
		}
		addTargets(byORExact[rawLower])
		if pub, bare, ok := resolveNamespacedVendorSlug(rawID); ok && pub != "" && bare != "" {
			bareLower := strings.ToLower(bare)
			addTargets(byPubExact[pubKey{pub, bareLower}])
			for _, ck := range canonicalOpenRouterSpecKeys(pub, bareLower) {
				addTargets(byPubCanon[pubKey{pub, ck}])
			}
		}
		if len(matched) == 0 {
			continue
		}

		fields := Object{}
		addFact := func(key string, val any) {
			fields[key] = Object{
				"value":       val,
				"origin":      "reference",
				"url":         rawURL,
				"evidence_id": evID,
				"checked_at":  checkedAt,
			}
		}

		ctxLen := item.ContextLength
		if ctxLen <= 0 && item.TopProvider != nil && item.TopProvider.ContextLength > 0 {
			ctxLen = item.TopProvider.ContextLength
		}
		if ctxLen > 0 {
			addFact("context_window", ctxLen)
		}
		if item.TopProvider != nil && item.TopProvider.MaxCompletionTokens > 0 {
			addFact("max_output_tokens", item.TopProvider.MaxCompletionTokens)
		}
		if item.Architecture != nil {
			if len(item.Architecture.InputModalities) > 0 {
				addFact("input_modalities", item.Architecture.InputModalities)
				for _, mod := range item.Architecture.InputModalities {
					switch strings.ToLower(strings.TrimSpace(mod)) {
					case "image":
						addFact("image_input", true)
					case "audio":
						addFact("audio_input", true)
					case "file":
						addFact("pdf_input", true)
					}
				}
			}
			if len(item.Architecture.OutputModalities) > 0 {
				addFact("output_modalities", item.Architecture.OutputModalities)
				for _, mod := range item.Architecture.OutputModalities {
					if strings.EqualFold(strings.TrimSpace(mod), "image") {
						addFact("image_generation", true)
					}
				}
			}
		}
		for _, param := range item.SupportedParameters {
			switch strings.ToLower(strings.TrimSpace(param)) {
			case "tools", "tool_choice":
				addFact("function_calling", true)
			case "structured_outputs":
				addFact("structured_outputs", true)
			case "reasoning", "include_reasoning":
				addFact("reasoning", true)
			}
		}
		orReleaseDate := ""
		if item.Created > 1_577_836_800 { // >= 2020-01-01 UTC
			orReleaseDate = time.Unix(item.Created, 0).UTC().Format("2006-01-02")
		}

		if len(fields) == 0 && orReleaseDate == "" {
			continue
		}

		profiles := Object{}
		if len(fields) > 0 {
			profiles["openrouter"] = Object{
				"provider_id": "openrouter",
				"scope":       "openrouter",
				"conditions":  Object{},
				"fields":      fields,
			}
		}
		for _, targetModel := range matched {
			curData := targetModel.Data
			curVer := targetModel.Version
			if len(profiles) > 0 {
				if _, changed, mErr := a.mergeModelCapabilities(targetModel.ID, curData, profiles, false); mErr == nil && changed {
					updatedIDs[targetModel.ID] = true
					if fresh, gErr := a.store.Get("models", targetModel.ID); gErr == nil {
						curData = fresh.Data
						curVer = fresh.Version
					}
				}
			}
			// Backfill missing or coarser release dates on non-locked, non-local models from OpenRouter's created timestamp.
			// Never regress an already-exact YYYY-MM-DD official release date (e.g. an active rolling-alias checkpoint date).
			if orReleaseDate != "" && !boolean(curData, "locked") && str(curData, "origin") != "local" {
				existingDate := kit.NormalizeReleaseDate(str(curData, "released_at"))
				if existingDate == "" || len(existingDate) < 10 {
					mergedDate := kit.MergeReleaseDate(existingDate, orReleaseDate)
					if mergedDate != "" && mergedDate != existingDate {
						nextData := clone(curData)
						nextData["released_at"] = mergedDate
						if _, pErr := a.store.Put("models", targetModel.ID, nextData, curVer); pErr == nil {
							updatedIDs[targetModel.ID] = true
						}
					}
				}
			}
		}
	}
	return len(updatedIDs), nil
}

func (a *App) extensionsRoute(r *http.Request, p []string) (any, error) {
	if len(p) == 2 && p[1] == "artificial-analysis" {
		switch r.Method {
		case http.MethodGet:
			return a.getArtificialAnalysisConfig()
		case http.MethodPut:
			var d Object
			if err := decode(r, &d); err != nil {
				return nil, err
			}
			return a.saveArtificialAnalysisConfig(d)
		default:
			return nil, &APIError{405, "method_not_allowed", "仅支持 GET 或 PUT 请求", nil}
		}
	}
	if len(p) == 3 && p[1] == "artificial-analysis" && p[2] == "sync" {
		if r.Method != http.MethodPost {
			return nil, &APIError{405, "method_not_allowed", "仅支持 POST 请求", nil}
		}
		return a.syncArtificialAnalysisGlobal(r.Context())
	}
	if len(p) == 3 && p[1] == "openrouter-capabilities" && p[2] == "sync" {
		if r.Method != http.MethodPost {
			return nil, &APIError{405, "method_not_allowed", "仅支持 POST 请求", nil}
		}
		return a.refreshSource(r.Context(), "", "openrouter")
	}
	return nil, ErrNotFound
}
