package desktop

import (
	"embed"
	"sync"

	"github.com/egoist/mygo/plugins/glass"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

//go:embed static/appicon.png
var staticFS embed.FS

// appIcon 是标题左边那个 App 图标，只在第一次用到时解码。
var appIcon = sync.OnceValue(func() *ui.Bitmap {
	data, err := staticFS.ReadFile("static/appicon.png")
	if err != nil {
		return nil
	}
	img, err := ui.DecodeBitmap(data)
	if err != nil {
		return nil
	}
	return img
})

// 这是几个页面共用的视觉零件，尺寸对齐迁移前 Web 端的写法。
// 需要自己控制底色边框的地方一律用 ui.ButtonBase：ui.Button 会按主题
// 重刷底色，压不住。

// glassGroup 是液态玻璃风格的按钮组：整块玻璃胶囊，里面并排放按钮，
// 悬停时只有被指到的那一格浮出一层薄光。
func glassGroup() ui.Element {
	return ui.Row().Style(s.Padding(3), s.Gap(2), s.Radius(14)).Material(glass.Glass{})
}

// glassSegment 是按钮组里的一格：只放图标。
func glassSegment(p Palette, name string, onClick func()) ui.Element {
	b := ui.ButtonBase().Style(s.Width(32), s.Height(32), s.Padding(0), s.Radius(11),
		s.Cursor(s.CursorPointer),
		s.Hover(s.Background(glassLift(p, 0.10))),
		s.Pressed(s.Background(glassLift(p, 0.16))),
	).OnClick(onClick)
	b.Children(func() {
		ui.Icon(icon(name)).Style(s.FontSize(16), s.TextColor(p.Text))
	})
	return b
}

// glassLift 是玻璃上叠的那层光：深色模式提亮，浅色模式压暗。
func glassLift(p Palette, a float32) s.Color {
	if p.Dark {
		return s.RGBA(255, 255, 255, a)
	}
	return s.RGBA(0, 0, 0, a*0.7)
}

// iconButton 是标题栏右侧那种方块图标按钮。
func iconButton(p Palette, name string, onClick func()) ui.Element {
	b := ui.ButtonBase().Style(s.Width(36), s.Height(36), s.Padding(0), s.Radius(8),
		s.Background(p.Surface), s.BorderWidth(1), s.BorderColor(p.Border),
		s.Cursor(s.CursorPointer),
		s.Hover(s.Background(p.SurfaceHover), s.BorderColor(s.RGBA(124, 126, 44, 0.45))),
	).OnClick(onClick)
	b.Children(func() {
		ui.Icon(icon(name)).Style(s.FontSize(17), s.TextColor(p.Text))
	})
	return b
}

// circleButton 是二级页面左上角的返回键，同样用液态玻璃，按下会有轻微回弹。
func circleButton(p Palette, name string, onClick func()) ui.Element {
	b := ui.ButtonBase().Style(s.Width(38), s.Height(38), s.Padding(0), s.Radius(999),
		s.Cursor(s.CursorPointer),
	).Material(glass.Glass{Interactive: true}).OnClick(onClick)
	b.Children(func() {
		ui.Icon(icon(name)).Style(s.FontSize(17), s.TextColor(p.Text))
	})
	return b
}

// chip 是「纯文本」这类带图标的小胶囊按钮。
func chip(p Palette, iconName, label string, onClick func()) ui.Element {
	b := ui.ButtonBase().Style(s.Height(32), s.Padding(0, 12), s.Radius(8),
		s.Background(p.Surface), s.BorderWidth(1), s.BorderColor(p.Border),
		s.Cursor(s.CursorPointer),
		s.Hover(s.Background(p.SurfaceHover), s.BorderColor(s.RGBA(124, 126, 44, 0.45))),
	).OnClick(onClick)
	b.Children(func() {
		ui.Row().Style(s.Gap(6), s.Align(s.Center)).Children(func() {
			if label != "" {
				ui.Text(label).Style(s.FontSize(11), s.FontWeight(700), s.LetterSpacing(0.6), s.SingleLine(true))
			}
			ui.Icon(icon(iconName)).Style(s.FontSize(15), s.TextColor(p.Text))
		})
	})
	return b
}

// closeButton 是抽屉右上角的关闭键：圆形底色，悬停提亮。
func closeButton(p Palette, onClick func()) ui.Element {
	hover := ui.NewSignal(false)
	b := ui.ButtonBase().Style(s.Width(28), s.Height(28), s.Padding(0), s.Radius(999),
		s.Background(p.SurfaceHover), s.Cursor(s.CursorPointer),
		s.Hover(s.Background(p.Pressed)),
	).OnHover(hover.Set).OnClick(onClick)
	b.Children(func() {
		ui.Icon(icon("x")).Style(s.FontSize(14), s.TextColor(func() s.Color {
			if hover.Get() {
				return p.Text
			}
			return p.Muted
		}))
	})
	return b
}

// card 是设置页那种分组卡片：横向不留 padding，行自己带内缩，
// 这样行的悬停底色才能铺满整张卡片。
func card(p Palette) ui.Element {
	return ui.Column().Style(s.Padding(2, 0), s.Radius(12),
		s.Background(p.Surface), s.BorderWidth(1), s.BorderColor(p.Border),
		s.ClipInset(s.Inset{Radius: 12}))
}

func divider(p Palette) {
	ui.Box().Style(s.Height(1), s.Width(s.Fill), s.Background(p.Border))
}

func sectionLabel(p Palette, text string) {
	ui.Text(text).Style(s.FontSize(12), s.FontWeight(700), s.TextColor(p.Subtle))
}

// withAlpha 给颜色换一个透明度，做渐隐的分段。
func withAlpha(c s.Color, a float32) s.Color {
	return s.RGBA(c.R, c.G, c.B, a)
}

// spacer 只是撑开一段固定高度：ui.Spacer 会吃掉剩余空间，这里不要它。
func spacer(h float32) {
	ui.Box().Style(s.Height(h), s.Width(s.Fill))
}

// labeledField 是带背景的输入字段：标签落在左上角，输入区透明贴在它下面，
// 获得焦点时外框转成橄榄色。
func labeledField(p Palette, label string, input func()) ui.Element {
	field := ui.Column().Style(s.Width(s.Fill), s.Padding(9, 12, 10, 12), s.Radius(10),
		s.Background(p.Canvas), s.BorderWidth(1), s.BorderColor(p.Border),
		s.FocusWithin(s.BorderColor(p.Accent)))
	field.Children(func() {
		ui.Text(label).Style(s.FontSize(10.5), s.FontWeight(700), s.LetterSpacing(0.5), s.TextColor(p.Muted))
		spacer(5)
		input()
	})
	return field
}

// dialogButton 是抽屉里的无底色文字按钮。
func dialogButton(p Palette, label string, onClick func()) ui.Element {
	b := ui.ButtonBase().Style(s.Height(38), s.Padding(0, 14), s.Radius(10),
		s.Cursor(s.CursorPointer), s.Hover(s.Background(p.SurfaceHover))).OnClick(onClick)
	b.Children(func() {
		ui.Text(label).Style(s.FontSize(13.5), s.TextColor(p.Text))
	})
	return b
}

// dialogIconButton 是抽屉里带图标的描边按钮，图标可以单独着色。
func dialogIconButton(p Palette, iconName string, iconColor s.Color, label string, onClick func()) ui.Element {
	b := ui.ButtonBase().Style(s.Height(38), s.Padding(0, 14), s.Radius(10),
		s.Background(p.Elevated), s.BorderWidth(1), s.BorderColor(p.Border),
		s.Cursor(s.CursorPointer), s.Hover(s.Background(p.SurfaceHover))).OnClick(onClick)
	b.Children(func() {
		ui.Row().Style(s.Gap(7), s.Align(s.Center)).Children(func() {
			ui.Icon(icon(iconName)).Style(s.FontSize(15), s.TextColor(iconColor))
			ui.Text(label).Style(s.FontSize(13.5), s.TextColor(p.Text))
		})
	})
	return b
}

// dialogGhostButton 是抽屉里带图标的纯文字按钮，样式同无底色的取消键。
func dialogGhostButton(p Palette, iconName string, iconColor s.Color, label string, onClick func()) ui.Element {
	b := ui.ButtonBase().Style(s.Height(38), s.Padding(0, 14), s.Radius(10),
		s.Cursor(s.CursorPointer), s.Hover(s.Background(p.SurfaceHover))).OnClick(onClick)
	b.Children(func() {
		ui.Row().Style(s.Gap(7), s.Align(s.Center)).Children(func() {
			ui.Icon(icon(iconName)).Style(s.FontSize(15), s.TextColor(iconColor))
			ui.Text(label).Style(s.FontSize(13.5), s.TextColor(p.Text))
		})
	})
	return b
}

// primaryDialogButton 是对话框里的主按钮。
func primaryDialogButton(p Palette, label string, onClick func()) ui.Element {
	b := ui.ButtonBase().Style(s.Height(38), s.Padding(0, 16), s.Radius(10),
		s.Background(p.Accent), s.Cursor(s.CursorPointer),
		s.Hover(s.Background(s.Hex("#8b8d38")))).OnClick(onClick)
	b.Children(func() {
		ui.Text(label).Style(s.FontSize(13.5), s.TextColor(p.AccentText))
	})
	return b
}
