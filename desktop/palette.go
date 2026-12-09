package desktop

import s "github.com/egoist/mygo/style"

// Palette 是原 Web 端 CSS 变量（base.scss）的 Go 版，深浅两套共用同一个橄榄主色。
type Palette struct {
	Dark         bool
	Canvas       s.Color
	Surface      s.Color
	SurfaceHover s.Color
	Pressed      s.Color
	Border       s.Color
	Text         s.Color
	Subtle       s.Color
	Muted        s.Color
	Accent       s.Color
	AccentText   s.Color
	Danger       s.Color
	// Elevated 是浮层里按钮这类浮在外壳之上的面。
	Elevated s.Color
	// Fade 是页面底部渐隐的落点：深色落纯黑，浅色落纯白。
	Fade s.Color
}

func PaletteFor(dark bool) Palette {
	if dark {
		return Palette{
			Dark:         true,
			Canvas:       s.Hex("#141414"),
			Surface:      s.Hex("#1d1d1d"),
			SurfaceHover: s.Hex("#272727"),
			Pressed:      s.Hex("#313131"),
			Border:       s.Hex("#2e2e2e"),
			Text:         s.Hex("#ffffff"),
			Subtle:       s.Hex("#cccccc"),
			Muted:        s.Hex("#8a8a8a"),
			Accent:       s.Hex("#7c7e2c"),
			AccentText:   s.Hex("#ffffff"),
			Danger:       s.Hex("#ef4444"),
			Elevated:     s.Hex("#2b2b2b"),
			Fade:         s.Hex("#000000"),
		}
	}
	return Palette{
		Canvas:       s.Hex("#f2f2f3"),
		Surface:      s.Hex("#ffffff"),
		SurfaceHover: s.Hex("#ececec"),
		Pressed:      s.Hex("#e2e2e2"),
		Border:       s.Hex("#e4e4e4"),
		Text:         s.Hex("#0a0a0a"),
		Subtle:       s.Hex("#3d3d3d"),
		Muted:        s.Hex("#767676"),
		Accent:       s.Hex("#7c7e2c"),
		AccentText:   s.Hex("#ffffff"),
		Danger:       s.Hex("#dc2626"),
		Elevated:     s.Hex("#ececec"),
		Fade:         s.Hex("#ffffff"),
	}
}

func (a *App) palette() Palette { return PaletteFor(a.dark.Peek()) }
