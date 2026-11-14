package app

func OpenAPI() Object { return openAPI() }
func openAPI() Object {
	stringField := Object{"type": "string"}
	free := Object{"type": "object", "additionalProperties": true}
	ref := func(name string) Object { return Object{"$ref": "#/components/schemas/" + name} }
	schemas := Object{
		"Error":          Object{"type": "object", "required": []string{"error"}, "properties": Object{"error": Object{"type": "object", "required": []string{"code", "message"}, "properties": Object{"code": stringField, "message": stringField, "details": Object{}}}}},
		"Resource":       Object{"type": "object", "required": []string{"id", "kind", "version", "updated_at", "data"}, "properties": Object{"id": stringField, "kind": stringField, "version": Object{"type": "integer", "minimum": 1}, "updated_at": Object{"type": "string", "format": "date-time"}, "data": free}},
		"Page":           Object{"type": "object", "properties": Object{"items": Object{"type": "array", "items": ref("Resource")}, "total": Object{"type": "integer"}, "offset": Object{"type": "integer"}, "limit": Object{"type": "integer"}}},
		"Event":          Object{"type": "object", "required": []string{"sequence", "job_id", "type", "time", "data"}, "properties": Object{"sequence": Object{"type": "integer"}, "job_id": stringField, "type": stringField, "time": Object{"type": "string", "format": "date-time"}, "data": free}},
		"Instance":       Object{"type": "object", "required": []string{"base_url"}, "properties": Object{"name": stringField, "base_url": Object{"type": "string", "format": "uri"}, "user_id": Object{"type": "integer"}, "admin_token": Object{"type": "string", "writeOnly": true}, "inference_token": Object{"type": "string", "writeOnly": true}, "allow_legacy_writes": Object{"type": "boolean", "default": false}}},
		"Model":          Object{"type": "object", "required": []string{"official_id", "publisher_id"}, "properties": Object{"official_id": stringField, "publisher_id": stringField, "display_name": stringField, "source_id": stringField, "identity_status": Object{"type": "string", "enum": []string{"verified", "provider_id_only", "pending"}}, "locked": Object{"type": "boolean"}, "evidence_ids": Object{"type": "array", "items": stringField}}},
		"PriceComponent": Object{"type": "object", "required": []string{"dimension", "amount", "unit", "unit_size"}, "properties": Object{"dimension": stringField, "amount": Object{"type": "string", "example": "2.50"}, "unit": stringField, "unit_size": Object{"type": "string", "example": "1000000"}, "schedule_exempt": Object{"type": "boolean"}}},
		"Price":          Object{"type": "object", "required": []string{"model_id", "provider_id", "currency", "basis", "components"}, "properties": Object{"model_id": stringField, "provider_id": stringField, "currency": stringField, "basis": Object{"type": "string", "enum": []string{"official", "channel", "retail"}}, "components": Object{"type": "array", "items": ref("PriceComponent")}, "conditions": free, "schedule": free, "locked": Object{"type": "boolean"}}},
		"AgentConfig":    Object{"type": "object", "required": []string{"instance_id", "channel_id", "model"}, "properties": Object{"instance_id": stringField, "channel_id": stringField, "model": stringField, "context_window": Object{"type": "integer"}, "max_tokens": Object{"type": "integer"}}},
		"JobInput":       Object{"type": "object", "required": []string{"type", "input"}, "properties": Object{"type": Object{"type": "string", "enum": []string{"agent", "refresh_source", "sync_channels", "apply_change", "rollback_change"}}, "input": free}},
		"Quote":          Object{"type": "object", "required": []string{"usage"}, "properties": Object{"price_id": stringField, "price": ref("Price"), "usage": Object{"type": "object", "additionalProperties": Object{"type": "string"}, "example": Object{"input": "1000000", "output": "500000"}}, "at": Object{"type": "string", "format": "date-time"}, "input_includes_cache": Object{"type": "boolean"}, "region": stringField, "context_tokens": Object{"type": "integer"}, "markup_multiplier": stringField, "group_multiplier": stringField, "fx_rate": stringField, "target_currency": stringField}},
	}
	paths := Object{}
	parameter := func(name, in string, required bool) Object {
		return Object{"name": name, "in": in, "required": required, "schema": stringField}
	}
	add := func(path, method, summary string, body any, result any, version bool) {
		responses := Object{"200": Object{"description": "成功", "content": Object{"application/json": Object{"schema": result}}}}
		for _, code := range []string{"400", "401", "403", "404", "409", "422", "423", "428", "429", "502", "503"} {
			responses[code] = Object{"description": "参见 Error.code 和 details；不得把失败当作完成", "content": Object{"application/json": Object{"schema": ref("Error")}}}
		}
		if method == "post" {
			responses["201"] = responses["200"]
			responses["202"] = responses["200"]
		}
		op := Object{"summary": summary, "operationId": method + "_" + path, "responses": responses}
		parameters := []Object{}
		for _, name := range []string{"id", "channel_id"} {
			if contains(path, "{"+name+"}") {
				parameters = append(parameters, parameter(name, "path", true))
			}
		}
		if version {
			parameters = append(parameters, parameter("If-Match", "header", true))
		}
		if len(parameters) > 0 {
			op["parameters"] = parameters
		}
		if body != nil {
			op["requestBody"] = Object{"required": true, "content": Object{"application/json": Object{"schema": body}}}
		}
		pathItem, _ := paths[path].(Object)
		if pathItem == nil {
			pathItem = Object{}
		}
		pathItem[method] = op
		paths[path] = pathItem
	}
	for _, kind := range []string{"instances", "sources", "models", "offerings", "prices", "mappings", "agent-configs", "schedules", "calendars", "decisions", "settings"} {
		schema := any(free)
		switch kind {
		case "instances":
			schema = ref("Instance")
		case "models":
			schema = ref("Model")
		case "prices":
			schema = ref("Price")
		case "agent-configs":
			schema = ref("AgentConfig")
		}
		base := "/api/v1/" + kind
		add(base, "get", "分页读取 "+kind, nil, ref("Page"), false)
		op := paths[base].(Object)["get"].(Object)
		params := []Object{}
		for _, name := range []string{"q", "offset", "limit", "instance_id", "source_id", "model_id", "channel_id", "status", "provider_id"} {
			params = append(params, parameter(name, "query", false))
		}
		op["parameters"] = params
		add(base, "post", "新增本地 "+kind, schema, ref("Resource"), false)
		add(base+"/{id}", "get", "读取 "+kind, nil, ref("Resource"), false)
		add(base+"/{id}", "put", "完整替换本地 data；省略的实例密钥保留", schema, ref("Resource"), true)
		add(base+"/{id}", "delete", "删除本地记录", nil, free, true)
		add(base+"/{id}/history", "get", "历史版本", nil, Object{"type": "array", "items": ref("Resource")}, false)
	}
	for _, row := range [][]string{{"instances", "probe"}, {"instances", "sync"}, {"instances", "inference-token"}, {"sources", "refresh"}, {"sources", "discover"}, {"agent-configs", "test"}} {
		add("/api/v1/"+row[0]+"/{id}/"+row[1], "post", row[0]+" "+row[1], free, free, false)
	}
	add("/api/v1/sources/{id}/fetch-history", "get", "读取价格源每次抓取历史记录", nil, free, false)
	add("/api/v1/instances/{id}/site-pricing", "get", "读取当前站点模型的远端定价配置快照", nil, free, false)
	add("/api/v1/instances/{id}/channels/{channel_id}/models", "post", "读取渠道配置中的模型和映射", free, free, false)
	add("/api/v1/instances/{id}/channels/{channel_id}/upstream-models", "post", "调用 New API 扫描该渠道上游并保存本地发现项", free, free, false)
	add("/api/v1/channels", "get", "同步后的本地渠道清单", nil, ref("Page"), false)
	for _, action := range []string{"export", "groups", "baseline"} {
		add("/api/v1/catalog/"+action, "get", "目录 "+action, nil, free, false)
	}
	for _, action := range []string{"import", "pull-baseline", "reset", "match", "merge", "split"} {
		add("/api/v1/catalog/"+action, "post", "本地目录 "+action, free, free, false)
	}
	add("/api/v1/pricing/quote", "post", "按精确小数、时区和日历试算", ref("Quote"), free, false)
	add("/api/v1/pricing/new-api-config", "post", "编译普通 token 价到 New API 旧倍率", free, free, false)
	add("/api/v1/pricing/exchange-rate", "get", "读取当前 USD/CNY 折算汇率与来源", nil, free, false)
	add("/api/v1/pricing/exchange-rate", "put", "手动保存 USD/CNY 折算汇率", free, free, false)
	add("/api/v1/pricing/exchange-rate/refresh", "post", "从公开汇率源同步最新 USD/CNY 汇率", free, free, false)
	add("/api/v1/pricing/sales-plan", "post", "计算默认/渠道/模型定价策略与独立别名，不写远端", free, free, false)
	add("/api/v1/catalog/site-mapping-preview", "post", "从当前站点已配置模型创建渠道映射写回预览", free, ref("Resource"), false)
	add("/api/v1/pricing/sales-preview", "post", "根据定价策略创建带版本保护的远端变更预览", free, ref("Resource"), false)
	add("/api/v1/changes", "get", "变更清单", nil, Object{"type": "array", "items": ref("Resource")}, false)
	add("/api/v1/changes/{id}", "get", "变更及执行检查点", nil, ref("Resource"), false)
	add("/api/v1/changes/preview", "post", "读取远端并生成写回预览", free, ref("Resource"), false)
	for _, action := range []string{"apply", "rollback", "reconcile"} {
		add("/api/v1/changes/{id}/"+action, "post", "变更 "+action, free, free, true)
	}
	add("/api/v1/reviews", "get", "待确认及已决提案", nil, Object{"type": "array", "items": ref("Resource")}, false)
	add("/api/v1/reviews", "post", "创建本地提案", free, ref("Resource"), false)
	add("/api/v1/reviews/{id}", "get", "读取提案", nil, ref("Resource"), false)
	for _, action := range []string{"approve", "reject"} {
		add("/api/v1/reviews/{id}/"+action, "post", "处理提案 "+action, free, ref("Resource"), true)
	}
	add("/api/v1/jobs", "get", "任务清单（数组）", nil, Object{"type": "array", "items": ref("Resource")}, false)
	add("/api/v1/jobs", "post", "启动持久化后台任务", ref("JobInput"), ref("Resource"), false)
	add("/api/v1/jobs/{id}", "get", "任务状态", nil, ref("Resource"), false)
	for _, action := range []string{"cancel", "resume", "messages"} {
		add("/api/v1/jobs/{id}/"+action, "post", "任务 "+action, free, free, false)
	}
	add("/api/v1/jobs/{id}/events", "get", "SSE 事件；Last-Event-ID 或 after 重放；format=json 返回事件页", nil, free, false)
	eventOp := paths["/api/v1/jobs/{id}/events"].(Object)["get"].(Object)
	eventOp["parameters"] = []Object{parameter("id", "path", true), parameter("Last-Event-ID", "header", false), parameter("after", "query", false), parameter("format", "query", false)}
	eventOp["responses"].(Object)["200"] = Object{"description": "持久化 sequence；不因一次 agent_end 判为完成", "content": Object{"text/event-stream": Object{"schema": Object{"type": "string"}}, "application/json": Object{"schema": free}}}
	add("/api/v1/evidence/{id}", "get", "抓取原文、SHA256、URL和时间", nil, free, false)
	add("/api/v1/runtime", "get", "Pi配置及后端能力", nil, free, false)
	add("/api/v1/auth/me", "get", "读取当前网页管理员登录状态与初始化状态", nil, free, false)
	add("/api/v1/auth/setup", "post", "首次初始化网页管理员账号密码", free, free, false)
	add("/api/v1/auth/login", "post", "网页管理员账号密码登录", free, free, false)
	add("/api/v1/auth/logout", "post", "退出网页管理员会话", free, free, false)
	add("/api/v1/auth/password", "post", "修改网页管理员密码", free, free, false)
	return Object{"openapi": "3.1.0", "info": Object{"title": "new-api-pricemap API", "version": "0.1.0", "description": "PriceMap HTTP API"}, "servers": []Object{{"url": "http://127.0.0.1:8787"}}, "security": []Object{{"bearerAuth": []string{}}}, "paths": paths, "components": Object{"schemas": schemas, "securitySchemes": Object{"bearerAuth": Object{"type": "http", "scheme": "bearer", "description": "仅当服务设置 MANAGER_API_TOKEN 时需要"}}}}
}
func contains(s, part string) bool {
	for i := 0; i+len(part) <= len(s); i++ {
		if s[i:i+len(part)] == part {
			return true
		}
	}
	return false
}
