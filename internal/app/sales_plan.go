package app

import (
	"context"
	"fmt"
	"math/big"
	"sort"
	"strings"
)

func salesRule(spec, offer Object) (Object, string, error) {
	rule := object(spec, "default")
	if len(rule) == 0 {
		rule = Object{"mode": "keep"}
	}
	best, label := 0, "default"
	for i, raw := range array(spec, "rules") {
		r, ok := raw.(map[string]any)
		if !ok {
			return nil, "", bad("定价规则项必须为对象")
		}
		candidate := Object(r)
		score := 0
		if channel := str(candidate, "channel_id"); channel != "" {
			if channel != str(offer, "channel_id") {
				continue
			}
			score += 1
		}
		if model := str(candidate, "model_id"); model != "" {
			if model != str(offer, "model_id") {
				continue
			}
			score += 2
		}
		if name := str(candidate, "downstream_model"); name != "" {
			if name != str(offer, "downstream_model") && name != str(offer, "pricing_origin_model") {
				continue
			}
			if str(candidate, "model_id") == "" {
				score += 2
			}
		}
		if score == 0 {
			return nil, "", bad("每条覆盖规则至少需指定一个渠道或模型")
		}
		if score == best {
			return nil, "", bad("存在两条优先级相同的规则同时匹配该模型，请移除重复规则")
		}
		if score > best {
			best, rule, label = score, candidate, fmt.Sprintf("rule:%d", i+1)
		}
	}
	return rule, label, nil
}

func fixedSalesPrice(rule Object) (Object, error) {
	input, e := decimal(rule["input_usd"])
	if e != nil || input.Sign() <= 0 {
		return nil, bad("固定输入售价必须为大于 0 的美元/百万 Token 数值")
	}
	output, e := decimal(rule["output_usd"])
	if e != nil || output.Sign() < 0 {
		return nil, bad("固定输出售价必须为非负数值")
	}
	values := Object{"ModelRatio": amount(new(big.Rat).Quo(input, big.NewRat(2, 1))), "CompletionRatio": amount(new(big.Rat).Quo(output, input))}
	for field, key := range map[string]string{"cache_read_usd": "CacheRatio", "cache_write_usd": "CreateCacheRatio"} {
		if str(rule, field) == "" {
			continue
		}
		n, e := decimal(rule[field])
		if e != nil || n.Sign() < 0 {
			return nil, bad("固定缓存售价必须为非负数值")
		}
		values[key] = amount(new(big.Rat).Quo(n, input))
	}
	return values, nil
}

func (a *App) salesPrice(rule Object, offer Resource, models map[string]Resource, ids map[string]string, prices []Resource) (Object, *Resource, error) {
	if str(rule, "mode") == "fixed" {
		v, e := fixedSalesPrice(rule)
		return v, nil, e
	}
	if str(rule, "mode") != "markup" {
		return nil, nil, bad("定价模式必须为 markup、fixed、keep 或 exclude")
	}
	model, ok := models[str(offer.Data, "model_id")]
	if !ok || str(offer.Data, "status") == "needs_review" {
		return nil, nil, bad("先确认该渠道模型的标准身份")
	}
	multiplier, e := decimal(rule["multiplier"])
	if e != nil || multiplier.Sign() <= 0 {
		return nil, nil, bad("加价倍率必须为正十进制数")
	}
	basis := str(rule, "basis")
	if basis == "" {
		basis = "official"
	}
	if basis != "official" && basis != "channel" && basis != "retail" {
		return nil, nil, bad("未知的价格基准类型")
	}
	if basis == "official" && isChannelReferenceModel(model, buildChannelOnlyModelSet(prices)) {
		return nil, nil, bad("该渠道模型尚未关联原厂官方模型，无法按官方基准价计算")
	}
	candidates := []Resource{}
	for _, p := range prices {
		if ids[str(p.Data, "model_id")] != ids[model.ID] {
			continue
		}
		if selected := str(rule, "price_id"); selected != "" {
			if p.ID == selected {
				if basis == "official" && (str(p.Data, "basis") == "channel" || isPureAggregatorSource(str(p.Data, "source_id")) || isPureAggregatorSource(str(p.Data, "provider_id"))) {
					return nil, nil, bad("官方定价模式不可选用集合商或渠道参考价目")
				}
				candidates = []Resource{p}
				break
			}
			continue
		}
		if str(p.Data, "basis") != basis || boolean(p.Data, "stale") {
			continue
		}
		if basis == "official" && (isPureAggregatorSource(str(p.Data, "source_id")) || isPureAggregatorSource(str(p.Data, "provider_id"))) {
			continue
		}
		if wantProvider := str(rule, "provider_id"); wantProvider != "" && str(p.Data, "provider_id") != wantProvider {
			continue
		}
		if len(object(p.Data, "conditions")) > 0 || len(object(p.Data, "schedule")) > 0 {
			continue
		}
		if basis == "channel" && str(p.Data, "channel_id") != "" && str(p.Data, "channel_id") != str(offer.Data, "channel_id") {
			continue
		}
		candidates = append(candidates, p)
	}
	if len(candidates) == 0 {
		return nil, nil, bad("没有可用于该规则的价格；可选择价目或设置固定售价")
	}
	// Prefer the author's own price over another source's observation of that price.
	if str(rule, "price_id") == "" && basis == "official" {
		author := []Resource{}
		for _, p := range candidates {
			if str(p.Data, "provider_id") == str(model.Data, "publisher_id") {
				author = append(author, p)
			}
		}
		if len(author) > 0 {
			candidates = author
		}
	}
	// When matching channel basis without an explicit provider_id, prefer the mapped model's own source provider if available.
	if str(rule, "price_id") == "" && str(rule, "provider_id") == "" && basis == "channel" && str(model.Data, "source_id") != "" {
		ownSource := []Resource{}
		for _, p := range candidates {
			if str(p.Data, "provider_id") == str(model.Data, "source_id") {
				ownSource = append(ownSource, p)
			}
		}
		if len(ownSource) > 0 {
			candidates = ownSource
		}
	}
	sort.Slice(candidates, func(i, j int) bool { return candidates[i].ID < candidates[j].ID })
	var values Object
	var chosen *Resource
	for _, price := range candidates {
		compiled, e := a.compilePrice(Object{"price_id": price.ID, "usd_per_currency": rule["usd_per_currency"]})
		if e != nil {
			if len(candidates) == 1 {
				return nil, nil, e
			}
			continue
		}
		v := object(compiled.(Object), "values")
		if values != nil && !equivalent(values, v) {
			return nil, nil, bad("存在多个不同价目，请在规则中明确选择一个")
		}
		values, chosen = v, &price
	}
	if chosen == nil {
		return nil, nil, bad("当前价目的条件或单位不能编译，请选择普通 token 价目或固定售价")
	}
	ratio, _ := decimal(values["ModelRatio"])
	values["ModelRatio"] = amount(new(big.Rat).Mul(ratio, multiplier))
	return values, chosen, nil
}

func (a *App) buildSalesPlan(spec Object) (Object, error) {
	instance := str(spec, "instance_id")
	if _, e := a.store.Get("instances", instance); e != nil {
		return nil, e
	}
	offers, e := a.store.List("offerings")
	if e != nil {
		return nil, e
	}
	channels, e := a.store.List("channels")
	if e != nil {
		return nil, e
	}
	allModels, e := a.store.List("models")
	if e != nil {
		return nil, e
	}
	prices, e := a.store.List("prices")
	if e != nil {
		return nil, e
	}
	_, ids := canonicalModels(allModels)
	models := map[string]Resource{}
	for _, m := range allModels {
		models[m.ID] = m
	}
	byChannel := map[string]Resource{}
	for _, c := range channels {
		if str(c.Data, "instance_id") == instance {
			byChannel[fmt.Sprint(c.Data["id"])] = c
		}
	}
	selected := map[string]bool{}
	for _, id := range array(spec, "offering_ids") {
		selected[fmt.Sprint(id)] = true
	}
	rows := []Object{}
	deps := Object{}
	groups := map[string][]int{}
	for _, offer := range offers {
		if str(offer.Data, "instance_id") != instance {
			continue
		}
		name := str(offer.Data, "downstream_model")
		if name == "" {
			continue
		} // Upstream discoveries are not enabled service models.
		channel, exists := byChannel[str(offer.Data, "channel_id")]
		if !exists {
			continue
		}
		ruleOffer := clone(offer.Data)
		ruleOffer["model_id"] = ids[str(offer.Data, "model_id")]
		rule, matched, ruleErr := salesRule(spec, ruleOffer)
		row := Object{"offering_id": offer.ID, "channel_id": offer.Data["channel_id"], "channel_name": channel.Data["name"], "model_id": ruleOffer["model_id"], "downstream_model": name, "upstream_model": offer.Data["upstream_model"], "rule": matched, "mode": str(rule, "mode"), "status": "skipped"}
		reason := ""
		inactive := false
		present, known := channel.Data["present_remotely"].(bool)
		switch {
		case !boolean(offer.Data, "enabled_in_channel") || boolean(offer.Data, "remote_missing") || known && !present:
			reason = "模型已从远端移除或未启用"
			inactive = true
		case integer(channel.Data, "status") != 1 && !boolean(spec, "include_disabled"):
			reason = "渠道已禁用"
			inactive = true
		case len(selected) > 0 && !selected[offer.ID]:
			reason = "未选中"
		case ruleErr != nil:
			reason = ruleErr.Error()
			row["status"] = "blocked"
		case str(rule, "mode") == "keep":
			reason = "保留现价和路由"
		case str(rule, "mode") == "exclude":
			reason = "排除该模型，保留现有配置"
		case boolean(offer.Data, "locked"):
			reason = "模型关联已锁定"
			row["status"] = "blocked"
		default:
			values, price, err := a.salesPrice(rule, offer, models, ids, prices)
			if err != nil {
				reason = err.Error()
				row["status"] = "blocked"
			} else {
				row["status"], row["pricing"], row["alias"] = "ready", values, str(rule, "alias")
				if price != nil {
					row["price_id"] = price.ID
					deps["prices/"+price.ID] = price.Version
				}
			}
		}
		row["reason"] = reason
		if inactive {
			row["inactive"] = true
		}
		deps["offerings/"+offer.ID] = offer.Version
		deps["channels/"+channel.ID] = channel.Version
		if m, ok := models[str(offer.Data, "model_id")]; ok {
			deps["models/"+m.ID] = m.Version
		}
		if !inactive {
			groups[name] = append(groups[name], len(rows))
		}
		rows = append(rows, row)
	}
	// Shared model prices are global in New API. Any retained/unknown peer forces
	// a separate name; otherwise the default rule may keep the existing name.
	for name, indices := range groups {
		base := ""
		allReady := true
		for _, i := range indices {
			if str(rows[i], "status") != "ready" {
				allReady = false
			}
			if str(rows[i], "rule") == "default" && str(rows[i], "status") == "ready" {
				base = encoded(rows[i]["pricing"])
			}
		}
		if allReady && base == "" {
			base = encoded(rows[indices[0]]["pricing"])
		}
		for _, i := range indices {
			row := rows[i]
			if str(row, "status") != "ready" {
				continue
			}
			alias := str(row, "alias")
			if alias == "" {
				alias = name
				if !allReady || encoded(row["pricing"]) != base {
					suffix := "--ch" + str(row, "channel_id")
					if !strings.HasSuffix(alias, suffix) {
						alias += suffix
					}
				}
			}
			row["alias"] = alias
			if alias != name {
				row["reason"] = "独立售价：新增服务名并从该渠道移除旧服务名"
			}
		}
	}
	ops := []Object{}
	pricingByAlias := map[string]Object{}
	for _, row := range rows {
		if str(row, "status") != "ready" {
			continue
		}
		alias, cid := str(row, "alias"), str(row, "channel_id")
		for _, peer := range rows {
			if boolean(peer, "inactive") {
				continue
			}
			if str(peer, "downstream_model") == alias && str(peer, "offering_id") != str(row, "offering_id") {
				if str(peer, "status") != "ready" || (str(peer, "alias") == alias && !equivalent(peer["pricing"], row["pricing"])) {
					return nil, bad("别名与需要保留的现有服务重名，请使用不同别名")
				}
			}
		}
		if alias == "" || strings.ContainsAny(alias, ",\r\n") {
			return nil, bad("服务别名格式无效")
		}
		values := object(row, "pricing")
		if old, ok := pricingByAlias[alias]; ok {
			if !equivalent(old, values) {
				return nil, bad("同一服务名对应不同售价，请使用不同别名")
			}
		} else {
			pricingByAlias[alias] = values
			ops = append(ops, Object{"target": "model_pricing", "model": alias, "value": values})
		}
		channel := byChannel[cid]
		mapping, err := parseChannelMapping(channel.Data["model_mapping"])
		if err != nil {
			return nil, err
		}
		name, upstream := str(row, "downstream_model"), str(row, "upstream_model")
		if alias != name {
			if target := str(mapping, alias); target != "" && target != upstream {
				return nil, bad("生成的别名已被其他模型使用，请指定不同别名")
			}
			for _, peer := range rows {
				if str(peer, "channel_id") == cid && str(peer, "downstream_model") == alias && str(peer, "offering_id") != str(row, "offering_id") {
					return nil, bad("生成的别名已存在于该渠道，请直接对已有服务配置定价")
				}
			}
			ops = append(ops, Object{"target": "channel_mapping", "channel_id": cid, "model": alias, "value": upstream})
			ops = append(ops, Object{"target": "channel_models", "channel_id": cid, "model": name, "value": false})
		} else if upstream != name && str(mapping, name) != upstream {
			ops = append(ops, Object{"target": "channel_mapping", "channel_id": cid, "model": alias, "value": upstream})
		}
	}
	ready, blocked := 0, 0
	for _, row := range rows {
		if str(row, "status") == "ready" {
			ready++
		}
		if str(row, "status") == "blocked" {
			blocked++
		}
	}
	return Object{"instance_id": instance, "rows": rows, "operations": ops, "dependencies": deps, "ready": ready, "blocked": blocked, "skipped": len(rows) - ready - blocked, "priority": "model+channel > model > channel > default; equal specificity is rejected"}, nil
}

func (a *App) previewSalesPlan(ctx context.Context, spec Object) (any, error) {
	plan, e := a.buildSalesPlan(spec)
	if e != nil {
		return nil, e
	}
	if integer(plan, "blocked") > 0 {
		return nil, &APIError{422, "sales_plan_blocked", "请先解决未确认项，或明确将这些模型设为保留/排除", plan}
	}
	if len(array(plan, "operations")) == 0 {
		return nil, bad("没有需要写回的变更")
	}
	for key := range object(plan, "dependencies") {
		if !strings.HasPrefix(key, "channels/") {
			continue
		}
		local, e := a.store.Get("channels", strings.TrimPrefix(key, "channels/"))
		if e != nil {
			return nil, e
		}
		if present, ok := local.Data["present_remotely"].(bool); ok && !present {
			continue
		}
		remote, e := a.remote(ctx, str(spec, "instance_id"), "GET", "/api/channel/"+fmt.Sprint(local.Data["id"]), nil)
		if e != nil {
			return nil, e
		}
		current, ok := remote.(map[string]any)
		if !ok {
			return nil, bad("远端渠道数据格式无效")
		}
		beforeMap, e := parseChannelMapping(local.Data["model_mapping"])
		if e != nil {
			return nil, e
		}
		afterMap, e := parseChannelMapping(current["model_mapping"])
		if e != nil {
			return nil, e
		}
		if !equivalent(beforeMap, afterMap) || !equivalent(local.Data["models"], current["models"]) || !equivalent(local.Data["status"], current["status"]) {
			return nil, &APIError{409, "channel_changed", "远端渠道已变化，请重新同步后计算计划", Object{"channel_id": local.Data["id"]}}
		}
	}
	c, e := a.previewChange(ctx, Object{"instance_id": plan["instance_id"], "operations": plan["operations"], "dependencies": plan["dependencies"], "sales_plan": plan, "sales_rules": spec})
	if e != nil {
		return nil, e
	}
	return c, nil
}
