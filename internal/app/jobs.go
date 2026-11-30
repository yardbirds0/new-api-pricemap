package app

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"
)

func (a *App) startJob(kind string, input Object) (Resource, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	switch kind {
	case "refresh_source", "sync_channels", "agent", "apply_change", "rollback_change":
	default:
		return Resource{}, bad("不支持的任务类型")
	}
	if kind == "refresh_source" && str(input, "target_id") != "" {
		if _, e := a.refreshableTarget(str(input, "source_id"), str(input, "target_id")); e != nil {
			return Resource{}, e
		}
	}
	if kind == "agent" {
		if str(input, "config_id") == "" || strings.TrimSpace(str(input, "message")) == "" {
			return Resource{}, bad("请提供智能体配置 config_id 与消息内容 message")
		}
		if a.cfg.PiCommand == "" {
			return Resource{}, &APIError{503, "pi_not_configured", "尚未配置 Pi 运行环境，无法创建智能体任务", nil}
		}
		if _, e := a.store.Get("agent-configs", str(input, "config_id")); e != nil {
			return Resource{}, e
		}
		delete(input, "session_id")
		if previous := str(input, "previous_job_id"); previous != "" {
			prior, e := a.store.Get("jobs", previous)
			if e != nil {
				return Resource{}, e
			}
			if str(prior.Data, "type") != "agent" || str(object(prior.Data, "input"), "config_id") != str(input, "config_id") {
				return Resource{}, bad("续接对话必须使用相同的智能体配置")
			}
			if state := str(prior.Data, "status"); state == "queued" || state == "running" || state == "cancelling" {
				return Resource{}, ErrConflict
			}
			session := str(object(prior.Data, "input"), "session_id")
			if session == "" {
				session = prior.ID
			}
			input["session_id"] = session
		}
	}
	// The caller supplies the key; repeated submission returns the original job.
	if key := str(input, "idempotency_key"); key != "" {
		jobs, e := a.store.List("jobs")
		if e != nil {
			return Resource{}, e
		}
		for _, j := range jobs {
			if str(object(j.Data, "input"), "idempotency_key") == key {
				if str(j.Data, "type") != kind || encoded(j.Data["input"]) != encoded(input) {
					return Resource{}, ErrConflict
				}
				return j, nil
			}
		}
	}
	d := Object{"type": kind, "status": "queued", "input": input, "created_at": now()}
	j, e := a.store.Put("jobs", newID(), d, 0)
	if e != nil {
		return j, e
	}
	_, _ = a.store.Event(j.ID, "job.queued", d)
	a.launch(j)
	return j, nil
}
func (a *App) launch(j Resource) {
	a.wg.Add(1)
	go func() {
		defer a.wg.Done()
		ctx, cancel := context.WithCancel(a.ctx)
		a.mu.Lock()
		a.running[j.ID] = cancel
		a.mu.Unlock()
		defer func() { cancel(); a.mu.Lock(); delete(a.running, j.ID); a.mu.Unlock() }()
		if e := a.updateJob(j.ID, "running", nil); e != nil {
			return
		}
		_, _ = a.store.Event(j.ID, "job.started", Object{"type": j.Data["type"]})
		var result any
		var e error
		input := object(j.Data, "input")
		switch str(j.Data, "type") {
		case "refresh_source":
			result, e = a.refreshSourceTarget(ctx, j.ID, str(input, "source_id"), str(input, "target_id"))
		case "sync_channels":
			result, e = a.syncChannels(ctx, j.ID, str(input, "instance_id"))
		case "agent":
			result, e = a.runAgent(ctx, j.ID, input)
		case "apply_change":
			result, e = a.applyChange(ctx, j.ID, str(input, "change_id"), false)
		case "rollback_change":
			result, e = a.applyChange(ctx, j.ID, str(input, "change_id"), true)
		}
		status := "completed"
		data := Object{"result": result}
		if e != nil {
			status = "failed"
			data["error"] = e.Error()
			var apiErr *APIError
			if errors.As(e, &apiErr) {
				data["error_code"] = apiErr.Code
				data["error_details"] = apiErr.Details
			}
		}
		if ctx.Err() != nil {
			status = "cancelled"
			data["error_code"] = "cancelled"
			delete(data, "error")
			delete(data, "error_details")
		}
		_ = a.updateJob(j.ID, status, data)
		_, _ = a.store.Event(j.ID, "job."+status, data)
	}()
}
func (a *App) updateJob(id, status string, extra Object) error {
	a.jobMu.Lock()
	defer a.jobMu.Unlock()
	for n := 0; n < 10; n++ {
		j, e := a.store.Get("jobs", id)
		if e != nil {
			return e
		}
		j.Data["status"] = status
		j.Data["status_at"] = now()
		for k, v := range extra {
			j.Data[k] = v
		}
		if _, e = a.store.Put("jobs", id, j.Data, j.Version); e == ErrConflict {
			continue
		} else {
			return e
		}
	}
	return ErrConflict
}
func (a *App) jobRoute(w http.ResponseWriter, r *http.Request, p []string) {
	var result any
	var e error
	status := 200
	if len(p) == 1 {
		if r.Method == "GET" {
			result, e = a.store.List("jobs")
		} else if r.Method == "POST" {
			var d Object
			if e = decode(r, &d); e == nil {
				result, e = a.startJob(str(d, "type"), object(d, "input"))
				status = 202
			}
		} else {
			e = bad("仅支持 GET 或 POST 请求")
		}
	} else if len(p) == 2 && r.Method == "GET" {
		result, e = a.store.Get("jobs", p[1])
	} else if len(p) == 3 {
		switch p[2] {
		case "events":
			a.eventStream(w, r, p[1])
			return
		case "cancel":
			if r.Method != "POST" {
				e = bad("仅支持 POST 请求")
				break
			}
			a.mu.Lock()
			cancel := a.running[p[1]]
			a.mu.Unlock()
			if cancel == nil {
				e = &APIError{409, "job_not_running", "当前任务未在运行中", nil}
			} else {
				_ = a.updateJob(p[1], "cancelling", nil)
				cancel()
				result = Object{"status": "cancelling"}
			}
		case "resume":
			if r.Method != "POST" {
				e = bad("仅支持 POST 请求")
				break
			}
			var j Resource
			j, e = a.store.Get("jobs", p[1])
			if e == nil {
				if str(j.Data, "type") == "apply_change" || str(j.Data, "type") == "rollback_change" {
					e = bad("请先核对写回状态并新建写回任务，不支持直接重放写操作")
				} else if s := str(j.Data, "status"); s == "running" || s == "queued" || s == "cancelling" {
					e = ErrConflict
				} else {
					a.launch(j)
					result = j
					status = 202
				}
			}
		case "messages":
			if r.Method != "POST" {
				e = bad("仅支持 POST 请求")
				break
			}
			var d Object
			if e = decode(r, &d); e != nil {
				break
			}
			a.piMu.Lock()
			send := a.piSend[p[1]]
			a.piMu.Unlock()
			if send == nil {
				e = &APIError{409, "agent_not_running", "智能体任务当前未在运行，请先恢复或新建任务后再发送消息", nil}
			} else {
				typ := str(d, "mode")
				if typ == "" {
					typ = "follow_up"
				}
				if typ != "steer" && typ != "follow_up" {
					e = bad("消息模式必须为 steer 或 follow_up")
				} else if str(d, "text") == "" {
					e = bad("消息内容不能为空")
				} else {
					e = send(Object{"id": newID(), "type": typ, "message": str(d, "text")})
					if e == nil {
						_, _ = a.store.Event(p[1], "message.user", d)
						result = Object{"accepted": true}
					}
				}
			}
		default:
			e = ErrNotFound
		}
	} else {
		e = ErrNotFound
	}
	if e != nil {
		a.fail(w, e)
		return
	}
	respond(w, status, a.store.Redact(result))
}
func (a *App) eventStream(w http.ResponseWriter, r *http.Request, id string) {
	if r.Method != "GET" {
		a.fail(w, bad("仅支持 GET 请求"))
		return
	}
	if _, e := a.store.Get("jobs", id); e != nil {
		a.fail(w, e)
		return
	}
	after, _ := strconv.ParseInt(r.URL.Query().Get("after"), 10, 64)
	if h := r.Header.Get("Last-Event-ID"); h != "" {
		after, _ = strconv.ParseInt(h, 10, 64)
	}
	if r.URL.Query().Get("format") == "json" {
		ev, e := a.store.Events(id, after, 1000)
		if e != nil {
			a.fail(w, e)
			return
		}
		respond(w, 200, Object{"items": ev})
		return
	}
	f, ok := w.(http.Flusher)
	if !ok {
		a.fail(w, bad("当前连接不支持流式事件推送"))
		return
	}
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("X-Accel-Buffering", "no")
	w.WriteHeader(200)
	ticker := time.NewTicker(500 * time.Millisecond)
	defer ticker.Stop()
	heartbeat := time.NewTicker(15 * time.Second)
	defer heartbeat.Stop()
	for {
		events, e := a.store.Events(id, after, 500)
		if e != nil {
			return
		}
		for _, v := range events {
			_, _ = fmt.Fprintf(w, "id: %d\nevent: %s\ndata: %s\n\n", v.Sequence, v.Type, encoded(v))
			after = v.Sequence
		}
		f.Flush()
		select {
		case <-r.Context().Done():
			return
		case <-a.ctx.Done():
			return
		case <-heartbeat.C:
			_, _ = fmt.Fprint(w, ": heartbeat\n\n")
			f.Flush()
		case <-ticker.C:
		}
	}
}
