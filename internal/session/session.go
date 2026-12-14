package session

import (
	"fmt"
	"sync"
	"time"

	"mouse/internal/model"
	"mouse/internal/mouse"
)

// Runner drives one Click Session for a Template.
type Runner struct {
	mu       sync.Mutex
	running  bool
	stopCh   chan struct{}
	execMode mouse.ExecMode
}

func New() *Runner {
	return &Runner{execMode: mouse.ExecTest}
}

func (r *Runner) Running() bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.running
}

func (r *Runner) Mode() mouse.ExecMode {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.execMode
}

// SetMode switches 挂机/测试 while a session is running (or before start).
func (r *Runner) SetMode(mode mouse.ExecMode) {
	r.mu.Lock()
	r.execMode = mode
	r.mu.Unlock()
}

// Start runs the session in a new goroutine.
func (r *Runner) Start(t model.Template, execMode mouse.ExecMode, onTick func(remaining int, desc string), onDone func()) bool {
	r.mu.Lock()
	if r.running {
		r.mu.Unlock()
		return false
	}
	r.running = true
	r.execMode = execMode
	r.stopCh = make(chan struct{})
	stopCh := r.stopCh
	r.mu.Unlock()

	go func() {
		defer func() {
			r.mu.Lock()
			r.running = false
			r.stopCh = nil
			r.mu.Unlock()
			if onDone != nil {
				onDone()
			}
		}()

		mouse.WaitUntilEscapeReleased()
		t.Normalize()
		if len(t.Targets) == 0 {
			return
		}

		if t.Mode == model.ModeRecorded {
			r.runRecorded(t, stopCh, onTick)
			return
		}
		r.runManual(t, stopCh, onTick)
	}()
	return true
}

func (r *Runner) runManual(t model.Template, stopCh <-chan struct{}, onTick func(int, string)) {
	idx := 0
	for {
		target := t.Targets[idx%len(t.Targets)]
		desc := target.Description
		if desc == "" {
			desc = "点击"
		}
		interval := target.IntervalSec
		if interval < 1 {
			interval = 1
		}
		for left := interval; left >= 1; left-- {
			if onTick != nil {
				onTick(left, desc)
			}
			if waitOrStop(stopCh, time.Second) {
				return
			}
			if mouse.EscapePressed() {
				mouse.WaitUntilEscapeReleased()
				return
			}
		}
		mouse.ClickInRegion(target.Region, r.Mode())
		idx++
		if mouse.EscapePressed() {
			mouse.WaitUntilEscapeReleased()
			return
		}
	}
}

func (r *Runner) runRecorded(t model.Template, stopCh <-chan struct{}, onTick func(int, string)) {
	for {
		for i, target := range t.Targets {
			desc := target.Description
			if desc == "" {
				desc = fmt.Sprintf("录制%d/%d", i+1, len(t.Targets))
			} else {
				desc = fmt.Sprintf("%s (%d/%d)", desc, i+1, len(t.Targets))
			}
			delay := time.Duration(target.DelayMs) * time.Millisecond
			if delay < 0 {
				delay = 0
			}
			deadline := time.Now().Add(delay)
			for {
				left := time.Until(deadline)
				if left <= 0 {
					break
				}
				secLeft := int(left.Seconds()) + 1
				if onTick != nil {
					onTick(secLeft, desc)
				}
				slice := left
				if slice > time.Second {
					slice = time.Second
				}
				if waitOrStop(stopCh, slice) {
					return
				}
				if mouse.EscapePressed() {
					mouse.WaitUntilEscapeReleased()
					return
				}
			}
			mouse.ClickAt(target.PointX, target.PointY, r.Mode())
			if mouse.EscapePressed() {
				mouse.WaitUntilEscapeReleased()
				return
			}
		}
	}
}

func (r *Runner) Stop() {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.running && r.stopCh != nil {
		select {
		case <-r.stopCh:
		default:
			close(r.stopCh)
		}
	}
}

func waitOrStop(stopCh <-chan struct{}, d time.Duration) bool {
	timer := time.NewTimer(d)
	defer timer.Stop()
	select {
	case <-stopCh:
		return true
	case <-timer.C:
		return false
	}
}
