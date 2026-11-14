package app

import (
	"testing"
)

func TestAgentBudgetUsesReportedUsageAndStopsNextTurn(t *testing.T) {
	a := testApp(t)
	put(t, a, "jobs", "j", Object{"status": "running"})
	put(t, a, "prices", "p", testPrice())
	put(t, a, "agent-configs", "c", Object{"cost_price_id": "p"})
	policy, _ := a.store.Get("settings", "policy")
	policy.Data["agent_budget_usd"] = "1"
	_, e := a.store.Put(policy.Kind, policy.ID, policy.Data, policy.Version)
	if e != nil {
		t.Fatal(e)
	}
	e = a.accountAgentUsage("j", "c", Object{"usage": Object{"input": 1000000, "output": 0}})
	if e == nil {
		t.Fatal("estimated $2 cost did not stop at $1 threshold")
	}
	j, _ := a.store.Get("jobs", "j")
	b := object(j.Data, "budget")
	if !boolean(b, "exhausted") || str(b, "estimated_cost_usd") != "2" || !boolean(b, "cost_threshold_enforced") {
		t.Fatal(b)
	}
}
