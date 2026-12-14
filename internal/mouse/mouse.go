package mouse

import (
	"math/rand"
	"syscall"
	"time"
	"unsafe"

	"mouse/internal/model"
)

// ExecMode controls how auto-clicks move the real cursor.
type ExecMode int

const (
	// ExecIdle 挂机模式：尽量不移动光标（消息点击；失败则闪点后立刻回来）。
	ExecIdle ExecMode = iota
	// ExecTest 测试模式：鼠标移到目标点并留下，方便确认点位。
	ExecTest
)

var (
	user32                     = syscall.NewLazyDLL("user32.dll")
	procSetCursorPos           = user32.NewProc("SetCursorPos")
	procMouseEvent             = user32.NewProc("mouse_event")
	procGetAsyncKey            = user32.NewProc("GetAsyncKeyState")
	procGetCursorPos           = user32.NewProc("GetCursorPos")
	procWindowFromPoint        = user32.NewProc("WindowFromPoint")
	procChildWindowFromPointEx = user32.NewProc("ChildWindowFromPointEx")
	procScreenToClient         = user32.NewProc("ScreenToClient")
	procSendMessageW           = user32.NewProc("SendMessageW")
)

const (
	MouseEventLeftDown = 0x0002
	MouseEventLeftUp   = 0x0004
	VKEscape           = 0x1B
	VKSpace            = 0x20
	VKLButton          = 0x01

	wmMouseMove   = 0x0200
	wmLButtonDown = 0x0201
	wmLButtonUp   = 0x0202
	mkLButton     = 0x0001

	cwpSkipInvisible   = 0x0001
	cwpSkipDisabled    = 0x0002
	cwpSkipTransparent = 0x0004
)

type point struct {
	X, Y int32
}

func SetCursorPos(x, y int) {
	procSetCursorPos.Call(uintptr(x), uintptr(y))
}

func GetCursorPos() (int, int) {
	var p point
	r, _, _ := procGetCursorPos.Call(uintptr(unsafe.Pointer(&p)))
	if r == 0 {
		return 0, 0
	}
	return int(p.X), int(p.Y)
}

func keyDown(vk int) bool {
	r, _, _ := procGetAsyncKey.Call(uintptr(vk))
	return r&0x8000 != 0
}

func EscapePressed() bool  { return keyDown(VKEscape) }
func SpacePressed() bool   { return keyDown(VKSpace) }
func LeftButtonDown() bool { return keyDown(VKLButton) }

func pointToUintptr(p point) uintptr {
	return *(*uintptr)(unsafe.Pointer(&p))
}

func windowAt(x, y int) uintptr {
	pt := point{X: int32(x), Y: int32(y)}
	hwnd, _, _ := procWindowFromPoint.Call(pointToUintptr(pt))
	if hwnd == 0 {
		return 0
	}
	flags := uintptr(cwpSkipInvisible | cwpSkipDisabled | cwpSkipTransparent)
	for i := 0; i < 16; i++ {
		var client point
		client.X, client.Y = int32(x), int32(y)
		procScreenToClient.Call(hwnd, uintptr(unsafe.Pointer(&client)))
		child, _, _ := procChildWindowFromPointEx.Call(hwnd, pointToUintptr(client), flags)
		if child == 0 || child == hwnd {
			break
		}
		hwnd = child
	}
	return hwnd
}

func clickViaMessage(x, y int) bool {
	hwnd := windowAt(x, y)
	if hwnd == 0 {
		return false
	}
	var client point
	client.X, client.Y = int32(x), int32(y)
	procScreenToClient.Call(hwnd, uintptr(unsafe.Pointer(&client)))
	lParam := uintptr(uint32(uint16(client.X)) | uint32(uint16(client.Y))<<16)

	procSendMessageW.Call(hwnd, wmMouseMove, 0, lParam)
	procSendMessageW.Call(hwnd, wmLButtonDown, mkLButton, lParam)
	procSendMessageW.Call(hwnd, wmLButtonUp, 0, lParam)
	return true
}

func clickPhysicalRestore(x, y int) {
	ox, oy := GetCursorPos()
	SetCursorPos(x, y)
	procMouseEvent.Call(MouseEventLeftDown, 0, 0, 0, 0)
	procMouseEvent.Call(MouseEventLeftUp, 0, 0, 0, 0)
	SetCursorPos(ox, oy)
}

func clickPhysicalStay(x, y int) {
	SetCursorPos(x, y)
	procMouseEvent.Call(MouseEventLeftDown, 0, 0, 0, 0)
	time.Sleep(15 * time.Millisecond)
	procMouseEvent.Call(MouseEventLeftUp, 0, 0, 0, 0)
}

// ClickAt clicks (x,y) according to ExecMode.
func ClickAt(x, y int, mode ExecMode) {
	if mode == ExecTest {
		clickPhysicalStay(x, y)
		return
	}
	// 挂机模式
	if clickViaMessage(x, y) {
		return
	}
	clickPhysicalRestore(x, y)
}

func RandomPoint(r model.Region) (int, int) {
	w := r.W
	h := r.H
	if w < 1 {
		w = 1
	}
	if h < 1 {
		h = 1
	}
	return r.X + rand.Intn(w), r.Y + rand.Intn(h)
}

func ClickInRegion(r model.Region, mode ExecMode) {
	x, y := RandomPoint(r)
	ClickAt(x, y, mode)
}

func WaitUntilEscapeReleased() {
	for EscapePressed() {
		time.Sleep(30 * time.Millisecond)
	}
}

func WaitUntilSpaceReleased() {
	for SpacePressed() {
		time.Sleep(30 * time.Millisecond)
	}
}

func WaitUntilLeftReleased() {
	for LeftButtonDown() {
		time.Sleep(10 * time.Millisecond)
	}
}
