package app

import (
	"fmt"
	"math/big"
	"strings"
)

func scopeContains(policy Object, id string) bool {
	for _, v := range array(policy, "allowed_instances") {
		if fmt.Sprint(v) == id {
			return true
		}
	}
	return false
}
func (a *App) automaticEligibility(d, policy Object) error {
	if str(d, "confidence") != "high" {
		return bad("自动应用要求高置信度（high）")
	}
	if e := a.validateEvidence(d); e != nil {
		return e
	}
	switch str(d, "type") {
	case "mapping":
		offer, e := a.store.Get("offerings", str(d, "offering_id"))
		if e != nil {
			return e
		}
		if !scopeContains(policy, str(offer.Data, "instance_id")) {
			return bad("该站点不在自动应用允许范围内")
		}
		model, e := a.store.Get("models", str(d, "model_id"))
		if e != nil {
			return e
		}
		if !boolean(d, "exact_match") || str(offer.Data, "upstream_model") != str(model.Data, "official_id") || str(model.Data, "identity_status") == "provider_id_only" {
			return bad("名称变体或第三方渠道模型标识需人工审核")
		}
		return nil
	case "remote_change":
		c, e := a.store.Get("changes", str(d, "change_id"))
		if e != nil {
			return e
		}
		if !scopeContains(policy, str(c.Data, "instance_id")) {
			return bad("该站点不在自动应用允许范围内")
		}
		price, e := a.store.Get("prices", str(c.Data, "price_id"))
		if e != nil {
			return bad("自动改价需要关联已采集的结构化价格记录")
		}
		if str(price.Data, "status") != "verified_structured" || str(price.Data, "origin") != "collector" || str(price.Data, "currency") != "USD" {
			return bad("自动改价仅支持采集器核验通过的美元结构化报价")
		}
		model, e := a.store.Get("models", str(price.Data, "model_id"))
		if e != nil {
			return e
		}
		compiled, e := a.compilePrice(Object{"price_id": price.ID})
		if e != nil {
			return e
		}
		values := object(compiled.(Object), "values")
		threshold, e := decimal(policy["max_price_change_percent"])
		if e != nil || threshold.Sign() < 0 {
			return bad("价格波动保护阈值配置无效")
		}
		for _, raw := range array(c.Data, "operations") {
			op := Object(raw.(map[string]any))
			if str(op, "target") != "model_pricing" || str(op, "model") != str(model.Data, "official_id") {
				return bad("自动远端写回仅支持带并发版本保护的官方标准模型定价")
			}
			before := object(op, "before")
			expected := clone(before)
			for k := range before {
				if strings.Contains(k, "billing_") {
					return bad("已配置计费表达式的模型需人工审核")
				}
			}
			for key, value := range values {
				expected[key] = value
				old, oe := decimal(before[key])
				next, _ := decimal(value)
				if oe != nil || old.Sign() == 0 {
					return bad("新增定价或原免费模型变更为收费需人工审核")
				}
				delta := new(big.Rat).Sub(next, old)
				delta.Abs(delta)
				delta.Quo(delta, old)
				delta.Mul(delta, big.NewRat(100, 1))
				if delta.Cmp(threshold) > 0 {
					return bad("价格变动幅度超出策略保护上限，需人工审核")
				}
			}
			if !equivalent(expected, op["value"]) {
				return bad("提交的倍率值与标准价格换算结果不一致")
			}
		}
		return nil
	}
	return bad("该类型变更需人工审核")
}
