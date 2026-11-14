package app

import (
	"fmt"
	"net/http"
	"strings"
)

func (a *App) reviewRoute(r *http.Request, p []string) (any, error) {
	if r.Method == "GET" {
		if len(p) == 1 {
			return a.store.List("reviews")
		}
		if len(p) == 2 {
			return a.store.Get("reviews", p[1])
		}
	}
	if r.Method != "POST" {
		return nil, bad("仅支持 POST 请求")
	}
	var d Object
	if e := decode(r, &d); e != nil {
		return nil, e
	}
	if len(p) == 1 {
		return a.propose(d, false)
	}
	if len(p) != 3 {
		return nil, ErrNotFound
	}
	rv, e := a.store.Get("reviews", p[1])
	if e != nil {
		return nil, e
	}
	version, e := expected(r)
	if e != nil {
		return nil, e
	}
	if rv.Version != version || str(rv.Data, "status") != "pending" {
		return nil, ErrConflict
	}
	switch p[2] {
	case "approve":
		rv.Data["status"] = "applying"
		rv, e = a.store.Put(rv.Kind, rv.ID, rv.Data, rv.Version)
		if e != nil {
			return nil, e
		}
		result, e := a.applyProposal(rv.Data, true)
		if e != nil {
			rv.Data["status"] = "pending"
			rv.Data["last_error"] = e.Error()
			_, _ = a.store.Put(rv.Kind, rv.ID, rv.Data, rv.Version)
			return nil, e
		}
		rv.Data["status"] = "approved"
		rv.Data["result"] = result
		rv.Data["decided_at"] = now()
		return a.store.Put(rv.Kind, rv.ID, rv.Data, rv.Version)
	case "reject":
		rv.Data["status"] = "rejected"
		rv.Data["reason"] = d["reason"]
		rv.Data["decided_at"] = now()
		return a.store.Put(rv.Kind, rv.ID, rv.Data, rv.Version)
	}
	return nil, ErrNotFound
}
func (a *App) validateEvidence(d Object) error {
	ids := array(d, "evidence_ids")
	if len(ids) == 0 {
		return bad("请附上已抓取的网页证据 ID（evidence_ids）")
	}
	for _, v := range ids {
		var body []byte
		var rawURL string
		if e := a.store.db.QueryRow("SELECT url,body FROM evidence WHERE id=?", fmt.Sprint(v)).Scan(&rawURL, &body); e != nil {
			return bad("未找到对应的网页证据记录")
		}
		for _, claim := range array(d, "literal_claims") {
			s := fmt.Sprint(claim)
			if s != "" && !strings.Contains(string(body), s) {
				return bad("网页原始证据中未找到摘录内容：" + s)
			}
		}
	}
	return nil
}
func (a *App) propose(d Object, fromAgent bool) (Resource, error) {
	typ := str(d, "type")
	if typ != "catalog_upsert" && typ != "mapping" && typ != "remote_change" {
		return Resource{}, bad("确认单类型必须为 catalog_upsert、mapping 或 remote_change")
	}
	d = clone(d)
	if fromAgent {
		if typ == "mapping" && d["expected_version"] == nil {
			if offer, e := a.store.Get("offerings", str(d, "offering_id")); e == nil {
				d["expected_version"] = offer.Version
			}
		}
		if typ == "remote_change" && d["expected_version"] == nil {
			if ch, e := a.store.Get("changes", str(d, "change_id")); e == nil {
				d["expected_version"] = ch.Version
			}
		}
		if typ == "mapping" && len(array(d, "evidence_ids")) == 0 {
			if model, e := a.store.Get("models", str(d, "model_id")); e == nil && len(array(model.Data, "evidence_ids")) > 0 {
				d["evidence_ids"] = model.Data["evidence_ids"]
			}
		}
	}
	d["status"] = "pending"
	d["from_agent"] = fromAgent
	d["created_at"] = now()
	reason := []string{}
	if e := a.validateEvidence(d); e != nil {
		reason = append(reason, e.Error())
	}
	if typ == "mapping" {
		targetModel, e := a.store.Get("models", str(d, "model_id"))
		if e != nil {
			return Resource{}, e
		}
		prices, _ := a.store.List("prices")
		if isChannelReferenceModel(targetModel, buildChannelOnlyModelSet(prices)) {
			return Resource{}, bad("标准模型关联只能指向原厂官方模型，不可指向集合商或渠道参考条目")
		}
	}
	if typ == "catalog_upsert" {
		kind := str(d, "kind")
		if !catalogKinds[kind] {
			return Resource{}, bad("确认单目标不属于本地目录资源")
		}
		if e := a.validate(kind, str(d, "resource_id"), object(d, "data")); e != nil {
			return Resource{}, e
		}
	}
	// AI confidence never bypasses validation. Only exact mapping proposals can auto-apply locally.
	auto := len(reason) == 0
	policy, _ := a.store.Get("settings", "policy")
	auto = auto && boolean(policy.Data, "auto_apply")
	if e := a.automaticEligibility(d, policy.Data); e != nil {
		auto = false
		reason = append(reason, e.Error())
	}
	if str(d, "confidence") != "high" {
		auto = false
		reason = append(reason, "置信度非高（high），需人工确认")
	}
	if typ == "catalog_upsert" {
		reason = append(reason, "目录价格补充需人工核验")
	}
	d["review_reasons"] = reason
	rv, e := a.store.Put("reviews", newID(), d, 0)
	if e != nil {
		return rv, e
	}
	if auto {
		rv.Data["status"] = "applying"
		rv, e = a.store.Put(rv.Kind, rv.ID, rv.Data, rv.Version)
		if e != nil {
			return rv, e
		}
		result, ae := a.applyProposal(d, false)
		if ae == nil {
			rv.Data["status"] = "auto_applied"
			if typ == "remote_change" {
				rv.Data["status"] = "auto_queued"
			}
			rv.Data["result"] = result
			rv, e = a.store.Put(rv.Kind, rv.ID, rv.Data, rv.Version)
		} else {
			rv.Data["status"] = "pending"
			rv.Data["review_reasons"] = append(reason, ae.Error())
			rv, e = a.store.Put(rv.Kind, rv.ID, rv.Data, rv.Version)
		}
	}
	return rv, e
}
func (a *App) applyProposal(d Object, human bool) (any, error) {
	switch str(d, "type") {
	case "catalog_upsert":
		kind, id, data := str(d, "kind"), str(d, "resource_id"), object(d, "data")
		if id == "" {
			id = newID()
		}
		old, e := a.store.Get(kind, id)
		if e == nil {
			if boolean(old.Data, "locked") {
				return nil, &APIError{423, "locked", "目标资源已锁定", nil}
			}
			if old.Version != integer(d, "expected_version") {
				return nil, ErrConflict
			}
		}
		data["origin"] = "local"
		data["evidence_ids"] = d["evidence_ids"]
		data["reviewed_by_human"] = human
		if e = a.validate(kind, id, data); e != nil {
			return nil, e
		}
		return a.store.Put(kind, id, data, old.Version)
	case "mapping":
		offer, e := a.store.Get("offerings", str(d, "offering_id"))
		if e != nil {
			return nil, e
		}
		if offer.Version != integer(d, "expected_version") {
			return nil, ErrConflict
		}
		if boolean(offer.Data, "locked") {
			return nil, &APIError{423, "locked", "该渠道模型关联已锁定", nil}
		}
		model, e := a.store.Get("models", str(d, "model_id"))
		if e != nil {
			return nil, e
		}
		if !human {
			if str(offer.Data, "upstream_model") != str(model.Data, "official_id") || str(model.Data, "identity_status") == "provider_id_only" {
				return nil, bad("自动关联要求渠道上游模型标识与官方标准模型标识完全一致")
			}
		}
		offer.Data["model_id"] = model.ID
		offer.Data["status"] = "mapped"
		offer.Data["mapping_origin"] = "review"
		return a.store.Put(offer.Kind, offer.ID, offer.Data, offer.Version)
	case "remote_change":
		if !human {
			policy, e := a.store.Get("settings", "policy")
			if e != nil {
				return nil, e
			}
			if !boolean(policy.Data, "auto_apply") {
				return nil, bad("当前未启用自动应用策略")
			}
			if e = a.automaticEligibility(d, policy.Data); e != nil {
				return nil, e
			}
		}
		c, e := a.store.Get("changes", str(d, "change_id"))
		if e != nil {
			return nil, e
		}
		if c.Version != integer(d, "expected_version") {
			return nil, ErrConflict
		}
		return a.startJob("apply_change", Object{"change_id": c.ID})
	}
	return nil, bad("不支持的确认单类型")
}
