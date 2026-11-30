package app

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"sort"
	"strings"
)

var catalogKinds = map[string]bool{"models": true, "offerings": true, "prices": true, "mappings": true, "sources": true, "calendars": true, "decisions": true}

func (a *App) catalog(r *http.Request, p []string) (any, error) {
	if len(p) < 2 {
		return nil, ErrNotFound
	}
	if r.Method == "GET" {
		switch p[1] {
		case "export":
			items := []Resource{}
			for k := range catalogKinds {
				rows, e := a.store.List(k)
				if e != nil {
					return nil, e
				}
				items = append(items, rows...)
			}
			sort.Slice(items, func(i, j int) bool { return items[i].Kind+items[i].ID < items[j].Kind+items[j].ID })
			return Object{"schema_version": "1", "product_name": "new-api-pricemap", "exported_at": now(), "resources": items}, nil
		case "groups":
			models, e := a.store.List("models")
			if e != nil {
				return nil, e
			}
			offerings, _ := a.store.List("offerings")
			prices, _ := a.store.List("prices")
			includeChannel := r.URL.Query().Get("include_channel") == "true"
			channelOnly := buildChannelOnlyModelSet(prices)
			if !includeChannel {
				officialModels := make([]Resource, 0, len(models))
				for _, m := range models {
					if !isChannelReferenceModel(m, channelOnly) {
						officialModels = append(officialModels, m)
					}
				}
				models = officialModels
			}
			canonical, ids := canonicalModels(models)
			profilesByModel := map[string]Object{}
			for _, model := range models {
				id := ids[model.ID]
				if id == model.ID || len(object(model.Data, "capability_profiles")) == 0 {
					continue
				}
				if profilesByModel[id] == nil {
					profilesByModel[id] = Object{}
				}
				mergeProfiles(profilesByModel[id], object(model.Data, "capability_profiles"), true)
			}
			out := []Object{}
			for _, m := range canonical {
				if profiles := profilesByModel[m.ID]; len(profiles) > 0 {
					m.Data = clone(m.Data)
					mergeProfiles(m.Data, object(profiles, "capability_profiles"), true)
				}
				o := []Resource{}
				pr := []Resource{}
				for _, x := range offerings {
					if ids[str(x.Data, "model_id")] == m.ID && !boolean(x.Data, "remote_missing") {
						o = append(o, x)
					}
				}
				for _, x := range prices {
					if ids[str(x.Data, "model_id")] == m.ID {
						if !includeChannel && (str(x.Data, "basis") == "channel" || isPureAggregatorSource(str(x.Data, "source_id")) || isPureAggregatorSource(str(x.Data, "provider_id"))) {
							continue
						}
						pr = append(pr, x)
					}
				}
				out = append(out, Object{"model": m, "offerings": o, "prices": pr})
			}
			return Object{"items": out, "total": len(out)}, nil
		case "baseline":
			return a.store.Get("settings", "baseline")
		}
		return nil, ErrNotFound
	}
	if r.Method != "POST" {
		return nil, bad("仅支持 GET 或 POST 请求")
	}
	var d Object
	if e := decode(r, &d); e != nil {
		return nil, e
	}
	switch p[1] {
	case "site-mapping-preview":
		return a.previewSiteMapping(r.Context(), d)
	case "import":
		var resources []Resource
		if e := json.Unmarshal([]byte(encoded(d["resources"])), &resources); e != nil {
			return nil, bad("请提供资源数组 resources")
		}
		return a.importCatalog(resources, boolean(d, "overwrite"), false)
	case "pull-baseline":
		return a.pullBaseline(r.Context(), d)
	case "reset":
		return a.resetCatalog(d)
	case "match":
		return a.matchOfferings(d)
	case "merge", "split":
		return a.reassignModels(p[1], d)
	}
	return nil, ErrNotFound
}
func (a *App) importCatalog(rows []Resource, overwrite, baseline bool) (any, error) {
	if len(rows) == 0 {
		return nil, bad("导入的资源列表不能为空")
	}
	for _, r := range rows {
		if !catalogKinds[r.Kind] || r.ID == "" {
			return nil, bad("包含不支持的目录资源类型或空 ID")
		}
		if e := a.validate(r.Kind, r.ID, r.Data); e != nil {
			return nil, e
		}
	}
	// Import is one SQLite transaction. A lock stops the entire import rather than producing a partial reset.
	a.store.mu.Lock()
	defer a.store.mu.Unlock()
	tx, e := a.store.db.Begin()
	if e != nil {
		return nil, e
	}
	defer tx.Rollback()
	count := 0
	for _, r := range rows {
		var version int64
		var raw string
		e = tx.QueryRow("SELECT version,data FROM resources WHERE kind=? AND id=?", r.Kind, r.ID).Scan(&version, &raw)
		if e == nil {
			var old Object
			_ = json.Unmarshal([]byte(raw), &old)
			if !overwrite {
				continue
			}
			if boolean(old, "locked") {
				return nil, &APIError{423, "locked", "目录导入包含已锁定的资源，请先解锁", Object{"kind": r.Kind, "id": r.ID}}
			}
			if r.Version != version {
				return nil, ErrConflict
			}
		}
		d := clone(r.Data)
		if baseline {
			if str(d, "origin") != "bundled_baseline" {
				d["origin"] = "github_baseline"
			}
		} else {
			d["origin"] = "local"
		}
		at := now()
		_, e = tx.Exec("INSERT INTO resources(kind,id,version,updated_at,data) VALUES(?,?,?,?,?) ON CONFLICT(kind,id) DO UPDATE SET version=excluded.version,updated_at=excluded.updated_at,data=excluded.data", r.Kind, r.ID, version+1, at, encoded(d))
		if e != nil {
			return nil, e
		}
		_, e = tx.Exec("INSERT INTO history(kind,id,version,updated_at,data) VALUES(?,?,?,?,?)", r.Kind, r.ID, version+1, at, encoded(d))
		if e != nil {
			return nil, e
		}
		count++
	}
	if e = tx.Commit(); e != nil {
		return nil, e
	}
	return Object{"imported": count, "total": len(rows), "atomic": true}, nil
}

var commitPattern = regexp.MustCompile(`^[0-9a-f]{40}$`)

func (a *App) pullBaseline(ctx context.Context, d Object) (any, error) {
	owner, repo, commit, path := str(d, "owner"), str(d, "repo"), str(d, "commit"), str(d, "path")
	if owner == "" || repo == "" || path == "" || !commitPattern.MatchString(commit) || strings.ContainsAny(owner+repo, "/\\") {
		return nil, bad("请填写有效的仓库所有者 owner、仓库名 repo、40 位提交哈希 commit 与文件路径 path")
	}
	raw := "https://raw.githubusercontent.com/" + url.PathEscape(owner) + "/" + url.PathEscape(repo) + "/" + commit + "/" + strings.TrimLeft(path, "/")
	req, e := http.NewRequestWithContext(ctx, "GET", raw, nil)
	if e != nil {
		return nil, e
	}
	resp, e := a.client.Do(req)
	if e != nil {
		return nil, e
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("拉取基准目录失败（HTTP %d）", resp.StatusCode)
	}
	body, e := io.ReadAll(io.LimitReader(resp.Body, 16<<20))
	if e != nil {
		return nil, e
	}
	var bundle Object
	if e = json.Unmarshal(body, &bundle); e != nil {
		return nil, e
	}
	var rows []Resource
	if e = json.Unmarshal([]byte(encoded(bundle["resources"])), &rows); e != nil || len(rows) == 0 {
		return nil, bad("基准目录中缺少有效的资源数据")
	}
	for _, r := range rows {
		if !catalogKinds[r.Kind] {
			return nil, bad("基准目录包含不允许导入的资源类型")
		}
		if e = a.validate(r.Kind, r.ID, r.Data); e != nil {
			return nil, e
		}
	}
	old, _ := a.store.Get("baselines", commit)
	b, e := a.store.Put("baselines", commit, Object{"url": raw, "commit": commit, "sha256": hash(bundle), "resources": rows, "fetched_at": now()}, old.Version)
	if e != nil {
		return nil, e
	}
	cfg, _ := a.store.Get("settings", "baseline")
	_, e = a.store.Put("settings", "baseline", Object{"commit": commit, "baseline_id": b.ID, "url": raw, "pulled_at": now()}, cfg.Version)
	return Object{"baseline_id": b.ID, "resources": len(rows), "applied": false, "sha256": b.Data["sha256"]}, e
}
func (a *App) resetCatalog(d Object) (any, error) {
	id := str(d, "baseline_id")
	if id == "" {
		cfg, e := a.store.Get("settings", "baseline")
		if e != nil {
			return nil, e
		}
		id = str(cfg.Data, "baseline_id")
	}
	b, e := a.store.Get("baselines", id)
	if e != nil {
		return nil, e
	}
	var rows []Resource
	_ = json.Unmarshal([]byte(encoded(b.Data["resources"])), &rows)
	versions := object(d, "expected_versions")
	preview := []Object{}
	currentVersions := Object{}
	for i := range rows {
		old, e := a.store.Get(rows[i].Kind, rows[i].ID)
		if e == nil {
			rows[i].Version = old.Version
			if boolean(old.Data, "locked") {
				return nil, &APIError{423, "locked", "存在已锁定的资源，请先解锁后再重置目录", Object{"id": old.ID}}
			}
			preview = append(preview, Object{"kind": old.Kind, "id": old.ID, "before": old.Data, "after": rows[i].Data, "version": old.Version})
		} else {
			rows[i].Version = 0
		}
		if boolean(d, "apply") {
			key := rows[i].Kind + "/" + rows[i].ID
			if fmt.Sprint(versions[key]) != fmt.Sprint(rows[i].Version) {
				return nil, ErrConflict
			}
		}
		currentVersions[rows[i].Kind+"/"+rows[i].ID] = rows[i].Version
	}
	if !boolean(d, "apply") {
		return Object{"baseline_id": id, "changes": preview, "resources": len(rows), "expected_versions": currentVersions, "policy": "restore baseline records; local-only records retained"}, nil
	}
	return a.importCatalog(rows, true, true)
}
func bareModelSlug(s string) string {
	s = strings.TrimSpace(strings.ToLower(s))
	if idx := strings.LastIndex(s, "/"); idx >= 0 {
		s = s[idx+1:]
	}
	return s
}

func isSimilarModelCandidate(upstream, officialID string) bool {
	if upstream == "" || officialID == "" {
		return false
	}
	if strings.HasPrefix(upstream, officialID+"-") || strings.HasPrefix(upstream, officialID+"_") || strings.HasSuffix(upstream, "/"+officialID) {
		return true
	}
	upSlug := bareModelSlug(upstream)
	idSlug := bareModelSlug(officialID)
	if upSlug == "" || idSlug == "" {
		return false
	}
	if upSlug == idSlug {
		return true
	}
	if strings.HasPrefix(upSlug, idSlug+"-") || strings.HasPrefix(upSlug, idSlug+"_") {
		return true
	}
	if strings.HasPrefix(idSlug, upSlug+"-") || strings.HasPrefix(idSlug, upSlug+"_") {
		return true
	}
	return false
}

func matchOfficialExactAndSimilar(upstream, downstream string, officialModels []Resource, allowNamespaceExact bool) ([]Resource, []Resource) {
	exact := []Resource{}
	similarModels := []Resource{}
	for _, m := range officialModels {
		if str(m.Data, "identity_status") == "provider_id_only" {
			continue
		}
		id := str(m.Data, "official_id")
		if exactModelName(m, upstream) {
			exact = append(exact, m)
		} else if isSimilarModelCandidate(upstream, id) || isSimilarModelCandidate(downstream, id) {
			similarModels = append(similarModels, m)
		}
	}
	exact, _ = canonicalModels(exact)
	if len(exact) == 0 && allowNamespaceExact {
		if pub, bare, ok := resolveNamespacedVendorSlug(upstream); ok {
			vendorExact := []Resource{}
			for _, m := range officialModels {
				if str(m.Data, "identity_status") == "provider_id_only" {
					continue
				}
				if normalizePublisherKey(str(m.Data, "publisher_id")) == normalizePublisherKey(pub) && strings.EqualFold(str(m.Data, "official_id"), bare) {
					vendorExact = append(vendorExact, m)
				}
			}
			vendorExact, _ = canonicalModels(vendorExact)
			if len(vendorExact) == 1 {
				exact = vendorExact
			}
		}
	}
	similarModels, _ = canonicalModels(similarModels)
	sort.Slice(similarModels, func(i, j int) bool {
		ai := str(similarModels[i].Data, "source_id") == str(similarModels[i].Data, "publisher_id")
		aj := str(similarModels[j].Data, "source_id") == str(similarModels[j].Data, "publisher_id")
		if ai != aj {
			return ai
		}
		si := bareModelSlug(str(similarModels[i].Data, "official_id")) == bareModelSlug(upstream)
		sj := bareModelSlug(str(similarModels[j].Data, "official_id")) == bareModelSlug(upstream)
		if si != sj {
			return si
		}
		return similarModels[i].ID < similarModels[j].ID
	})
	return exact, similarModels
}

func (a *App) matchOfferings(d Object) (any, error) {
	configured := map[string]bool{}
	if boolean(d, "configured_only") {
		channels, e := a.store.List("channels")
		if e != nil {
			return nil, e
		}
		for _, c := range channels {
			if v, ok := c.Data["present_remotely"].(bool); ok && !v {
				continue
			}
			for _, name := range strings.Split(str(c.Data, "models"), ",") {
				configured[str(c.Data, "instance_id")+"\x00"+fmt.Sprint(c.Data["id"])+"\x00"+strings.TrimSpace(name)] = true
			}
		}
	}
	models, e := a.store.List("models")
	if e != nil {
		return nil, e
	}
	prices, _ := a.store.List("prices")
	channelOnly := buildChannelOnlyModelSet(prices)
	modelByID := make(map[string]Resource, len(models))
	officialModels := make([]Resource, 0, len(models))
	for _, m := range models {
		modelByID[m.ID] = m
		if !isChannelReferenceModel(m, channelOnly) {
			officialModels = append(officialModels, m)
		}
	}
	offers, e := a.store.List("offerings")
	if e != nil {
		return nil, e
	}
	out := []Object{}
	for _, o := range offers {
		if boolean(d, "configured_only") && (!boolean(o.Data, "enabled_in_channel") || !configured[str(o.Data, "instance_id")+"\x00"+str(o.Data, "channel_id")+"\x00"+str(o.Data, "downstream_model")]) {
			continue
		}
		if str(d, "instance_id") != "" && str(o.Data, "instance_id") != str(d, "instance_id") {
			continue
		}
		if boolean(o.Data, "locked") || boolean(o.Data, "remote_missing") {
			continue
		}
		staleChannelBinding := false
		if existingID := str(o.Data, "model_id"); existingID != "" {
			if existingModel, ok := modelByID[existingID]; ok && !isChannelReferenceModel(existingModel, channelOnly) {
				out = append(out, Object{
					"offering_id":        o.ID,
					"offering_version":   o.Version,
					"channel_id":         o.Data["channel_id"],
					"downstream_model":   o.Data["downstream_model"],
					"upstream_model":     o.Data["upstream_model"],
					"enabled_in_channel": boolean(o.Data, "enabled_in_channel"),
					"status":             "preserved",
					"model_id":           o.Data["model_id"],
				})
				continue
			}
			staleChannelBinding = true
		}
		name := str(o.Data, "upstream_model")
		exact, similarModels := matchOfficialExactAndSimilar(name, str(o.Data, "downstream_model"), officialModels, staleChannelBinding)
		if len(similarModels) > 8 {
			similarModels = similarModels[:8]
		}
		candidates := []Object{}
		for _, m := range similarModels {
			candidates = append(candidates, Object{
				"model_id":     m.ID,
				"official_id":  str(m.Data, "official_id"),
				"publisher_id": str(m.Data, "publisher_id"),
				"source_id":    str(m.Data, "source_id"),
				"reason":       "string_similarity_only",
				"auto_apply":   false,
			})
		}
		entry := Object{
			"offering_id":        o.ID,
			"offering_version":   o.Version,
			"channel_id":         o.Data["channel_id"],
			"downstream_model":   o.Data["downstream_model"],
			"upstream_model":     name,
			"enabled_in_channel": boolean(o.Data, "enabled_in_channel"),
			"candidates":         candidates,
			"status":             "needs_agent",
		}
		if len(exact) == 1 {
			entry["status"] = "exact_unique"
			entry["model_id"] = exact[0].ID
			if boolean(d, "apply_exact") {
				o.Data["model_id"] = exact[0].ID
				o.Data["status"] = "mapped"
				o.Data["mapping_origin"] = "exact"
				updated, pe := a.store.Put(o.Kind, o.ID, o.Data, o.Version)
				if pe != nil {
					return nil, pe
				}
				entry["offering_version"] = updated.Version
			}
		} else {
			if len(exact) > 1 {
				entry["status"] = "ambiguous_publisher"
			}
			if staleChannelBinding && boolean(d, "apply_exact") {
				delete(o.Data, "model_id")
				delete(o.Data, "mapping_origin")
				o.Data["status"] = "unmapped"
				updated, pe := a.store.Put(o.Kind, o.ID, o.Data, o.Version)
				if pe != nil {
					return nil, pe
				}
				entry["offering_version"] = updated.Version
			}
		}
		out = append(out, entry)
	}
	return Object{"items": out, "matching": "deterministic exact match; similarity produces candidates only; AI decisions use reviews"}, nil
}
func (a *App) reassignModels(action string, d Object) (any, error) {
	target := str(d, "target_model_id")
	tm, e := a.store.Get("models", target)
	if e != nil {
		return nil, e
	}
	prices, _ := a.store.List("prices")
	if isChannelReferenceModel(tm, buildChannelOnlyModelSet(prices)) {
		return nil, bad("标准模型关联只能指向原厂官方模型，不可指向集合商或渠道参考条目")
	}
	ids := array(d, "offering_ids")
	if len(ids) == 0 {
		return nil, bad("请显式指定渠道模型 offering_ids")
	}
	rows := []Resource{}
	versions := object(d, "expected_versions")
	for _, id := range ids {
		r, e := a.store.Get("offerings", fmt.Sprint(id))
		if e != nil {
			return nil, e
		}
		if boolean(r.Data, "locked") {
			return nil, &APIError{423, "locked", "该渠道模型关联已锁定", nil}
		}
		if fmt.Sprint(versions[r.ID]) != fmt.Sprint(r.Version) {
			return nil, ErrConflict
		}
		r.Data["model_id"] = target
		r.Data["status"] = "mapped"
		r.Data["mapping_origin"] = "manual"
		rows = append(rows, r)
	}
	if !boolean(d, "apply") {
		return Object{"action": action, "updates": rows, "remote_write": false}, nil
	}
	return a.importCatalog(rows, true, false)
}
