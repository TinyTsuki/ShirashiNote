// region Fyne 主程序
package appui

import (
	"context"
	"encoding/hex"
	"fmt"
	"strconv"
	"strings"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
	"image/color"

	"xin.vanilla/shirashi/internal/meta"
	"xin.vanilla/shirashi/internal/model"
	"xin.vanilla/shirashi/internal/paths"
	"xin.vanilla/shirashi/internal/platform"
	"xin.vanilla/shirashi/internal/plug"
	"xin.vanilla/shirashi/internal/reminder"
	"xin.vanilla/shirashi/internal/storage"
)

type tintedTheme struct {
	fyne.Theme
	primary color.Color
}

func (t *tintedTheme) Color(name fyne.ThemeColorName, variant fyne.ThemeVariant) color.Color {
	switch name {
	case theme.ColorNamePrimary, theme.ColorNameFocus, theme.ColorNameHyperlink:
		return t.primary
	default:
		return t.Theme.Color(name, variant)
	}
}

func parseHexNRGBA(s string) color.NRGBA {
	s = strings.TrimSpace(strings.TrimPrefix(s, "#"))
	if len(s) != 6 {
		return color.NRGBA{R: 0x5B, G: 0x8C, B: 0x5A, A: 0xFF}
	}
	var buf [3]byte
	_, err := hex.Decode(buf[:], []byte(s))
	if err != nil {
		return color.NRGBA{R: 0x5B, G: 0x8C, B: 0x5A, A: 0xFF}
	}
	return color.NRGBA{R: buf[0], G: buf[1], B: buf[2], A: 0xFF}
}

func windowTitle() string {
	return meta.AppName + " · " + meta.ArtifactID
}

type uiState struct {
	app     fyne.App
	win     fyne.Window
	store   *storage.Store
	loop    *reminder.Loop
	data    []model.Todo
	list    *widget.List
	plugDir string
	set     model.Settings
}

func Run() error {
	dbpath, err := paths.DBPath()
	if err != nil {
		return err
	}
	st, err := storage.Open(dbpath)
	if err != nil {
		return err
	}
	defer st.Close()

	plugDir, err := paths.PluginDir()
	if err != nil {
		return err
	}

	ctx := context.Background()
	set, err := st.Settings(ctx)
	if err != nil {
		return err
	}

	a := app.NewWithID("xin.vanilla.shirashi")
	a.Settings().SetTheme(&tintedTheme{Theme: theme.DefaultTheme(), primary: parseHexNRGBA(set.ThemePrimaryHex)})

	w := a.NewWindow(windowTitle())
	w.Resize(fyne.NewSize(780, 520))
	w.SetFixedSize(false)

	state := &uiState{
		app:     a,
		win:     w,
		store:   st,
		data:    nil,
		plugDir: plugDir,
		set:     set,
	}

	state.loop = reminder.NewLoop(st, w)

	actx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go state.loop.Run(actx)

	top := widget.NewToolbar(
		widget.NewToolbarAction(theme.ContentAddIcon(), func() { showEditor(state, nil) }),
		widget.NewToolbarAction(theme.ViewRefreshIcon(), func() { state.reload() }),
		widget.NewToolbarAction(theme.SettingsIcon(), func() { showSettings(state) }),
		widget.NewToolbarAction(theme.DocumentIcon(), func() { showPlugins(state) }),
	)

	state.list = widget.NewList(
		func() int { return len(state.data) },
		func() fyne.CanvasObject {
			strip := canvas.NewRectangle(color.NRGBA{A: 0xFF})
			strip.SetMinSize(fyne.NewSize(6, 28))
			title := widget.NewLabel("title")
			title.Truncation = fyne.TextTruncateClip
			sub := widget.NewLabel("sub")
			sub.TextStyle = fyne.TextStyle{Italic: true}
			pr := widget.NewLabel("P0")
			return container.NewHBox(strip, pr, container.NewVBox(title, sub))
		},
		func(i widget.ListItemID, o fyne.CanvasObject) {
			box := o.(*fyne.Container)
			strip := box.Objects[0].(*canvas.Rectangle)
			pr := box.Objects[1].(*widget.Label)
			vb := box.Objects[2].(*fyne.Container)
			title := vb.Objects[0].(*widget.Label)
			sub := vb.Objects[1].(*widget.Label)
			td := state.data[i]
			title.SetText(td.Title)
			sub.SetText(todoSubLabel(td))
			pr.SetText(fmt.Sprintf("P%d", td.Priority))
			if strings.TrimSpace(td.ItemColor) != "" {
				strip.FillColor = parseHexNRGBA(td.ItemColor)
			} else {
				strip.FillColor = color.NRGBA{A: 0x30}
			}
			strip.Refresh()
		},
	)
	state.list.OnSelected = func(id widget.ListItemID) {
		td := state.data[id]
		showEditor(state, &td)
	}

	bordered := container.NewBorder(top, nil, nil, nil, state.list)
	w.SetContent(bordered)
	state.reload()

	w.SetCloseIntercept(func() {
		cancel()
		w.Close()
	})

	go func() {
		time.Sleep(400 * time.Millisecond)
		applyWindowHints(state)
	}()
	w.ShowAndRun()
	return nil
}

func todoSubLabel(t model.Todo) string {
	var b strings.Builder
	if t.DueAt != nil {
		b.WriteString("截止 ")
		b.WriteString(t.DueAt.Local().Format("2006-01-02 15:04"))
		b.WriteString(" · ")
	}
	if t.Done {
		b.WriteString("已完成")
	} else {
		b.WriteString("进行中")
	}
	return b.String()
}

func (s *uiState) reload() {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	list, err := s.store.ListTodos(ctx)
	if err != nil {
		dialog.ShowError(err, s.win)
		return
	}
	s.data = list
	if s.list != nil {
		s.list.Refresh()
	}
}

func applyWindowHints(s *uiState) {
	_ = platform.ApplyHints(s.win.Title(), s.set.WindowMode, s.set.ClickThrough)
}

func showSettings(s *uiState) {
	hexE := widget.NewEntry()
	hexE.SetText(s.set.ThemePrimaryHex)

	mode := widget.NewRadioGroup([]string{"普通", "置顶", "桌面层（底层）"}, func(ch string) {})
	switch s.set.WindowMode {
	case model.WindowModeTop:
		mode.Selected = "置顶"
	case model.WindowModeDesktop:
		mode.Selected = "桌面层（底层）"
	default:
		mode.Selected = "普通"
	}

	through := widget.NewCheck("鼠标穿透（仅桌面层）", func(bool) {})
	through.Checked = s.set.ClickThrough

	form := &widget.Form{
		Items: []*widget.FormItem{
			widget.NewFormItem("主题色 #RRGGBB", hexE),
			widget.NewFormItem("窗口模式", mode),
			widget.NewFormItem("", through),
		},
	}

	dialog.ShowCustomConfirm("设置", "保存", "取消", form, func(ok bool) {
		if !ok {
			return
		}
		st := s.set
		st.ThemePrimaryHex = strings.TrimSpace(hexE.Text)
		if st.ThemePrimaryHex == "" {
			st.ThemePrimaryHex = model.DefaultSettings().ThemePrimaryHex
		}
		switch mode.Selected {
		case "置顶":
			st.WindowMode = model.WindowModeTop
		case "桌面层（底层）":
			st.WindowMode = model.WindowModeDesktop
		default:
			st.WindowMode = model.WindowModeNormal
		}
		st.ClickThrough = through.Checked
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()
		if err := s.store.SaveSettings(ctx, st); err != nil {
			dialog.ShowError(err, s.win)
			return
		}
		s.set = st
		s.app.Settings().SetTheme(&tintedTheme{Theme: theme.DefaultTheme(), primary: parseHexNRGBA(st.ThemePrimaryHex)})
		applyWindowHints(s)
	}, s.win)
}

func showPlugins(s *uiState) {
	txt, err := plug.Summarize(s.plugDir)
	if err != nil {
		dialog.ShowError(err, s.win)
		return
	}
	l := widget.NewLabel(txt)
	l.Wrapping = fyne.TextWrapWord
	d := dialog.NewCustom("插件", "关闭", container.NewScroll(l), s.win)
	d.Resize(fyne.NewSize(480, 260))
	d.Show()
}

func showEditor(s *uiState, cur *model.Todo) {
	title := widget.NewEntry()
	detail := widget.NewMultiLineEntry()
	detail.SetMinRowsVisible(4)
	priority := widget.NewSelect([]string{"0 低", "1 中", "2 高", "3 紧急"}, nil)
	due := widget.NewEntry()
	due.SetPlaceHolder("2006-01-02 15:04（留空=无截止）")
	col := widget.NewEntry()
	col.SetPlaceHolder("#RRGGBB，可选")

	var id int64
	done := false
	if cur != nil {
		id = cur.ID
		title.SetText(cur.Title)
		detail.SetText(cur.Detail)
		priority.SetSelected(fmt.Sprintf("%d %s", cur.Priority, prioLabel(cur.Priority)))
		if cur.DueAt != nil {
			due.SetText(cur.DueAt.Local().Format("2006-01-02 15:04"))
		}
		col.SetText(cur.ItemColor)
		done = cur.Done
	} else {
		priority.SetSelected("1 中")
	}

	form := widget.NewForm(
		widget.NewFormItem("标题", title),
		widget.NewFormItem("详情", detail),
		widget.NewFormItem("优先级", priority),
		widget.NewFormItem("截止", due),
		widget.NewFormItem("标记色", col),
	)

	var doneCheck *widget.Check
	if cur != nil {
		doneCheck = widget.NewCheck("已完成", func(b bool) { done = b })
		doneCheck.Checked = cur.Done
		form.Items = append(form.Items, widget.NewFormItem("状态", doneCheck))
	}

	btns := container.NewHBox(layout.NewSpacer())
	var dlg dialog.Dialog
	if cur != nil {
		delBtn := widget.NewButtonWithIcon("删除", theme.DeleteIcon(), func() {
			ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
			defer cancel()
			if err := s.store.DeleteTodo(ctx, id); err != nil {
				dialog.ShowError(err, s.win)
				return
			}
			s.loop.Forget(id)
			s.reload()
			dlg.Hide()
		})
		btns.Add(delBtn)
	}
	content := container.NewVBox(form, btns)

	dlg = dialog.NewCustomConfirm("待办", "保存", "取消", content, func(ok bool) {
		if !ok {
			return
		}
		pr := parsePriority(priority.Selected)
		var duePtr *time.Time
		if strings.TrimSpace(due.Text) != "" {
			t, err := time.ParseInLocation("2006-01-02 15:04", strings.TrimSpace(due.Text), time.Local)
			if err != nil {
				dialog.ShowError(err, s.win)
				return
			}
			duePtr = &t
		}
		td := model.Todo{
			ID:        id,
			Title:     strings.TrimSpace(title.Text),
			Detail:    strings.TrimSpace(detail.Text),
			Priority:  pr,
			Done:      done,
			DueAt:     duePtr,
			ItemColor: strings.TrimSpace(col.Text),
		}
		if td.Title == "" {
			dialog.ShowInformation("提示", "标题不能为空", s.win)
			return
		}
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()
		var err error
		if cur == nil {
			_, err = s.store.InsertTodo(ctx, td)
		} else {
			err = s.store.UpdateTodo(ctx, td)
		}
		if err != nil {
			dialog.ShowError(err, s.win)
			return
		}
		if cur != nil {
			s.loop.Forget(id)
		}
		s.reload()
	}, s.win)
	dlg.Resize(fyne.NewSize(520, 420))
	dlg.Show()
}

func prioLabel(p int) string {
	switch p {
	case 0:
		return "低"
	case 1:
		return "中"
	case 2:
		return "高"
	case 3:
		return "紧急"
	default:
		return fmt.Sprintf("%d", p)
	}
}

func parsePriority(sel string) int {
	i := strings.IndexByte(sel, ' ')
	if i <= 0 {
		return 1
	}
	n, err := strconv.Atoi(strings.TrimSpace(sel[:i]))
	if err != nil {
		return 1
	}
	return n
}

// endregion Fyne 主程序
