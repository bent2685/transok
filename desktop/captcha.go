package desktop

import (
	"strings"

	"transok/locales"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

const captchaLength = 5

// captchaDrawer 是设置口令的抽屉，5 个格子逐位输入。
func (a *App) captchaDrawer(p Palette) {
	a.drawer(p, a.captchaOpen, drawerSpec{
		icon:        "shield-lock",
		title:       locales.CaptchaTitle,
		description: func() string { return locales.CaptchaDescription(captchaLength) },
		center:      true,
		body: func() {
			a.otpBoxes(p)
			// 格子里下面留一段空，按钮不至于贴着。
			spacer(10)
		},
		footer: func() {
			dialogGhostButton(p, "refresh", p.Text, locales.CaptchaReset(), a.resetCaptcha)
			ui.Spacer().Style(s.Grow(1))
			dialogIconButton(p, "check", p.Accent, locales.DialogConfirm(), func() {
				a.applyCaptcha()
				a.captchaOpen.Set(false)
			})
		},
	})
}

func (a *App) otpBoxes(p Palette) {
	ui.Row().Style(s.Gap(12), s.Justify(s.Center)).Children(func() {
		for i := 0; i < captchaLength; i++ {
			i := i
			box := ui.TextInput(a.captchaDigits[i]).MaxLength(1).Key(otpKey(i)).Style(
				s.Width(46), s.MinWidth(46), s.Height(54), s.Radius(10),
				s.FontSize(18), s.FontWeight(700), s.TextAlign(s.Center),
				s.Background(p.Surface), s.BorderWidth(1), s.BorderColor(p.Border),
				s.FocusWithin(s.BorderColor(p.Accent)),
			)
			if i == 0 {
				box.AutoFocus()
			}
			box.Ref(&a.captchaInputs[i])
			box.OnChange(func() {
				switch {
				case a.captchaDigits[i].Peek() != "" && i+1 < captchaLength:
					a.captchaInputs[i+1].Focus()
				case a.captchaDigits[i].Peek() == "" && i > 0:
					a.captchaInputs[i-1].Focus()
				}
			})
		}
	})
}

func (a *App) resetCaptcha() {
	for i := range a.captchaDigits {
		a.captchaDigits[i].Set("")
	}
	a.captchaInputs[0].Focus()
}

func joincode(digits []string) string {
	return strings.Join(digits, "")
}

func (a *App) joinCode() string {
	digits := make([]string, captchaLength)
	for i := range a.captchaDigits {
		digits[i] = a.captchaDigits[i].Peek()
	}
	return joincode(digits)
}
