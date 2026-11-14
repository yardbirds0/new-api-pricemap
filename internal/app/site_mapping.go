package app

import (
	"context"
	"fmt"
	"net/url"
	"strings"
)

// A mapping plan starts from configured site offerings, not from the official
// catalogue. Identifying a model and changing a remote route are separate acts.
func (a *App) previewSiteMapping(ctx context.Context, spec Object) (Resource, error) {
	instance := str(spec, "instance_id")
	if _, e := a.store.Get("instances", instance); e != nil {
		return Resource{}, e
	}
	entries := array(spec, "routes")
	if len(entries) == 0 || len(entries) > 100 {
		return Resource{}, bad("请选择 1 至 100 条站点模型映射")
	}
	versions := object(spec, "expected_versions")
	dependencies := Object{}
	channels := map[string]Object{}
	ops := []Object{}
	rows := []Object{}
	seenOffers, written := map[string]bool{}, map[string]string{}
	for _, raw := range entries {
		m, ok := raw.(map[string]any)
		if !ok {
			return Resource{}, bad("路由映射项格式无效")
		}
		entry := Object(m)
		offer, e := a.store.Get("offerings", str(entry, "offering_id"))
		if e != nil {
			return Resource{}, e
		}
		if seenOffers[offer.ID] {
			return Resource{}, bad("存在重复的站点渠道模型")
		}
		seenOffers[offer.ID] = true
		if fmt.Sprint(versions[offer.ID]) != fmt.Sprint(offer.Version) {
			return Resource{}, ErrConflict
		}
		if str(offer.Data, "instance_id") != instance || !boolean(offer.Data, "enabled_in_channel") || boolean(offer.Data, "remote_missing") {
			return Resource{}, bad("只能修改当前站点已配置的模型")
		}
		if boolean(offer.Data, "locked") {
			return Resource{}, &APIError{423, "locked", "该站点模型已锁定", nil}
		}
		cid := str(offer.Data, "channel_id")
		channel, ok := channels[cid]
		if !ok {
			v, e := a.remote(ctx, instance, "GET", "/api/channel/"+url.PathEscape(cid), nil)
			if e != nil {
				return Resource{}, e
			}
			m, ok := v.(map[string]any)
			if !ok {
				return Resource{}, bad("远端渠道数据格式无效")
			}
			channel = Object(m)
			channels[cid] = channel
		}
		mapping, e := parseChannelMapping(channel["model_mapping"])
		if e != nil {
			return Resource{}, e
		}
		listed := map[string]bool{}
		for _, name := range strings.Split(str(channel, "models"), ",") {
			listed[strings.TrimSpace(name)] = true
		}
		original := str(offer.Data, "downstream_model")
		rawMapped := str(mapping, original)
		actual := rawMapped
		if actual == "" {
			actual = original
		}
		if !listed[original] || actual != str(offer.Data, "upstream_model") {
			return Resource{}, &APIError{409, "site_mapping_changed", "站点映射已变化，请先同步站点模型", nil}
		}
		alias := strings.TrimSpace(str(entry, "downstream_model"))
		upstream := strings.TrimSpace(str(entry, "upstream_model"))
		if alias == "" || upstream == "" || strings.ContainsAny(alias, ",\r\n\t") || strings.ContainsAny(upstream, "\r\n\t") {
			return Resource{}, bad("请填写有效的对外模型名和上游模型名")
		}
		key := cid + "\x00" + alias
		if prior, exists := written[key]; exists && prior != upstream {
			return Resource{}, bad("同一渠道的同一对外模型名不能指向两个上游模型")
		}
		if alias != original && listed[alias] {
			existing := str(mapping, alias)
			if existing == "" {
				existing = alias
			}
			if existing != upstream {
				return Resource{}, bad("该调用名在此渠道已指向其他模型，请选择不同名称")
			}
		}
		if _, exists := written[key]; !exists && (alias != original || actual != upstream || rawMapped == "") {
			ops = append(ops, Object{"target": "channel_mapping", "channel_id": cid, "model": alias, "value": upstream})
		}
		written[key] = upstream
		if alias != original && !boolean(spec, "keep_original") {
			ops = append(ops, Object{"target": "channel_models", "channel_id": cid, "model": original, "value": false})
		}
		dependencies["offerings/"+offer.ID] = offer.Version
		rows = append(rows, Object{"offering_id": offer.ID, "channel_id": cid, "downstream_model": original, "alias": alias, "upstream_model": upstream, "status": "ready"})
	}
	if len(ops) == 0 {
		return Resource{}, bad("映射没有变化")
	}
	// A selected old name may also be another selected route's final name.
	kept := []Object{}
	for _, op := range ops {
		if str(op, "target") == "channel_models" && op["value"] == false {
			if _, ok := written[str(op, "channel_id")+"\x00"+str(op, "model")]; ok {
				continue
			}
		}
		kept = append(kept, op)
	}
	return a.previewChange(ctx, Object{"instance_id": instance, "operations": kept, "dependencies": dependencies, "site_mapping": Object{"rows": rows}})
}
