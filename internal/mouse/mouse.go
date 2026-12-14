package mouse

import (
	"math/rand"
	"syscall"
	"time"
	"unsafe"

	"mouse/internal/model"
)

var (
	user32           = syscall.NewLazyDLL("user32.dll")
	procSetCursorPos = user32.NewProc("SetCursorPos")
	procMouseEvent   = user32.NewProc("mouse_event")
	procGetAsyncKey  = user32.NewProc("GetAsyncKeyState")
	procGetCursorPos = user32.NewProc("GetCursorPos")
)

const (
	MouseEventLeftDown = 0x0002
	MouseEventLeftUp   = 0x0004
	VKEscape           = 0x1B
	VKSpace            = 0x20
	VKLButton          = 0x01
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

func LeftClick() {
	procMouseEvent.Call(MouseEventLeftDown, 0, 0, 0, 0)
	time.Sleep(8 * time.Millisecond)
	procMouseEvent.Call(MouseEventLeftUp, 0, 0, 0, 0)
}

// ClickAt moves to (x,y), clicks, then restores the cursor so the user barely notices.
func ClickAt(x, y int) {
	ox, oy := GetCursorPos()
	SetCursorPos(x, y)
	LeftClick()
	SetCursorPos(ox, oy)
}

func keyDown(vk int) bool {
	r, _, _ := procGetAsyncKey.Call(uintptr(vk))
	return r&0x8000 != 0
}

func EscapePressed() bool { return keyDown(VKEscape) }
func SpacePressed() bool  { return keyDown(VKSpace) }
func LeftButtonDown() bool { return keyDown(VKLButton) }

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

func ClickInRegion(r model.Region) {
	x, y := RandomPoint(r)
	ClickAt(x, y)
}

// WaitUntilEscapeReleased avoids treating the same Esc keypress as an immediate re-trigger.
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
