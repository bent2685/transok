package desktop

import (
	"strconv"
	"time"

	"transok/backend/app"
	"transok/backend/services"
	"transok/locales"

	"github.com/egoist/mygo/plugins/glass"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// enterSelect 进入多选模式，顺手清空上一轮的勾选。
func (a *App) enterSelect() {
	a.selectMode.Set(true)
	a.selected.Clear()
}

func (a *App) leaveSelect() {
	a.selectMode.Set(false)
	a.selected.Clear()
}

func (a *App) toggleSelected(id string) {
	a.selected.Toggle(id)
}

func (a *App) toggleAllSelected(allSelected *ui.Memo[bool]) {
	if allSelected.Peek() {
		a.selected.Clear()
		return
	}
	for _, f := range a.files.Peek() {
		a.selected.Add(f.Id)
	}
}

// deleteSelected 把勾选的条目从分享清单里去掉，磁盘上的文件不动。
func (a *App) deleteSelected() {
	var deleted []services.FileInfo
	a.files.Update(func(files []services.FileInfo) []services.FileInfo {
		kept := make([]services.FileInfo, 0, len(files))
		for _, f := range files {
			if a.selected.Has(f.Id) {
				deleted = append(deleted, f)
				continue
			}
			kept = append(kept, f)
		}
		return kept
	})
	a.deleteAsk.Set(false)
	a.leaveSelect()
	services.Storage().Set("share-list", a.files.Peek())

	if len(a.files.Peek()) == 0 {
		a.share.Set(false)
		services.Storage().Set("is-share", false)
		app.Gin().Stop()
	}
}

// selectBar 是多选模式下底部那排操作：删除、全选或取消全选，都是玻璃按钮。
func (a *App) selectBar(p Palette) {
	allSelected := ui.NewMemo(func() bool {
		files := a.files.Get()
		if len(files) == 0 {
			return false
		}
		for _, f := range files {
			if !a.selected.Has(f.Id) {
				return false
			}
		}
		return true
	})

	ui.Row().Style(s.Gap(10), s.Align(s.Center)).Children(func() {
		ui.Dynamic(func() {
			count := a.selected.Len()

			// 没勾任何一项时删除键是不可用的。
			del := ui.ButtonBase().Style(s.Height(44), s.Padding(0, 18), s.Radius(999),
				s.Cursor(s.CursorPointer))
			if count == 0 {
				del.Material(glass.Glass{})
			} else {
				del.Material(glass.Glass{Tint: p.Danger, Interactive: true}).
					OnClick(func() { a.deleteAsk.Set(true) })
			}
			del.Children(func() {
				ui.Row().Style(s.Gap(7), s.Align(s.Center)).Children(func() {
					tint := p.AccentText
					if count == 0 {
						tint = p.Muted
					}
					ui.Icon(icon("trash")).Style(s.FontSize(15), s.TextColor(tint))
					ui.Textf("%s (%d)", locales.SelectDelete(), count).Style(s.FontSize(13),
						s.FontWeight(700), s.TextColor(tint))
				})
			})

			label := locales.SelectAll()
			name := "check"
			if allSelected.Get() {
				label = locales.SelectNone()
				name = "x"
			}
			toggle := ui.ButtonBase().Style(s.Height(44), s.Padding(0, 18), s.Radius(999),
				s.Cursor(s.CursorPointer)).Material(glass.Glass{Interactive: true}).
				OnClick(func() { a.toggleAllSelected(allSelected) })
			toggle.Children(func() {
				ui.Row().Style(s.Gap(7), s.Align(s.Center)).Children(func() {
					ui.Icon(icon(name)).Style(s.FontSize(15), s.TextColor(p.Text))
					ui.Text(label).Style(s.FontSize(13), s.FontWeight(700), s.TextColor(p.Text))
				})
			})
		})
	})
}

// selectBox 是每行右侧的圆形选框：未选中是空心描边，选中后填成橄榄色，
// 中间的勾随弹簧放大浮出。
func (a *App) selectBox(p Palette, id string) {
	fill := ui.AnimateTo(func() float32 {
		if a.selected.Has(id) {
			return 1
		}
		return 0
	}, ui.Animation{
		Spring: ui.SpringOptions{Duration: 260 * time.Millisecond, Bounce: 0.3},
	})

	box := ui.Column().Style(
		s.Width(20), s.Height(20), s.Radius(999),
		s.Align(s.Center), s.Justify(s.Center),
		s.Dynamic(func() s.Attr {
			t := clamp01(fill.Get())
			return s.Of(
				s.Background(p.Canvas.Mix(p.Accent, t)),
				s.BorderWidth(1.5*(1-t)),
				s.BorderColor(p.Muted.Mix(p.Accent, t)),
			)
		}),
	).PassThrough(true)

	box.Children(func() {
		mark := ui.Column().Style(
			s.Width(20), s.Height(20), s.Align(s.Center), s.Justify(s.Center),
			s.Dynamic(func() s.Attr {
				t := clamp01(fill.Get())
				if t <= 0.01 {
					return s.Opacity(0)
				}
				return s.Of(s.Opacity(t), s.ScaleX(0.55+0.45*t), s.ScaleY(0.55+0.45*t))
			}),
		).PassThrough(true)
		mark.Children(func() {
			ui.Icon(icon("check")).Style(s.FontSize(12), s.TextColor(p.AccentText))
		})
	})
}

// deleteDrawer 是删除前的确认，跟其他弹层一样走抽屉。
func (a *App) deleteDrawer(p Palette) {
	a.drawer(p, a.deleteAsk, drawerSpec{
		icon:        "trash",
		title:       func() string { return locales.DeleteTitle(a.selected.Len()) },
		description: locales.DeleteDesc,
		footer: func() {
			ui.Spacer().Style(s.Grow(1))
			dialogButton(p, locales.DialogCancel(), func() { a.deleteAsk.Set(false) })
			dialogIconButton(p, "trash", p.Danger, locales.SelectDelete(), a.deleteSelected)
		},
	})
}

// otpKey 给验证码格子一个稳定的 key。
func otpKey(i int) string { return "otp" + strconv.Itoa(i) }
