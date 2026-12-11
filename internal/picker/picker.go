package picker

import (
	"fmt"
	"runtime"
	"syscall"
	"unsafe"

	"mouse/internal/model"
)

var (
	user32                         = syscall.NewLazyDLL("user32.dll")
	gdi32                          = syscall.NewLazyDLL("gdi32.dll")
	procRegisterClassExW           = user32.NewProc("RegisterClassExW")
	procCreateWindowExW            = user32.NewProc("CreateWindowExW")
	procDestroyWindow              = user32.NewProc("DestroyWindow")
	procShowWindow                 = user32.NewProc("ShowWindow")
	procUpdateWindow               = user32.NewProc("UpdateWindow")
	procGetMessageW                = user32.NewProc("GetMessageW")
	procTranslateMessage           = user32.NewProc("TranslateMessage")
	procDispatchMessageW           = user32.NewProc("DispatchMessageW")
	procDefWindowProcW             = user32.NewProc("DefWindowProcW")
	procSetLayeredWindowAttributes = user32.NewProc("SetLayeredWindowAttributes")
	procInvalidateRect             = user32.NewProc("InvalidateRect")
	procFillRect                   = user32.NewProc("FillRect")
	procFrameRect                  = user32.NewProc("FrameRect")
	procCreateSolidBrush           = gdi32.NewProc("CreateSolidBrush")
	procDeleteObject               = gdi32.NewProc("DeleteObject")
	procSetCapture                 = user32.NewProc("SetCapture")
	procReleaseCapture             = user32.NewProc("ReleaseCapture")
	procGetSystemMetrics           = user32.NewProc("GetSystemMetrics")
	procLoadCursorW                = user32.NewProc("LoadCursorW")
	procPostQuitMessage            = user32.NewProc("PostQuitMessage")
	procSetWindowPos               = user32.NewProc("SetWindowPos")
	procBeginPaint                 = user32.NewProc("BeginPaint")
	procEndPaint                   = user32.NewProc("EndPaint")
)

const (
	wsPopup           = 0x80000000
	wsVisible         = 0x10000000
	wsExTopmost       = 0x00000008
	wsExLayered       = 0x00080000
	wsExToolwindow    = 0x00000080
	lwaAlpha          = 0x00000002
	swShow            = 5
	smXVirtualScreen  = 76
	smYVirtualScreen  = 77
	smCXVirtualScreen = 78
	smCYVirtualScreen = 79
	smCXScreen        = 0
	smCYScreen        = 1
	wmDestroy         = 0x0002
	wmPaint           = 0x000F
	wmKeyDown         = 0x0100
	wmLButtonDown     = 0x0201
	wmLButtonUp       = 0x0202
	wmMouseMove       = 0x0200
	wmEraseBkgnd      = 0x0014
	vkEscape          = 0x1B
	hwndTopmost       = ^uintptr(0)
	swpShowWindow     = 0x0040
	idcCross          = 32515
)

type rect struct {
	Left, Top, Right, Bottom int32
}

type msg struct {
	Hwnd    uintptr
	Message uint32
	WParam  uintptr
	LParam  uintptr
	Time    uint32
	Pt      struct{ X, Y int32 }
}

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

type pickerState struct {
	dragging bool
	ok       bool
	x0, y0   int
	x1, y1   int
	vx, vy   int
	vw, vh   int
}

var (
	state     pickerState
	classAtom uintptr
	className = syscall.StringToUTF16Ptr("MouseRegionPickerClass")
)

func systemMetric(idx int) int {
	r, _, _ := procGetSystemMetrics.Call(uintptr(idx))
	return int(r)
}

func wndProc(hwnd uintptr, msg uint32, wParam, lParam uintptr) uintptr {
	switch msg {
	case wmEraseBkgnd:
		return 1
	case wmPaint:
		var ps paintStruct
		hdc, _, _ := procBeginPaint.Call(hwnd, uintptr(unsafe.Pointer(&ps)))
		paint(hdc)
		procEndPaint.Call(hwnd, uintptr(unsafe.Pointer(&ps)))
		return 0
	case wmLButtonDown:
		state.dragging = true
		state.x0 = state.vx + int(int16(lParam&0xFFFF))
		state.y0 = state.vy + int(int16((lParam>>16)&0xFFFF))
		state.x1, state.y1 = state.x0, state.y0
		procSetCapture.Call(hwnd)
		procInvalidateRect.Call(hwnd, 0, 1)
		return 0
	case wmMouseMove:
		if state.dragging {
			state.x1 = state.vx + int(int16(lParam&0xFFFF))
			state.y1 = state.vy + int(int16((lParam>>16)&0xFFFF))
			procInvalidateRect.Call(hwnd, 0, 1)
		}
		return 0
	case wmLButtonUp:
		if state.dragging {
			state.dragging = false
			state.x1 = state.vx + int(int16(lParam&0xFFFF))
			state.y1 = state.vy + int(int16((lParam>>16)&0xFFFF))
			procReleaseCapture.Call()
			r := normalize(state.x0, state.y0, state.x1, state.y1)
			if r.W >= 2 && r.H >= 2 {
				state.ok = true
				procDestroyWindow.Call(hwnd)
			} else {
				procInvalidateRect.Call(hwnd, 0, 1)
			}
		}
		return 0
	case wmKeyDown:
		if wParam == vkEscape {
			state.ok = false
			procDestroyWindow.Call(hwnd)
			return 0
		}
	case wmDestroy:
		procPostQuitMessage.Call(0)
		return 0
	}
	r, _, _ := procDefWindowProcW.Call(hwnd, uintptr(msg), wParam, lParam)
	return r
}

func paint(hdc uintptr) {
	brushBg, _, _ := procCreateSolidBrush.Call(0x000000)
	brushSel, _, _ := procCreateSolidBrush.Call(0x00AAFF)
	defer procDeleteObject.Call(brushBg)
	defer procDeleteObject.Call(brushSel)

	full := rect{0, 0, int32(state.vw), int32(state.vh)}
	procFillRect.Call(hdc, uintptr(unsafe.Pointer(&full)), brushBg)

	if state.dragging || state.x0 != state.x1 || state.y0 != state.y1 {
		r := normalize(state.x0, state.y0, state.x1, state.y1)
		local := rect{
			Left:   int32(r.X - state.vx),
			Top:    int32(r.Y - state.vy),
			Right:  int32(r.X - state.vx + r.W),
			Bottom: int32(r.Y - state.vy + r.H),
		}
		brushClear, _, _ := procCreateSolidBrush.Call(0x404040)
		procFillRect.Call(hdc, uintptr(unsafe.Pointer(&local)), brushClear)
		procDeleteObject.Call(brushClear)
		procFrameRect.Call(hdc, uintptr(unsafe.Pointer(&local)), brushSel)
	}
}

func normalize(x0, y0, x1, y1 int) model.Region {
	left, right := x0, x1
	if right < left {
		left, right = right, left
	}
	top, bottom := y0, y1
	if bottom < top {
		top, bottom = bottom, top
	}
	return model.Region{X: left, Y: top, W: right - left, H: bottom - top}
}

func ensureClass() error {
	if classAtom != 0 {
		return nil
	}
	cursor, _, _ := procLoadCursorW.Call(0, uintptr(idcCross))
	var wc wndClassEx
	wc.Size = uint32(unsafe.Sizeof(wc))
	wc.WndProc = syscall.NewCallback(wndProc)
	wc.Cursor = cursor
	wc.ClassName = className
	atom, _, err := procRegisterClassExW.Call(uintptr(unsafe.Pointer(&wc)))
	if atom == 0 {
		// Class may already exist from a previous pick on another thread layout.
		return fmt.Errorf("RegisterClassExW: %v", err)
	}
	classAtom = atom
	return nil
}

// Pick shows a fullscreen translucent overlay on a dedicated OS thread.
// Drag a rectangle to confirm; Esc cancels.
func Pick() (model.Region, bool, error) {
	type result struct {
		r   model.Region
		ok  bool
		err error
	}
	ch := make(chan result, 1)
	go func() {
		runtime.LockOSThread()
		defer runtime.UnlockOSThread()
		r, ok, err := pickOnThread()
		ch <- result{r, ok, err}
	}()
	res := <-ch
	return res.r, res.ok, res.err
}

func pickOnThread() (model.Region, bool, error) {
	if err := ensureClass(); err != nil {
		// Ignore already-exists by retrying create; RegisterClass fails if exists.
		// Fall through — CreateWindowEx still works if class exists.
	}

	state = pickerState{
		vx: systemMetric(smXVirtualScreen),
		vy: systemMetric(smYVirtualScreen),
		vw: systemMetric(smCXVirtualScreen),
		vh: systemMetric(smCYVirtualScreen),
	}
	if state.vw <= 0 || state.vh <= 0 {
		state.vx, state.vy = 0, 0
		state.vw = systemMetric(smCXScreen)
		state.vh = systemMetric(smCYScreen)
	}

	// Ensure class exists (first call or after failed ensure).
	if classAtom == 0 {
		cursor, _, _ := procLoadCursorW.Call(0, uintptr(idcCross))
		var wc wndClassEx
		wc.Size = uint32(unsafe.Sizeof(wc))
		wc.WndProc = syscall.NewCallback(wndProc)
		wc.Cursor = cursor
		wc.ClassName = className
		atom, _, _ := procRegisterClassExW.Call(uintptr(unsafe.Pointer(&wc)))
		classAtom = atom
	}

	hwnd, _, err := procCreateWindowExW.Call(
		uintptr(wsExTopmost|wsExLayered|wsExToolwindow),
		uintptr(unsafe.Pointer(className)),
		uintptr(unsafe.Pointer(syscall.StringToUTF16Ptr("框选点击区域 — 拖拽选择，Esc 取消"))),
		uintptr(wsPopup|wsVisible),
		uintptr(state.vx),
		uintptr(state.vy),
		uintptr(state.vw),
		uintptr(state.vh),
		0, 0, 0, 0,
	)
	if hwnd == 0 {
		return model.Region{}, false, fmt.Errorf("CreateWindowExW: %v", err)
	}

	procSetLayeredWindowAttributes.Call(hwnd, 0, 140, lwaAlpha)
	procSetWindowPos.Call(hwnd, hwndTopmost, uintptr(state.vx), uintptr(state.vy), uintptr(state.vw), uintptr(state.vh), swpShowWindow)
	procShowWindow.Call(hwnd, swShow)
	procUpdateWindow.Call(hwnd)

	var m msg
	for {
		ret, _, _ := procGetMessageW.Call(uintptr(unsafe.Pointer(&m)), 0, 0, 0)
		if int32(ret) <= 0 {
			break
		}
		procTranslateMessage.Call(uintptr(unsafe.Pointer(&m)))
		procDispatchMessageW.Call(uintptr(unsafe.Pointer(&m)))
	}

	if !state.ok {
		return model.Region{}, false, nil
	}
	r := normalize(state.x0, state.y0, state.x1, state.y1)
	if !r.Valid() {
		return model.Region{}, false, nil
	}
	return r, true, nil
}
