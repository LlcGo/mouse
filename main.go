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
		Size:     Size{Width: 460, Height: 360},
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
		out[i] = fmt.Sprintf("%s  |  %ds  |  (%d,%d %dx%d)",
			t.Name, t.IntervalSec, t.Region.X, t.Region.Y, t.Region.W, t.Region.H)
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
	return a.items[i], i, true
}

func (a *app) statusText() string {
	if a.runner.Running() {
		return "状态: 运行中（Esc 停止）"
	}
	if t, _, ok := a.selected(); ok {
		return fmt.Sprintf("状态: 已选中「%s」", t.Name)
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
	name, interval, ok := a.editMeta("新建模板", "新模板", 2)
	if !ok {
		return
	}
	a.mainWin.SetVisible(false)
	region, picked, err := picker.Pick()
	a.mainWin.SetVisible(true)
	a.mainWin.SetFocus()
	if err != nil {
		walk.MsgBox(a.mainWin, "错误", "框选失败: "+err.Error(), walk.MsgBoxIconError)
		return
	}
	if !picked {
		return
	}
	t := model.Template{
		ID:          fmt.Sprintf("%d", time.Now().UnixNano()),
		Name:        name,
		Region:      region,
		IntervalSec: interval,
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
	name, interval, ok := a.editMeta("编辑模板", t.Name, t.IntervalSec)
	if !ok {
		return
	}
	rePick := walk.MsgBox(a.mainWin, "区域", "是否重新框选点击区域？\n选「是」重新框选，选「否」保留原区域。",
		walk.MsgBoxYesNo|walk.MsgBoxIconQuestion)
	region := t.Region
	if rePick == walk.DlgCmdYes {
		a.mainWin.SetVisible(false)
		r, picked, err := picker.Pick()
		a.mainWin.SetVisible(true)
		a.mainWin.SetFocus()
		if err != nil {
			walk.MsgBox(a.mainWin, "错误", "框选失败: "+err.Error(), walk.MsgBoxIconError)
			return
		}
		if !picked {
			return
		}
		region = r
	}
	t.Name = name
	t.IntervalSec = interval
	t.Region = region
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

	started := a.runner.Start(t, func(remaining int) {
		a.hud.SetRemaining(remaining)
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

func (a *app) editMeta(title, name string, interval int) (string, int, bool) {
	var dlg *walk.Dialog
	var nameEdit *walk.LineEdit
	var intervalEdit *walk.LineEdit
	var accept *walk.PushButton

	ok := false
	outName := name
	outInterval := interval

	_, err := Dialog{
		AssignTo:      &dlg,
		Title:         title,
		MinSize:       Size{Width: 320, Height: 160},
		Layout:        VBox{},
		DefaultButton: &accept,
		Children: []Widget{
			Label{Text: "名称"},
			LineEdit{AssignTo: &nameEdit, Text: name},
			Label{Text: "间隔（整秒，至少 1）"},
			LineEdit{AssignTo: &intervalEdit, Text: strconv.Itoa(interval)},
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
						sec, err := strconv.Atoi(intervalEdit.Text())
						if err != nil || sec < 1 {
							walk.MsgBox(dlg, "提示", "间隔必须是 ≥1 的整数秒", walk.MsgBoxIconInformation)
							return
						}
						outName = n
						outInterval = sec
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
	return outName, outInterval, true
}
