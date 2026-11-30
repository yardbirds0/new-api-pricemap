package app

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"regexp"
	"slices"
	"strings"
)

var targetIDPattern = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9._-]{0,63}$`)

func validateSourceTargets(data Object) error {
	if data["targets"] == nil {
		return nil
	}
	rows := array(data, "targets")
	if rows == nil || len(rows) > 100 {
		return bad("targets 必须为数组，最多 100 条")
	}
	seen := map[string]bool{}
	for _, value := range rows {
		target, ok := value.(map[string]any)
		id := str(target, "id")
		if !ok || !targetIDPattern.MatchString(id) || strings.HasPrefix(id, "legacy-") || seen[id] {
			return bad("采集入口 ID 无效、重复或使用了保留前缀 legacy-")
		}
		seen[id] = true
		raw, ok := target["url"].(string)
		if !ok {
			return bad("每条采集入口必须提供 url，可为空字符串")
		}
		if raw != "" && !validTargetURL(raw) {
			return bad("采集 URL 必须为 HTTP(S)，且不得携带凭据")
		}
		role := str(target, "role")
		if !slices.Contains([]string{"pricing", "release_dates", "capabilities", "performance"}, role) {
			return bad("不支持的采集用途 role")
		}
		parser := object(target, "parser")
		if role == "pricing" && len(parser) > 0 && str(parser, "type") != "json_models" {
			return bad("自定义价格入口使用 json_models 规则，留空则沿用厂商规则")
		}
		if !targetHasLegacyRole(target) && raw != "" {
			if !slices.Contains([]string{"json", "table", "document", "index", "id_list", "evidence"}, str(parser, "type")) {
				return bad("请为采集入口指定支持的 parser.type")
			}
			if slices.Contains([]string{"json", "table"}, str(parser, "type")) && (str(parser, "id_field") == "" || len(object(parser, "fields")) == 0) {
				return bad("JSON 或表格规则需要 id_field 和 fields")
			}
			if rawRegex := str(parser, "link_pattern"); rawRegex != "" {
				if _, err := regexp.Compile(rawRegex); err != nil {
					return bad("link_pattern 不是有效的正则表达式")
				}
			}
		}
		auth := object(target, "auth")
		if len(auth) > 0 {
			if !slices.Contains([]string{"bearer", "x-api-key", "x-goog-api-key"}, str(auth, "type")) || (raw != "" && !strings.HasPrefix(raw, "https://")) || targetHasLegacyRole(target) {
				return bad("鉴权入口必须使用 HTTPS 及支持的认证方式")
			}
			for key := range auth {
				if key != "type" {
					return bad("请通过凭据接口保存密钥")
				}
			}
		}
		for key := range target {
			switch strings.ToLower(key) {
			case "api_key", "token", "authorization", "headers", "secret_ref":
				return bad("请通过凭据接口保存密钥")
			}
		}
	}
	return nil
}

func validTargetURL(raw string) bool {
	if validURL(raw) != nil {
		return false
	}
	u, _ := url.Parse(raw)
	query, err := url.ParseQuery(u.RawQuery)
	if err != nil {
		return false
	}
	for key := range query {
		switch strings.ToLower(key) {
		case "key", "api_key", "apikey", "access_token", "token", "authorization", "signature", "x-amz-signature":
			return false
		}
	}
	return true
}

func sourceTargetEnabled(target Object) bool {
	return target["enabled"] == nil || boolean(target, "enabled")
}

func targetHasLegacyRole(target Object) bool {
	role := str(target, "role")
	return role == "pricing" || role == "release_dates"
}

func configuredSourceTargets(source Resource) []Object {
	out := []Object{}
	for _, row := range array(source.Data, "targets") {
		if target, ok := row.(map[string]any); ok {
			out = append(out, target)
		}
	}
	return out
}

func sourceTargets(source Resource) []Object {
	out := configuredSourceTargets(source)
	for _, role := range []string{"pricing", "release_dates"} {
		custom := false
		for _, target := range out {
			custom = custom || str(target, "role") == role
		}
		if custom {
			continue
		}
		urls := targetPricingURLs(source)
		if role == "release_dates" {
			urls = targetReleaseDateURLs(source)
		}
		for _, raw := range urls {
			out = append(out, Object{"id": "legacy-" + role + "-" + hash(raw)[:12], "url": raw, "role": role, "legacy": true, "enabled": true})
		}
	}
	return out
}

func sourceURLsForRole(source Resource, role string) []string {
	out := []string{}
	for _, target := range sourceTargets(source) {
		if raw := str(target, "url"); str(target, "role") == role && boolean(target, "legacy") && sourceTargetEnabled(target) && raw != "" {
			out = append(out, raw)
		}
	}
	return out
}

func sourceTargetKey(sourceID string, target Object) string {
	return hash(Object{"source_id": sourceID, "target": target})
}

func (a *App) refreshableTarget(sourceID, targetID string) (Object, error) {
	source, err := a.store.Get("sources", sourceID)
	if err != nil {
		return nil, err
	}
	for _, target := range sourceTargets(source) {
		if str(target, "id") != targetID {
			continue
		}
		if !boolean(source.Data, "enabled") || !sourceTargetEnabled(target) || str(target, "url") == "" {
			return nil, bad("该采集入口停用或尚未配置 URL")
		}
		return target, nil
	}
	return nil, ErrNotFound
}

func (a *App) sourceTargetAction(r *http.Request, p []string) (any, error) {
	if len(p) == 3 && r.Method == http.MethodGet {
		source, err := a.store.Get("sources", p[1])
		if err != nil {
			return nil, err
		}
		items := []Object{}
		for _, target := range sourceTargets(source) {
			row := clone(target)
			if state, err := a.store.Get("source_target_state", sourceTargetKey(source.ID, target)); err == nil {
				row["latest"] = state.Data
			} else if err != ErrNotFound {
				return nil, err
			}
			if len(object(target, "auth")) > 0 {
				_, err := a.store.Secret(sourceTargetSecretRef(source.ID, target))
				row["credential_configured"] = err == nil
			}
			items = append(items, row)
		}
		return Object{"source_id": source.ID, "version": source.Version, "enabled": boolean(source.Data, "enabled"), "items": items}, nil
	}
	if len(p) == 5 && r.Method == http.MethodPost {
		switch p[4] {
		case "refresh":
			return a.startJob("refresh_source", Object{"source_id": p[1], "target_id": p[3]})
		case "credential":
			target, err := a.refreshableTarget(p[1], p[3])
			if err != nil {
				return nil, err
			}
			if len(object(target, "auth")) == 0 {
				return nil, bad("该入口未配置认证方式")
			}
			data := Object{}
			if err := decode(r, &data); err != nil {
				return nil, err
			}
			value := strings.TrimSpace(str(data, "api_key"))
			if len(value) < 4 || len(value) > 8192 || strings.ContainsAny(value, "\r\n") {
				return nil, bad("请提供有效的 API Key")
			}
			if err := a.store.SaveSecret(sourceTargetSecretRef(p[1], target), value); err != nil {
				return nil, err
			}
			return Object{"credential_configured": true}, nil
		}
	}
	return nil, ErrNotFound
}

func sourceTargetSecretRef(sourceID string, target Object) string {
	u, _ := url.Parse(str(target, "url"))
	return "source-target:" + hash([]string{sourceID, str(target, "id"), u.String(), str(object(target, "auth"), "type")})
}

func fetchStatus(fetched, errors, normalized int) string {
	switch {
	case fetched == 0:
		return "failed"
	case errors > 0:
		return "partial_failure"
	case normalized > 0:
		return "normalized"
	default:
		return "fetched_requires_extraction"
	}
}

func (a *App) runSourceTarget(ctx context.Context, job string, source Resource, target Object) (Object, error) {
	raw := str(target, "url")
	role := str(target, "role")
	var result Object
	var err error
	if targetHasLegacyRole(target) {
		var prices, releases []string
		if role == "pricing" {
			prices = []string{raw}
		} else {
			releases = []string{raw}
		}
		var output any
		output, err = a.refreshLegacySource(ctx, job, source, prices, releases, false, object(target, "parser"))
		if output != nil {
			result = output.(Object)
		}
	} else {
		result, err = a.collectCapabilityTarget(ctx, job, source, target)
	}
	if result == nil {
		result = Object{"status": "failed", "errors": []string{fmt.Sprint(err)}}
	}
	result["target_id"], result["url"], result["role"], result["checked_at"] = str(target, "id"), raw, role, now()
	if ctx.Err() != nil {
		return result, ctx.Err()
	}
	key := sourceTargetKey(source.ID, target)
	if current, getErr := a.refreshableTarget(source.ID, str(target, "id")); getErr != nil || sourceTargetKey(source.ID, current) != key {
		return result, ErrConflict
	}
	version := int64(0)
	previous, getErr := a.store.Get("source_target_state", key)
	if getErr == nil {
		version = previous.Version
	} else if getErr != ErrNotFound {
		return result, getErr
	}
	if _, saveErr := a.store.Put("source_target_state", key, result, version); saveErr != nil {
		return result, saveErr
	}
	if err == nil && str(result, "status") == "failed" {
		err = fmt.Errorf("采集入口未取得资料")
	}
	return result, err
}

func (a *App) syncLegacyTargetStates(
	source Resource,
	pricingEvByURL map[string]Object,
	releaseEvByURL map[string]Object,
	normalizedModels int,
	updatedDates int,
	allErrors []string,
	checkedAt string,
) {
	for _, target := range sourceTargets(source) {
		if !boolean(target, "legacy") {
			continue
		}
		role := str(target, "role")
		rawURL := strings.TrimSpace(str(target, "url"))
		if rawURL == "" {
			continue
		}
		var ev Object
		var ok bool
		if role == "pricing" {
			ev, ok = pricingEvByURL[rawURL]
		} else if role == "release_dates" {
			ev, ok = releaseEvByURL[rawURL]
		} else {
			continue
		}
		evs := []Object{}
		if ok && len(ev) > 0 {
			evs = append(evs, ev)
		}
		targetErrors := []string{}
		for _, errMsg := range allErrors {
			if strings.Contains(errMsg, rawURL) {
				targetErrors = append(targetErrors, errMsg)
			}
		}
		count := 0
		if role == "pricing" {
			count = normalizedModels
		} else {
			count = updatedDates
		}
		status := fetchStatus(len(evs), len(targetErrors), count)
		if !ok && len(targetErrors) == 0 {
			continue
		}
		state := Object{
			"source_id":             source.ID,
			"target_id":             str(target, "id"),
			"url":                   rawURL,
			"role":                  role,
			"checked_at":            checkedAt,
			"status":                status,
			"evidence":              evs,
			"errors":                targetErrors,
			"normalized_models":     normalizedModels,
			"release_dates_updated": updatedDates,
		}
		key := sourceTargetKey(source.ID, target)
		version := int64(0)
		if prev, err := a.store.Get("source_target_state", key); err == nil {
			version = prev.Version
		}
		_, _ = a.store.Put("source_target_state", key, state, version)
	}
}
