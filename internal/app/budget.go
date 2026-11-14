package app

import (
	"fmt"
	"math/big"
)

// Thresholds stop subsequent model turns. A completed upstream request may already
// have incurred cost; this is usage-based control, never a guarantee of final billing.
func (a *App) accountAgentUsage(job, config string, message Object) error {
	usage := object(message, "usage")
	if len(usage) == 0 {
		return nil
	}
	a.jobMu.Lock()
	defer a.jobMu.Unlock()
	policy, e := a.store.Get("settings", "policy")
	if e != nil {
		return e
	}
	inOut := integer(usage, "input") + integer(usage, "output") + integer(usage, "cacheWrite")
	cacheRead := integer(usage, "cacheRead")
	if inOut < 0 || cacheRead < 0 {
		return bad("模型 Token 用量不能为负数")
	}
	tokens := inOut + cacheRead/10
	j, e := a.store.Get("jobs", job)
	if e != nil {
		return e
	}
	budget := clone(object(j.Data, "budget"))
	budget["used_tokens"] = integer(budget, "used_tokens") + tokens
	budget["raw_tokens"] = integer(budget, "raw_tokens") + inOut + cacheRead
	budget["cache_read_tokens"] = integer(budget, "cache_read_tokens") + cacheRead
	budget["cost_status"] = "unavailable"
	budget["cost_threshold_enforced"] = false
	cfg, e := a.store.Get("agent-configs", config)
	if e != nil {
		return e
	}
	thresholdHit := false
	tokenLimit := integer(policy.Data, "max_agent_tokens")
	if tokenLimit <= 0 {
		tokenLimit = 2000000
	}
	budget["token_threshold"] = tokenLimit
	if integer(budget, "used_tokens") >= tokenLimit {
		thresholdHit = true
		budget["reason"] = "token threshold reached"
	}
	if priceID := str(cfg.Data, "cost_price_id"); priceID != "" {
		quote, e := a.quote(Object{"price_id": priceID, "region": cfg.Data["cost_region"], "context_tokens": cfg.Data["cost_context_tokens"], "usage": Object{"input": fmt.Sprint(integer(usage, "input")), "output": fmt.Sprint(integer(usage, "output")), "cache_read": fmt.Sprint(integer(usage, "cacheRead")), "cache_write": fmt.Sprint(integer(usage, "cacheWrite"))}})
		if e != nil {
			budget["cost_reason"] = e.Error()
		}
		if e == nil {
			q := quote.(Object)
			cost, ce := decimal(q["amount"])
			if ce == nil {
				if str(q, "currency") != "USD" {
					fx, fe := decimal(cfg.Data["cost_usd_per_currency"])
					if fe != nil || fx.Sign() <= 0 {
						cost = nil
					} else {
						cost.Mul(cost, fx)
					}
				}
				if cost != nil {
					old, _ := decimal(budget["estimated_cost_usd"])
					if old == nil {
						old = new(big.Rat)
					}
					old.Add(old, cost)
					budget["estimated_cost_usd"] = amount(old)
					budget["cost_status"] = "estimate_from_usage"
					limit, le := decimal(policy.Data["agent_budget_usd"])
					if le == nil && limit.Sign() > 0 {
						budget["cost_threshold_enforced"] = true
						budget["cost_threshold_usd"] = amount(limit)
						if old.Cmp(limit) >= 0 {
							thresholdHit = true
							budget["reason"] = "estimated cost threshold reached"
						}
					}
				}
			}
		}
	}
	budget["exhausted"] = thresholdHit
	budget["updated_at"] = now()
	persisted := false
	for attempt := 0; attempt < 5; attempt++ {
		current, e := a.store.Get("jobs", job)
		if e != nil {
			return e
		}
		current.Data["budget"] = budget
		if _, e = a.store.Put(current.Kind, current.ID, current.Data, current.Version); e == ErrConflict {
			continue
		} else if e != nil {
			return e
		} else {
			persisted = true
			break
		}
	}
	if !persisted {
		return ErrConflict
	}
	_, _ = a.store.Event(job, "budget.updated", budget)
	if thresholdHit {
		_, _ = a.store.Event(job, "budget.exhausted", budget)
		return &APIError{429, "agent_budget_exhausted", "本轮已达到用量预算上限，请新建对话或缩小操作范围。", budget}
	}
	return nil
}
