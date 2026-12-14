package hud

import (
	"fmt"
	"sync"

	"github.com/lxn/walk"
	"github.com/lxn/win"
)

// Bar is a tiny always-on-top countdown strip in the top-right corner.
type Bar struct {
	mu        sync.Mutex
	win       *walk.MainWindow
	label     *walk.Label
	dismissed bool // user closed with X; stay hidden until ShowAgain
}

func New() *Bar { return &Bar{} }

func (b *Bar) Ensure() error {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.ensureLocked()
}

func (b *Bar) ensureLocked() error {
	if b.win != nil && b.win.Handle() != 0 {
		return nil
	}
	b.win = nil
	b.label = nil

	mw, err := walk.NewMainWindow()
	if err != nil {
		return err
	}
	mw.SetTitle("剩余秒数")
	mw.SetSize(walk.Size{Width: 220, Height: 56})
	mw.SetMinMaxSize(walk.Size{Width: 160, Height: 48}, walk.Size{Width: 320, Height: 72})

	layout := walk.NewVBoxLayout()
	if err := layout.SetMargins(walk.Margins{HNear: 10, VNear: 6, HFar: 10, VFar: 6}); err != nil {
		mw.Dispose()
		return err
	}
	if err := mw.SetLayout(layout); err != nil {
		mw.Dispose()
		return err
	}

	lbl, err := walk.NewLabel(mw)
	if err != nil {
		mw.Dispose()
		return err
	}
	if font, err := walk.NewFont("Segoe UI", 14, walk.FontBold); err == nil {
		lbl.SetFont(font)
	}
	lbl.SetTextAlignment(walk.AlignCenter)
	lbl.SetText("—")

	// X = dismiss until user clicks 「显示倒计时」.
	mw.Closing().Attach(func(canceled *bool, _ walk.CloseReason) {
		*canceled = true
		b.mu.Lock()
		b.dismissed = true
		b.mu.Unlock()
		mw.Hide()
	})

	b.win = mw
	b.label = lbl
	b.placeTopRightLocked()
	mw.Hide() // created hidden; Show/ShowAgain will reveal
	return nil
}

func (b *Bar) placeTopRightLocked() {
	if b.win == nil || b.win.Handle() == 0 {
		return
	}
	hwnd := b.win.Handle()
	style := win.GetWindowLong(hwnd, win.GWL_EXSTYLE)
	style |= win.WS_EX_TOPMOST | win.WS_EX_TOOLWINDOW
	style &^= win.WS_EX_APPWINDOW
	win.SetWindowLong(hwnd, win.GWL_EXSTYLE, style)

	screenW := int(win.GetSystemMetrics(win.SM_CXSCREEN))
	x := screenW - 240
	if x < 0 {
		x = 0
	}
	win.SetWindowPos(hwnd, win.HWND_TOPMOST, int32(x), 10, 220, 56, win.SWP_NOACTIVATE)
}

func (b *Bar) Show() {
	_ = b.Ensure()
	b.mu.Lock()
	b.dismissed = false
	b.mu.Unlock()
	b.sync(func() {
		if b.win == nil || b.win.Handle() == 0 {
			return
		}
		b.placeTopRightLocked()
		b.win.Show()
		hwnd := b.win.Handle()
		win.SetWindowPos(hwnd, win.HWND_TOPMOST, 0, 0, 0, 0, win.SWP_NOMOVE|win.SWP_NOSIZE|win.SWP_SHOWWINDOW|win.SWP_NOACTIVATE)
	})
}

// ShowAgain clears dismiss and brings the bar back (only way after user hits X).
func (b *Bar) ShowAgain(idleText string) error {
	if err := b.Ensure(); err != nil {
		return err
	}
	if idleText == "" {
		idleText = "倒计时"
	}
	b.mu.Lock()
	b.dismissed = false
	b.mu.Unlock()
	b.applyText(idleText, true)
	b.Show()
	return nil
}

func (b *Bar) SetText(text string) {
	// Update label text, but do not force-show if user dismissed the bar.
	b.applyText(text, false)
}

func (b *Bar) applyText(text string, forceShow bool) {
	b.sync(func() {
		if b.label != nil {
			_ = b.label.SetText(text)
		}
		if b.win == nil || b.win.Handle() == 0 {
			return
		}
		b.mu.Lock()
		dismissed := b.dismissed
		b.mu.Unlock()
		if dismissed && !forceShow {
			return
		}
		hwnd := b.win.Handle()
		win.SetWindowPos(hwnd, win.HWND_TOPMOST, 0, 0, 0, 0, win.SWP_NOMOVE|win.SWP_NOSIZE|win.SWP_SHOWWINDOW)
		b.win.Show()
	})
}

func (b *Bar) SetRemaining(sec int, desc string) {
	text := fmt.Sprintf("%d 秒", sec)
	if desc != "" {
		text = fmt.Sprintf("%d 秒 · %s", sec, desc)
	}
	b.SetText(text)
}

func (b *Bar) Hide() {
	b.sync(func() {
		if b.win != nil && b.win.Handle() != 0 {
			b.win.Hide()
		}
	})
}

func (b *Bar) sync(fn func()) {
	b.mu.Lock()
	w := b.win
	b.mu.Unlock()
	if w != nil && w.Handle() != 0 {
		w.Synchronize(fn)
		return
	}
	fn()
}
