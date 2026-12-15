package hud

import (
	"fmt"
	"sync"
	"syscall"
	"unsafe"
)

var (
	user32                         = syscall.NewLazyDLL("user32.dll")
	gdi32                          = syscall.NewLazyDLL("gdi32.dll")
	procRegisterClassExW           = user32.NewProc("RegisterClassExW")
	procCreateWindowExW            = user32.NewProc("CreateWindowExW")
	procDestroyWindow              = user32.NewProc("DestroyWindow")
	procShowWindow                 = user32.NewProc("ShowWindow")
	procUpdateWindow               = user32.NewProc("UpdateWindow")
	procSetWindowPos               = user32.NewProc("SetWindowPos")
	procSetWindowTextW             = user32.NewProc("SetWindowTextW")
	procDefWindowProcW             = user32.NewProc("DefWindowProcW")
	procGetSystemMetrics           = user32.NewProc("GetSystemMetrics")
	procSetLayeredWindowAttributes = user32.NewProc("SetLayeredWindowAttributes")
	procInvalidateRect             = user32.NewProc("InvalidateRect")
	procBeginPaint                 = user32.NewProc("BeginPaint")
	procEndPaint                   = user32.NewProc("EndPaint")
	procFillRect                   = user32.NewProc("FillRect")
	procCreateSolidBrush           = gdi32.NewProc("CreateSolidBrush")
	procDeleteObject               = gdi32.NewProc("DeleteObject")
	procSetBkMode                  = gdi32.NewProc("SetBkMode")
	procSetTextColor               = gdi32.NewProc("SetTextColor")
	procDrawTextW                  = user32.NewProc("DrawTextW")
	procGetClientRect              = user32.NewProc("GetClientRect")
	procPostMessageW               = user32.NewProc("PostMessageW")
)

const (
	wsPopup        = 0x80000000
	wsVisible      = 0x10000000
	wsExTopmost    = 0x00000008
	wsExToolwindow = 0x00000080
	wsExLayered    = 0x00080000
	wsExNoActivate = 0x08000000
	lwaAlpha       = 0x00000002
	swShow         = 5
	swHide         = 0
	hwndTopmost    = ^uintptr(0)
	swpNoActivate  = 0x0010
	swpShowWindow  = 0x0040
	swpHideWindow  = 0x0080
	swpNoMove      = 0x0002
	swpNoSize      = 0x0001
	wmClose        = 0x0010
	wmDestroy      = 0x0002
	wmPaint        = 0x000F
	wmEraseBkgnd   = 0x0014
	wmSetText      = 0x000C
	smCXScreen     = 0
	dtCenter       = 0x00000001
	dtVCenter      = 0x00000004
	dtSingleLine   = 0x00000020
	dtWordBreak    = 0x00000010
	transparent    = 1
	colorWindow    = 5
)

type rect struct{ Left, Top, Right, Bottom int32 }

type paintStruct struct {
	Hdc         uintptr
	Erase       int32
	RcPaint     rect
	Restore     int32
	IncUpdate   int32
	RgbReserved [32]byte
}

type wndClassEx struct {
	Size       uint32
	Style      uint32
	WndProc    uintptr
	ClsExtra   int32
	WndExtra   int32
	Instance   uintptr
	Icon       uintptr
	Cursor     uintptr
	Background uintptr
	MenuName   *uint16
	ClassName  *uint16
	IconSm     uintptr
}

// Bar is a tiny always-on-top countdown strip (pure Win32, no walk).
type Bar struct {
	mu        sync.Mutex
	hwnd      uintptr
	text      string
	dismissed bool
	classAtom uintptr
}

var (
	hudOwner   *Bar
	className  = syscall.StringToUTF16Ptr("MouseCountdownHUD")
	classReady sync.Once
)

func New() *Bar { return &Bar{text: "—"} }

func hudWndProc(hwnd uintptr, msg uint32, wParam, lParam uintptr) uintptr {
	switch msg {
	case wmEraseBkgnd:
		return 1
	case wmPaint:
		var ps paintStruct
		hdc, _, _ := procBeginPaint.Call(hwnd, uintptr(unsafe.Pointer(&ps)))
		var rc rect
		procGetClientRect.Call(hwnd, uintptr(unsafe.Pointer(&rc)))
		brush, _, _ := procCreateSolidBrush.Call(0x2A2118) // dark blue-gray BGR
		procFillRect.Call(hdc, uintptr(unsafe.Pointer(&rc)), brush)
		procDeleteObject.Call(brush)
		procSetBkMode.Call(hdc, transparent)
		procSetTextColor.Call(hdc, 0xE8E0D0)
		text := "—"
		if hudOwner != nil {
			hudOwner.mu.Lock()
			text = hudOwner.text
			hudOwner.mu.Unlock()
		}
		ptr := syscall.StringToUTF16Ptr(text)
		procDrawTextW.Call(hdc, uintptr(unsafe.Pointer(ptr)), uintptr(^uint32(0)), uintptr(unsafe.Pointer(&rc)), dtCenter|dtVCenter|dtWordBreak)
		procEndPaint.Call(hwnd, uintptr(unsafe.Pointer(&ps)))
		return 0
	case wmClose:
		if hudOwner != nil {
			hudOwner.mu.Lock()
			hudOwner.dismissed = true
			hudOwner.mu.Unlock()
		}
		procShowWindow.Call(hwnd, swHide)
		return 0
	case wmDestroy:
		return 0
	}
	r, _, _ := procDefWindowProcW.Call(hwnd, uintptr(msg), wParam, lParam)
	return r
}

func (b *Bar) Ensure() error {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.ensureLocked()
}

func (b *Bar) ensureLocked() error {
	if b.hwnd != 0 {
		return nil
	}
	hudOwner = b
	var regErr error
	classReady.Do(func() {
		var wc wndClassEx
		wc.Size = uint32(unsafe.Sizeof(wc))
		wc.WndProc = syscall.NewCallback(hudWndProc)
		wc.Background = colorWindow + 1
		wc.ClassName = className
		atom, _, err := procRegisterClassExW.Call(uintptr(unsafe.Pointer(&wc)))
		if atom == 0 {
			regErr = err
			return
		}
		b.classAtom = atom
	})
	if regErr != nil && b.classAtom == 0 {
		// class may already exist
	}

	screenW, _, _ := procGetSystemMetrics.Call(smCXScreen)
	x := int(screenW) - 240
	if x < 0 {
		x = 0
	}
	hwnd, _, err := procCreateWindowExW.Call(
		uintptr(wsExTopmost|wsExToolwindow|wsExLayered|wsExNoActivate),
		uintptr(unsafe.Pointer(className)),
		uintptr(unsafe.Pointer(syscall.StringToUTF16Ptr("剩余秒数"))),
		uintptr(wsPopup),
		uintptr(x), 10, 220, 56,
		0, 0, 0, 0,
	)
	if hwnd == 0 {
		return fmt.Errorf("CreateWindowExW: %v", err)
	}
	procSetLayeredWindowAttributes.Call(hwnd, 0, 230, lwaAlpha)
	b.hwnd = hwnd
	procShowWindow.Call(hwnd, swHide)
	return nil
}

func (b *Bar) place() {
	if b.hwnd == 0 {
		return
	}
	screenW, _, _ := procGetSystemMetrics.Call(smCXScreen)
	x := int(screenW) - 240
	if x < 0 {
		x = 0
	}
	procSetWindowPos.Call(b.hwnd, hwndTopmost, uintptr(x), 10, 220, 56, swpNoActivate|swpShowWindow)
}

func (b *Bar) Show() {
	_ = b.Ensure()
	b.mu.Lock()
	b.dismissed = false
	hwnd := b.hwnd
	b.mu.Unlock()
	if hwnd == 0 {
		return
	}
	b.place()
	procShowWindow.Call(hwnd, swShow)
	procInvalidateRect.Call(hwnd, 0, 1)
}

func (b *Bar) ShowAgain(idleText string) error {
	if err := b.Ensure(); err != nil {
		return err
	}
	if idleText == "" {
		idleText = "倒计时"
	}
	b.mu.Lock()
	b.dismissed = false
	b.text = idleText
	b.mu.Unlock()
	b.Show()
	return nil
}

func (b *Bar) SetText(text string) {
	b.mu.Lock()
	b.text = text
	dismissed := b.dismissed
	hwnd := b.hwnd
	b.mu.Unlock()
	if hwnd == 0 {
		return
	}
	procInvalidateRect.Call(hwnd, 0, 1)
	if dismissed {
		return
	}
	procShowWindow.Call(hwnd, swShow)
	procSetWindowPos.Call(hwnd, hwndTopmost, 0, 0, 0, 0, swpNoMove|swpNoSize|swpNoActivate|swpShowWindow)
}

func (b *Bar) SetRemaining(sec int, desc string) {
	text := fmt.Sprintf("%d 秒", sec)
	if desc != "" {
		text = fmt.Sprintf("%d 秒 · %s", sec, desc)
	}
	b.SetText(text)
}

func (b *Bar) Hide() {
	b.mu.Lock()
	hwnd := b.hwnd
	b.mu.Unlock()
	if hwnd != 0 {
		procShowWindow.Call(hwnd, swHide)
	}
}
