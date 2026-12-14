package main

//go:generate go run github.com/akavel/rsrc@v0.10.2 -manifest app.manifest -ico app.ico -o rsrc.syso

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"sync"
	"time"

	"mouse/internal/hud"
	"mouse/internal/model"
	"mouse/internal/mouse"
	"mouse/internal/picker"
	"mouse/internal/session"
	"mouse/internal/store"

	"github.com/lxn/walk"
	. "github.com/lxn/walk/declarative"
)

type app struct {
	store      *store.File
	runner     *session.Runner
	hud        *hud.Bar
	items      []model.Template
	mainWin    *walk.MainWindow
	list       *walk.ListBox
	status     *walk.Label
	btnRunIdle *walk.PushButton
	btnRunTest *walk.PushButton
	runMode    mouse.ExecMode // meaningful while runner is active
}

func main() {
	st, err := store.New()
	if err != nil {
		walk.MsgBox(nil, "错误", err.Error(), walk.MsgBoxIconError)
		return
	}
	items, err := st.Load()
	if err != nil {
		walk.MsgBox(nil, "错误", "读取 templates.json 失败: "+err.Error(), walk.MsgBoxIconError)
		return
	}

	a := &app{
		store:  st,
		runner: session.New(),
		hud:    hud.New(),
		items:  items,
	}

	modelNames := a.listStrings()

	appIcon := loadAppIcon()

	if err := (MainWindow{
		AssignTo: &a.mainWin,
		Title:    "鼠标区域点击器",
		Icon:     appIcon,
		MinSize:  Size{Width: 420, Height: 320},
		Size:     Size{Width: 480, Height: 360},
		Layout:   VBox{},
		Children: []Widget{
			Label{Text: "模板列表（默认测试模式；要点「挂机模式」才会挂机）"},
			ListBox{
				AssignTo: &a.list,
				Model:    modelNames,
				OnCurrentIndexChanged: func() {
					a.refreshStatus()
				},
			},
			Composite{
				Layout: HBox{},
				Children: []Widget{
					PushButton{Text: "新建", OnClicked: a.onCreate},
					PushButton{Text: "编辑", OnClicked: a.onEdit},
					PushButton{Text: "删除", OnClicked: a.onDelete},
					HSpacer{},
					PushButton{AssignTo: &a.btnRunTest, Text: "测试模式", OnClicked: func() { a.onRun(mouse.ExecTest) }},
					PushButton{AssignTo: &a.btnRunIdle, Text: "挂机模式", OnClicked: func() { a.onRun(mouse.ExecIdle) }},
					PushButton{Text: "停止", OnClicked: a.onStop},
					PushButton{Text: "显示倒计时", OnClicked: a.onShowHUD},
				},
			},
			Label{AssignTo: &a.status, Text: "状态: 测试模式（待命）"},
			Label{Text: "测试=鼠标移过去核对点位 · 挂机=尽量不挪鼠标 · 关掉倒数后需点「显示倒计时」 · 数据: " + st.Path()},
		},
	}.Create()); err != nil {
		panic(err)
	}

	a.refreshStatus()
	a.mainWin.Run()
}

func loadAppIcon() *walk.Icon {
	// Prefer icon embedded in the executable (via rsrc.syso).
	if ico, err := walk.NewIconFromResourceId(2); err == nil {
		return ico
	}
	// Fallback: app.ico beside the executable / working directory.
	candidates := []string{"app.ico"}
	if exe, err := os.Executable(); err == nil {
		candidates = append([]string{filepath.Join(filepath.Dir(exe), "app.ico")}, candidates...)
	}
	for _, p := range candidates {
		if ico, err := walk.NewIconFromFile(p); err == nil {
			return ico
		}
	}
	return nil
}

func (a *app) listStrings() []string {
	out := make([]string, len(a.items))
	for i, t := range a.items {
		t.Normalize()
		if t.Mode == model.ModeRecorded {
			out[i] = fmt.Sprintf("%s  |  自动识别  |  %d 次点击", t.Name, len(t.Targets))
			continue
		}
		parts := make([]string, 0, len(t.Targets))
		for _, c := range t.Targets {
			d := c.Description
			if d == "" {
				d = "未命名"
			}
			parts = append(parts, fmt.Sprintf("%s(%ds)", d, c.IntervalSec))
		}
		out[i] = fmt.Sprintf("%s  |  手动  |  %d点: %v", t.Name, len(t.Targets), parts)
	}
	return out
}

func (a *app) reloadList(keepID string) {
	strings := a.listStrings()
	_ = a.list.SetModel(strings)
	if keepID != "" {
		for i, t := range a.items {
			if t.ID == keepID {
				_ = a.list.SetCurrentIndex(i)
				a.refreshStatus()
				return
			}
		}
	}
	if len(a.items) > 0 {
		_ = a.list.SetCurrentIndex(0)
	}
	a.refreshStatus()
}

func (a *app) selected() (model.Template, int, bool) {
	if a.list == nil {
		return model.Template{}, -1, false
	}
	i := a.list.CurrentIndex()
	if i < 0 || i >= len(a.items) {
		return model.Template{}, -1, false
	}
	t := a.items[i]
	t.Normalize()
	return t, i, true
}

func (a *app) statusText() string {
	if a.runner.Running() {
		if a.runMode == mouse.ExecIdle {
			return "状态: 挂机模式运行中（Esc / 停止）"
		}
		return "状态: 测试模式运行中（Esc / 停止）"
	}
	if t, _, ok := a.selected(); ok {
		return fmt.Sprintf("状态: 测试模式（待命）· 已选中「%s」（%d 点）", t.Name, len(t.Targets))
	}
	return "状态: 测试模式（待命）· 未选中模板"
}

func (a *app) refreshStatus() {
	if a.status != nil {
		_ = a.status.SetText(a.statusText())
	}
}

func (a *app) persist() bool {
	if err := a.store.Save(a.items); err != nil {
		walk.MsgBox(a.mainWin, "错误", "保存失败: "+err.Error(), walk.MsgBoxIconError)
		return false
	}
	return true
}

func (a *app) onCreate() {
	if a.runner.Running() {
		walk.MsgBox(a.mainWin, "提示", "请先停止当前任务", walk.MsgBoxIconInformation)
		return
	}
	mode, ok := a.chooseCreateMode()
	if !ok {
		return
	}

	var t model.Template
	switch mode {
	case model.ModeRecorded:
		name, ok := a.askName("新建（自动识别）", "录制模板")
		if !ok {
			return
		}
		targets, ok := a.recordTargets()
		if !ok {
			return
		}
		t = model.Template{
			ID:      fmt.Sprintf("%d", time.Now().UnixNano()),
			Name:    name,
			Mode:    model.ModeRecorded,
			Targets: targets,
		}
	default:
		name, count, ok := a.editMeta("新建（手动框选）", "新模板", 1)
		if !ok {
			return
		}
		targets, ok := a.collectTargets(count)
		if !ok {
			return
		}
		t = model.Template{
			ID:      fmt.Sprintf("%d", time.Now().UnixNano()),
			Name:    name,
			Mode:    model.ModeManual,
			Targets: targets,
		}
	}

	a.items = append(a.items, t)
	if !a.persist() {
		a.items = a.items[:len(a.items)-1]
		return
	}
	a.reloadList(t.ID)
}

func (a *app) onEdit() {
	if a.runner.Running() {
		walk.MsgBox(a.mainWin, "提示", "请先停止当前任务", walk.MsgBoxIconInformation)
		return
	}
	t, idx, ok := a.selected()
	if !ok {
		walk.MsgBox(a.mainWin, "提示", "请先选中一个模板", walk.MsgBoxIconInformation)
		return
	}

	if t.Mode == model.ModeRecorded {
		name, ok := a.askName("编辑（自动识别）", t.Name)
		if !ok {
			return
		}
		reRec := walk.MsgBox(a.mainWin, "重新录制",
			"是否重新自动识别录制？\n选「是」清空旧操作并重录；选「否」只改名称。",
			walk.MsgBoxYesNo|walk.MsgBoxIconQuestion)
		targets := t.Targets
		if reRec == walk.DlgCmdYes {
			newTargets, ok := a.recordTargets()
			if !ok {
				return
			}
			targets = newTargets
		}
		t.Name = name
		t.Mode = model.ModeRecorded
		t.Targets = targets
		t.Region = model.Region{}
		t.IntervalSec = 0
		a.items[idx] = t
		if !a.persist() {
			return
		}
		a.reloadList(t.ID)
		return
	}

	name, count, ok := a.editMeta("编辑（手动框选）", t.Name, len(t.Targets))
	if !ok {
		return
	}
	rePick := walk.MsgBox(a.mainWin, "点击点",
		"是否重新设置全部点击点（框选 → 秒数 → 描述）？\n选「是」按新的点击次数重录；选「否」只改名称，保留原点击点。",
		walk.MsgBoxYesNo|walk.MsgBoxIconQuestion)
	targets := t.Targets
	if rePick == walk.DlgCmdYes {
		newTargets, ok := a.collectTargets(count)
		if !ok {
			return
		}
		targets = newTargets
	}
	t.Name = name
	t.Mode = model.ModeManual
	t.Targets = targets
	t.Region = model.Region{}
	t.IntervalSec = 0
	a.items[idx] = t
	if !a.persist() {
		return
	}
	a.reloadList(t.ID)
}

func (a *app) onDelete() {
	if a.runner.Running() {
		walk.MsgBox(a.mainWin, "提示", "请先停止当前任务", walk.MsgBoxIconInformation)
		return
	}
	t, idx, ok := a.selected()
	if !ok {
		walk.MsgBox(a.mainWin, "提示", "请先选中一个模板", walk.MsgBoxIconInformation)
		return
	}
	if walk.MsgBox(a.mainWin, "删除", "确定删除「"+t.Name+"」？",
		walk.MsgBoxYesNo|walk.MsgBoxIconQuestion) != walk.DlgCmdYes {
		return
	}
	a.items = append(a.items[:idx], a.items[idx+1:]...)
	if !a.persist() {
		return
	}
	a.reloadList("")
}

func (a *app) setRunButtonsEnabled(enabled bool) {
	if a.btnRunIdle != nil {
		a.btnRunIdle.SetEnabled(enabled)
	}
	if a.btnRunTest != nil {
		a.btnRunTest.SetEnabled(enabled)
	}
}

func (a *app) onRun(mode mouse.ExecMode) {
	if a.runner.Running() {
		walk.MsgBox(a.mainWin, "提示", "已在运行中", walk.MsgBoxIconInformation)
		return
	}
	t, _, ok := a.selected()
	if !ok {
		walk.MsgBox(a.mainWin, "提示", "请先选中一个模板", walk.MsgBoxIconInformation)
		return
	}
	if !t.Valid() {
		walk.MsgBox(a.mainWin, "错误", "模板无效", walk.MsgBoxIconError)
		return
	}
	if err := a.hud.Ensure(); err != nil {
		walk.MsgBox(a.mainWin, "错误", "无法创建倒计时条: "+err.Error(), walk.MsgBoxIconError)
		return
	}
	modeName := "挂机"
	if mode == mouse.ExecTest {
		modeName = "测试"
	}
	a.runMode = mode
	// Fresh run: show countdown; if user later hits X it stays closed until 「显示倒计时」.
	_ = a.hud.ShowAgain(modeName + "模式")
	a.setRunButtonsEnabled(false)
	a.refreshStatus()

	started := a.runner.Start(t, mode, func(remaining int, desc string) {
		a.hud.SetRemaining(remaining, modeName+" · "+desc)
	}, func() {
		a.mainWin.Synchronize(func() {
			a.hud.Hide()
			a.setRunButtonsEnabled(true)
			a.refreshStatus()
		})
	})
	if !started {
		a.hud.Hide()
		a.setRunButtonsEnabled(true)
		a.refreshStatus()
	}
}

func (a *app) onStop() {
	a.runner.Stop()
}

func (a *app) onShowHUD() {
	text := "倒计时"
	if a.runner.Running() {
		text = "运行中…"
	}
	if err := a.hud.ShowAgain(text); err != nil {
		walk.MsgBox(a.mainWin, "错误", "无法显示倒计时框: "+err.Error(), walk.MsgBoxIconError)
	}
}

// collectTargets: for each point → Region Picker → interval seconds → description.
func (a *app) collectTargets(count int) ([]model.ClickTarget, bool) {
	targets := make([]model.ClickTarget, 0, count)
	for i := 1; i <= count; i++ {
		walk.MsgBox(a.mainWin, "框选",
			fmt.Sprintf("即将框选第 %d / %d 个点击区域。\n全屏拖拽画出矩形，Esc 取消。", i, count),
			walk.MsgBoxIconInformation)

		a.mainWin.SetVisible(false)
		region, picked, err := picker.Pick()
		a.mainWin.SetVisible(true)
		a.mainWin.SetFocus()
		if err != nil {
			walk.MsgBox(a.mainWin, "错误", "框选失败: "+err.Error(), walk.MsgBoxIconError)
			return nil, false
		}
		if !picked {
			return nil, false
		}

		sec, ok := a.askSeconds(fmt.Sprintf("第 %d / %d 个点击点：间隔秒数", i, count), 2)
		if !ok {
			return nil, false
		}
		desc, ok := a.askDescription(fmt.Sprintf("第 %d / %d 个点击点的描述", i, count), fmt.Sprintf("点击点%d", i))
		if !ok {
			return nil, false
		}
		targets = append(targets, model.ClickTarget{
			Description: desc,
			Region:      region,
			IntervalSec: sec,
		})
	}
	return targets, true
}

func (a *app) askSeconds(title string, def int) (int, bool) {
	var dlg *walk.Dialog
	var edit *walk.LineEdit
	var accept *walk.PushButton
	ok := false
	out := def

	_, err := Dialog{
		AssignTo:      &dlg,
		Title:         title,
		MinSize:       Size{Width: 320, Height: 140},
		Layout:        VBox{},
		DefaultButton: &accept,
		Children: []Widget{
			Label{Text: "间隔秒数（整秒，至少 1）"},
			LineEdit{AssignTo: &edit, Text: strconv.Itoa(def)},
			Composite{
				Layout: HBox{},
				Children: []Widget{
					HSpacer{},
					PushButton{AssignTo: &accept, Text: "确定", OnClicked: func() {
						sec, err := strconv.Atoi(edit.Text())
						if err != nil || sec < 1 {
							walk.MsgBox(dlg, "提示", "必须是 ≥1 的整数秒", walk.MsgBoxIconInformation)
							return
						}
						out = sec
						ok = true
						dlg.Accept()
					}},
					PushButton{Text: "取消", OnClicked: func() { dlg.Cancel() }},
				},
			},
		},
	}.Run(a.mainWin)
	if err != nil || !ok {
		return 0, false
	}
	return out, true
}

func (a *app) askDescription(title, def string) (string, bool) {
	var dlg *walk.Dialog
	var edit *walk.LineEdit
	var accept *walk.PushButton
	ok := false
	out := def

	_, err := Dialog{
		AssignTo:      &dlg,
		Title:         title,
		MinSize:       Size{Width: 320, Height: 140},
		Layout:        VBox{},
		DefaultButton: &accept,
		Children: []Widget{
			Label{Text: "描述（方便区分这个点击点）"},
			LineEdit{AssignTo: &edit, Text: def},
			Composite{
				Layout: HBox{},
				Children: []Widget{
					HSpacer{},
					PushButton{AssignTo: &accept, Text: "确定", OnClicked: func() {
						d := edit.Text()
						if d == "" {
							walk.MsgBox(dlg, "提示", "描述不能为空", walk.MsgBoxIconInformation)
							return
						}
						out = d
						ok = true
						dlg.Accept()
					}},
					PushButton{Text: "取消", OnClicked: func() { dlg.Cancel() }},
				},
			},
		},
	}.Run(a.mainWin)
	if err != nil || !ok {
		return "", false
	}
	return out, true
}

func (a *app) chooseCreateMode() (string, bool) {
	var dlg *walk.Dialog
	mode := ""
	_, err := Dialog{
		AssignTo: &dlg,
		Title:    "新建模板 — 选择方式",
		MinSize:  Size{Width: 360, Height: 160},
		Layout:   VBox{},
		Children: []Widget{
			Label{Text: "请选择创建方式："},
			PushButton{Text: "手动框选（框选区域 → 秒数 → 描述）", OnClicked: func() {
				mode = model.ModeManual
				dlg.Accept()
			}},
			PushButton{Text: "自动识别（记录鼠标点击与时间，空格保存）", OnClicked: func() {
				mode = model.ModeRecorded
				dlg.Accept()
			}},
			PushButton{Text: "取消", OnClicked: func() { dlg.Cancel() }},
		},
	}.Run(a.mainWin)
	if err != nil || mode == "" {
		return "", false
	}
	return mode, true
}

func (a *app) askName(title, def string) (string, bool) {
	var dlg *walk.Dialog
	var edit *walk.LineEdit
	var accept *walk.PushButton
	ok := false
	out := def
	_, err := Dialog{
		AssignTo:      &dlg,
		Title:         title,
		MinSize:       Size{Width: 320, Height: 140},
		Layout:        VBox{},
		DefaultButton: &accept,
		Children: []Widget{
			Label{Text: "名称"},
			LineEdit{AssignTo: &edit, Text: def},
			Composite{
				Layout: HBox{},
				Children: []Widget{
					HSpacer{},
					PushButton{AssignTo: &accept, Text: "下一步", OnClicked: func() {
						n := edit.Text()
						if n == "" {
							walk.MsgBox(dlg, "提示", "名称不能为空", walk.MsgBoxIconInformation)
							return
						}
						out = n
						ok = true
						dlg.Accept()
					}},
					PushButton{Text: "取消", OnClicked: func() { dlg.Cancel() }},
				},
			},
		},
	}.Run(a.mainWin)
	if err != nil || !ok {
		return "", false
	}
	return out, true
}

// recordTargets opens Auto Record: capture left-clicks with timing until Space/Save.
func (a *app) recordTargets() ([]model.ClickTarget, bool) {
	walk.MsgBox(a.mainWin, "自动识别",
		"即将开始录制。\n\n• 用鼠标左键正常点击你要记录的操作\n• 按空格或点「保存」结束并写入模板\n• Esc 或「取消」放弃本次录制",
		walk.MsgBoxIconInformation)

	var dlg *walk.Dialog
	var statusLbl *walk.Label
	var acceptBtn *walk.PushButton

	var (
		mu        sync.Mutex
		clicks    []model.ClickTarget
		lastTime  time.Time
		haveClick bool
		prevDown  bool
		prevSpace bool
		finished  bool
		accepted  bool
		stopOnce  sync.Once
	)
	stopCh := make(chan struct{})
	stop := func() { stopOnce.Do(func() { close(stopCh) }) }
	recordStart := time.Now()

	finishAccept := func() {
		mu.Lock()
		defer mu.Unlock()
		if finished {
			return
		}
		if len(clicks) == 0 {
			return
		}
		finished = true
		accepted = true
		stop()
		dlg.Accept()
	}
	finishCancel := func() {
		mu.Lock()
		defer mu.Unlock()
		if finished {
			return
		}
		finished = true
		accepted = false
		stop()
		dlg.Cancel()
	}

	go func() {
		// Wait until dialog handle exists.
		for i := 0; i < 50; i++ {
			if dlg != nil {
				break
			}
			time.Sleep(20 * time.Millisecond)
		}
		mouse.WaitUntilLeftReleased()
		mouse.WaitUntilSpaceReleased()
		mouse.WaitUntilEscapeReleased()
		ticker := time.NewTicker(15 * time.Millisecond)
		defer ticker.Stop()
		for {
			select {
			case <-stopCh:
				return
			case <-ticker.C:
				if dlg == nil {
					continue
				}
				esc := mouse.EscapePressed()
				space := mouse.SpacePressed()
				down := mouse.LeftButtonDown()
				x, y := mouse.GetCursorPos()
				dlg.Synchronize(func() {
					mu.Lock()
					defer mu.Unlock()
					if finished {
						return
					}
					if esc {
						finished = true
						accepted = false
						stop()
						dlg.Cancel()
						return
					}
					if space && !prevSpace && len(clicks) > 0 {
						finished = true
						accepted = true
						stop()
						dlg.Accept()
						return
					}
					prevSpace = space
					if down && !prevDown {
						now := time.Now()
						delay := 0
						if !haveClick {
							delay = int(now.Sub(recordStart) / time.Millisecond)
							haveClick = true
						} else {
							delay = int(now.Sub(lastTime) / time.Millisecond)
						}
						if delay < 0 {
							delay = 0
						}
						lastTime = now
						n := len(clicks) + 1
						clicks = append(clicks, model.ClickTarget{
							Description: fmt.Sprintf("录制点%d", n),
							PointX:      x,
							PointY:      y,
							DelayMs:     delay,
						})
						if statusLbl != nil {
							_ = statusLbl.SetText(fmt.Sprintf(
								"录制中… 已记录 %d 次\n最近: (%d, %d) 间隔 %d ms\n空格保存 · Esc 取消",
								len(clicks), x, y, delay))
						}
						if acceptBtn != nil {
							acceptBtn.SetEnabled(true)
						}
					}
					prevDown = down
				})
			}
		}
	}()

	_, err := Dialog{
		AssignTo: &dlg,
		Title:    "自动识别录制中",
		MinSize:  Size{Width: 360, Height: 180},
		Layout:   VBox{},
		Children: []Widget{
			Label{
				AssignTo: &statusLbl,
				Text:     "录制中… 已记录 0 次\n请用左键点击要记录的位置\n空格保存 · Esc 取消",
			},
			Composite{
				Layout: HBox{},
				Children: []Widget{
					HSpacer{},
					PushButton{AssignTo: &acceptBtn, Text: "保存 (空格)", Enabled: false, OnClicked: finishAccept},
					PushButton{Text: "取消 (Esc)", OnClicked: finishCancel},
				},
			},
		},
	}.Run(a.mainWin)
	stop()
	if err != nil {
		return nil, false
	}
	mu.Lock()
	defer mu.Unlock()
	if !accepted || len(clicks) == 0 {
		return nil, false
	}
	out := make([]model.ClickTarget, len(clicks))
	copy(out, clicks)
	return out, true
}

func (a *app) editMeta(title, name string, clickCount int) (string, int, bool) {
	if clickCount < 1 {
		clickCount = 1
	}
	var dlg *walk.Dialog
	var nameEdit *walk.LineEdit
	var countEdit *walk.LineEdit
	var accept *walk.PushButton

	ok := false
	outName := name
	outCount := clickCount

	_, err := Dialog{
		AssignTo:      &dlg,
		Title:         title,
		MinSize:       Size{Width: 340, Height: 180},
		Layout:        VBox{},
		DefaultButton: &accept,
		Children: []Widget{
			Label{Text: "名称"},
			LineEdit{AssignTo: &nameEdit, Text: name},
			Label{Text: "点击次数（几个框选区域，至少 1）"},
			LineEdit{AssignTo: &countEdit, Text: strconv.Itoa(clickCount)},
			Composite{
				Layout: HBox{},
				Children: []Widget{
					HSpacer{},
					PushButton{AssignTo: &accept, Text: "下一步 / 确定", OnClicked: func() {
						n := nameEdit.Text()
						if n == "" {
							walk.MsgBox(dlg, "提示", "名称不能为空", walk.MsgBoxIconInformation)
							return
						}
						cnt, err := strconv.Atoi(countEdit.Text())
						if err != nil || cnt < 1 {
							walk.MsgBox(dlg, "提示", "点击次数必须是 ≥1 的整数", walk.MsgBoxIconInformation)
							return
						}
						if cnt > 20 {
							walk.MsgBox(dlg, "提示", "点击次数最多 20", walk.MsgBoxIconInformation)
							return
						}
						outName = n
						outCount = cnt
						ok = true
						dlg.Accept()
					}},
					PushButton{Text: "取消", OnClicked: func() { dlg.Cancel() }},
				},
			},
		},
	}.Run(a.mainWin)
	if err != nil || !ok {
		return "", 0, false
	}
	return outName, outCount, true
}
