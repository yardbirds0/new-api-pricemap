package app

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
)

func TestConcurrentBridgeToolCallsNoConflict(t *testing.T) {
	a := testApp(t)
	put(t, a, "jobs", "agent-job", Object{"type": "agent", "status": "running"})
	token := "bridge-token-123"
	a.mu.Lock()
	a.bridges[token] = "agent-job"
	a.mu.Unlock()

	put(t, a, "models", "m1", Object{"official_id": "gpt-5.4", "publisher_id": "openai", "source_id": "openai", "evidence_ids": []string{"e1", "e2"}})
	put(t, a, "sources", "minimax-cn", Object{"name": "MiniMax", "publisher_id": "minimax", "enabled": true, "collector_implemented": false, "latest_evidence": []Object{{"id": "huge"}}})

	var wg sync.WaitGroup
	errs := make(chan string, 10)
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			payload := Object{
				"action":  "catalog.list",
				"params":  Object{"kind": "sources"},
				"call_id": fmt.Sprintf("call-%d", idx),
			}
			if idx%2 == 1 {
				payload = Object{
					"action":  "pricing.exchange_rate",
					"params":  Object{},
					"call_id": fmt.Sprintf("call-%d", idx),
				}
			}
			req := httptest.NewRequest("POST", "/api/v1/bridge/agent-job", bytes.NewBufferString(encoded(payload)))
			req.Header.Set("Authorization", "Bearer "+token)
			req.Header.Set("Content-Type", "application/json")
			rec := httptest.NewRecorder()
			a.Handler().ServeHTTP(rec, req)
			if rec.Code != 200 {
				errs <- fmt.Sprintf("call %d got HTTP %d: %s", idx, rec.Code, rec.Body.String())
			}
		}(i)
	}
	wg.Wait()
	close(errs)
	for msg := range errs {
		t.Fatal(msg)
	}

	j, e := a.store.Get("jobs", "agent-job")
	if e != nil || integer(j.Data, "tool_calls") != 8 {
		t.Fatalf("expected tool_calls=8, got %v (err=%v)", j.Data, e)
	}

	// Verify source alias resolution and collector_implemented enrichment
	srcRes, e := a.executeTool(context.Background(), "catalog.read", Object{"kind": "sources", "id": "minimax"})
	if e != nil {
		t.Fatalf("resolveSourceID failed: %v", e)
	}
	srcResource := srcRes.(Resource)
	if srcResource.ID != "minimax-cn" || !boolean(srcResource.Data, "collector_implemented") {
		t.Fatalf("unexpected source metadata: %+v", srcResource)
	}

	// Verify pricing.exchange_rate includes usd_per_cny
	fxRes, e := a.executeTool(context.Background(), "pricing.exchange_rate", Object{})
	if e != nil {
		t.Fatal(e)
	}
	fxObj := fxRes.(Object)
	if str(fxObj, "usd_per_cny") == "" {
		t.Fatalf("expected usd_per_cny in %v", fxObj)
	}
}

func TestMatchOfferingsBareSlugCandidatesOnly(t *testing.T) {
	a := testApp(t)
	put(t, a, "models", "mm", Object{"official_id": "MiniMax-M2.5", "publisher_id": "minimax", "source_id": "minimax-cn"})
	put(t, a, "offerings", "off1", Object{"instance_id": "default", "channel_id": "2", "downstream_model": "minimax-m2.5", "upstream_model": "MiniMaxAI/MiniMax-M2.5", "enabled_in_channel": true, "status": "unmapped"})

	res, e := a.matchOfferings(Object{"instance_id": "default", "apply_exact": true})
	if e != nil {
		t.Fatal(e)
	}
	items := array(res.(Object), "items")
	if len(items) != 1 {
		t.Fatalf("expected 1 offering match entry, got %d", len(items))
	}
	entry := Object(items[0].(map[string]any))
	if str(entry, "status") != "needs_agent" {
		t.Fatalf("expected needs_agent, got %v", entry)
	}
	cands := array(entry, "candidates")
	if len(cands) != 1 {
		t.Fatalf("expected 1 candidate, got %v", cands)
	}
	cand := Object(cands[0].(map[string]any))
	if str(cand, "model_id") != "mm" || boolean(cand, "auto_apply") {
		t.Fatalf("unexpected candidate: %v", cand)
	}
}

func TestAgentRecordsAPIAndSessionHydration(t *testing.T) {
	a := testApp(t)
	_ = a.store.SaveSecret("secret-ref", "sk-topsecretvalue999")
	put(t, a, "instances", "default", Object{"name": "测试网关", "base_url": "http://127.0.0.1:9999", "admin_secret_ref": "secret-ref"})
	put(t, a, "channels", "default:5", Object{"id": 5, "instance_id": "default", "name": "高级自定义", "status": 1, "models": "deepseek-v4.1-flash", "present_remotely": true})
	put(t, a, "agent-configs", "cfg1", Object{"instance_id": "default", "channel_id": "5", "model": "deepseek-v4.1-flash"})
	put(t, a, "reviews", "rv1", Object{"type": "mapping", "status": "pending", "offering_id": "off1", "model_id": "mm"})

	put(t, a, "jobs", "job-1", Object{
		"type":       "agent",
		"status":     "completed",
		"created_at": "2026-11-12T01:00:00.000Z",
		"status_at":  "2026-11-12T01:00:04.200Z",
		"input":      Object{"config_id": "cfg1", "message": "请刷新官方价格并检查映射"},
	})

	_, _ = a.store.db.Exec("INSERT INTO events(job_id,type,time,data) VALUES(?,?,?,?)",
		"job-1", "pi.message_start", "2026-11-12T01:00:00.100Z",
		encoded(Object{"type": "message_start", "message": Object{"role": "assistant", "model": "deepseek-v4.1-flash"}}))
	_, _ = a.store.db.Exec("INSERT INTO events(job_id,type,time,data) VALUES(?,?,?,?)",
		"job-1", "pi.message_update", "2026-11-12T01:00:00.450Z",
		encoded(Object{"type": "message_update", "message": Object{"role": "assistant"}}))
	_, _ = a.store.db.Exec("INSERT INTO events(job_id,type,time,data) VALUES(?,?,?,?)",
		"job-1", "pi.message_end", "2026-11-12T01:00:01.600Z",
		encoded(Object{
			"type": "message_end",
			"message": Object{
				"role":       "assistant",
				"model":      "deepseek-v4.1-flash",
				"stopReason": "toolUse",
				"usage":      Object{"input": 1200, "output": 80, "cacheRead": 400, "cacheWrite": 0, "totalTokens": 1680},
				"content": []Object{
					{"type": "toolCall", "id": "tc-1", "name": "manager", "arguments": Object{"action": "catalog.propose", "params": Object{"type": "mapping", "offering_id": "off1", "model_id": "mm"}}},
				},
			},
		}))
	_, _ = a.store.db.Exec("INSERT INTO events(job_id,type,time,data) VALUES(?,?,?,?)",
		"job-1", "tool.started", "2026-11-12T01:00:01.650Z",
		encoded(Object{"call_id": "tc-1", "name": "catalog.propose", "params": Object{"type": "mapping", "offering_id": "off1"}}))
	_, _ = a.store.db.Exec("INSERT INTO events(job_id,type,time,data) VALUES(?,?,?,?)",
		"job-1", "tool.completed", "2026-11-12T01:00:02.150Z",
		encoded(Object{"call_id": "tc-1", "name": "catalog.propose"}))
	_, _ = a.store.db.Exec("INSERT INTO events(job_id,type,time,data) VALUES(?,?,?,?)",
		"job-1", "pi.tool_execution_end", "2026-11-12T01:00:02.160Z",
		encoded(Object{
			"toolCallId": "tc-1",
			"toolName":   "manager",
			"isError":    false,
			"result":     Object{"content": []Object{{"type": "text", "text": encoded(Object{"result": Object{"kind": "reviews", "id": "rv1", "version": 1, "data": Object{"type": "mapping", "status": "pending", "offering_id": "off1"}}})}}},
		}))
	_, _ = a.store.db.Exec("INSERT INTO events(job_id,type,time,data) VALUES(?,?,?,?)",
		"job-1", "pi.message_start", "2026-11-12T01:00:02.200Z",
		encoded(Object{"type": "message_start", "message": Object{"role": "assistant", "model": "deepseek-v4.1-flash"}}))
	_, _ = a.store.db.Exec("INSERT INTO events(job_id,type,time,data) VALUES(?,?,?,?)",
		"job-1", "pi.message_end", "2026-11-12T01:00:04.100Z",
		encoded(Object{
			"type": "message_end",
			"message": Object{
				"role":       "assistant",
				"model":      "deepseek-v4.1-flash",
				"stopReason": "stop",
				"usage":      Object{"input": 1500, "output": 220, "cacheRead": 1000, "cacheWrite": 0, "totalTokens": 2720},
				"content": []Object{
					{"type": "text", "text": "已完成提案创建，等待确认。"},
				},
			},
		}))

	// 1. List endpoint
	rec := request(t, a, "GET", "/api/v1/agent-records", nil, "")
	if rec.Code != 200 {
		t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
	}
	if strings.Contains(rec.Body.String(), "sk-topsecretvalue999") {
		t.Fatal("secret leaked in agent-records")
	}
	var listBody Object
	_ = json.Unmarshal(rec.Body.Bytes(), &listBody)
	items := array(listBody, "items")
	if len(items) != 2 {
		t.Fatalf("expected 2 AI call records, got %d: %s", len(items), rec.Body.String())
	}
	// Second item (oldest, index 1) is call 1 with TTFT=350ms and Latency=1500ms
	call1 := Object(items[1].(map[string]any))
	if integer(call1, "latency_ms") != 1500 || integer(call1, "ttft_ms") != 350 || integer(call1, "tool_count") != 1 {
		t.Fatalf("unexpected call1 metrics: %v", call1)
	}

	// 2. Detail endpoint
	recDetail := request(t, a, "GET", "/api/v1/agent-records/job-1:1", nil, "")
	if recDetail.Code != 200 {
		t.Fatalf("expected 200 detail, got %d: %s", recDetail.Code, recDetail.Body.String())
	}

	// 3. Session hydration endpoint
	recSession := request(t, a, "GET", "/api/v1/agent-records/session/job-1", nil, "")
	if recSession.Code != 200 {
		t.Fatalf("expected 200 session, got %d: %s", recSession.Code, recSession.Body.String())
	}
	var sessBody Object
	_ = json.Unmarshal(recSession.Body.Bytes(), &sessBody)
	turns := array(sessBody, "turns")
	if len(turns) != 1 {
		t.Fatalf("expected 1 hydrated turn, got %d", len(turns))
	}
	turn0 := Object(turns[0].(map[string]any))
	if str(turn0, "assistant_text") != "已完成提案创建，等待确认。" || len(array(turn0, "artifacts")) != 1 {
		t.Fatalf("unexpected hydrated turn: %v", turn0)
	}
}

func TestRepairSessionFilesHealsOrphanToolUse(t *testing.T) {
	dir := t.TempDir()
	sessionFile := filepath.Join(dir, "2026-11-11_sess1.jsonl")
	orphan := encoded(Object{
		"type":      "message",
		"id":        "msg-a1",
		"parentId":  "msg-u1",
		"timestamp": "2026-11-11T19:06:31.780Z",
		"message": Object{
			"role":       "assistant",
			"stopReason": "toolUse",
			"content": []Object{
				{"type": "toolCall", "id": "call_orphan_1", "name": "manager"},
			},
		},
	})
	if err := os.WriteFile(sessionFile, []byte(orphan+"\n"), 0600); err != nil {
		t.Fatal(err)
	}
	repairSessionFiles(dir)
	raw, err := os.ReadFile(sessionFile)
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSpace(string(raw)), "\n")
	if len(lines) != 2 {
		t.Fatalf("expected 2 lines after healing orphan toolUse, got %d: %s", len(lines), string(raw))
	}
	var healed Object
	if err := json.Unmarshal([]byte(lines[1]), &healed); err != nil {
		t.Fatal(err)
	}
	msg := object(healed, "message")
	if str(healed, "parentId") != "msg-a1" || str(msg, "role") != "toolResult" || str(msg, "toolCallId") != "call_orphan_1" || !boolean(msg, "isError") {
		t.Fatalf("unexpected healed toolResult: %v", healed)
	}
	// Idempotent second call must not append anything else
	repairSessionFiles(dir)
	raw2, _ := os.ReadFile(sessionFile)
	if string(raw2) != string(raw) {
		t.Fatal("repairSessionFiles should be idempotent once healed")
	}
}

func TestCatalogListEnrichesOfferingsAndSkipsMissingChannels(t *testing.T) {
	a := testApp(t)
	put(t, a, "instances", "default", Object{"name": "Main Site", "base_url": "http://127.0.0.1:3000"})
	put(t, a, "channels", "default:2", Object{"id": 2, "instance_id": "default", "name": "硅基流动", "status": 1, "present_remotely": true})
	put(t, a, "channels", "default:8", Object{"id": 8, "instance_id": "default", "name": "已删除渠道", "status": 1, "present_remotely": false})
	put(t, a, "models", "m-ds", Object{"official_id": "deepseek-v3", "publisher_id": "deepseek", "source_id": "deepseek"})
	p := testPrice()
	p["model_id"] = "m-ds"
	p["provider_id"] = "deepseek"
	put(t, a, "prices", "p-ds", p)
	put(t, a, "offerings", "off-active", Object{"instance_id": "default", "channel_id": "2", "downstream_model": "deepseek-v3", "model_id": "m-ds", "enabled_in_channel": true, "status": "mapped"})
	put(t, a, "offerings", "off-ghost", Object{"instance_id": "default", "channel_id": "8", "downstream_model": "deepseek-v3", "model_id": "m-ds", "enabled_in_channel": true, "locked": true, "status": "mapped"})

	res, err := a.executeTool(context.Background(), "catalog.list", Object{"kind": "offerings", "configured_only": true})
	if err != nil {
		t.Fatal(err)
	}
	items := res.(Object)["items"].([]Resource)
	if len(items) != 1 || items[0].ID != "off-active" {
		t.Fatalf("expected only active channel offering, got %v", items)
	}
	d := items[0].Data
	if str(d, "model_official_id") != "deepseek-v3" || integer(d, "channel_status") != 1 || len(d["available_prices"].([]Object)) != 1 {
		t.Fatalf("expected enriched offering metadata and available_prices, got %v", d)
	}
}

func TestAgentRecordsToolSummariesAndErrorNormalization(t *testing.T) {
	a := testApp(t)
	put(t, a, "instances", "default", Object{"name": "测试网关", "base_url": "http://127.0.0.1:9999"})
	put(t, a, "channels", "default:2", Object{"id": 2, "instance_id": "default", "name": "硅基流动", "status": 1, "present_remotely": true})
	put(t, a, "agent-configs", "cfg1", Object{"instance_id": "default", "channel_id": "2", "model": "deepseek-v4-pro"})

	// 1. Historical 401 job with legacy English error text on job.Data["error"]
	put(t, a, "jobs", "job-auth", Object{
		"type":       "agent",
		"status":     "failed",
		"error":      "model run ended with an error; see persisted message events",
		"created_at": "2026-11-12T02:00:00.000Z",
		"status_at":  "2026-11-12T02:00:01.500Z",
		"input":      Object{"config_id": "cfg1", "message": "测试 401 错误"},
	})
	_, _ = a.store.db.Exec("INSERT INTO events(job_id,type,time,data) VALUES(?,?,?,?)",
		"job-auth", "pi.message_start", "2026-11-12T02:00:00.100Z",
		encoded(Object{"type": "message_start", "message": Object{"role": "assistant", "model": "deepseek-v4-pro"}}))
	_, _ = a.store.db.Exec("INSERT INTO events(job_id,type,time,data) VALUES(?,?,?,?)",
		"job-auth", "pi.message_end", "2026-11-12T02:00:01.400Z",
		encoded(Object{
			"type": "message_end",
			"message": Object{
				"role":         "assistant",
				"model":        "deepseek-v4-pro",
				"stopReason":   "error",
				"errorMessage": `401 {"code":"","message":"Invalid token (request id: 20261112)","type":"new_api_error"}`,
			},
		}))

	// 2. Historical cancelled job with legacy English cancellation text
	put(t, a, "jobs", "job-cancel", Object{
		"type":       "agent",
		"status":     "cancelled",
		"error":      "task cancelled; reconcile any in-flight remote write before retry",
		"created_at": "2026-11-12T02:05:00.000Z",
		"status_at":  "2026-11-12T02:05:01.000Z",
		"input":      Object{"config_id": "cfg1", "message": "测试停止"},
	})
	_, _ = a.store.db.Exec("INSERT INTO events(job_id,type,time,data) VALUES(?,?,?,?)",
		"job-cancel", "pi.message_start", "2026-11-12T02:05:00.100Z",
		encoded(Object{"type": "message_start", "message": Object{"role": "assistant", "model": "deepseek-v4-pro"}}))
	_, _ = a.store.db.Exec("INSERT INTO events(job_id,type,time,data) VALUES(?,?,?,?)",
		"job-cancel", "pi.message_end", "2026-11-12T02:05:00.900Z",
		encoded(Object{
			"type": "message_end",
			"message": Object{
				"role":       "assistant",
				"model":      "deepseek-v4-pro",
				"stopReason": "aborted",
			},
		}))

	// 3. Tool calls with distinct publisher_id / kind / result counts and legacy English tool error
	put(t, a, "jobs", "job-tools", Object{
		"type":       "agent",
		"status":     "completed",
		"created_at": "2026-11-12T02:10:00.000Z",
		"status_at":  "2026-11-12T02:10:03.000Z",
		"input":      Object{"config_id": "cfg1", "message": "测试工具详情"},
	})
	_, _ = a.store.db.Exec("INSERT INTO events(job_id,type,time,data) VALUES(?,?,?,?)",
		"job-tools", "pi.message_start", "2026-11-12T02:10:00.100Z",
		encoded(Object{"type": "message_start", "message": Object{"role": "assistant", "model": "deepseek-v4-pro"}}))
	_, _ = a.store.db.Exec("INSERT INTO events(job_id,type,time,data) VALUES(?,?,?,?)",
		"job-tools", "pi.message_end", "2026-11-12T02:10:01.000Z",
		encoded(Object{
			"type": "message_end",
			"message": Object{
				"role":       "assistant",
				"model":      "deepseek-v4-pro",
				"stopReason": "toolUse",
				"content": []Object{
					{"type": "toolCall", "id": "tc-ds", "name": "manager", "arguments": Object{"action": "catalog.list", "params": Object{"kind": "models", "publisher_id": "deepseek", "status": "active", "limit": 50}}},
					{"type": "toolCall", "id": "tc-zp", "name": "manager", "arguments": Object{"action": "catalog.list", "params": Object{"kind": "models", "publisher_id": "zhipu", "status": "active", "limit": 20}}},
					{"type": "toolCall", "id": "tc-mp", "name": "manager", "arguments": Object{"action": "catalog.list", "params": Object{"kind": "mappings"}}},
					{"type": "toolCall", "id": "tc-pv", "name": "manager", "arguments": Object{"action": "catalog.site_mapping_preview", "params": Object{"instance_id": "default", "routes": []Object{{"from": "deepseek-v4-pro", "to": "deepseek-ai/deepseek-v4-pro"}}}}},
				},
			},
		}))
	_, _ = a.store.db.Exec("INSERT INTO events(job_id,type,time,data) VALUES(?,?,?,?)",
		"job-tools", "pi.tool_execution_end", "2026-11-12T02:10:01.200Z",
		encoded(Object{"toolCallId": "tc-ds", "toolName": "manager", "isError": false, "result": Object{"content": []Object{{"type": "text", "text": encoded(Object{"result": Object{"total": 127, "items": make([]Object, 50)}})}}}}))
	_, _ = a.store.db.Exec("INSERT INTO events(job_id,type,time,data) VALUES(?,?,?,?)",
		"job-tools", "pi.tool_execution_end", "2026-11-12T02:10:01.300Z",
		encoded(Object{"toolCallId": "tc-zp", "toolName": "manager", "isError": false, "result": Object{"content": []Object{{"type": "text", "text": encoded(Object{"result": Object{"total": 0, "items": []Object{}}})}}}}))
	_, _ = a.store.db.Exec("INSERT INTO events(job_id,type,time,data) VALUES(?,?,?,?)",
		"job-tools", "pi.tool_execution_end", "2026-11-12T02:10:01.400Z",
		encoded(Object{"toolCallId": "tc-mp", "toolName": "manager", "isError": false, "result": Object{"content": []Object{{"type": "text", "text": encoded(Object{"result": Object{"total": 0, "items": []Object{}}})}}}}))
	_, _ = a.store.db.Exec("INSERT INTO events(job_id,type,time,data) VALUES(?,?,?,?)",
		"job-tools", "pi.tool_execution_end", "2026-11-12T02:10:01.800Z",
		encoded(Object{"toolCallId": "tc-pv", "toolName": "manager", "isError": true, "result": Object{"content": []Object{{"type": "text", "text": encoded(Object{"error": Object{"code": "conflict", "message": "this alias is used by an Agent configuration; update the Agent configuration before removing it"}})}}}}))

	// Check 401 session turn normalization
	recAuth := request(t, a, "GET", "/api/v1/agent-records/session/job-auth", nil, "")
	var bodyAuth Object
	_ = json.Unmarshal(recAuth.Body.Bytes(), &bodyAuth)
	turnAuth := Object(array(bodyAuth, "turns")[0].(map[string]any))
	if str(turnAuth, "error_code") != "inference_token_invalid" || integer(turnAuth, "upstream_status") != 401 || strings.Contains(str(turnAuth, "error"), "Invalid token") || strings.Contains(str(turnAuth, "error"), "model run ended") {
		t.Fatalf("expected clean normalized 401 turn, got %v", turnAuth)
	}

	// Check cancelled session turn normalization
	recCancel := request(t, a, "GET", "/api/v1/agent-records/session/job-cancel", nil, "")
	var bodyCancel Object
	_ = json.Unmarshal(recCancel.Body.Bytes(), &bodyCancel)
	turnCancel := Object(array(bodyCancel, "turns")[0].(map[string]any))
	if str(turnCancel, "status") != "cancelled" || str(turnCancel, "error_code") != "cancelled" || str(turnCancel, "error") != "" {
		t.Fatalf("expected clean cancelled turn with empty error, got %v", turnCancel)
	}

	// Check tool summaries and legacy tool error translation
	recTools := request(t, a, "GET", "/api/v1/agent-records/session/job-tools", nil, "")
	var bodyTools Object
	_ = json.Unmarshal(recTools.Body.Bytes(), &bodyTools)
	turnTools := Object(array(bodyTools, "turns")[0].(map[string]any))
	tcs := array(turnTools, "tool_calls")
	if len(tcs) != 4 {
		t.Fatalf("expected 4 tool calls, got %d", len(tcs))
	}
	tc0 := Object(tcs[0].(map[string]any))
	tc1 := Object(tcs[1].(map[string]any))
	tc2 := Object(tcs[2].(map[string]any))
	tc3 := Object(tcs[3].(map[string]any))
	if !strings.Contains(str(tc0, "args_summary"), "DeepSeek") || str(tc0, "result_summary") != "匹配 127 条（返回 50 条）" {
		t.Fatalf("unexpected tc0 summary: %v", tc0)
	}
	if !strings.Contains(str(tc1, "args_summary"), "智谱 GLM") || str(tc1, "result_summary") != "共 0 条" {
		t.Fatalf("unexpected tc1 summary: %v", tc1)
	}
	if str(tc2, "display_title") != "查询手动模型映射" || str(tc2, "args_summary") != "全部映射记录" {
		t.Fatalf("unexpected tc2 summary: %v", tc2)
	}
	if strings.Contains(str(tc3, "error"), "Agent configuration") || !strings.Contains(str(tc3, "error"), "智能体") {
		t.Fatalf("expected Chinese normalized tool error, got %v", tc3)
	}
}
