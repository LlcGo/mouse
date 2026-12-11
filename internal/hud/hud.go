package hud

import (
	"fmt"
	"sync"

	"github.com/lxn/walk"
	"github.com/lxn/win"
)

// Bar is a tiny always-on-top countdown strip in the top-right corner.
type Bar struct {
	mu    sync.Mutex
	win   *walk.MainWindow
	label *walk.Label
}

func New() *Bar { return &Bar{} }

func (b *Bar) Ensure() error {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.win != nil {
		return nil
	}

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

	hwnd := mw.Handle()
	style := win.GetWindowLong(hwnd, win.GWL_EXSTYLE)
	style |= win.WS_EX_TOPMOST | win.WS_EX_TOOLWINDOW
	style &^= win.WS_EX_APPWINDOW
	win.SetWindowLong(hwnd, win.GWL_EXSTYLE, style)

	screenW := int(win.GetSystemMetrics(win.SM_CXSCREEN))
	x := screenW - 240
	if x < 0 {
		x = 0
	}
	win.SetWindowPos(hwnd, win.HWND_TOPMOST, int32(x), 10, 220, 56, win.SWP_SHOWWINDOW)

	b.win = mw
	b.label = lbl
	return nil
}

func (b *Bar) Show() {
	b.sync(func() {
		if b.win == nil {
			return
		}
		b.win.Show()
		hwnd := b.win.Handle()
		win.SetWindowPos(hwnd, win.HWND_TOPMOST, 0, 0, 0, 0, win.SWP_NOMOVE|win.SWP_NOSIZE|win.SWP_SHOWWINDOW)
	})
}

func (b *Bar) SetRemaining(sec int, desc string) {
	text := fmt.Sprintf("%d 秒", sec)
	if desc != "" {
		text = fmt.Sprintf("%d 秒 · %s", sec, desc)
	}
	b.sync(func() {
		if b.label != nil {
			_ = b.label.SetText(text)
		}
		if b.win != nil {
			hwnd := b.win.Handle()
			win.SetWindowPos(hwnd, win.HWND_TOPMOST, 0, 0, 0, 0, win.SWP_NOMOVE|win.SWP_NOSIZE|win.SWP_SHOWWINDOW)
		}
	})
}

func (b *Bar) Hide() {
	b.sync(func() {
		if b.win != nil {
			b.win.Hide()
		}
	})
}

func (b *Bar) sync(fn func()) {
	b.mu.Lock()
	w := b.win
	b.mu.Unlock()
	if w != nil {
		w.Synchronize(fn)
		return
	}
	fn()
}
