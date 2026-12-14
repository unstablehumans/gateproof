package main

import (
	"errors"
	"strings"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	"github.com/unstablehumans/gateproof/internal/domain"
	"github.com/unstablehumans/gateproof/internal/engine"
	"github.com/unstablehumans/gateproof/internal/evaluator"
	"github.com/unstablehumans/gateproof/internal/i18n"
)

func stateEvent(state domain.AssessmentState) engine.ProgressEvent {
	return engine.ProgressEvent{Kind: engine.ProgressStateChanged, State: state}
}

func TestLiveScanProgress(t *testing.T) {
	tr, err := i18n.NewEmbedded()
	if err != nil {
		t.Fatal(err)
	}
	synctest.Test(t, func(t *testing.T) {
		var out strings.Builder
		var width atomic.Int64
		width.Store(80)
		p := newScanProgress(&out, tr, func() int { return int(width.Load()) })
		p.OnProgress(stateEvent(domain.StatePreparing))
		advance := func() { time.Sleep(550 * time.Millisecond); synctest.Wait() }
		advance()
		if out.Len() != 0 {
			t.Fatal("emitted progress before resolving locale")
		}
		p.resolve("ru")
		advance()
		if err := p.warning("native warning"); err != nil {
			t.Fatal(err)
		}
		p.OnProgress(stateEvent(domain.StateBaseline))
		p.OnProgress(engine.ProgressEvent{Kind: engine.ProgressGateCompleted, Gate: "vet\nforged\x1b[31m"})
		p.OnProgress(stateEvent(domain.StateRunning))
		p.OnProgress(engine.ProgressEvent{Kind: engine.ProgressScenarioCompleted, ScenarioID: "OPT", Verdict: evaluator.VerdictNotApplicable})
		p.OnProgress(engine.ProgressEvent{Kind: engine.ProgressScenarioStarted, ScenarioID: "QLT-001"})
		snapshot := func() string {
			p.printer.live.mu.Lock()
			defer p.printer.live.mu.Unlock()
			return out.String()
		}
		start := len(snapshot())
		advance()
		frames := snapshot()[start:]
		if strings.Count(frames, "QLT-001") < 2 || strings.Contains(frames, "\n") || strings.ContainsAny(frames, "%") || !strings.Contains(frames, "RUNNING") || !strings.Contains(frames, "Завершено: 1") {
			t.Errorf("unexpected frames %q", frames)
		}
		width.Store(8)
		advance()
		narrow := len(snapshot())
		advance()
		if len(snapshot()) != narrow {
			t.Error("redrew a line that would wrap")
		}
		width.Store(80)
		advance()
		width.Store(0)
		advance()
		start = len(snapshot())
		p.OnProgress(engine.ProgressEvent{Kind: engine.ProgressScenarioCompleted, ScenarioID: "QLT-001", Verdict: evaluator.VerdictBlocked})
		if got := snapshot()[start:]; got != "Сценарий QLT-001 завершён, вердикт: BLOCKED\n" {
			t.Errorf("expected plain verdict after failed width probe, got %q", got)
		}
		width.Store(80)
		p.OnProgress(engine.ProgressEvent{Kind: engine.ProgressScenarioStarted, ScenarioID: "QLT-002"})
		p.OnProgress(engine.ProgressEvent{Kind: engine.ProgressScenarioCompleted, ScenarioID: "QLT-002", Verdict: evaluator.VerdictBlocked})
		advance()
		p.OnProgress(stateEvent(domain.StateCompleted))
		p.finish("ru")
		text := out.String()
		requireText(t, text, "Состояние: PREPARING", "\r\x1b[2Knative warning\nСостояние: BASELINE", "\x1b[32mBLOCKED\x1b[0m", "Завершено: 3", "\r\x1b[2KСостояние: COMPLETED\n")
		if strings.Count(text, "\n") != 11 || strings.Contains(text, "\nforged") || strings.Contains(text, "\x1b[31m") {
			t.Errorf("log corruption: %q", text)
		}
		advance()
		if out.String() != text {
			t.Error("wrote frames after final status")
		}
	})
}

func TestActivityStopsOnEveryExit(t *testing.T) {
	tr, err := i18n.NewEmbedded()
	if err != nil {
		t.Fatal(err)
	}
	for _, state := range []domain.AssessmentState{domain.StateCancelled, domain.StateBaselineFailed, domain.StateTimeout, domain.StateFailed} {
		synctest.Test(t, func(t *testing.T) {
			var out strings.Builder
			p := newScanProgress(&out, tr, func() int { return 60 })
			p.OnProgress(stateEvent(domain.StatePreparing))
			if state != domain.StateFailed {
				p.resolve("en")
			}
			time.Sleep(time.Second)
			synctest.Wait()
			p.OnProgress(stateEvent(state))
			p.finish("en")
			text := out.String()
			time.Sleep(time.Second)
			synctest.Wait()
			if out.String() != text || !strings.HasSuffix(text, state.String()+"\n") || strings.Contains(text, "\r") != (state != domain.StateFailed) {
				t.Errorf("exit %s log %q", state, text)
			}
		})
	}
}

type brokenFrame struct{ calls int }

func (w *brokenFrame) Write(b []byte) (int, error) {
	if strings.Contains(string(b), "\r") {
		w.calls++
		return 0, errors.New("frame failed")
	}
	return len(b), nil
}

func TestBrokenFrameStopsTicker(t *testing.T) {
	tr, err := i18n.NewEmbedded()
	if err != nil {
		t.Fatal(err)
	}
	synctest.Test(t, func(t *testing.T) {
		w := new(brokenFrame)
		p := newScanProgress(w, tr, func() int { return 80 })
		p.OnProgress(stateEvent(domain.StatePreparing))
		p.resolve("en")
		time.Sleep(2 * time.Second)
		synctest.Wait()
		if w.calls != 1 {
			t.Errorf("%d redraw attempts", w.calls)
		}
		p.finish("en")
	})
}
