package desktop

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// 抽屉的进出场：遮罩淡入淡出，面板从自身高度滑上来，带一点回弹。
var (
	drawerBackdrop = &ui.Transition{
		Animation: ui.Animation{Duration: 240 * time.Millisecond, Ease: ui.EaseOut},
		Opacity:   true,
	}
	drawerPanel = &ui.Transition{
		Animation: ui.Animation{Spring: ui.SpringOptions{Duration: 320 * time.Millisecond, Bounce: 0.16}},
		Opacity:   true,
		Pose:      true,
	}
)

// drawerSpec 描述一个抽屉：顶部橄榄图标块、标题与说明，中间由 body 填，
// 底部由 footer 排按钮。二级面板都走这一个组件，观感才一致。
type drawerSpec struct {
	icon        string
	title       func() string
	description func() string
	// center 把默认头部改成一列居中，用于短文案的面板（如验证码）。
	center bool
	// header 取代默认的图标 + 标题行，用于标题本身可编辑的抽屉。
	header func()
	body   func()
	footer func()
}

// drawer 是全局的底部抽屉：点遮罩、按 Esc 或点右上角的叉都能收起。
func (a *App) drawer(p Palette, open *ui.Signal[bool], spec drawerSpec) {
	close := func() { open.Set(false) }

	ui.Overlay(func() {
		ui.Show(open, func() {
			// 遮罩与面板是兄弟：各自的进出场才互不牵连。
			back := ui.Box().Style(
				s.Position(s.Absolute), s.Left(0), s.Top(0), s.Right(0), s.Bottom(0),
				s.Background(s.RGBA(0, 0, 0, 0.62)), ui.Animate(drawerBackdrop),
				s.Enter(s.Opacity(0)), s.Exit(s.Opacity(0)),
			).Modal()
			back.OnClick(close).OnFileDragOver(a.dragging.Set)

			wrap := ui.Column().Style(
				s.Position(s.Absolute), s.Left(0), s.Right(0), s.Bottom(0),
				s.Justify(s.End), ui.Animate(drawerPanel),
				s.Enter(s.TranslatePercent(0, 100)), s.Exit(s.TranslatePercent(0, 100)),
			)
			wrap.Children(func() {
				panel := ui.Column().Style(
					s.Width(s.Fill), s.Radius(18, 18, 0, 0),
					s.Padding(8, 20, 18, 20), s.Background(p.Surface),
				)
				panel.OverlayShortcut(0, ui.KeyEscape, close)

				panel.Children(func() {
					// 关闭键浮在右上角的圆底按钮上，不占排版空间。
					ui.Row().Style(s.Position(s.Absolute), s.Right(16), s.Top(14)).Children(func() {
						closeButton(p, close)
					})

					spacer(26)
					if spec.header != nil {
						spec.header()
					} else if spec.center {
						ui.Column().Style(s.Align(s.Center), s.Justify(s.Center), s.Gap(0)).Children(func() {
							tile := ui.Column().Style(s.Width(52), s.Height(52), s.Radius(13),
								s.Align(s.Center), s.Justify(s.Center), s.Background(p.Accent),
								s.Shadow(s.BoxShadow{Y: 6, Blur: 18, Color: s.RGBA(124, 126, 44, 0.45)}))
							tile.Children(func() {
								ui.Icon(icon(spec.icon)).Style(s.FontSize(26), s.TextColor(p.AccentText))
							})
							spacer(14)
							ui.Text(spec.title).Style(s.FontSize(22), s.FontWeight(800), s.LetterSpacing(-0.5))
							if spec.description != nil {
								spacer(6)
								ui.Text(spec.description).Style(s.FontSize(12.5), s.TextColor(p.Muted))
							}
						})
					} else {
						ui.Row().Style(s.Gap(12), s.Align(s.Center)).Children(func() {
							tile := ui.Column().Style(s.Width(40), s.Height(40), s.Radius(11),
								s.Align(s.Center), s.Justify(s.Center), s.Background(p.Accent),
								s.Shadow(s.BoxShadow{Y: 4, Blur: 14, Color: s.RGBA(124, 126, 44, 0.35)}))
							tile.Children(func() {
								ui.Icon(icon(spec.icon)).Style(s.FontSize(21), s.TextColor(p.AccentText))
							})
							ui.Column().Style(s.Grow(1), s.Gap(3)).Children(func() {
								ui.Text(spec.title).Style(s.FontSize(20), s.FontWeight(800), s.LetterSpacing(-0.4))
								if spec.description != nil {
									ui.Text(spec.description).Style(s.FontSize(12), s.TextColor(p.Muted))
								}
							})
						})
					}

					spacer(24)
					if spec.body != nil {
						spec.body()
					}
					if spec.footer != nil {
						spacer(26)
						ui.Row().Style(s.Gap(14), s.Align(s.Center)).Children(spec.footer)
					}
				})
			})
		})
	})
}
