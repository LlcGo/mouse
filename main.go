package main

//go:generate go run github.com/akavel/rsrc@v0.10.2 -manifest app.manifest -o rsrc.syso

import (
	"fmt"
	"strconv"
	"time"

	"mouse/internal/hud"
	"mouse/internal/model"
	"mouse/internal/picker"
	"mouse/internal/session"
	"mouse/internal/store"

	"github.com/lxn/walk"
	. "github.com/lxn/walk/declarative"
)

type app struct {
	store   *store.File
	runner  *session.Runner
	hud     *hud.Bar
	items   []model.Template
	mainWin *walk.MainWindow
	list    *walk.ListBox
	status  *walk.Label
	btnRun  *walk.PushButton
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

	if err := (MainWindow{
		AssignTo: &a.mainWin,
		Title:    "鼠标区域点击器",
		MinSize:  Size{Width: 420, Height: 320},
		Size:     Size{Width: 480, Height: 360},
		Layout:   VBox{},
		Children: []Widget{
			Label{Text: "模板列表（先选中，再点「执行」）"},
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
					PushButton{AssignTo: &a.btnRun, Text: "执行", OnClicked: a.onRun},
					PushButton{Text: "停止", OnClicked: a.onStop},
				},
			},
			Label{AssignTo: &a.status, Text: "状态: 未选中模板"},
			Label{Text: "运行中按 Esc 停止 · 数据: " + st.Path()},
		},
	}.Create()); err != nil {
		panic(err)
	}

	a.refreshStatus()
	a.mainWin.Run()
}

func (a *app) listStrings() []string {
	out := make([]string, len(a.items))
	for i, t := range a.items {
		t.Normalize()
		parts := make([]string, 0, len(t.Targets))
		for _, c := range t.Targets {
			d := c.Description
			if d == "" {
				d = "未命名"
			}
			parts = append(parts, fmt.Sprintf("%s(%ds)", d, c.IntervalSec))
		}
		out[i] = fmt.Sprintf("%s  |  %d点: %v", t.Name, len(t.Targets), parts)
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
		return "状态: 运行中（Esc 停止）"
	}
	if t, _, ok := a.selected(); ok {
		return fmt.Sprintf("状态: 已选中「%s」（%d 个点击点）", t.Name, len(t.Targets))
	}
	return "状态: 未选中模板"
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
	name, count, ok := a.editMeta("新建模板", "新模板", 1)
	if !ok {
		return
	}
	targets, ok := a.collectTargets(count)
	if !ok {
		return
	}
	t := model.Template{
		ID:      fmt.Sprintf("%d", time.Now().UnixNano()),
		Name:    name,
		Targets: targets,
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
	name, count, ok := a.editMeta("编辑模板", t.Name, len(t.Targets))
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

func (a *app) onRun() {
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
	a.hud.Show()
	a.btnRun.SetEnabled(false)
	a.refreshStatus()

	started := a.runner.Start(t, func(remaining int, desc string) {
		a.hud.SetRemaining(remaining, desc)
	}, func() {
		a.mainWin.Synchronize(func() {
			a.hud.Hide()
			a.btnRun.SetEnabled(true)
			a.refreshStatus()
		})
	})
	if !started {
		a.hud.Hide()
		a.btnRun.SetEnabled(true)
	}
}

func (a *app) onStop() {
	a.runner.Stop()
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
