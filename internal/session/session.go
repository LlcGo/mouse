package session

import (
	"sync"
	"time"

	"mouse/internal/model"
	"mouse/internal/mouse"
)

// Runner drives one Click Session for a Template.
type Runner struct {
	mu      sync.Mutex
	running bool
	stopCh  chan struct{}
}

func New() *Runner { return &Runner{} }

func (r *Runner) Running() bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.running
}

// Start runs the session in a new goroutine. onTick(remainingSec) is called each second
// (remainingSec >= 1 during countdown; 0 can be used by HUD to show "点击").
// onDone is called when the session ends for any reason.
func (r *Runner) Start(t model.Template, onTick func(remaining int), onDone func()) bool {
	r.mu.Lock()
	if r.running {
		r.mu.Unlock()
		return false
	}
	r.running = true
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
		interval := t.IntervalSec
		if interval < 1 {
			interval = 1
		}

		for {
			for left := interval; left >= 1; left-- {
				if onTick != nil {
					onTick(left)
				}
				if waitOrStop(stopCh, time.Second) {
					return
				}
				if mouse.EscapePressed() {
					mouse.WaitUntilEscapeReleased()
					return
				}
			}
			mouse.ClickInRegion(t.Region)
			if mouse.EscapePressed() {
				mouse.WaitUntilEscapeReleased()
				return
			}
		}
	}()
	return true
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
