package main

import (
	"flag"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"
	"unsafe"
)

var (
	user32           = syscall.NewLazyDLL("user32.dll")
	procSetCursorPos = user32.NewProc("SetCursorPos")
	procMouseEvent   = user32.NewProc("mouse_event")
	procGetCursorPos = user32.NewProc("GetCursorPos")
	procGetAsyncKey  = user32.NewProc("GetAsyncKeyState")
)

const (
	mouseEventLeftDown = 0x0002
	mouseEventLeftUp   = 0x0004
	vkEscape           = 0x1B
	vkF8               = 0x77
)

type point struct {
	X, Y int32
}

func setCursorPos(x, y int) error {
	r, _, err := procSetCursorPos.Call(uintptr(x), uintptr(y))
	if r == 0 {
		return err
	}
	return nil
}

func getCursorPos() (int, int, error) {
	var p point
	r, _, err := procGetCursorPos.Call(uintptr(unsafe.Pointer(&p)))
	if r == 0 {
		return 0, 0, err
	}
	return int(p.X), int(p.Y), nil
}

func leftClick() {
	procMouseEvent.Call(mouseEventLeftDown, 0, 0, 0, 0)
	time.Sleep(20 * time.Millisecond)
	procMouseEvent.Call(mouseEventLeftUp, 0, 0, 0, 0)
}

func keyPressed(vk int) bool {
	r, _, _ := procGetAsyncKey.Call(uintptr(vk))
	return r&0x8000 != 0
}

func main() {
	x := flag.Int("x", -1, "点击的 X 坐标（屏幕像素）")
	y := flag.Int("y", -1, "点击的 Y 坐标（屏幕像素）")
	interval := flag.Duration("interval", time.Second, "点击间隔，例如 500ms、1s、2s")
	count := flag.Int("count", 0, "点击次数，0 表示一直点到手动停止")
	delay := flag.Duration("delay", 3*time.Second, "开始前倒计时")
	capture := flag.Bool("capture", false, "启动后用当前鼠标位置作为点击坐标")
	flag.Parse()

	if *interval <= 0 {
		fmt.Fprintln(os.Stderr, "interval 必须大于 0")
		os.Exit(1)
	}

	clickX, clickY := *x, *y
	if *capture || clickX < 0 || clickY < 0 {
		fmt.Println("请把鼠标移到要点击的位置，3 秒后自动读取坐标…")
		for i := 3; i >= 1; i-- {
			fmt.Printf("  %d…\n", i)
			time.Sleep(time.Second)
		}
		var err error
		clickX, clickY, err = getCursorPos()
		if err != nil {
			fmt.Fprintf(os.Stderr, "读取鼠标位置失败: %v\n", err)
			os.Exit(1)
		}
	}

	fmt.Printf("目标坐标: (%d, %d)\n", clickX, clickY)
	fmt.Printf("点击间隔: %v\n", *interval)
	if *count > 0 {
		fmt.Printf("计划次数: %d\n", *count)
	} else {
		fmt.Println("计划次数: 无限（按 Esc 或 F8 停止）")
	}

	if *delay > 0 {
		fmt.Printf("\n%d 秒后开始，期间可取消（Ctrl+C）…\n", int(delay.Seconds()))
		deadline := time.Now().Add(*delay)
		for time.Now().Before(deadline) {
			if keyPressed(vkEscape) {
				fmt.Println("已取消")
				return
			}
			time.Sleep(50 * time.Millisecond)
		}
	}

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)

	fmt.Println("开始点击。按 Esc / F8 / Ctrl+C 停止。")
	ticker := time.NewTicker(*interval)
	defer ticker.Stop()

	n := 0
	doClick := func() bool {
		if err := setCursorPos(clickX, clickY); err != nil {
			fmt.Fprintf(os.Stderr, "移动鼠标失败: %v\n", err)
			return false
		}
		leftClick()
		n++
		fmt.Printf("\r已点击 %d 次", n)
		if *count > 0 && n >= *count {
			fmt.Println("\n达到指定次数，结束。")
			return false
		}
		return true
	}

	if !doClick() {
		return
	}

	for {
		select {
		case <-stop:
			fmt.Println("\n已停止。")
			return
		case <-ticker.C:
			if keyPressed(vkEscape) || keyPressed(vkF8) {
				fmt.Println("\n已停止。")
				return
			}
			if !doClick() {
				return
			}
		}
	}
}
