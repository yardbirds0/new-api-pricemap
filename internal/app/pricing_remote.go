package app

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"strings"
)

func (a *App) pricingEntry(ctx context.Context, instance, model string) (Object, error) {
	v, e := a.remote(ctx, instance, "GET", "/api/option/model_pricing?model="+url.QueryEscape(model), nil)
	if e != nil {
		return nil, e
	}
	root, ok := v.(map[string]any)
	if !ok {
		return nil, bad("远端模型定价快照格式无效")
	}
	for _, v := range array(Object(root), "entries") {
		entry, ok := v.(map[string]any)
		if ok && str(Object(entry), "model_name") == model {
			return Object(entry), nil
		}
	}
	return Object{"model_name": model, "configured": Object{}, "version": root["empty_version"]}, nil
}

func mergeOptionJSONMaps(models Object, options Object) {
	optionKeys := []string{
		"ModelRatio",
		"CompletionRatio",
		"CacheRatio",
		"CreateCacheRatio",
		"ModelPrice",
		"billing_setting.billing_mode",
		"billing_setting.billing_expr",
	}
	for _, key := range optionKeys {
		raw, ok := options[key].(string)
		if !ok || strings.TrimSpace(raw) == "" {
			continue
		}
		var parsed map[string]any
		dec := json.NewDecoder(strings.NewReader(raw))
		dec.UseNumber()
		if err := dec.Decode(&parsed); err != nil {
			continue
		}
		for name, val := range parsed {
			name = strings.TrimSpace(name)
			if name == "" {
				continue
			}
			entry := object(models, name)
			if len(entry) == 0 {
				entry = Object{"configured": Object{}, "effective": Object{}}
				models[name] = entry
			}
			cfg := object(entry, "configured")
			if len(cfg) == 0 {
				cfg = Object{}
				entry["configured"] = cfg
			}
			if _, exists := cfg[key]; !exists {
				cfg[key] = val
			}
		}
	}
}

func (a *App) sitePricing(ctx context.Context, instance string) (Object, error) {
	inst, e := a.store.Get("instances", instance)
	if e != nil {
		return nil, e
	}
	if v, pe := a.remote(ctx, instance, "GET", "/api/option/model_pricing", nil); pe == nil {
		if root, ok := v.(map[string]any); ok {
			models := Object{}
			for _, raw := range array(Object(root), "entries") {
				entry, ok := raw.(map[string]any)
				if !ok {
					continue
				}
				name := strings.TrimSpace(str(Object(entry), "model_name"))
				if name == "" {
					continue
				}
				models[name] = Object{
					"configured": object(Object(entry), "configured"),
					"effective":  object(Object(entry), "effective"),
				}
			}
			mergeOptionJSONMaps(models, object(Object(root), "options"))
			return Object{
				"instance_id":         instance,
				"adapter":             "model_pricing",
				"pricing_v2":          true,
				"allow_legacy_writes": boolean(inst.Data, "allow_legacy_writes"),
				"models":              models,
			}, nil
		}
	}
	rawOpts, e := a.remote(ctx, instance, "GET", "/api/option/", nil)
	if e != nil {
		return nil, e
	}
	items, ok := rawOpts.([]any)
	if !ok {
		return nil, bad("远端 New API 配置列表响应格式无效")
	}
	optStrings := Object{}
	for _, item := range items {
		if m, ok := item.(map[string]any); ok {
			if s, ok := m["value"].(string); ok {
				optStrings[fmt.Sprint(m["key"])] = s
			}
		}
	}
	models := Object{}
	mergeOptionJSONMaps(models, optStrings)
	return Object{
		"instance_id":         instance,
		"adapter":             "option",
		"pricing_v2":          false,
		"allow_legacy_writes": boolean(inst.Data, "allow_legacy_writes"),
		"models":              models,
	}, nil
}
