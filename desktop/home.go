package desktop

import (
	"fmt"
	"time"

	"transok/backend/app"
	"transok/backend/services"
	"transok/locales"

	"github.com/egoist/mygo/plugins/glass"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/google/uuid"
)

// homeHeaderHeight 是标题区预留的高度：内容从这里开始，标题绝对定位在上面。
const homeHeaderHeight float32 = 58

func (a *App) home(p Palette) {
	// 内容整页滚动，顶部留出比标题更高的边距，滚上来的内容会沉到标题下方。
	ui.ScrollView().Style(s.Grow(1)).Scrollbars(false).TrackScroll(a.scroll).Children(func() {
		ui.Column().Style(s.Width(s.Fill), s.Padding(homeHeaderHeight, 16, 0, 16)).Children(func() {
			a.dropArea(p)
			spacer(18)
			a.filesHeader(p)
			spacer(14)
			a.filesList(p)
		})
		spacer(130)
	})

	// 标题绝对定位在最上层，容器本身是一层从实心到透明的渐变，
	// 内容滚过时就像沉进背景里。
	ui.Overlay(func() {
		band := ui.Column().Style(
			s.Position(s.Absolute), s.Left(0), s.Right(0), s.Top(0),
			s.Height(homeHeaderHeight+26),
		)
		// 滚起来之后头部整块变实，文案不会和按钮叠在一起；回到顶部再淡回去。
		band.Style(s.Dynamic(func() s.Attr {
			scrolled := clamp01(a.scroll.Y() / 24)
			return ui.GradientFill(ui.LinearGradient{Angle: 180, Stops: []ui.GradientStop{
				{Color: withAlpha(p.Canvas, 1), At: 0},
				{Color: withAlpha(p.Canvas, 1), At: 0.72 + 0.1*scrolled},
				{Color: withAlpha(p.Canvas, 0.6*scrolled), At: 0.86 + 0.06*scrolled},
				{Color: withAlpha(p.Canvas, 0), At: 1},
			}})
		}))
		band.Children(func() {
			ui.Column().Style(s.Width(s.Fill), s.Padding(0, 16)).Children(func() {
				if ui.Current().TitleBar().Peek().Height > 0 {
					ui.Box().Style(s.Width(s.Fill), s.Height(a.titleBarStrip())).DragWindow()
				}
				a.homeHeader(p)
			})
		})
	})

	ui.Overlay(func() {
		// 底部渐隐：列表滚到按钮下方时被吃掉，落点深色纯黑、浅色纯白。
		fade := ui.Box().Style(
			s.Position(s.Absolute), s.Left(0), s.Right(0), s.Bottom(0), s.Height(150),
		).PassThrough(true)

		// 分享中这层逐渐透出橄榄色，像是从底部往上打的光。
		glowOn := ui.AnimateTo(func() float32 { return boolFloat(a.share.Get()) }, ui.Animation{
			Duration:  700 * time.Millisecond,
			Ease:      ui.EaseOut,
			NonMotion: true,
		})
		fade.Style(s.Dynamic(func() s.Attr {
			on := clamp01(glowOn.Get())
			return ui.GradientFill(ui.LinearGradient{Angle: 180, Stops: []ui.GradientStop{
				{Color: withAlpha(p.Canvas, 0), At: 0},
				{Color: withAlpha(p.Canvas.Mix(p.Accent, 0.10*on), 0.92), At: 0.5},
				{Color: withAlpha(p.Fade.Mix(p.Accent, 0.20*on), 1), At: 1},
			}})
		}))

		ui.Show(func() bool { return glowOn.Get() > 0.01 }, func() {
			ui.Box().Style(
				s.Position(s.Absolute), s.Left(0), s.Right(0), s.Bottom(0), s.Height(260),
				s.Dynamic(func() s.Attr {
					on := clamp01(glowOn.Get())
					return ui.GradientFill(ui.RadialGradient{
						Center: ui.Point{X: 0.5, Y: 1},
						Radius: 230,
						Stops: []ui.GradientStop{
							{Color: withAlpha(p.Accent, 0.17*on), At: 0},
							{Color: withAlpha(p.Accent, 0.06*on), At: 0.5},
							{Color: withAlpha(p.Accent, 0), At: 1},
						},
					})
				}),
			).PassThrough(true)
		})

		ui.Row().Style(
			s.Position(s.Absolute), s.Left(0), s.Right(0), s.Bottom(26), s.Justify(s.Center),
		).OnFileDragOver(a.dragging.Set).Children(func() {
			ui.Show(a.selectMode, func() {
				a.selectBar(p)
			}, func() {
				a.shareButton(p)
			})
		})
	})

	// 抽屉常驻构建，关闭时靠 Exit 动画退场。
	a.captchaDrawer(p)
	a.noteDrawer(p)
	a.pureTextDrawer(p)
	a.shareDrawer(p)
	a.deleteDrawer(p)
	a.qrDrawer(p)
}

func (a *App) homeHeader(p Palette) {
	header := ui.Row().Style(s.Align(s.Center)).DragWindow()
	header.Children(func() {
		ui.Column().Style(s.Grow(1)).Children(func() {
			ui.Row().Style(s.Align(s.Center), s.Gap(9)).Children(func() {
				if icon := appIcon(); icon != nil {
					ui.Image(icon).Fit(ui.Cover).Style(s.Width(36), s.Height(36), s.Radius(9))
				}
				ui.Row().Style(s.Align(s.End), s.Gap(4)).Children(func() {
					ui.Text(a.appInfo["name"]).Style(s.FontSize(27), s.FontWeight(800), s.LetterSpacing(-1.2))
					ui.Box().Style(s.Width(5), s.Height(5), s.Radius(1), s.Background(p.Accent), s.Margin(0, 0, 5, 0))
				})
			})
		})
		glassGroup().Children(func() {
			glassSegment(p, "device-desktop-search", func() { a.page.Set(discoverRoute) })
			glassSegment(p, "share", func() { a.shareOpen.Set(true) })
			glassSegment(p, "settings", func() { a.page.Set(settingsRoute) })
		})
	})
}

// dropArea 接住从系统拖进来的文件与文件夹，也提供选择入口。
func (a *App) dropArea(p Palette) {
	// 整块也能点，点了直接开系统的多选文件对话框。
	area := ui.ButtonBase().Style(
		s.Height(132), s.Radius(12), s.Align(s.Center), s.Justify(s.Center),
		s.Background(p.Surface), s.BorderWidth(1), s.BorderStyle(s.Dashed),
		s.BorderColor(p.Border), s.Cursor(s.CursorPointer),
		s.Hover(s.BorderColor(s.RGBA(124, 126, 44, 0.45))),
		s.When(a.dragging, s.BorderColor(p.Accent), s.Background(s.RGBA(124, 126, 44, 0.10))),
	).OnClick(func() { a.addPaths(services.File().SelectFiles()) })

	// ButtonBase 是横向排布，里面再放一列，三个元素才能换行居中。
	area.Children(func() {
		ui.Column().Style(s.Gap(8), s.Align(s.Center), s.Justify(s.Center)).PassThrough(true).Children(func() {
			// 深色用液态玻璃；浅色下玻璃与白底糊在一起，改成灰色实底。按下由外层整块接住。
			pill := ui.Row().Style(s.Height(34), s.Padding(0, 16), s.Radius(11)).PassThrough(true)
			if p.Dark {
				pill.Material(glass.Glass{})
				pill.Style(s.Hover(s.Background(glassLift(p, 0.08))))
			} else {
				pill.Style(s.Background(p.SurfaceHover), s.Hover(s.Background(p.Pressed)))
			}
			pill.Children(func() {
				ui.Row().Style(s.Gap(6), s.Align(s.Center)).Children(func() {
					ui.Icon(icon("plus")).Style(s.FontSize(14), s.TextColor(p.Text))
					ui.Text(locales.HomeUploadButton()).Style(s.FontSize(12.5), s.FontWeight(600),
						s.TextColor(p.Text), s.SingleLine(true))
				})
			})

			ui.Text(locales.HomeDropHint()).Style(s.FontSize(13.5), s.FontWeight(700),
				s.TextColor(p.Text), s.TextAlign(s.Center))
			ui.Text(locales.HomeNoLimit()).Style(s.FontSize(11.5), s.TextColor(p.Muted),
				s.TextAlign(s.Center))
		})
	})
}

func (a *App) filesHeader(p Palette) {
	count := ui.NewMemo(func() int { return len(a.files.Get()) })

	ui.Row().Style(s.Align(s.Center)).Children(func() {
		ui.Row().Style(s.Grow(1), s.Gap(6), s.Align(s.Baseline)).Children(func() {
			ui.Text(locales.HomeFileList()).Style(s.FontSize(17), s.FontWeight(800))
			ui.Show(func() bool { return count.Get() > 0 }, func() {
				ui.Textf("(%d)", count).Style(s.FontSize(15), s.FontWeight(800), s.TextColor(p.Accent))
			})
		})
		ui.Show(a.selectMode, func() {
			glassGroup().Children(func() {
				glassSegment(p, "x", a.leaveSelect)
			})
		}, func() {
			glassGroup().Children(func() {
				glassSegment(p, "lock", a.openCaptcha)
				glassSegment(p, "text-plus", a.addPureText)
				ui.Show(func() bool { return count.Get() > 0 }, func() {
					glassSegment(p, "trash", a.enterSelect)
				})
			})
		})
	})
}

func (a *App) filesList(p Palette) {
	count := ui.NewMemo(func() int { return len(a.files.Get()) })

	ui.Show(func() bool { return count.Get() == 0 }, func() {
		ui.Column().Style(s.Height(220)).Children(func() { a.emptyList(p) })
	}, func() {
		// 卡片本身不滚，滚动交给外层的整页滚动容器。
		ui.Column().Style(
			s.Width(s.Fill), s.Radius(12), s.Background(p.Surface),
			s.BorderWidth(1), s.BorderColor(p.Border),
			s.ClipInset(s.Inset{Radius: 12}),
		).Children(func() {
			ui.Dynamic(func() {
				for i, f := range a.files.Get() {
					a.fileRow(p, i, f)
				}
			})
		})
	})
}

func (a *App) fileRow(p Palette, i int, f services.FileInfo) {
	row := ui.Column().Style(s.Width(s.Fill))
	row.Children(func() {
		if i > 0 {
			// 分割线从文字起始处开始，像 iOS 那样不压到图标。
			ui.Row().Style(s.Padding(0, 0, 0, 56)).Children(func() {
				ui.Box().Style(s.Height(1), s.Width(s.Fill), s.Background(p.Border))
			})
		}

		body := ui.Row().Style(
			s.Padding(9, 12), s.Gap(12), s.Align(s.Center),
			s.Hover(s.Background(p.SurfaceHover)),
			s.When(func() bool { return a.selectMode.Get() && a.selected.Has(f.Id) },
				s.Background(s.RGBA(124, 126, 44, 0.12))),
		)
		// 右键菜单：在文件管理器中打开、删除这一项。
		body.ContextMenu(func(m *ui.Menu) {
			m.Item(locales.HomeOpenInManager()).Disabled(f.Type == "pure-text").
				OnClick(func() { services.File().OpenInFileManager(f.Path) })
			m.Separator()
			m.Item(locales.SelectDelete()).OnClick(func() {
				a.selected.Clear()
				a.selected.Add(f.Id)
				a.deleteAsk.Set(true)
			})
		})

		body.OnClick(func() {
			if a.selectMode.Peek() {
				a.toggleSelected(f.Id)
				return
			}
			if f.Type == "pure-text" {
				a.openTextDrawer(f)
			}
		})

		body.Children(func() {
			tile := ui.Column().Style(s.Width(34), s.Height(34), s.Radius(8),
				s.Align(s.Center), s.Justify(s.Center), s.Background(p.SurfaceHover))
			tile.Children(func() {
				ui.Icon(icon(fileIcon(f))).Style(s.FontSize(18), s.TextColor(fileTint(f)))
			})

			ui.Column().Style(s.Grow(1), s.Gap(3)).Children(func() {
				if f.Type == "pure-text" {
					a.pureTextRow(p, f)
				} else {
					ui.Text(f.Name).Style(s.FontSize(13.5), s.FontWeight(700), s.SingleLine(true))
					ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
						meta := humanSize(f.Size)
						if f.Type == "folder" {
							meta = locales.HomeFolder()
						}
						ui.Text(meta).Style(s.FontSize(11.5), s.TextColor(p.Muted))
						a.noteLink(p, f)
					})
				}
			})

			ui.Show(a.selectMode, func() {
				a.selectBox(p, f.Id)
			})
		})
	})
}

// emptyList 是清单为空时的占位：居中的图标与说明，本身也接得住拖进来的文件。
func (a *App) emptyList(p Palette) {
	box := ui.Column().Style(s.Grow(1), s.Align(s.Center), s.Justify(s.Center), s.Padding(0, 0, 40, 0))

	box.Children(func() {
		tile := ui.Column().Style(s.Width(46), s.Height(46), s.Radius(12),
			s.Align(s.Center), s.Justify(s.Center), s.Background(p.SurfaceHover),
			s.When(a.dragging, s.Background(s.RGBA(124, 126, 44, 0.18))))
		tile.Children(func() {
			ui.Icon(icon("files-off")).Style(s.FontSize(21), s.TextColor(func() s.Color {
				if a.dragging.Get() {
					return p.Accent
				}
				return p.Muted
			}))
		})

		spacer(12)
		ui.Text(locales.HomeEmptyTitle()).Style(s.FontSize(13), s.FontWeight(700),
			s.TextColor(p.Subtle))
		spacer(5)
		ui.Text(locales.HomeEmptyHint()).Style(s.FontSize(11.5), s.TextColor(p.Muted),
			s.TextAlign(s.Center), s.MaxWidth(220))
	})
}

func (a *App) pureTextRow(p Palette, f services.FileInfo) {
	name := f.Name
	if name == "" {
		name = locales.HomePureText()
	}
	ui.Text(name).Style(s.FontSize(13.5), s.FontWeight(700), s.SingleLine(true))

	preview := f.Text
	if preview == "" {
		preview = locales.HomeTextNoContent()
	}
	link := ui.ButtonBase().Style(s.Padding(0), s.Background(s.Transparent),
		s.Justify(s.Start), s.Gap(4), s.Cursor(s.CursorPointer)).
		OnClick(func() { a.openTextDrawer(f) })
	link.Children(func() {
		ui.Icon(icon("edit")).Style(s.FontSize(13), s.TextColor(p.Accent))
		ui.Text(preview).Style(s.FontSize(11.5), s.TextColor(p.Accent), s.SingleLine(true))
	})
}

func (a *App) noteLink(p Palette, f services.FileInfo) {
	label := f.Note
	if label == "" {
		label = locales.HomeNoteAdd()
	}
	link := ui.ButtonBase().Style(s.Padding(0), s.Background(s.Transparent),
		s.Justify(s.Start), s.Gap(4), s.Cursor(s.CursorPointer)).OnClick(func() {
		a.noteID = f.Id
		a.noteDraft.Set(f.Note)
		a.noteOpen.Set(true)
	})
	link.Children(func() {
		ui.Icon(icon("message-plus")).Style(s.FontSize(12), s.TextColor(p.Accent))
		ui.Text(label).Style(s.FontSize(11.5), s.TextColor(p.Accent), s.SingleLine(true))
	})
}

func (a *App) shareButton(p Palette) {
	box := ui.Row().Style(s.Width(56), s.Height(56), s.Align(s.Center), s.Justify(s.Center))
	box.Children(func() {
		b := ui.ButtonBase().Style(
			s.Width(56), s.Height(56), s.Padding(0), s.Radius(999),
			s.Background(p.Accent), s.Cursor(s.CursorPointer),
			s.Shadow(s.BoxShadow{Y: 10, Blur: 28, Spread: -4, Color: s.RGBA(124, 126, 44, 0.55)}),
			s.Hover(s.Background(s.Hex("#8b8d38"))),
		).OnClick(a.toggleShare)
		b.Label(func() string {
			if a.share.Get() {
				return locales.HomeShareStop()
			}
			return locales.HomeShareStart()
		})

		// 带过冲的弹簧值：0 未分享，1 分享中。
		on := ui.AnimateTo(func() float32 { return boolFloat(a.share.Get()) }, ui.Animation{
			Spring:    ui.SpringOptions{Duration: 380 * time.Millisecond, Bounce: 0.28},
			NonMotion: true,
		})

		// 分享中：两圈错开的呼吸光晕，先实心后描边，扩张到位再淡出。
		ui.Show(func() bool { return on.Get() > 0.02 }, func() {
			halo := ui.Loop(1600*time.Millisecond, ui.Linear)
			for i := 0; i < 2; i++ {
				offset := float32(0)
				peak := float32(0.35)
				if i == 1 {
					offset, peak = 0.3125, 0.5
				}
				ring := ui.Box().Style(
					s.Position(s.Absolute), s.Left(0), s.Top(0), s.Right(0), s.Bottom(0),
					s.Radius(999),
				).PassThrough(true)
				if i == 0 {
					ring.Style(s.Background(p.Accent))
				} else {
					ring.Style(s.BorderWidth(1.5), s.BorderColor(p.Accent))
				}
				ring.Style(s.Dynamic(func() s.Attr {
					u := frac(halo.Get() + offset)
					opacity, scale := pulse(u, peak)
					return s.Of(s.Opacity(opacity*clamp01(on.Get())),
						s.ScaleX(scale), s.ScaleY(scale))
				}))
			}
		})

		// 图标交叉切换：一个转出去，另一个从反方向转进来。
		b.Children(func() {
			ui.Box().Style(s.Width(26), s.Height(26)).Children(func() {
				swapIcon(p, "broadcast",
					func() float32 { return 1 - on.Get() },
					func() float32 { return -90 * on.Get() },
					func() float32 { return 1 - 0.4*on.Get() })
				swapIcon(p, "player-stop",
					on.Get,
					func() float32 { return 90 * (1 - on.Get()) },
					func() float32 { return 0.6 + 0.4*on.Get() })
			})
		})
	})
}

// swapIcon 是叠在同一个位置上的图标，用透明度、角度和缩放做切换。
func swapIcon(p Palette, name string, opacity, rotate, scale func() float32) {
	layer := ui.Box().Style(
		s.Position(s.Absolute), s.Left(0), s.Top(0), s.Right(0), s.Bottom(0),
		s.Align(s.Center), s.Justify(s.Center),
		ui.LiveOpacity(opacity),
		s.Rotate(rotate),
		s.ScaleX(scale), s.ScaleY(scale),
	).PassThrough(true)
	layer.Children(func() {
		ui.Icon(icon(name)).Style(s.FontSize(24), s.TextColor(p.AccentText))
	})
}

// pulse 把 0..1 的循环时间换成光晕的透明度与缩放：前 45% 扩张并浮现，之后停在原处淡出。
func pulse(u, peak float32) (opacity, scale float32) {
	if u <= 0.45 {
		k := u / 0.45
		return peak * k, 1 + 0.22*k
	}
	return peak * (1 - (u-0.45)/0.55), 1.22
}

func frac(v float32) float32 {
	v -= float32(int(v))
	if v < 0 {
		v++
	}
	return v
}

func clamp01(v float32) float32 {
	if v < 0 {
		return 0
	}
	if v > 1 {
		return 1
	}
	return v
}

func boolFloat(b bool) float32 {
	if b {
		return 1
	}
	return 0
}

func (a *App) noteDrawer(p Palette) {
	a.drawer(p, a.noteOpen, drawerSpec{
		icon:  "message-plus",
		title: locales.HomeNoteTitle,
		body: func() {
			labeledField(p, locales.HomeNoteLabel(), func() {
				ui.TextInput(a.noteDraft).
					Placeholder(locales.HomeNotePlaceholder()).
					OnSubmit(func() { a.saveNote() }).
					AutoFocus().Key("note").Style(
					s.Width(s.Fill), s.FontSize(13), s.Padding(0),
					s.Background(s.Transparent), s.BorderWidth(0))
			})
		},
		footer: func() {
			ui.Spacer().Style(s.Grow(1))
			dialogButton(p, locales.DialogCancel(), func() { a.noteOpen.Set(false) })
			primaryDialogButton(p, locales.DialogConfirm(), a.saveNote)
		},
	})
}

func (a *App) pureTextDrawer(p Palette) {
	a.drawer(p, a.textOpen, drawerSpec{
		header: func() {
			ui.Text(locales.HomeEditText()).Style(s.FontSize(11), s.FontWeight(700),
				s.LetterSpacing(0.4), s.TextColor(p.Muted))
			spacer(6)

			// 标题就地可改：输入框长得像标题，右边一个笔形图标提示可编辑。
			ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
				ui.TextInput(a.textName).
					Placeholder(locales.HomeTextInputTitle()).
					AutoFocus().Key("text-name").Style(
					s.Grow(1), s.FontSize(21), s.FontWeight(800), s.Padding(0),
					s.Background(s.Transparent), s.BorderWidth(0))
				ui.Icon(icon("edit")).Style(s.FontSize(14), s.TextColor(p.Muted))
			})
		},
		body: func() {
			labeledField(p, locales.HomeTextContentLabel(), func() {
				ui.TextArea(a.textDraft).Lines(6, 14).
					Placeholder(locales.HomeEnterContent()).
					Key("text-body").Style(
					s.Width(s.Fill), s.FontSize(13), s.Padding(0),
					s.Background(s.Transparent), s.BorderWidth(0))
			})
		},
		footer: func() {
			ui.Spacer().Style(s.Grow(1))
			dialogButton(p, locales.DialogCancel(), func() { a.textOpen.Set(false) })
			primaryDialogButton(p, locales.DialogConfirm(), a.saveText)
		},
	})
}

// openTextDrawer 把条目的标题与内容读进草稿，改完点确认才写回。
func (a *App) openTextDrawer(f services.FileInfo) {
	a.textID, a.textNew = f.Id, false
	a.textName.Set(f.Name)
	a.textDraft.Set(f.Text)
	a.textOpen.Set(true)
}

// addPureText 只是打开一个空白抽屉：确认时才真正落成条目，取消就什么都不留。
func (a *App) addPureText() {
	a.textID, a.textNew = "", true
	a.textName.Set("")
	a.textDraft.Set("")
	a.textOpen.Set(true)
}

// addPaths 把选中的路径变成分享项，去重后写回存储。
func (a *App) addPaths(paths []string) {
	added := false
	a.files.Update(func(files []services.FileInfo) []services.FileInfo {
		for _, path := range paths {
			if hasPath(files, path) {
				continue
			}
			file := services.File().GetFile(path)
			if file == nil {
				continue
			}
			files = append(files, *file)
			added = true
		}
		return files
	})
	if added {
		services.Storage().Set("share-list", a.files.Peek())
	}
}

func hasPath(files []services.FileInfo, path string) bool {
	for _, f := range files {
		if f.Path == path {
			return true
		}
	}
	return false
}

func (a *App) saveNote() {
	note := a.noteDraft.Peek()
	a.files.Update(func(files []services.FileInfo) []services.FileInfo {
		for i := range files {
			if files[i].Id == a.noteID {
				files[i].Note = note
			}
		}
		return files
	})
	a.noteOpen.Set(false)
	services.Storage().Set("share-list", a.files.Peek())
}

func (a *App) saveText() {
	name, text := a.textName.Peek(), a.textDraft.Peek()
	if a.textNew && name == "" && text == "" {
		// 什么都没填就点确认，等于取消。
		a.textNew, a.textID = false, ""
		a.textOpen.Set(false)
		return
	}
	if a.textNew {
		id := uuid.NewString()
		a.files.Update(func(files []services.FileInfo) []services.FileInfo {
			return append(files, services.FileInfo{
				Id: id, Path: id, Type: "pure-text", Name: name, Text: text,
			})
		})
		a.textNew = false
	} else {
		a.files.Update(func(files []services.FileInfo) []services.FileInfo {
			for i := range files {
				if files[i].Id == a.textID {
					files[i].Name = name
					files[i].Text = text
				}
			}
			return files
		})
	}
	a.textOpen.Set(false)
	services.Storage().Set("share-list", a.files.Peek())
}

func (a *App) applyCaptcha() {
	a.captcha = a.joinCode()
	services.Share().SetCaptcha(a.captcha)
}

func (a *App) toggleShare() {
	a.share.Update(func(share bool) bool { return !share })
	on := a.share.Peek()
	services.Storage().Set("is-share", on)
	if on {
		services.Storage().Set("share-list", a.files.Peek())
		app.Gin().Start(":" + a.port.Peek())
		return
	}
	app.Gin().Stop()
}

func fileIcon(f services.FileInfo) string {
	if f.Type == "folder" {
		return "folder"
	}
	if f.Type == "pure-text" {
		return "keyboard"
	}
	if name, ok := fileIcons[f.Type]; ok {
		return name
	}
	return "file"
}

// fileTint 给每种文件类型一块颜色，图标用白色压在上面，像 iOS 设置里的图标。
func fileTint(f services.FileInfo) s.Color {
	switch f.Type {
	case "folder":
		return s.Hex("#3b82f6")
	case "pure-text":
		return s.Hex("#7c7e2c")
	case "jpg", "jpeg", "png", "gif", "svg", "bmp":
		return s.Hex("#0ea5e9")
	case "pdf":
		return s.Hex("#ef4444")
	case "doc", "docx":
		return s.Hex("#2563eb")
	case "xls", "xlsx":
		return s.Hex("#16a34a")
	case "ppt", "pptx":
		return s.Hex("#ea580c")
	case "zip", "rar", "7z", "tar", "gz", "iso":
		return s.Hex("#d97706")
	case "apk":
		return s.Hex("#22c55e")
	case "ipa":
		return s.Hex("#64748b")
	case "ts", "js", "tsx", "jsx", "html", "css", "scss", "json", "yaml", "toml":
		return s.Hex("#8b5cf6")
	case "md", "txt":
		return s.Hex("#64748b")
	}
	return s.Hex("#6b7280")
}

// fileIcons 对齐 Web 端 Uploader/file-type.ts 的映射。
var fileIcons = map[string]string{
	"jpg": "file-type-jpg", "jpeg": "file-type-jpg", "png": "file-type-png",
	"gif": "photo-bolt", "svg": "file-type-svg", "bmp": "file-type-bmp",
	"pdf": "file-type-pdf", "doc": "file-type-doc", "docx": "file-type-doc",
	"xls": "file-type-xls", "xlsx": "file-type-xls",
	"ppt": "file-type-ppt", "pptx": "file-type-ppt",
	"txt": "file-type-txt", "zip": "file-type-zip",
	"rar": "file-zip", "7z": "file-zip", "tar": "file-zip", "gz": "file-zip",
	"ts": "file-type-ts", "js": "file-type-js", "html": "file-type-html",
	"css": "file-type-css", "scss": "file-type-css", "json": "file-dots",
	"yaml": "file-dots", "toml": "file-dots", "md": "markdown",
	"apk": "brand-android", "ipa": "brand-apple",
}

func humanSize(size int64) string {
	const unit = 1024
	if size < unit {
		return fmt.Sprintf("%d B", size)
	}
	units := []string{"KB", "MB", "GB", "TB"}
	value := float64(size)
	for _, u := range units {
		value /= unit
		if value < unit {
			return fmt.Sprintf("%.2f%s", value, u)
		}
	}
	return fmt.Sprintf("%.2fPB", value/unit)
}
