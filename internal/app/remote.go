package app

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"time"
)

func hash(v any) string { b := sha256.Sum256([]byte(encoded(v))); return hex.EncodeToString(b[:]) }
func (a *App) remote(ctx context.Context, instance, method, path string, body any) (any, error) {
	r, e := a.store.Get("instances", instance)
	if e != nil {
		return nil, e
	}
	token, e := a.store.Secret(str(r.Data, "admin_secret_ref"))
	if e != nil {
		return nil, bad("站点尚未配置管理员授权令牌")
	}
	var reader io.Reader
	if body != nil {
		reader = bytes.NewBufferString(encoded(body))
	}
	req, e := http.NewRequestWithContext(ctx, method, str(r.Data, "base_url")+path, reader)
	if e != nil {
		return nil, e
	}
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")
	if uid := integer(r.Data, "user_id"); uid > 0 {
		req.Header.Set("New-Api-User", strconv.FormatInt(uid, 10))
	}
	resp, e := a.client.Do(req)
	if e != nil {
		return nil, e
	}
	defer resp.Body.Close()
	raw, e := io.ReadAll(io.LimitReader(resp.Body, 16<<20))
	if e != nil {
		return nil, e
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		if resp.StatusCode == 409 {
			return nil, ErrConflict
		}
		return nil, &APIError{502, "remote_http_error", fmt.Sprintf("远端站点返回 HTTP %d", resp.StatusCode), Object{"body": string(raw)}}
	}
	var d Object
	if e = json.Unmarshal(raw, &d); e != nil {
		return nil, &APIError{502, "remote_invalid_json", "远端站点返回的 JSON 格式无效", nil}
	}
	if success, ok := d["success"].(bool); ok && !success {
		return nil, &APIError{502, "remote_rejected", str(d, "message"), d}
	}
	if v, ok := d["data"]; ok {
		return v, nil
	}
	return d, nil
}
func (a *App) probeInstance(ctx context.Context, id string) (any, error) {
	v, e := a.remote(ctx, id, "GET", "/api/channel/?p=1&page_size=1", nil)
	if e != nil {
		return nil, e
	}
	cap := Object{"channel_read": true, "legacy_option_write": "adapter_available_permission_not_tested", "pin_requires_admin_inference_token": true, "holiday_calendar_native": false, "pricing_v2": "not_detected"}
	if pricing, pe := a.remote(ctx, id, "GET", "/api/option/model_pricing", nil); pe == nil {
		cap["pricing_v2"] = "detected"
		cap["pricing_config"] = pricing
	}
	items, total := channelItems(v)
	return Object{"connected": true, "channels_sample_count": len(items), "channels_total": total, "capabilities": cap}, nil
}
func channelItems(v any) ([]any, int) {
	if arr, ok := v.([]any); ok {
		return arr, len(arr)
	}
	o, ok := v.(map[string]any)
	if !ok {
		return nil, 0
	}
	items, _ := o["items"].([]any)
	if items == nil {
		items, _ = o["data"].([]any)
	}
	total := int(integer(Object(o), "total"))
	return items, total
}
func (a *App) syncChannels(ctx context.Context, job, id string) (any, error) {
	// Carry identity and the saved rule's original service name to aliases we created.
	lineage := map[string]Object{}
	changes, _ := a.store.List("changes")
	for _, change := range changes {
		if str(change.Data, "instance_id") != id || str(change.Data, "status") != "applied" {
			continue
		}
		lineageRows := append(array(object(change.Data, "sales_plan"), "rows"), array(object(change.Data, "site_mapping"), "rows")...)
		for _, raw := range lineageRows {
			row := Object(raw.(map[string]any))
			if str(row, "status") != "ready" || str(row, "alias") == str(row, "downstream_model") {
				continue
			}
			if source, e := a.store.Get("offerings", str(row, "offering_id")); e == nil {
				origin := str(source.Data, "pricing_origin_model")
				if origin == "" {
					origin = str(row, "downstream_model")
				}
				metadata := clone(source.Data)
				metadata["pricing_origin_model"] = origin
				lineage[str(row, "channel_id")+"\x00"+str(row, "alias")] = metadata
			}
		}
	}
	seen := map[string]bool{}
	seenOffers := map[string]bool{}
	count := 0
	for page := 1; page <= 1000; page++ {
		v, e := a.remote(ctx, id, "GET", fmt.Sprintf("/api/channel/?p=%d&page_size=100", page), nil)
		if e != nil {
			return nil, e
		}
		items, total := channelItems(v)
		added := 0
		for _, it := range items {
			m, ok := it.(map[string]any)
			if !ok {
				continue
			}
			d := publicChannel(Object(m))
			cid := fmt.Sprint(d["id"])
			if seen[cid] {
				continue
			}
			seen[cid] = true
			added++
			delete(d, "key")
			delete(d, "secret")
			d["instance_id"] = id
			d["present_remotely"] = true
			mapping, mapErr := parseChannelMapping(d["model_mapping"])
			if mapErr != nil {
				return nil, mapErr
			}
			localID := id + ":" + cid
			old, e := a.store.Get("channels", localID)
			version := int64(0)
			if e == nil {
				version = old.Version
			}
			if _, e = a.store.Put("channels", localID, d, version); e != nil {
				return nil, e
			}
			for _, name := range strings.Split(str(d, "models"), ",") {
				name = strings.TrimSpace(name)
				if name == "" {
					continue
				}
				oid := hash(Object{"instance": id, "channel": cid, "model": name})
				seenOffers[oid] = true
				old, e := a.store.Get("offerings", oid)
				ov := int64(0)
				upstream := name
				if target := str(mapping, name); target != "" {
					upstream = target
				}
				data := Object{"instance_id": id, "channel_id": cid, "downstream_model": name, "upstream_model": upstream, "enabled_in_channel": true, "channel_status": d["status"], "status": "unmapped", "last_seen_at": now()}
				if e == ErrNotFound {
					if metadata, ok := lineage[cid+"\x00"+name]; ok && str(metadata, "upstream_model") == upstream {
						for _, k := range []string{"model_id", "status", "mapping_origin", "pricing_origin_model"} {
							if v, exists := metadata[k]; exists {
								data[k] = v
							}
						}
					}
				}
				if e == nil {
					if boolean(old.Data, "locked") {
						continue
					}
					ov = old.Version
					for _, k := range []string{"model_id", "status", "locked", "mapping_origin", "upstream_seen_at", "pricing_origin_model"} {
						if value, ok := old.Data[k]; ok {
							data[k] = value
						}
					}
				}
				if ov > 0 && str(old.Data, "upstream_model") != upstream && str(old.Data, "model_id") != "" {
					data["previous_model_id"] = old.Data["model_id"]
					data["mapping_reason"] = "remote_upstream_changed"
					data["status"] = "needs_review"
					if str(old.Data, "mapping_origin") != "manual" {
						delete(data, "model_id")
						data["status"] = "unmapped"
					}
				}
				if _, e = a.store.Put("offerings", oid, data, ov); e != nil {
					return nil, e
				}
			}
			count++
		}
		_, _ = a.store.Event(job, "channels.page", Object{"page": page, "count": count})
		if len(items) == 0 || count >= total && total > 0 || len(items) < 100 {
			break
		}
		if added == 0 {
			return nil, fmt.Errorf("远端渠道分页返回重复数据，同步已中止")
		}
		if page == 1000 {
			return nil, fmt.Errorf("远端渠道分页超出上限（1000 页）")
		}
	}
	previous, e := a.store.List("offerings")
	if e != nil {
		return nil, e
	}
	for _, offer := range previous {
		if str(offer.Data, "instance_id") != id || str(offer.Data, "downstream_model") == "" || seenOffers[offer.ID] || boolean(offer.Data, "locked") {
			continue
		}
		offer.Data["enabled_in_channel"] = false
		offer.Data["remote_missing"] = true
		if _, e = a.store.Put(offer.Kind, offer.ID, offer.Data, offer.Version); e != nil {
			return nil, e
		}
	}
	channels, e := a.store.List("channels")
	if e != nil {
		return nil, e
	}
	for _, channel := range channels {
		if str(channel.Data, "instance_id") != id || seen[fmt.Sprint(channel.Data["id"])] {
			continue
		}
		channel.Data["present_remotely"] = false
		if _, e = a.store.Put(channel.Kind, channel.ID, channel.Data, channel.Version); e != nil {
			return nil, e
		}
	}
	return Object{"channels_synced": count, "missing_channels_policy": "retain_previous"}, nil
}
func (a *App) channelAction(r *http.Request, p []string) (any, error) {
	if len(p) != 5 || (p[4] != "models" && p[4] != "upstream-models") {
		return nil, ErrNotFound
	}
	if p[4] == "upstream-models" {
		return a.scanUpstream(r.Context(), p[1], p[3])
	}
	v, e := a.remote(r.Context(), p[1], "GET", "/api/channel/"+url.PathEscape(p[3]), nil)
	if e != nil {
		return nil, e
	}
	m, ok := v.(map[string]any)
	if !ok {
		return nil, bad("远端渠道数据格式无效")
	}
	return Object{"channel": publicChannel(Object(m))}, nil
}
func publicChannel(d Object) Object {
	safe := Object{}
	for _, k := range []string{"id", "type", "name", "status", "base_url", "models", "model_mapping", "group", "priority", "weight", "tag", "created_time", "test_time", "response_time", "used_quota"} {
		if v, ok := d[k]; ok {
			safe[k] = v
		}
	}
	return safe
}
func (a *App) scanUpstream(ctx context.Context, instance, channel string) (any, error) {
	if _, e := strconv.Atoi(channel); e != nil {
		return nil, bad("渠道 ID 必须为数字")
	}
	v, e := a.remote(ctx, instance, "GET", "/api/channel/fetch_models/"+channel, nil)
	if e != nil {
		return nil, e
	}
	ids, ok := v.([]any)
	if !ok {
		return nil, bad("上游返回的模型列表格式不受支持")
	}
	for _, v := range ids {
		name, ok := v.(string)
		if !ok || name == "" {
			return nil, bad("上游返回的模型标识必须为非空字符串")
		}
		id := hash(Object{"instance": instance, "channel": channel, "model": name})
		old, e := a.store.Get("offerings", id)
		if e == nil {
			if boolean(old.Data, "locked") {
				continue
			}
			old.Data["upstream_seen_at"] = now()
			if _, e = a.store.Put(old.Kind, old.ID, old.Data, old.Version); e != nil {
				return nil, e
			}
		} else if e == ErrNotFound {
			if _, e = a.store.Put("offerings", id, Object{"instance_id": instance, "channel_id": channel, "upstream_model": name, "status": "discovered", "enabled_in_channel": false, "upstream_seen_at": now()}, 0); e != nil {
				return nil, e
			}
		} else {
			return nil, e
		}
	}
	return Object{"instance_id": instance, "channel_id": channel, "models": ids, "discovered": len(ids), "enabled_remotely": false}, nil
}
func (a *App) agentEndpoint(ctx context.Context, config string) (Object, string, error) {
	c, e := a.store.Get("agent-configs", config)
	if e != nil {
		return nil, "", e
	}
	inst, e := a.store.Get("instances", str(c.Data, "instance_id"))
	if e != nil {
		return nil, "", e
	}
	token, e := a.store.Secret(str(inst.Data, "inference_secret_ref"))
	if e != nil || strings.TrimSpace(token) == "" {
		return nil, "", &APIError{422, "inference_token_required", "站点尚未配置推理 Key（与渠道上游 Key 独立），请补充填入推理 Key 或自动创建 PriceMap 推理 Key", nil}
	}
	token = strings.TrimSpace(token)
	cid := fmt.Sprint(c.Data["channel_id"])
	if _, e = strconv.Atoi(cid); e != nil {
		return nil, "", bad("渠道 ID 必须为数字")
	}
	raw := strings.TrimPrefix(token, "sk-")
	if strings.Contains(raw, "-") {
		return nil, "", &APIError{422, "inference_token_routing_suffix", "推理 Key 不应包含渠道后缀（-channelId），请提供原始 sk-... 令牌或自动创建 PriceMap 推理 Key", nil}
	}
	token = "sk-" + raw + "-" + cid
	endpoint := strings.TrimRight(str(inst.Data, "base_url"), "/")
	if !strings.HasSuffix(endpoint, "/v1") {
		endpoint += "/v1"
	}
	return Object{"base_url": endpoint, "model": str(c.Data, "model"), "channel_id": cid, "instance_id": inst.ID, "context_window": c.Data["context_window"], "max_tokens": c.Data["max_tokens"]}, token, nil
}

func normalizeInferenceKey(raw string) (string, bool) {
	s := strings.TrimSpace(raw)
	if s == "" {
		return "", false
	}
	body := strings.TrimPrefix(s, "sk-")
	if len(body) < 8 || strings.ContainsAny(body, "*- \t\r\n") {
		return "", false
	}
	return "sk-" + body, true
}

func extractUnmaskedTokenKey(v any) string {
	switch x := v.(type) {
	case string:
		if k, ok := normalizeInferenceKey(x); ok {
			return k
		}
	case Object:
		if k, ok := normalizeInferenceKey(str(x, "key")); ok {
			return k
		}
		if nested := extractUnmaskedTokenKey(x["token"]); nested != "" {
			return nested
		}
		if nested := extractUnmaskedTokenKey(x["data"]); nested != "" {
			return nested
		}
	case map[string]any:
		return extractUnmaskedTokenKey(Object(x))
	}
	return ""
}

func (a *App) revealTokenKeyByID(ctx context.Context, instanceID, tokenID string) string {
	tokenID = strings.TrimSpace(tokenID)
	if tokenID == "" || tokenID == "<nil>" || tokenID == "0" {
		return ""
	}
	escaped := url.PathEscape(tokenID)
	if v, err := a.remote(ctx, instanceID, "POST", "/api/token/"+escaped+"/key", Object{}); err == nil {
		if k := extractUnmaskedTokenKey(v); k != "" {
			return k
		}
	}
	if v, err := a.remote(ctx, instanceID, "GET", "/api/token/"+escaped, nil); err == nil {
		if k := extractUnmaskedTokenKey(v); k != "" {
			return k
		}
	}
	return ""
}

func (a *App) listRemoteTokens(ctx context.Context, instanceID, path string) ([]Object, error) {
	v, err := a.remote(ctx, instanceID, "GET", path, nil)
	if err != nil {
		return nil, err
	}
	items, _ := channelItems(v)
	out := make([]Object, 0, len(items))
	for _, it := range items {
		if m, ok := it.(map[string]any); ok {
			out = append(out, Object(m))
		} else if o, ok := it.(Object); ok {
			out = append(out, o)
		}
	}
	sort.SliceStable(out, func(i, j int) bool {
		idI, idJ := integer(out[i], "id"), integer(out[j], "id")
		if idI != idJ {
			return idI > idJ
		}
		return integer(out[i], "created_time") > integer(out[j], "created_time")
	})
	return out, nil
}

func (a *App) provisionInferenceToken(ctx context.Context, id string, d Object) (any, error) {
	inst, e := a.store.Get("instances", id)
	if e != nil {
		return nil, e
	}
	adminTok, e := a.store.Secret(str(inst.Data, "admin_secret_ref"))
	if e != nil || strings.TrimSpace(adminTok) == "" {
		return nil, &APIError{422, "admin_token_required", "站点尚未配置管理员授权令牌（Admin Access Token），无法自动创建推理 Key", nil}
	}
	tokenName := strings.TrimSpace(str(d, "name"))
	if tokenName == "" {
		tokenName = "PriceMap"
	}
	forceNew := boolean(d, "force_new")

	existingIDs := map[string]bool{}
	var fullKey string
	reused := false

	if tokens, listErr := a.listRemoteTokens(ctx, id, "/api/token/?p=1&size=50&page_size=50"); listErr == nil {
		nowUnix := time.Now().Unix()
		for _, tok := range tokens {
			tid := fmt.Sprint(tok["id"])
			if tid != "" && tid != "<nil>" {
				existingIDs[tid] = true
			}
			if !forceNew && fullKey == "" &&
				str(tok, "name") == tokenName &&
				integer(tok, "status") == 1 &&
				boolean(tok, "unlimited_quota") &&
				!boolean(tok, "model_limits_enabled") &&
				(integer(tok, "expired_time") == -1 || integer(tok, "expired_time") > nowUnix+86400) {
				if k := extractUnmaskedTokenKey(tok); k != "" {
					fullKey = k
					reused = true
				} else if k := a.revealTokenKeyByID(ctx, id, tid); k != "" {
					fullKey = k
					reused = true
				}
			}
		}
	}

	if fullKey == "" {
		payload := Object{
			"name":                 tokenName,
			"remain_quota":         500000,
			"expired_time":         -1,
			"unlimited_quota":      true,
			"model_limits_enabled": false,
			"model_limits":         "",
			"allow_ips":            "",
			"group":                "",
		}
		created, createErr := a.remote(ctx, id, "POST", "/api/token/", payload)
		if createErr != nil {
			return nil, &APIError{502, "inference_token_provision_failed", "自动创建 PriceMap 推理 Key 失败（请确认管理员授权令牌具备令牌管理权限，或手动填入推理 Key）：" + createErr.Error(), nil}
		}
		fullKey = extractUnmaskedTokenKey(created)
		if fullKey == "" {
			if cm, ok := created.(map[string]any); ok && cm["id"] != nil {
				fullKey = a.revealTokenKeyByID(ctx, id, fmt.Sprint(cm["id"]))
			} else if co, ok := created.(Object); ok && co["id"] != nil {
				fullKey = a.revealTokenKeyByID(ctx, id, fmt.Sprint(co["id"]))
			}
		}
		if fullKey == "" {
			paths := []string{
				"/api/token/?p=1&size=50&page_size=50",
				"/api/token/search?keyword=" + url.QueryEscape(tokenName) + "&p=1&size=20&page_size=20",
			}
			for _, p := range paths {
				tokens, listErr := a.listRemoteTokens(ctx, id, p)
				if listErr != nil {
					continue
				}
				for _, onlyNew := range []bool{true, false} {
					for _, tok := range tokens {
						if str(tok, "name") != tokenName || integer(tok, "status") != 1 {
							continue
						}
						tid := fmt.Sprint(tok["id"])
						if onlyNew && existingIDs[tid] {
							continue
						}
						if k := extractUnmaskedTokenKey(tok); k != "" {
							fullKey = k
							break
						}
						if k := a.revealTokenKeyByID(ctx, id, tid); k != "" {
							fullKey = k
							break
						}
					}
					if fullKey != "" {
						break
					}
				}
				if fullKey != "" {
					break
				}
			}
		}
		if fullKey == "" {
			return nil, &APIError{502, "inference_token_reveal_failed", "已在站点创建 PriceMap 令牌，但远端未返回明文 sk- 密钥，请前往 New API「令牌管理」复制该密钥后手动填入", nil}
		}
	}

	var updated Resource
	for attempt := 0; attempt < 5; attempt++ {
		cur, ge := a.store.Get("instances", id)
		if ge != nil {
			return nil, ge
		}
		ref := cur.ID + ":inference_token:" + newID()
		if se := a.store.SaveSecret(ref, fullKey); se != nil {
			return nil, se
		}
		next := clone(cur.Data)
		next["inference_secret_ref"] = ref
		next["inference_token_name"] = tokenName
		next["inference_token_source"] = "auto"
		next["inference_token_updated_at"] = now()
		u, pe := a.store.Put("instances", cur.ID, next, cur.Version)
		if pe == ErrConflict {
			continue
		}
		if pe != nil {
			return nil, pe
		}
		updated = u
		break
	}
	return Object{
		"provisioned": true,
		"reused":      reused,
		"token_name":  tokenName,
		"instance":    updated,
	}, nil
}
func (a *App) testAgentConfig(ctx context.Context, id string) (any, error) {
	cfg, key, e := a.agentEndpoint(ctx, id)
	if e != nil {
		return nil, e
	}
	body := Object{"model": cfg["model"], "messages": []Object{{"role": "user", "content": "Reply OK."}}, "max_tokens": 4, "stream": false}
	req, e := http.NewRequestWithContext(ctx, "POST", str(cfg, "base_url")+"/chat/completions", bytes.NewBufferString(encoded(body)))
	if e != nil {
		return nil, e
	}
	req.Header.Set("Authorization", "Bearer "+key)
	req.Header.Set("Content-Type", "application/json")
	res, e := a.client.Do(req)
	if e != nil {
		return nil, e
	}
	defer res.Body.Close()
	b, _ := io.ReadAll(io.LimitReader(res.Body, 1<<20))
	if res.StatusCode != 200 {
		return nil, &APIError{502, "agent_route_test_failed", fmt.Sprintf("推理连通测试失败（HTTP %d）", res.StatusCode), Object{"upstream_status": res.StatusCode}}
	}
	var output any
	_ = json.Unmarshal(b, &output)
	return Object{"success": true, "route": "requested_channel_pinned", "pin_verified_by_log": false, "output": output}, nil
}

func parseChannelMapping(value any) (Object, error) {
	if value == nil || value == "" {
		return Object{}, nil
	}
	var mapping Object
	if text, ok := value.(string); ok {
		if e := json.Unmarshal([]byte(text), &mapping); e != nil {
			return nil, bad("渠道 model_mapping JSON 格式无效")
		}
	} else {
		if e := json.Unmarshal([]byte(encoded(value)), &mapping); e != nil {
			return nil, bad("渠道 model_mapping 对象格式无效")
		}
	}
	if mapping == nil {
		mapping = Object{}
	}
	for _, target := range mapping {
		if _, ok := target.(string); !ok {
			return nil, bad("渠道 model_mapping 的目标模型名必须为字符串")
		}
	}
	return mapping, nil
}
