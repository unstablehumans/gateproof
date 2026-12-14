package main

import (
	"fmt"
	"io"
	"sync"
	"time"

	"github.com/rivo/uniseg"

	"github.com/unstablehumans/gateproof/internal/domain"
	"github.com/unstablehumans/gateproof/internal/engine"
)

// activityLine owns the one transient stderr line. Only the ticker draws
// frames. The scan writes permanent events and the native warning directly
// under the same lock, without waiting for a tick or queuing output.
type activityLine struct {
	mu         sync.Mutex
	w          io.Writer
	width      terminalWidth
	countLabel string
	phase      domain.AssessmentState
	scenario   string
	completed  int
	visible    bool
	err        error
	stop, done chan struct{}
}

func startActivity(w io.Writer, width terminalWidth, label string) *activityLine {
	a := &activityLine{w: w, width: width, countLabel: label, stop: make(chan struct{}), done: make(chan struct{})}
	go a.run()
	return a
}

func (a *activityLine) run() {
	defer close(a.done)
	ticker := time.NewTicker(125 * time.Millisecond)
	defer ticker.Stop()
	const frames = `|/-\`
	for i := 0; ; i = (i + 1) % len(frames) {
		select {
		case <-a.stop:
			return
		case <-ticker.C:
			if !a.redraw(frames[i]) {
				return
			}
		}
	}
}

const eraseLine = "\r\x1b[2K"

func (a *activityLine) clear() {
	if a.visible && a.err == nil {
		_, a.err = io.WriteString(a.w, eraseLine)
		a.visible = false
	}
}

func (a *activityLine) redraw(frame byte) bool {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.err != nil || a.phase.IsTerminal() {
		return false
	}
	if a.phase == domain.StateUnknown {
		return true
	}
	line := fmt.Sprintf("%c  %s%s  %s", frame, a.phase, a.scenario, fmt.Sprintf(a.countLabel, a.completed))
	// Leave the last column unused to avoid terminal autowrap.
	if uniseg.StringWidth(line) >= a.width.columns() {
		a.clear()
	} else {
		_, a.err = io.WriteString(a.w, eraseLine+line)
		a.visible = a.err == nil
	}
	return a.err == nil
}

func (a *activityLine) log(line string, e engine.ProgressEvent) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.clear()
	if a.err != nil {
		return a.err
	}
	switch e.Kind {
	case engine.ProgressStateChanged:
		a.phase = e.State
		a.scenario = ""
	case engine.ProgressScenarioStarted:
		a.scenario = "  " + e.ScenarioID
	case engine.ProgressScenarioCompleted:
		a.completed++
		a.scenario = ""
	}
	_, a.err = fmt.Fprintln(a.w, line)
	return a.err
}

func (a *activityLine) finish() {
	close(a.stop)
	<-a.done
	a.clear()
}
