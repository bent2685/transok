package desktop

import (
	"transok/backend/services"
	"transok/locales"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/i18n"
	"github.com/egoist/mygo/plugins/updater"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func (a *App) settings(p Palette) {
	ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(0, 16, 16, 16)).Children(func() {
		dragHeader(p, locales.SettingsTitle(), func() { a.page.Set(homeRoute) })

		spacer(22)
		sectionLabel(p, locales.SettingsCommon())
		spacer(8)

		card(p).Children(func() {
			a.languageRow(p)
			divider(p)
			a.portRow(p)
			divider(p)
			a.deviceRow(p)
		})

		spacer(22)
		sectionLabel(p, locales.SettingsAbout())
		spacer(8)

		card(p).Children(func() {
			a.valueRow(p, "circle-dot", locales.SettingsAppName(), a.appInfo["name"])
			divider(p)
			a.versionRow(p)
			divider(p)
			a.valueRow(p, "user-circle", locales.SettingsAuthor(), a.appInfo["author"])
			divider(p)
			a.valueRow(p, "mail", locales.SettingsEmail(), a.appInfo["email"])
			divider(p)

			ui.Row().Style(
				s.Gap(12), s.Align(s.Center), s.Padding(11, 14), s.Height(48),
				s.Cursor(s.CursorPointer), s.Hover(s.Background(glassLift(p, 0.06))),
			).OnClick(func() {
				mygo.Shell.OpenExternal("https://github.com/bent2685/transok")
			}).Children(func() {
				ui.Icon(icon("brand-github")).Style(s.FontSize(17), s.TextColor(p.Text))
				ui.Text("Github").Style(s.Grow(1), s.FontSize(13.5), s.FontWeight(700))
				ui.Text("transok").Style(s.FontSize(13.5), s.FontWeight(700))
			})
		})

		spacer(18)
		ui.Row().Style(s.Justify(s.Center)).Children(func() {
			ui.Text(locales.SettingsFooter()).Style(s.FontSize(11.5), s.TextColor(p.Muted))
		})
	})
}

// dragHeader 是详情页的返回键 + 大标题，兼作窗口拖动区。
func dragHeader(p Palette, title string, back func()) {
	header := ui.Row().Style(s.Gap(12), s.Align(s.Center)).DragWindow()
	header.Children(func() {
		circleButton(p, "arrow-left", back)
		ui.Text(title).Style(s.FontSize(27), s.FontWeight(800), s.LetterSpacing(-1))
	})
}

// row 是卡片里的一行：图标 + 标题 + 右侧内容。
func (a *App) row(p Palette, iconName, label string, trailing func()) ui.Element {
	row := ui.Row().Style(s.Gap(12), s.Align(s.Center), s.Padding(11, 14), s.Height(48))
	row.Children(func() {
		ui.Icon(icon(iconName)).Style(s.FontSize(17), s.TextColor(p.Text))
		ui.Text(label).Style(s.Grow(1), s.FontSize(13.5), s.FontWeight(700), s.SingleLine(true))
		if trailing != nil {
			trailing()
		}
	})
	return row
}

// rowHover 只给能点的行加悬停底色，纯展示的行不加。
func rowHover(row ui.Element, p Palette) ui.Element {
	return row.Style(s.Hover(s.Background(glassLift(p, 0.06))))
}

func (a *App) valueRow(p Palette, iconName, label, value string) ui.Element {
	return a.row(p, iconName, label, func() {
		ui.Text(value).Style(s.FontSize(13), s.TextColor(p.Text), s.SingleLine(true))
	})
}

func (a *App) portRow(p Palette) {
	row := a.row(p, "plug", locales.SettingsPort(), func() {
		input := a.fieldInput(p, "port", a.port)
		input.OnSubmit(func() { services.Storage().Set("port", a.port.Peek()) })
		input.OnChange(func() { services.Storage().Set("port", a.port.Peek()) })
	})
	rowHover(row, p)
}

// deviceRow 让设备名就地在输入框里改，改完写回存储，mDNS 广播读的就是它。
func (a *App) deviceRow(p Palette) {
	row := a.row(p, "device-laptop", locales.SettingsDeviceName(), func() {
		input := a.fieldInput(p, "device", a.device)
		input.OnSubmit(func() { services.Storage().Set("uname", a.device.Peek()) })
		input.OnChange(func() { services.Storage().Set("uname", a.device.Peek()) })
	})
	rowHover(row, p)
}

// controlWidth 是每行右侧操作区的统一宽度，三个控件对齐成一条竖线。
const controlWidth float32 = 96

// fieldInput 是行右侧的无边框输入框，保留圆角底色。
func (a *App) fieldInput(p Palette, key string, value *ui.Signal[string]) *ui.TextInputElement {
	input := ui.TextInput(value)
	input.Key(key).Style(
		s.Width(controlWidth), s.Height(28), s.Radius(7),
		s.FontSize(13), s.TextAlign(s.End), s.Padding(0, 8),
		s.Background(p.Canvas), s.BorderWidth(0),
	)
	return input
}

// versionRow 显示版本号，点击手动检查更新，弹出的是 updater 插件的原生更新窗口。
func (a *App) versionRow(p Palette) {
	row := a.row(p, "info-circle", locales.SettingsVersion(), func() {
		ui.Text(a.appInfo["version"]).Style(s.FontSize(13), s.TextColor(p.Text), s.SingleLine(true))
		ui.Icon(icon("refresh")).Style(s.FontSize(14), s.TextColor(p.Muted))
	})
	row.Style(s.Cursor(s.CursorPointer)).OnClick(updater.CheckForUpdates)
	rowHover(row, p)
}

func (a *App) languageRow(p Palette) {
	row := a.row(p, "language", locales.SettingsLanguage(), func() {
		sel := ui.SelectBase(a.language)
		sel.Trigger.Style(
			s.Width(controlWidth), s.Height(30), s.Padding(0, 10), s.Radius(8), s.Gap(6),
			s.Align(s.Center), s.Justify(s.End), s.Background(p.Canvas),
			s.BorderWidth(0), s.Cursor(s.CursorPointer),
		)
		sel.Trigger.Children(func() {
			ui.Text(func() string { return i18n.Autonym(a.language.Get()) }).
				Style(s.FontSize(13), s.SingleLine(true))
			ui.Icon(icon("chevron-down")).Style(s.FontSize(14), s.TextColor(p.Muted))
		})
		sel.Popup(func(panel ui.Element) {
			panel.Style(
				s.Margin(4, 0, 0, 0), s.Padding(4), s.Radius(10),
				s.Background(p.Canvas), s.BorderWidth(1), s.BorderColor(p.Border),
			)
			for _, tag := range languages {
				item := sel.Item(tag).Style(
					s.Padding(7, 10), s.Radius(6), s.Cursor(s.CursorPointer),
					s.Focused(s.Background(p.Accent)),
				)
				item.Children(func() {
					ui.Text(i18n.Autonym(tag)).Style(s.FontSize(13))
				})
			}
		})
	})
	rowHover(row, p)
}
