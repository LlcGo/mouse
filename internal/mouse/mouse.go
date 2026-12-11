package mouse

import (
	"math/rand"
	"syscall"
	"time"

	"mouse/internal/model"
)

var (
	user32           = syscall.NewLazyDLL("user32.dll")
	procSetCursorPos = user32.NewProc("SetCursorPos")
	procMouseEvent   = user32.NewProc("mouse_event")
	procGetAsyncKey  = user32.NewProc("GetAsyncKeyState")
)

const (
	MouseEventLeftDown = 0x0002
	MouseEventLeftUp   = 0x0004
	VKEscape           = 0x1B
)

func SetCursorPos(x, y int) {
	procSetCursorPos.Call(uintptr(x), uintptr(y))
}

func LeftClick() {
	procMouseEvent.Call(MouseEventLeftDown, 0, 0, 0, 0)
	time.Sleep(20 * time.Millisecond)
	procMouseEvent.Call(MouseEventLeftUp, 0, 0, 0, 0)
}

func EscapePressed() bool {
	r, _, _ := procGetAsyncKey.Call(uintptr(VKEscape))
	return r&0x8000 != 0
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

func ClickInRegion(r model.Region) {
	x, y := RandomPoint(r)
	SetCursorPos(x, y)
	LeftClick()
}

// WaitUntilEscapeReleased avoids treating the same Esc keypress as an immediate re-trigger.
func WaitUntilEscapeReleased() {
	for EscapePressed() {
		time.Sleep(30 * time.Millisecond)
	}
}
