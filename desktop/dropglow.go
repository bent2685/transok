package desktop

import (
	"math"
	"time"

	"transok/locales"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// dropGlow 是文件悬在窗口上时的浮层：整窗压暗，几团色斑缓慢荡漾，
// 像 Apple Music 的流动渐变；中间提示松手即可添加。
func (a *App) dropGlow(p Palette) {
	// 浮层常驻构建，拖拽结束靠 Exit 淡出，不会一下子消失。
	ui.Overlay(func() {
		ui.Show(a.dragging, func() {
			back := ui.Box().Style(
				s.Position(s.Absolute), s.Left(0), s.Top(0), s.Right(0), s.Bottom(0),
				s.Background(s.RGBA(0, 0, 0, 0.55)),
				ui.Animate(dropBackdrop),
				s.Enter(s.Opacity(0)), s.Exit(s.Opacity(0)),
			).PassThrough(true)

			back.Children(func() {
				// 色斑铺得比窗口大一圈，模糊之后边缘才不会露白。
				blobs := ui.Box().Style(
					s.Position(s.Absolute), s.Left(-80), s.Top(-80), s.Right(-80), s.Bottom(-80),
					s.Blur(70),
				).PassThrough(true)
				blobs.Children(func() {
					flow := ui.Loop(9000*time.Millisecond, ui.Linear)
					for i, col := range dropColors {
						i, col := i, col
						phase := float64(i)*1.7 + 0.6
						ui.Box().Style(
							s.Position(s.Absolute), s.Left(0), s.Top(0), s.Right(0), s.Bottom(0),
							s.Dynamic(func() s.Attr {
								t := 2 * math.Pi * (float64(flow.Get()) + float64(i)/float64(len(dropColors)))
								return ui.GradientFill(ui.RadialGradient{
									Center: ui.Point{
										X: float32(0.5 + 0.34*math.Sin(t+phase)),
										Y: float32(0.5 + 0.30*math.Cos(t*0.8+phase)),
									},
									Radius: 210,
									Oklab:  true,
									Stops: []ui.GradientStop{
										{Color: withAlpha(col, 0.55), At: 0},
										{Color: withAlpha(col, 0.22), At: 0.55},
										{Color: withAlpha(col, 0), At: 1},
									},
								})
							}),
						).PassThrough(true)
					}
				})

				ui.Column().Style(
					s.Position(s.Absolute), s.Left(0), s.Top(0), s.Right(0), s.Bottom(0),
					s.Align(s.Center), s.Justify(s.Center), s.Gap(12),
				).PassThrough(true).Children(func() {
					tile := ui.Column().Style(s.Width(56), s.Height(56), s.Radius(999),
						s.Align(s.Center), s.Justify(s.Center), s.Background(p.Accent),
						s.Shadow(s.BoxShadow{Y: 10, Blur: 30, Color: s.RGBA(124, 126, 44, 0.55)}))
					tile.Children(func() {
						ui.Icon(icon("upload")).Style(s.FontSize(26), s.TextColor(p.AccentText))
					})
					ui.Text(locales.HomeDropRelease()).Style(s.FontSize(15), s.FontWeight(700),
						s.TextColor(s.Hex("#ffffff")))
				})
			})
		})
	})
}

var dropBackdrop = &ui.Transition{
	Animation: ui.Animation{Duration: 160 * time.Millisecond, Ease: ui.EaseOut},
	Opacity:   true,
}

// dropColors 是荡漾的几团颜色：橄榄主色打底，配冷色与暖色各一，
// 混在一起才有流动感。
var dropColors = []s.Color{
	s.Hex("#7c7e2c"),
	s.Hex("#4f7d5a"),
	s.Hex("#8a6a3a"),
	s.Hex("#6b6f2f"),
}
