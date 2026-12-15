package main

import (
	"context"
	"fmt"
	"sync"
	"time"

	"mouse/internal/hud"
	"mouse/internal/model"
	"mouse/internal/mouse"
	"mouse/internal/picker"
	"mouse/internal/session"
	"mouse/internal/store"

	"github.com/wailsapp/wails/v2/pkg/runtime"
)

type App struct {
	ctx    context.Context
	store  *store.File
	runner *session.Runner
	hud    *hud.Bar

	mu       sync.Mutex
	items    []model.Template
	selected string
	runMode  mouse.ExecMode

	recMu     sync.Mutex
	recording bool
	recStop   chan struct{}
	recClicks []model.ClickTarget
}

type TemplateDTO struct {
	ID      string              `json:"id"`
	Name    string              `json:"name"`
	Mode    string              `json:"mode"`
	Summary string              `json:"summary"`
	Targets []model.ClickTarget `json:"targets"`
}

type StatusDTO struct {
	Running    bool   `json:"running"`
	Mode       string `json:"mode"` // test | idle | standby
	SelectedID string `json:"selectedId"`
	Text       string `json:"text"`
	DataPath   string `json:"dataPath"`
}

func NewApp() *App {
	return &App{
		runner:  session.New(),
		hud:     hud.New(),
		runMode: mouse.ExecTest,
	}
}

func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
	st, err := store.New()
	if err != nil {
		runtime.LogError(ctx, err.Error())
		return
	}
	a.store = st
	items, err := st.Load()
	if err != nil {
		runtime.LogError(ctx, err.Error())
		items = nil
	}
	a.mu.Lock()
	a.items = items
	if a.selected == "" && len(a.items) > 0 {
		a.selected = a.items[0].ID
	}
	a.mu.Unlock()
	a.emitAll()
}

func (a *App) emitAll() {
	if a.ctx == nil {
		return
	}
	runtime.EventsEmit(a.ctx, "templates", a.GetTemplates())
	runtime.EventsEmit(a.ctx, "status", a.GetStatus())
}

func (a *App) GetTemplates() []TemplateDTO {
	a.mu.Lock()
	defer a.mu.Unlock()
	out := make([]TemplateDTO, 0, len(a.items))
	for _, t := range a.items {
		t.Normalize()
		summary := ""
		if t.Mode == model.ModeRecorded {
			summary = fmt.Sprintf("自动识别 · %d 次点击", len(t.Targets))
		} else {
			parts := make([]string, 0, len(t.Targets))
			for _, c := range t.Targets {
				d := c.Description
				if d == "" {
					d = "未命名"
				}
				parts = append(parts, fmt.Sprintf("%s(%ds)", d, c.IntervalSec))
			}
			summary = fmt.Sprintf("手动 · %d 点", len(t.Targets))
			if len(parts) > 0 {
				summary += " · " + joinLimited(parts, 3)
			}
		}
		out = append(out, TemplateDTO{
			ID: t.ID, Name: t.Name, Mode: t.Mode, Summary: summary, Targets: t.Targets,
		})
	}
	return out
}

func joinLimited(parts []string, n int) string {
	if len(parts) <= n {
		s := ""
		for i, p := range parts {
			if i > 0 {
				s += ", "
			}
			s += p
		}
		return s
	}
	s := ""
	for i := 0; i < n; i++ {
		if i > 0 {
			s += ", "
		}
		s += parts[i]
	}
	return s + "…"
}

func (a *App) GetStatus() StatusDTO {
	a.mu.Lock()
	sel := a.selected
	mode := a.runMode
	path := ""
	if a.store != nil {
		path = a.store.Path()
	}
	a.mu.Unlock()

	running := a.runner.Running()
	modeStr := "standby"
	text := "测试模式（待命）"
	if running {
		m := a.runner.Mode()
		if m == mouse.ExecIdle {
			modeStr = "idle"
			text = "挂机模式运行中"
		} else {
			modeStr = "test"
			text = "测试模式运行中"
		}
	} else if mode == mouse.ExecIdle {
		modeStr = "standby"
	}

	if sel != "" && !running {
		if t, ok := a.find(sel); ok {
			text = fmt.Sprintf("测试模式（待命）· %s", t.Name)
		}
	}
	return StatusDTO{
		Running: running, Mode: modeStr, SelectedID: sel, Text: text, DataPath: path,
	}
}

func (a *App) SelectTemplate(id string) {
	a.mu.Lock()
	a.selected = id
	a.mu.Unlock()
	a.emitAll()
}

func (a *App) find(id string) (model.Template, bool) {
	a.mu.Lock()
	defer a.mu.Unlock()
	for _, t := range a.items {
		if t.ID == id {
			t.Normalize()
			return t, true
		}
	}
	return model.Template{}, false
}

func (a *App) DeleteTemplate(id string) error {
	if a.runner.Running() {
		return fmt.Errorf("请先停止当前任务")
	}
	a.mu.Lock()
	idx := -1
	for i, t := range a.items {
		if t.ID == id {
			idx = i
			break
		}
	}
	if idx < 0 {
		a.mu.Unlock()
		return fmt.Errorf("未找到模板")
	}
	a.items = append(a.items[:idx], a.items[idx+1:]...)
	if a.selected == id {
		a.selected = ""
	}
	err := a.store.Save(a.items)
	a.mu.Unlock()
	if err != nil {
		return err
	}
	a.emitAll()
	return nil
}

func (a *App) RenameTemplate(id, name string) error {
	if a.runner.Running() {
		return fmt.Errorf("请先停止当前任务")
	}
	if name == "" {
		return fmt.Errorf("名称不能为空")
	}
	a.mu.Lock()
	idx := -1
	for i, t := range a.items {
		if t.ID == id {
			idx = i
			break
		}
	}
	if idx < 0 {
		a.mu.Unlock()
		return fmt.Errorf("未找到模板")
	}
	a.items[idx].Name = name
	err := a.store.Save(a.items)
	a.mu.Unlock()
	if err != nil {
		return err
	}
	a.emitAll()
	return nil
}

// PickRegion hides the main window and opens the region picker.
func (a *App) PickRegion() (model.Region, error) {
	if a.runner.Running() {
		return model.Region{}, fmt.Errorf("请先停止当前任务")
	}
	runtime.WindowHide(a.ctx)
	defer runtime.WindowShow(a.ctx)
	r, ok, err := picker.Pick()
	if err != nil {
		return model.Region{}, err
	}
	if !ok {
		return model.Region{}, fmt.Errorf("已取消框选")
	}
	return r, nil
}

func (a *App) CreateManual(name string, targets []model.ClickTarget) error {
	if a.runner.Running() {
		return fmt.Errorf("请先停止当前任务")
	}
	if name == "" || len(targets) == 0 {
		return fmt.Errorf("名称与点击点不能为空")
	}
	t := model.Template{
		ID:      fmt.Sprintf("%d", time.Now().UnixNano()),
		Name:    name,
		Mode:    model.ModeManual,
		Targets: targets,
	}
	if !t.Valid() {
		return fmt.Errorf("模板无效，请检查每个点的区域与间隔")
	}
	a.mu.Lock()
	a.items = append(a.items, t)
	a.selected = t.ID
	err := a.store.Save(a.items)
	a.mu.Unlock()
	if err != nil {
		return err
	}
	a.emitAll()
	return nil
}

func (a *App) CreateRecorded(name string, targets []model.ClickTarget) error {
	if a.runner.Running() {
		return fmt.Errorf("请先停止当前任务")
	}
	if name == "" || len(targets) == 0 {
		return fmt.Errorf("名称与录制点击不能为空")
	}
	t := model.Template{
		ID:      fmt.Sprintf("%d", time.Now().UnixNano()),
		Name:    name,
		Mode:    model.ModeRecorded,
		Targets: targets,
	}
	if !t.Valid() {
		return fmt.Errorf("录制结果无效")
	}
	a.mu.Lock()
	a.items = append(a.items, t)
	a.selected = t.ID
	err := a.store.Save(a.items)
	a.mu.Unlock()
	if err != nil {
		return err
	}
	a.emitAll()
	return nil
}

func (a *App) ReplaceTargets(id string, targets []model.ClickTarget, mode string) error {
	if a.runner.Running() {
		return fmt.Errorf("请先停止当前任务")
	}
	a.mu.Lock()
	idx := -1
	for i, t := range a.items {
		if t.ID == id {
			idx = i
			break
		}
	}
	if idx < 0 {
		a.mu.Unlock()
		return fmt.Errorf("未找到模板")
	}
	a.items[idx].Targets = targets
	if mode != "" {
		a.items[idx].Mode = mode
	}
	a.items[idx].Region = model.Region{}
	a.items[idx].IntervalSec = 0
	err := a.store.Save(a.items)
	a.mu.Unlock()
	if err != nil {
		return err
	}
	a.emitAll()
	return nil
}

// StartRecording begins capturing left clicks until StopRecording / Esc.
func (a *App) StartRecording() error {
	a.recMu.Lock()
	defer a.recMu.Unlock()
	if a.recording {
		return fmt.Errorf("已在录制中")
	}
	if a.runner.Running() {
		return fmt.Errorf("请先停止当前任务")
	}
	a.recording = true
	a.recClicks = nil
	a.recStop = make(chan struct{})
	stop := a.recStop
	go a.recordLoop(stop)
	runtime.EventsEmit(a.ctx, "recording", map[string]any{"active": true, "count": 0})
	return nil
}

func (a *App) recordLoop(stop <-chan struct{}) {
	mouse.WaitUntilLeftReleased()
	mouse.WaitUntilSpaceReleased()
	mouse.WaitUntilEscapeReleased()
	recordStart := time.Now()
	var lastTime time.Time
	have := false
	prevDown := false
	prevSpace := false
	ticker := time.NewTicker(15 * time.Millisecond)
	defer ticker.Stop()
	for {
		select {
		case <-stop:
			return
		case <-ticker.C:
			if mouse.EscapePressed() {
				a.finishRecording(false)
				return
			}
			space := mouse.SpacePressed()
			if space && !prevSpace {
				a.finishRecording(true)
				return
			}
			prevSpace = space
			down := mouse.LeftButtonDown()
			if down && !prevDown {
				x, y := mouse.GetCursorPos()
				now := time.Now()
				delay := 0
				if !have {
					delay = int(now.Sub(recordStart) / time.Millisecond)
					have = true
				} else {
					delay = int(now.Sub(lastTime) / time.Millisecond)
				}
				if delay < 0 {
					delay = 0
				}
				lastTime = now
				a.recMu.Lock()
				n := len(a.recClicks) + 1
				a.recClicks = append(a.recClicks, model.ClickTarget{
					Description: fmt.Sprintf("录制点%d", n),
					PointX:      x,
					PointY:      y,
					DelayMs:     delay,
				})
				count := len(a.recClicks)
				a.recMu.Unlock()
				runtime.EventsEmit(a.ctx, "recording", map[string]any{
					"active": true, "count": count, "x": x, "y": y, "delayMs": delay,
				})
			}
			prevDown = down
		}
	}
}

func (a *App) finishRecording(save bool) {
	a.recMu.Lock()
	if !a.recording {
		a.recMu.Unlock()
		return
	}
	a.recording = false
	if a.recStop != nil {
		select {
		case <-a.recStop:
		default:
			close(a.recStop)
		}
	}
	clicks := append([]model.ClickTarget(nil), a.recClicks...)
	a.recMu.Unlock()
	runtime.EventsEmit(a.ctx, "recording", map[string]any{
		"active": false, "saved": save, "clicks": clicks, "count": len(clicks),
	})
}

func (a *App) StopRecording() []model.ClickTarget {
	a.finishRecording(true)
	a.recMu.Lock()
	defer a.recMu.Unlock()
	return append([]model.ClickTarget(nil), a.recClicks...)
}

func (a *App) CancelRecording() {
	a.finishRecording(false)
}

func (a *App) ModeOrRun(mode string) error {
	var m mouse.ExecMode
	if mode == "idle" {
		m = mouse.ExecIdle
	} else {
		m = mouse.ExecTest
	}
	if a.runner.Running() {
		a.runner.SetMode(m)
		a.mu.Lock()
		a.runMode = m
		a.mu.Unlock()
		name := "测试"
		if m == mouse.ExecIdle {
			name = "挂机"
		}
		a.hud.SetText(name + "模式（已切换）")
		a.emitAll()
		return nil
	}
	return a.start(m)
}

func (a *App) start(mode mouse.ExecMode) error {
	a.mu.Lock()
	if len(a.items) == 0 {
		a.mu.Unlock()
		return fmt.Errorf("还没有模板，请先在「新建」里创建一个")
	}
	sel := a.selected
	if sel == "" {
		sel = a.items[0].ID
		a.selected = sel
	}
	a.mu.Unlock()

	t, ok := a.find(sel)
	if !ok {
		return fmt.Errorf("未找到选中的模板，请先点一下模板卡片")
	}
	t.Normalize()
	if !t.Valid() {
		return fmt.Errorf("模板「%s」无效，请编辑或重建", t.Name)
	}
	if err := a.hud.Ensure(); err != nil {
		return fmt.Errorf("倒计时窗口创建失败: %v", err)
	}
	a.mu.Lock()
	a.runMode = mode
	a.mu.Unlock()
	name := "测试"
	if mode == mouse.ExecIdle {
		name = "挂机"
	}
	_ = a.hud.ShowAgain(name + "模式")
	started := a.runner.Start(t, mode, func(remaining int, desc string) {
		cur := "测试"
		if a.runner.Mode() == mouse.ExecIdle {
			cur = "挂机"
		}
		a.hud.SetRemaining(remaining, cur+" · "+desc)
		if a.ctx != nil {
			runtime.EventsEmit(a.ctx, "tick", map[string]any{
				"remaining": remaining, "desc": desc, "mode": cur,
			})
			runtime.EventsEmit(a.ctx, "status", a.GetStatus())
		}
	}, func() {
		a.hud.Hide()
		a.emitAll()
	})
	if !started {
		a.hud.Hide()
		return fmt.Errorf("无法启动（可能已在运行）")
	}
	a.emitAll()
	return nil
}

func (a *App) Stop() {
	a.runner.Stop()
	a.emitAll()
}

func (a *App) ShowHUD() error {
	text := "倒计时"
	if a.runner.Running() {
		text = "运行中…"
	}
	return a.hud.ShowAgain(text)
}
