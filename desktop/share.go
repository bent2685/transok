package desktop

import (
	"time"

	"transok/locales"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// openCaptcha 把已保存的口令读进格子，再打开抽屉。
func (a *App) openCaptcha() {
	for i := range a.captchaDigits {
		a.captchaDigits[i].Set("")
	}
	for i := 0; i < len(a.captcha) && i < captchaLength; i++ {
		a.captchaDigits[i].Set(string(a.captcha[i]))
	}
	a.captchaOpen.Set(true)
}

// shareDrawer 列出本机可访问的分享地址，点一行就复制。
func (a *App) shareDrawer(p Palette) {
	a.drawer(p, a.shareOpen, drawerSpec{
		icon:        "share",
		title:       locales.ShareTitle,
		description: locales.ShareDesc,
		body: func() {
			urls := a.shareURLs()
			if len(urls) == 0 {
				ui.Text(locales.ShareEmpty()).Style(s.FontSize(12.5), s.TextColor(p.Muted))
				return
			}
			ui.Column().Style(s.Width(s.Fill), s.Gap(8)).Children(func() {
				ui.Show(func() bool { return !a.share.Get() }, func() {
					a.shareOffNotice(p)
				})
				for i, url := range urls {
					a.shareURLRow(p, i, url)
				}
			})
		},
		footer: func() {
			ui.Spacer().Style(s.Grow(1))
			dialogButton(p, locales.ShareSeeAll(), func() {
				a.shareOpen.Set(false)
				a.page.Set(allURLRoute)
			})
		},
	})
}

// shareOffNotice 提醒分享服务还没开：此时列出的地址打不开。
func (a *App) shareOffNotice(p Palette) {
	ui.Row().Style(
		s.Width(s.Fill), s.Padding(10, 12), s.Gap(8), s.Radius(10), s.Align(s.Center),
		s.Background(s.RGBA(124, 126, 44, 0.12)),
		s.BorderWidth(1), s.BorderColor(s.RGBA(124, 126, 44, 0.45)),
	).Children(func() {
		ui.Icon(icon("info-circle")).Style(s.FontSize(15), s.TextColor(p.Accent))
		ui.Text(locales.ShareOffNotice()).Style(s.Grow(1), s.FontSize(12), s.TextColor(p.Text))
	})
}

func (a *App) shareURLRow(p Palette, i int, url string) {
	line := ui.Row().Style(s.Width(s.Fill), s.Gap(8), s.Align(s.Center))
	line.Children(func() {
		a.shareURLCopy(p, i, url)
		a.qrButton(p, url)
	})
}

func (a *App) shareURLCopy(p Palette, i int, url string) {
	copied := func() bool { return a.copiedURL.Get() == url }

	row := ui.ButtonBase().Style(
		s.Grow(1), s.Padding(10, 12), s.Gap(10), s.Radius(10),
		s.Background(p.Canvas), s.BorderWidth(1), s.BorderColor(p.Border),
		s.Cursor(s.CursorPointer),
		s.Hover(s.BorderColor(s.RGBA(124, 126, 44, 0.45))),
		s.When(copied,
			s.BorderColor(s.RGBA(124, 126, 44, 0.45)),
			s.Background(s.RGBA(124, 126, 44, 0.12))),
	).OnClick(func() { a.copyURL(url) })
	row.Children(func() {
		ui.Textf("%02d", i+1).Style(s.FontSize(11), s.TextColor(p.Muted), s.Width(18))
		ui.Text(url).Style(s.Grow(1), s.FontSize(12), s.Font("monospace"), s.SingleLine(true))
		ui.Show(copied, func() {
			ui.Row().Style(s.Gap(4), s.Align(s.Center)).Children(func() {
				ui.Icon(icon("check")).Style(s.FontSize(14), s.TextColor(p.Accent))
				ui.Text(locales.ShareCopied()).Style(s.FontSize(11.5), s.TextColor(p.Accent))
			})
		}, func() {
			ui.Icon(icon("copy")).Style(s.FontSize(15), s.TextColor(p.Accent))
		})
	})
}

// copyURL 复制地址，并让那一行短暂变成"已复制"。
func (a *App) copyURL(url string) {
	c := ui.Current()
	mygo.Clipboard.WriteText(url)
	a.copiedURL.Set(url)
	c.After(1500*time.Millisecond, func() {
		if a.copiedURL.Peek() == url {
			a.copiedURL.Set("")
		}
	})
}
