package app

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"
)

var writableOptions = map[string]bool{"ModelRatio": true, "CompletionRatio": true, "CacheRatio": true, "CreateCacheRatio": true, "ModelPrice": true}

func (a *App) changeRoute(r *http.Request, p []string) (any, error) {
	if len(p) == 1 && r.Method == "GET" {
		return a.store.List("changes")
	}
	if len(p) == 2 && r.Method == "GET" {
		return a.store.Get("changes", p[1])
	}
	if r.Method != "POST" {
		return nil, bad("仅支持 POST 请求")
	}
	var d Object
	if e := decode(r, &d); e != nil {
		return nil, e
	}
	if len(p) == 2 && p[1] == "preview" {
		return a.previewChange(r.Context(), d)
	}
	if len(p) != 3 {
		return nil, ErrNotFound
	}
	c, e := a.store.Get("changes", p[1])
	if e != nil {
		return nil, e
	}
	v, e := expected(r)
	if e != nil {
		return nil, e
	}
	if v != c.Version {
		return nil, ErrConflict
	}
	switch p[2] {
	case "apply":
		return a.startJob("apply_change", Object{"change_id": c.ID, "idempotency_key": str(d, "idempotency_key")})
	case "rollback":
		return a.startJob("rollback_change", Object{"change_id": c.ID, "idempotency_key": str(d, "idempotency_key")})
	case "reconcile":
		return a.reconcileChange(r.Context(), c)
	}
	return nil, ErrNotFound
}
func (a *App) previewChange(ctx context.Context, d Object) (Resource, error) {
	id := str(d, "instance_id")
	inst, e := a.store.Get("instances", id)
	if e != nil {
		return Resource{}, e
	}
	rawOps := array(d, "operations")
	if len(rawOps) == 0 || len(rawOps) > 500 {
		return Resource{}, bad("单次预览需包含 1 至 500 项变更操作")
	}
	ops := []Object{}
	allCAS := true
	seen := map[string]bool{}
	for _, v := range rawOps {
		m, ok := v.(map[string]any)
		if !ok {
			return Resource{}, bad("变更操作项格式无效")
		}
		op := clone(Object(m))
		target := str(op, "target")
		if target != "option" && target != "channel_mapping" && target != "model_pricing" && target != "channel_models" {
			return Resource{}, bad("变更目标必须为 option、channel_mapping、channel_models 或 model_pricing")
		}
		if target != "model_pricing" && !boolean(inst.Data, "allow_legacy_writes") {
			return Resource{}, &APIError{422, "write_adapter_disabled", "当前站点未开启渠道映射与传统倍率写回开关（allow_legacy_writes），请在站点设置中开启后再预览", nil}
		}
		if target != "model_pricing" {
			allCAS = false
		}
		model := str(op, "model")
		if model == "" {
			return Resource{}, bad("变更操作缺少模型名称")
		}
		if target == "model_pricing" {
			pricing := object(op, "value")
			if len(pricing) == 0 {
				return Resource{}, bad("model_pricing 变更值不能为空")
			}
			for key, value := range pricing {
				if writableOptions[key] || key == "AudioRatio" || key == "AudioCompletionRatio" || key == "ImageRatio" {
					n, ne := decimal(value)
					if ne != nil || n.Sign() < 0 {
						return Resource{}, bad("计费数值必须为非负十进制数")
					}
					pricing[key] = json.Number(amount(n))
				}
			}
			op["value"] = pricing
			if _, e = a.remote(ctx, id, "POST", "/api/option/model_pricing/preview", Object{"model_name": model, "pricing": pricing}); e != nil {
				return Resource{}, e
			}
		} else if target == "option" {
			if !writableOptions[str(op, "key")] {
				return Resource{}, bad("不支持修改该系统配置项")
			}
			n, e := decimal(op["value"])
			if e != nil || n.Sign() < 0 {
				return Resource{}, bad("计费倍率必须为非负十进制数")
			}
		} else {
			if _, e := strconv.Atoi(fmt.Sprint(op["channel_id"])); e != nil {
				return Resource{}, bad("渠道 ID 必须为数字")
			}
			if target == "channel_mapping" && str(op, "value") == "" {
				return Resource{}, bad("上游模型映射名称不能为空")
			}
			if target == "channel_models" {
				if _, ok := op["value"].(bool); !ok {
					return Resource{}, bad("渠道模型开关值必须为布尔类型")
				}
			}
		}
		key := target + ":" + fmt.Sprint(op["channel_id"]) + ":" + str(op, "key") + ":" + model
		if seen[key] {
			return Resource{}, bad("存在重复的变更操作项")
		}
		seen[key] = true
		before, exists, e := a.readField(ctx, id, op)
		if e != nil {
			return Resource{}, e
		}
		op["before"], op["before_exists"], op["status"] = before, exists, "pending"
		op["before_hash"] = hash(Object{"exists": exists, "value": before})
		ops = append(ops, op)
		if target == "channel_mapping" {
			_, specified := op["ensure_listed"]
			if !specified || boolean(op, "ensure_listed") {
				listOp := Object{"target": "channel_models", "channel_id": op["channel_id"], "model": model, "value": true, "status": "pending"}
				old, exists, e := a.readField(ctx, id, listOp)
				if e != nil {
					return Resource{}, e
				}
				if old != true {
					listOp["before"], listOp["before_exists"] = old, exists
					ops = append(ops, listOp)
				}
			}
		}
	}
	data := Object{"instance_id": id, "operations": ops, "status": "previewed", "created_at": now(), "atomic_remote_cas": false, "adapter": "legacy-field-merge-readback", "warnings": []string{"渠道与传统配置写回采用逐项读取校验与回读确认，执行期间请避免在站点后台并发修改同一渠道或倍率。", "若修改了对外模型服务名，调用方需使用新名称请求该渠道模型。"}, "price_id": d["price_id"], "price_version": d["price_version"]}
	data["remote_field_cas"] = allCAS
	data["dependencies"] = d["dependencies"]
	data["sales_plan"] = d["sales_plan"]
	data["site_mapping"] = d["site_mapping"]
	data["sales_rules"] = d["sales_rules"]
	data["atomic_remote_cas"] = allCAS
	data["instance_version"] = inst.Version
	data["instance_base_url"] = inst.Data["base_url"]
	data["atomic_remote_transaction"] = false
	if allCAS {
		data["adapter"] = "model-pricing-expected-version"
		data["warnings"] = []string{"每项模型定价更新均受远端版本号（expected_version）并发保护，多项更新按顺序逐项校验并回读确认。"}
	}
	if e = a.checkPriceVersion(data); e != nil {
		return Resource{}, e
	}
	return a.store.Put("changes", newID(), data, 0)
}
func (a *App) checkPriceVersion(d Object) error {
	for key, version := range object(d, "dependencies") {
		parts := strings.SplitN(key, "/", 2)
		if len(parts) != 2 {
			return bad("变更依赖项格式无效")
		}
		r, e := a.store.Get(parts[0], parts[1])
		if e != nil {
			return e
		}
		if fmt.Sprint(r.Version) != fmt.Sprint(version) {
			return ErrConflict
		}
	}
	if id := str(d, "price_id"); id != "" {
		r, e := a.store.Get("prices", id)
		if e != nil {
			return e
		}
		if r.Version != integer(d, "price_version") {
			return ErrConflict
		}
		if boolean(r.Data, "locked") {
			return &APIError{423, "locked", "关联的价格记录已锁定", nil}
		}
	}
	return nil
}
func (a *App) optionMap(ctx context.Context, id, key string) (Object, error) {
	v, e := a.remote(ctx, id, "GET", "/api/option/", nil)
	if e != nil {
		return nil, e
	}
	items, ok := v.([]any)
	if !ok {
		return nil, bad("远端 New API 配置列表响应格式无效")
	}
	for _, item := range items {
		m, ok := item.(map[string]any)
		if !ok {
			continue
		}
		if fmt.Sprint(m["key"]) == key {
			var result Object
			raw, _ := m["value"].(string)
			if raw == "" {
				return Object{}, nil
			}
			dec := json.NewDecoder(strings.NewReader(raw))
			dec.UseNumber()
			if e = dec.Decode(&result); e != nil {
				return nil, e
			}
			return result, nil
		}
	}
	return Object{}, nil
}
func (a *App) readField(ctx context.Context, id string, op Object) (any, bool, error) {
	if str(op, "target") == "model_pricing" {
		entry, e := a.pricingEntry(ctx, id, str(op, "model"))
		if e != nil {
			return nil, false, e
		}
		return object(entry, "configured"), true, nil
	}
	var fields Object
	var e error
	if str(op, "target") == "option" {
		fields, e = a.optionMap(ctx, id, str(op, "key"))
	} else {
		v, re := a.remote(ctx, id, "GET", "/api/channel/"+fmt.Sprint(op["channel_id"]), nil)
		e = re
		if e == nil {
			m, ok := v.(map[string]any)
			if !ok {
				return nil, false, bad("远端渠道响应格式无效")
			}
			if str(op, "target") == "channel_models" {
				for _, name := range strings.Split(fmt.Sprint(m["models"]), ",") {
					if strings.TrimSpace(name) == str(op, "model") {
						return true, true, nil
					}
				}
				return false, true, nil
			}
			raw, _ := m["model_mapping"].(string)
			fields = Object{}
			if raw != "" {
				e = json.Unmarshal([]byte(raw), &fields)
			}
		}
	}
	if e != nil {
		return nil, false, e
	}
	value, exists := fields[str(op, "model")]
	return value, exists, nil
}
func equivalent(a, b any) bool {
	if a == nil || b == nil {
		return a == nil && b == nil
	}
	if x, e := decimal(a); e == nil {
		if y, e := decimal(b); e == nil {
			return x.Cmp(y) == 0
		}
	}
	toMap := func(v any) (Object, bool) {
		switch m := v.(type) {
		case Object:
			return m, true
		case map[string]any:
			return Object(m), true
		}
		return nil, false
	}
	if left, ok := toMap(a); ok {
		right, ok := toMap(b)
		if !ok || len(left) != len(right) {
			return false
		}
		for k, v := range left {
			rv, exists := right[k]
			if !exists || !equivalent(v, rv) {
				return false
			}
		}
		return true
	}
	return encoded(a) == encoded(b)
}
func (a *App) writeField(ctx context.Context, id string, op Object, value any, exists bool) error {
	target := str(op, "target")
	model := str(op, "model")
	if target == "model_pricing" {
		entry, e := a.pricingEntry(ctx, id, model)
		if e != nil {
			return e
		}
		want := op["before"]
		if str(op, "direction") == "rollback" {
			want = op["value"]
		}
		if !equivalent(object(entry, "configured"), want) {
			return ErrConflict
		}
		_, e = a.remote(ctx, id, "PATCH", "/api/option/model_pricing", Object{"changes": []Object{{"model_name": model, "expected_version": entry["version"], "pricing": value}}})
		return e
	}
	if target == "option" {
		fields, e := a.optionMap(ctx, id, str(op, "key"))
		if e != nil {
			return e
		}
		if exists {
			n, e := decimal(value)
			if e != nil {
				return e
			}
			fields[model] = json.Number(amount(n))
		} else {
			delete(fields, model)
		}
		_, e = a.remote(ctx, id, "PUT", "/api/option/", Object{"key": op["key"], "value": encoded(fields)})
		return e
	}
	v, e := a.remote(ctx, id, "GET", "/api/channel/"+fmt.Sprint(op["channel_id"]), nil)
	if e != nil {
		return e
	}
	channel, ok := v.(map[string]any)
	if !ok {
		return bad("远端渠道数据无效")
	}
	fields := Object{}
	if raw, _ := channel["model_mapping"].(string); raw != "" {
		if e = json.Unmarshal([]byte(raw), &fields); e != nil {
			return e
		}
	}
	if target != "channel_models" {
		if exists {
			fields[model] = value
		} else {
			delete(fields, model)
		}
		channel["model_mapping"] = encoded(fields)
	}
	if target == "channel_models" {
		names := []string{}
		found := false
		wanted, _ := value.(bool)
		for _, name := range strings.Split(fmt.Sprint(channel["models"]), ",") {
			if strings.TrimSpace(name) == model {
				found = true
				if wanted {
					names = append(names, name)
				}
			} else if name != "" {
				names = append(names, name)
			}
		}
		if wanted && !found {
			names = append(names, model)
		}
		channel["models"] = strings.Join(names, ",")
	}
	delete(channel, "key")
	delete(channel, "secret")
	delete(channel, "status")
	_, e = a.remote(ctx, id, "PUT", "/api/channel/", channel)
	return e
}
func (a *App) applyChange(ctx context.Context, job, id string, rollback bool) (any, error) {
	c, e := a.store.Get("changes", id)
	if e != nil {
		return nil, e
	}
	state := str(c.Data, "status")
	instResource, ie := a.store.Get("instances", str(c.Data, "instance_id"))
	if ie != nil {
		return nil, ie
	}
	if str(c.Data, "instance_base_url") != str(instResource.Data, "base_url") {
		return nil, ErrConflict
	}
	if !rollback && integer(c.Data, "instance_version") != instResource.Version {
		return nil, ErrConflict
	}
	if state == "applying" || state == "rolling_back" || state == "uncertain" {
		return nil, &APIError{409, "reconcile_required", "前一次远端写回状态尚未确认，请先执行状态对账后再重试", nil}
	}
	if !rollback && state == "applied" {
		return c, nil
	}
	if !rollback {
		if e = a.checkPriceVersion(c.Data); e != nil {
			return nil, e
		}
	}
	if rollback && state != "applied" && state != "partial" {
		return nil, bad("仅支持回滚已应用或部分应用的写回记录")
	}
	ops := array(c.Data, "operations")
	inst := str(c.Data, "instance_id")
	c.Data["status"] = "applying"
	if rollback {
		c.Data["status"] = "rolling_back"
	}
	c, e = a.store.Put(c.Kind, c.ID, c.Data, c.Version)
	if e != nil {
		return nil, e
	}
	done := 0
	for i := 0; i < len(ops); i++ {
		idx := i
		if rollback {
			idx = len(ops) - 1 - i
		}
		op := Object(ops[idx].(map[string]any))
		if rollback && str(op, "status") != "applied" {
			continue
		}
		if !rollback && str(op, "status") == "applied" {
			continue
		}
		if ctx.Err() != nil {
			c.Data["status"] = "partial"
			_, _ = a.store.Put(c.Kind, c.ID, c.Data, c.Version)
			return nil, ctx.Err()
		}
		before, exists, re := a.readField(ctx, inst, op)
		want, wantExists := op["before"], boolean(op, "before_exists")
		dest, destExists := op["value"], true
		if rollback {
			want, wantExists = op["value"], true
			dest, destExists = op["before"], boolean(op, "before_exists")
		}
		if re != nil || exists != wantExists || !equivalent(before, want) {
			c.Data["status"] = "partial"
			_, _ = a.store.Put(c.Kind, c.ID, c.Data, c.Version)
			if re != nil {
				return nil, re
			}
			return nil, ErrConflict
		}
		op["status"] = "in_flight"
		op["direction"] = "apply"
		if rollback {
			op["direction"] = "rollback"
		}
		c.Data["operations"] = ops
		c, e = a.store.Put(c.Kind, c.ID, c.Data, c.Version)
		if e != nil {
			return nil, e
		}
		_, _ = a.store.Event(job, "change.write.started", Object{"index": idx, "operation": op})
		writeErr := a.writeField(ctx, inst, op, dest, destExists)
		readCtx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		actual, actualExists, readErr := a.readField(readCtx, inst, op)
		cancel()
		if readErr != nil {
			op["status"] = "uncertain"
			c.Data["status"] = "uncertain"
			op["error"] = readErr.Error()
			c.Data["operations"] = ops
			_, _ = a.store.Put(c.Kind, c.ID, c.Data, c.Version)
			return nil, &APIError{502, "remote_write_uncertain", "远端写回响应或回读校验未完成，请先执行状态对账后再重试", nil}
		}
		if actualExists != destExists || !equivalent(actual, dest) {
			op["status"] = "conflict"
			c.Data["status"] = "partial"
			c.Data["operations"] = ops
			_, _ = a.store.Put(c.Kind, c.ID, c.Data, c.Version)
			if writeErr != nil {
				return nil, writeErr
			}
			return nil, &APIError{502, "readback_mismatch", "远端写回后的回读值与目标值不一致", nil}
		}
		op["status"] = "applied"
		if rollback {
			op["status"] = "rolled_back"
		}
		op["readback_at"] = now()
		done++
		c.Data["operations"] = ops
		c, e = a.store.Put(c.Kind, c.ID, c.Data, c.Version)
		if e != nil {
			return nil, e
		}
		_, _ = a.store.Event(job, "change.write.verified", Object{"index": idx, "status": op["status"], "response_lost_but_readback_confirmed": writeErr != nil})
	}
	c.Data["status"] = "applied"
	if rollback {
		c.Data["status"] = "rolled_back"
	}
	c.Data["completed_at"] = now()
	c, e = a.store.Put(c.Kind, c.ID, c.Data, c.Version)
	if e == nil {
		a.syncAgentConfigsForChange(job, c, rollback)
	}
	return Object{"change": c, "verified_steps": done}, e
}

func (a *App) syncAgentConfigsForChange(job string, c Resource, rollback bool) {
	inst := str(c.Data, "instance_id")
	if inst == "" {
		return
	}
	type routeRename struct {
		channelID string
		from      string
		to        string
	}
	var renames []routeRename
	seen := map[string]bool{}
	addRename := func(cid, from, to string) {
		cid = strings.TrimSpace(cid)
		from = strings.TrimSpace(from)
		to = strings.TrimSpace(to)
		if cid == "" || from == "" || to == "" || from == to {
			return
		}
		key := cid + "\x00" + from
		if seen[key] {
			return
		}
		seen[key] = true
		renames = append(renames, routeRename{channelID: cid, from: from, to: to})
	}

	planRows := append(array(object(c.Data, "site_mapping"), "rows"), array(object(c.Data, "sales_plan"), "rows")...)
	for _, raw := range planRows {
		m, ok := raw.(map[string]any)
		if !ok {
			continue
		}
		row := Object(m)
		if st := str(row, "status"); st != "" && st != "ready" {
			continue
		}
		cid := fmt.Sprint(row["channel_id"])
		orig := str(row, "downstream_model")
		alias := str(row, "alias")
		if rollback {
			addRename(cid, alias, orig)
		} else {
			addRename(cid, orig, alias)
		}
	}

	if len(renames) == 0 {
		removedByCh := map[string][]string{}
		addedByCh := map[string][]string{}
		for _, raw := range array(c.Data, "operations") {
			m, ok := raw.(map[string]any)
			if !ok {
				continue
			}
			op := Object(m)
			cid := fmt.Sprint(op["channel_id"])
			model := strings.TrimSpace(str(op, "model"))
			if cid == "" || model == "" {
				continue
			}
			if str(op, "target") == "channel_models" {
				if val, ok := op["value"].(bool); ok {
					if !val {
						removedByCh[cid] = append(removedByCh[cid], model)
					} else if op["before"] != true {
						addedByCh[cid] = append(addedByCh[cid], model)
					}
				}
			}
		}
		for cid, removed := range removedByCh {
			added := addedByCh[cid]
			if len(removed) == 1 && len(added) == 1 {
				if rollback {
					addRename(cid, added[0], removed[0])
				} else {
					addRename(cid, removed[0], added[0])
				}
			}
		}
	}

	if len(renames) == 0 {
		return
	}
	configs, err := a.store.List("agent-configs")
	if err != nil || len(configs) == 0 {
		return
	}
	for _, cfg := range configs {
		if str(cfg.Data, "instance_id") != inst {
			continue
		}
		cid := fmt.Sprint(cfg.Data["channel_id"])
		curModel := strings.TrimSpace(str(cfg.Data, "model"))
		for _, rn := range renames {
			if rn.channelID != cid || rn.from != curModel {
				continue
			}
			nextData := clone(cfg.Data)
			nextData["model"] = rn.to
			curName := strings.TrimSpace(str(nextData, "name"))
			switch {
			case curName == rn.from:
				nextData["name"] = rn.to
			case strings.HasSuffix(curName, " · "+rn.from):
				nextData["name"] = strings.TrimSuffix(curName, rn.from) + rn.to
			case strings.HasSuffix(curName, "·"+rn.from):
				nextData["name"] = strings.TrimSuffix(curName, rn.from) + rn.to
			}
			if _, putErr := a.store.Put("agent-configs", cfg.ID, nextData, cfg.Version); putErr == nil && job != "" {
				_, _ = a.store.Event(job, "agent_config.migrated", Object{
					"config_id":  cfg.ID,
					"channel_id": cid,
					"from":       rn.from,
					"to":         rn.to,
				})
			}
			break
		}
	}
}
func (a *App) reconcileChange(ctx context.Context, c Resource) (any, error) {
	jobs, e := a.store.List("jobs")
	if e != nil {
		return nil, e
	}
	for _, j := range jobs {
		if str(object(j.Data, "input"), "change_id") == c.ID {
			status := str(j.Data, "status")
			if status == "running" || status == "queued" || status == "cancelling" {
				return nil, &APIError{409, "job_active", "写回任务仍在运行中，请等待其停止后再执行对账", nil}
			}
		}
	}
	inst, e := a.store.Get("instances", str(c.Data, "instance_id"))
	if e != nil {
		return nil, e
	}
	if str(inst.Data, "base_url") != str(c.Data, "instance_base_url") {
		return nil, ErrConflict
	}
	ops := array(c.Data, "operations")
	unknown := false
	for _, v := range ops {
		op := Object(v.(map[string]any))
		if s := str(op, "status"); s != "in_flight" && s != "uncertain" {
			continue
		}
		actual, exists, e := a.readField(ctx, str(c.Data, "instance_id"), op)
		if e != nil {
			return nil, e
		}
		dest, destExists := op["value"], true
		if str(op, "direction") == "rollback" {
			dest, destExists = op["before"], boolean(op, "before_exists")
		}
		if exists == destExists && equivalent(actual, dest) {
			op["status"] = "applied"
			if str(op, "direction") == "rollback" {
				op["status"] = "rolled_back"
			}
		} else if exists == boolean(op, "before_exists") && equivalent(actual, op["before"]) {
			op["status"] = "pending"
		} else {
			op["status"] = "conflict"
			unknown = true
		}
	}
	c.Data["operations"] = ops
	c.Data["status"] = "partial"
	if unknown {
		c.Data["status"] = "conflict"
	}
	return a.store.Put(c.Kind, c.ID, c.Data, c.Version)
}
