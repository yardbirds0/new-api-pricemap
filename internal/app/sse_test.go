package app

import (
	"bufio"
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestSSEWireReplaysOnlyAfterLastEventID(t *testing.T) {
	a := testApp(t)
	put(t, a, "jobs", "j", Object{"status": "completed"})
	first, _ := a.store.Event("j", "message.user", Object{"text": "old"})
	last, _ := a.store.Event("j", "job.completed", Object{})
	srv := httptest.NewServer(a.Handler())
	defer srv.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	req, _ := http.NewRequestWithContext(ctx, "GET", srv.URL+"/api/v1/jobs/j/events", nil)
	req.Header.Set("Last-Event-ID", fmt.Sprint(first.Sequence))
	res, e := srv.Client().Do(req)
	if e != nil {
		t.Fatal(e)
	}
	defer res.Body.Close()
	if res.Header.Get("Content-Type") != "text/event-stream" {
		t.Fatal(res.Header)
	}
	scanner := bufio.NewScanner(res.Body)
	lines := []string{}
	for scanner.Scan() {
		line := scanner.Text()
		lines = append(lines, line)
		if line == "" {
			break
		}
	}
	frame := strings.Join(lines, "\n")
	if !strings.Contains(frame, fmt.Sprintf("id: %d", last.Sequence)) || !strings.Contains(frame, "event: job.completed") || strings.Contains(frame, `"old"`) {
		t.Fatal(frame)
	}
}
