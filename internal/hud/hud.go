package hud

import (
	"fmt"
	"runtime"
	"sync"
	"syscall"
	"unsafe"
)

var (
	user32                         = syscall.NewLazyDLL("user32.dll")
	gdi32                          = syscall.NewLazyDLL("gdi32.dll")
	procRegisterClassExW           = user32.NewProc("RegisterClassExW")
	procCreateWindowExW            = user32.NewProc("CreateWindowExW")
	procShowWindow                 = user32.NewProc("ShowWindow")
	procSetWindowPos               = user32.NewProc("SetWindowPos")
	procDefWindowProcW             = user32.NewProc("DefWindowProcW")
	procGetSystemMetrics           = user32.NewProc("GetSystemMetrics")
	procSetLayeredWindowAttributes = user32.NewProc("SetLayeredWindowAttributes")
	procInvalidateRect             = user32.NewProc("InvalidateRect")
	procBeginPaint                 = user32.NewProc("BeginPaint")
	procEndPaint                   = user32.NewProc("EndPaint")
	procFillRect                   = user32.NewProc("FillRect")
	procCreateSolidBrush           = gdi32.NewProc("CreateSolidBrush")
	procDeleteObject               = gdi32.NewProc("DeleteObject")
	procCreateFontW                = gdi32.NewProc("CreateFontW")
	procSelectObject               = gdi32.NewProc("SelectObject")
	procSetBkMode                  = gdi32.NewProc("SetBkMode")
	procSetTextColor               = gdi32.NewProc("SetTextColor")
	procDrawTextW                  = user32.NewProc("DrawTextW")
	procGetClientRect              = user32.NewProc("GetClientRect")
	procGetMessageW                = user32.NewProc("GetMessageW")
	procTranslateMessage           = user32.NewProc("TranslateMessage")
	procDispatchMessageW           = user32.NewProc("DispatchMessageW")
	procPostMessageW               = user32.NewProc("PostMessageW")
)

const (
	wsPopup        = 0x80000000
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
	swpNoMove      = 0x0002
	swpNoSize      = 0x0001
	wmClose        = 0x0010
	wmDestroy      = 0x0002
	wmPaint        = 0x000F
	wmEraseBkgnd   = 0x0014
	smCXScreen     = 0
	dtCenter       = 0x00000001
	dtVCenter      = 0x00000004
	dtWordBreak    = 0x00000010
	dtNoClip       = 0x00000100
	transparent    = 1
	colorWindow    = 5
	wmUser         = 0x0400
	fwBold         = 700
	defaultCharset = 1
	outTTOnly      = 3
	clipDefault    = 0
	clearTypeQual  = 5
	ffDontCare     = 0

	msgShow = wmUser + 1
	msgHide = wmUser + 2
	msgText = wmUser + 3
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

type msg struct {
	Hwnd    uintptr
	Message uint32
	WParam  uintptr
	LParam  uintptr
	Time    uint32
	Pt      struct{ X, Y int32 }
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

// Bar is a tiny always-on-top countdown strip with its own Win32 message loop.
type Bar struct {
	mu        sync.Mutex
	hwnd      uintptr
	text      string
	dismissed bool
	started   bool
	readyCh   chan struct{}
	readyErr  error
}

var (
	hudOwner  *Bar
	className = syscall.StringToUTF16Ptr("MouseCountdownHUD")
)

func New() *Bar {
	return &Bar{text: "—", readyCh: make(chan struct{})}
}

func hudWndProc(hwnd uintptr, message uint32, wParam, lParam uintptr) uintptr {
	switch message {
	case wmEraseBkgnd:
		return 1
	case wmPaint:
		var ps paintStruct
		hdc, _, _ := procBeginPaint.Call(hwnd, uintptr(unsafe.Pointer(&ps)))
		var rc rect
		procGetClientRect.Call(hwnd, uintptr(unsafe.Pointer(&rc)))
		brush, _, _ := procCreateSolidBrush.Call(0x2A2118)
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
		h := int(rc.Bottom - rc.Top)
		// Negative height = character height; fill most of the bar.
		fontH := -(h * 58 / 100)
		if fontH > -28 {
			fontH = -28
		}
		if len([]rune(text)) > 12 {
			fontH = -(h * 42 / 100)
			if fontH > -22 {
				fontH = -22
			}
		}
		face := syscall.StringToUTF16Ptr("Segoe UI")
		font, _, _ := procCreateFontW.Call(
			uintptr(fontH), 0, 0, 0, fwBold,
			0, 0, 0, defaultCharset, outTTOnly, clipDefault, clearTypeQual, ffDontCare,
			uintptr(unsafe.Pointer(face)),
		)
		old, _, _ := procSelectObject.Call(hdc, font)
		ptr := syscall.StringToUTF16Ptr(text)
		procDrawTextW.Call(
			hdc, uintptr(unsafe.Pointer(ptr)), uintptr(^uint32(0)), uintptr(unsafe.Pointer(&rc)),
			dtCenter|dtVCenter|dtWordBreak|dtNoClip,
		)
		procSelectObject.Call(hdc, old)
		if font != 0 {
			procDeleteObject.Call(font)
		}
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
	case msgShow:
		placeWindow(hwnd)
		procShowWindow.Call(hwnd, swShow)
		procInvalidateRect.Call(hwnd, 0, 1)
		return 0
	case msgHide:
		procShowWindow.Call(hwnd, swHide)
		return 0
	case msgText:
		procInvalidateRect.Call(hwnd, 0, 1)
		if hudOwner != nil {
			hudOwner.mu.Lock()
			dismissed := hudOwner.dismissed
			hudOwner.mu.Unlock()
			if !dismissed {
				procShowWindow.Call(hwnd, swShow)
				procSetWindowPos.Call(hwnd, hwndTopmost, 0, 0, 0, 0, swpNoMove|swpNoSize|swpNoActivate|swpShowWindow)
			}
		}
		return 0
	}
	r, _, _ := procDefWindowProcW.Call(hwnd, uintptr(message), wParam, lParam)
	return r
}

func placeWindow(hwnd uintptr) {
	screenW, _, _ := procGetSystemMetrics.Call(smCXScreen)
	x := int(screenW) - 280
	if x < 0 {
		x = 0
	}
	procSetWindowPos.Call(hwnd, hwndTopmost, uintptr(x), 12, 260, 64, swpNoActivate|swpShowWindow)
}

func (b *Bar) Ensure() error {
	b.mu.Lock()
	if b.hwnd != 0 {
		b.mu.Unlock()
		return nil
	}
	if !b.started {
		b.started = true
		b.mu.Unlock()
		go b.loop()
	} else {
		b.mu.Unlock()
	}
	<-b.readyCh
	return b.readyErr
}

func (b *Bar) loop() {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	hudOwner = b
	var wc wndClassEx
	wc.Size = uint32(unsafe.Sizeof(wc))
	wc.WndProc = syscall.NewCallback(hudWndProc)
	wc.Background = colorWindow + 1
	wc.ClassName = className
	_, _, _ = procRegisterClassExW.Call(uintptr(unsafe.Pointer(&wc)))

	screenW, _, _ := procGetSystemMetrics.Call(smCXScreen)
	x := int(screenW) - 280
	if x < 0 {
		x = 0
	}
	hwnd, _, err := procCreateWindowExW.Call(
		uintptr(wsExTopmost|wsExToolwindow|wsExLayered|wsExNoActivate),
		uintptr(unsafe.Pointer(className)),
		uintptr(unsafe.Pointer(syscall.StringToUTF16Ptr("剩余秒数"))),
		uintptr(wsPopup),
		uintptr(x), 12, 260, 64,
		0, 0, 0, 0,
	)
	if hwnd == 0 {
		b.readyErr = fmt.Errorf("CreateWindowExW: %v", err)
		close(b.readyCh)
		return
	}
	procSetLayeredWindowAttributes.Call(hwnd, 0, 235, lwaAlpha)
	procShowWindow.Call(hwnd, swHide)

	b.mu.Lock()
	b.hwnd = hwnd
	b.mu.Unlock()
	close(b.readyCh)

	var m msg
	for {
		ret, _, _ := procGetMessageW.Call(uintptr(unsafe.Pointer(&m)), 0, 0, 0)
		if int32(ret) <= 0 {
			return
		}
		procTranslateMessage.Call(uintptr(unsafe.Pointer(&m)))
		procDispatchMessageW.Call(uintptr(unsafe.Pointer(&m)))
	}
}

func (b *Bar) post(msgID uint32) {
	b.mu.Lock()
	hwnd := b.hwnd
	b.mu.Unlock()
	if hwnd == 0 {
		return
	}
	procPostMessageW.Call(hwnd, uintptr(msgID), 0, 0)
}

func (b *Bar) Show() {
	_ = b.Ensure()
	b.mu.Lock()
	b.dismissed = false
	b.mu.Unlock()
	b.post(msgShow)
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
	b.post(msgText)
	b.post(msgShow)
	return nil
}

func (b *Bar) SetText(text string) {
	b.mu.Lock()
	b.text = text
	hwnd := b.hwnd
	b.mu.Unlock()
	if hwnd == 0 {
		return
	}
	b.post(msgText)
}

func (b *Bar) SetRemaining(sec int, desc string) {
	text := fmt.Sprintf("%d 秒", sec)
	if desc != "" {
		text = fmt.Sprintf("%d 秒 · %s", sec, desc)
	}
	b.SetText(text)
}

func (b *Bar) Hide() {
	b.post(msgHide)
}
