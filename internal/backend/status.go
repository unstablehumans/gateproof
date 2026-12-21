package backend

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"
)

func (s *Server) operation(w http.ResponseWriter, r *http.Request, v *session) {
	id, action, _ := strings.Cut(strings.TrimPrefix(r.URL.Path, "/api/v1/assessments/"), "/")
	s.mu.Lock()
	if !v.prune(time.Now()) {
		s.mu.Unlock()
		lost.send(w)
		return
	}
	j := v.runs[id]
	if j == nil {
		s.mu.Unlock()
		missing.send(w)
		return
	}
	switch r.Method + " " + action {
	case "GET ":
		snapshot := j.snapshot()
		if extended(r) && r.URL.Query().Get("resources") == "1" {
			snapshot["resource_usage"] = j.observer.Snapshot()
		}
		s.mu.Unlock()
		respond(w, 200, project(r, snapshot))
	case "POST cancel":
		code := 200
		snapshot := j.snapshot()
		if !j.state.IsTerminal() {
			code = 202
			s.cancel(j)
		}
		s.mu.Unlock()
		respond(w, code, project(r, snapshot))
	case "GET report":
		doc, terminal := j.doc, j.state.IsTerminal()
		s.mu.Unlock()
		if doc == nil {
			code := "REPORT_PENDING"
			if terminal {
				code = "REPORT_UNAVAILABLE"
			}
			(&failure{409, code, nil}).send(w)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write(doc)
	case "GET events":
		s.mu.Unlock()
		s.events(w, r, v, j)
	default:
		s.mu.Unlock()
		missing.send(w)
	}
}
func (s *Server) events(w http.ResponseWriter, r *http.Request, v *session, j *run) {
	activity := extended(r)
	values := r.URL.Query()["after"]
	if last := r.Header.Values("Last-Event-ID"); len(last) > 0 {
		values = last
	}
	if len(values) != 1 {
		bad.send(w)
		return
	}
	cursor, err := strconv.ParseUint(values[0], 10, 53)
	if err != nil || strconv.FormatUint(cursor, 10) != values[0] {
		bad.send(w)
		return
	}
	w.Header().Set("Content-Type", "text/event-stream")
	control := http.NewResponseController(w)
	for {
		s.mu.Lock()
		if !v.prune(time.Now()) || v.runs[j.id] != j {
			s.mu.Unlock()
			return
		}

		changed, terminal := j.changed, j.state.IsTerminal()
		reset := cursor > j.sequence || cursor+1 < j.events[0].seq
		var batch []event
		for _, e := range j.events {
			if e.seq > cursor {
				batch = append(batch, e)
			}
		}
		s.mu.Unlock()
		_ = control.SetWriteDeadline(time.Now().Add(5 * time.Second))
		if reset {
			_, _ = fmt.Fprint(w, "data: {\"kind\":\"reset\"}\n\n")
			return
		}
		for _, e := range batch {
			s.mu.Lock()
			live := v.prune(time.Now()) && v.runs[j.id] == j
			s.mu.Unlock()
			if !live {
				return
			}
			if !activity {
				e.data = e.legacy
			}
			if _, err := fmt.Fprintf(w, "id: %d\ndata: %s\n\n", e.seq, e.data); err != nil {
				return
			}
			cursor = e.seq
		}
		if len(batch) == 0 {
			_, _ = fmt.Fprint(w, ": heartbeat\n\n")
		}
		if control.Flush() != nil || terminal {
			return
		}
		select {
		case <-r.Context().Done():
			return
		case <-v.ctx.Done():
			return
		case <-changed:
		case <-time.After(10 * time.Second):
		}
	}
}
