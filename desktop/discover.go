package desktop

import (
	"fmt"
	"time"

	"transok/backend/services"
	"transok/backend/utils/mdns/handlers"
	"transok/locales"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func (a *App) discover(p Palette) {
	count := ui.NewMemo(func() int { return len(a.devices.Get()) })

	ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(0, 16, 16, 16)).Children(func() {
		header := ui.Row().Style(s.Gap(12), s.Align(s.Center)).DragWindow()
		header.Children(func() {
			circleButton(p, "arrow-left", func() { a.page.Set(homeRoute) })
			ui.Text(locales.DiscoverTitle()).Style(s.FontSize(27), s.FontWeight(800), s.LetterSpacing(-1))
			ui.Spacer().Style(s.Grow(1))
			spin := ui.Loop(2*time.Second, ui.Linear)
			ui.Icon(icon("loader-2")).Style(s.FontSize(18), s.TextColor(p.Accent),
				s.Rotate(func() float32 { return spin.Get() * 360 }))
		})

		spacer(10)

		ui.Show(func() bool { return count.Get() == 0 }, func() {
			ui.Column().Style(s.Grow(1), s.Align(s.Center), s.Justify(s.Center), s.Gap(12)).Children(func() {
				ui.Icon(icon("files-off")).Style(s.FontSize(34), s.TextColor(p.Muted))
				ui.Text(locales.DiscoverNoDevices()).Style(s.FontSize(13.5), s.TextColor(p.Muted))
			})
		}, func() {
			ui.List(a.devices, func(d handlers.DiscoverDevice) string { return d.Uname + d.IP },
				func(d handlers.DiscoverDevice, r ui.ListRow) {
					row := ui.Row().Style(
						s.Padding(9, 10), s.Gap(10), s.Radius(10), s.Align(s.Center),
						s.Background(p.Surface), s.BorderWidth(1), s.BorderColor(p.Border),
						s.Hover(s.BorderColor(s.RGBA(124, 126, 44, 0.35))),
					)
					row.Children(func() {
						ui.Column().Style(s.Width(36), s.Height(36), s.Radius(8),
							s.Align(s.Center), s.Justify(s.Center),
							s.Background(p.SurfaceHover)).Children(func() {
							ui.Icon(icon("device-laptop")).Style(s.FontSize(18), s.TextColor(p.Text))
						})
						ui.Column().Style(s.Grow(1), s.Gap(3)).Children(func() {
							ui.Text(d.Uname).Style(s.FontSize(13.5), s.FontWeight(700), s.SingleLine(true))
							ui.Textf("%s:%s", d.IP, d.Port).Style(s.FontSize(11.5),
								s.TextColor(p.Muted), s.SingleLine(true))
						})
					})
				}).Style(s.Grow(1), s.Gap(8))
		})
	})
}

// allURLs 列出本机可用的分享地址。
func (a *App) allURLs(p Palette) {
	urls := a.shareURLs()

	ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(0, 16, 16, 16)).Children(func() {
		dragHeader(p, locales.AllURLTitle(), func() { a.page.Set(homeRoute) })
		spacer(14)

		if len(urls) == 0 {
			ui.Column().Style(s.Grow(1), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
				ui.Text(locales.AllURLEmpty()).Style(s.FontSize(13), s.TextColor(p.Muted))
			})
			return
		}

		ui.Column().Style(s.Gap(8)).Children(func() {
			for _, url := range urls {
				url := url
				copied := func() bool { return a.copiedURL.Get() == url }
				ui.Row().Style(s.Width(s.Fill), s.Gap(8), s.Align(s.Center)).Children(func() {
					row := ui.ButtonBase().Style(
						s.Grow(1), s.Padding(11, 12), s.Gap(8), s.Radius(10),
						s.Align(s.Center), s.Justify(s.Start),
						s.Background(p.Surface), s.BorderWidth(1), s.BorderColor(p.Border),
						s.Cursor(s.CursorPointer),
						s.Hover(s.BorderColor(s.RGBA(124, 126, 44, 0.45))),
						s.When(copied,
							s.BorderColor(s.RGBA(124, 126, 44, 0.45)),
							s.Background(s.RGBA(124, 126, 44, 0.12))),
					).OnClick(func() { a.copyURL(url) })
					row.Children(func() {
						ui.Text(url).Style(s.Grow(1), s.FontSize(12.5), s.Font("monospace"), s.SingleLine(true))
						ui.Show(copied, func() {
							ui.Row().Style(s.Gap(4), s.Align(s.Center)).Children(func() {
								ui.Icon(icon("check")).Style(s.FontSize(14), s.TextColor(p.Accent))
								ui.Text(locales.ShareCopied()).Style(s.FontSize(11.5), s.TextColor(p.Accent))
							})
						}, func() {
							ui.Icon(icon("copy")).Style(s.FontSize(15), s.TextColor(p.Muted))
						})
					})
					a.qrButton(p, url)
				})
			}
		})
	})
	a.qrDrawer(p)
}

func (a *App) shareURLs() []string {
	urls := make([]string, 0, 3)
	for _, ip := range services.System().GetLocalIps() {
		urls = append(urls, fmt.Sprintf("http://%s:%s", ip, a.port.Peek()))
	}
	return urls
}

// watchDevices 每 3 秒在后台取一次局域网设备，结果回投到视图。
func (a *App) watchDevices() {
	a.devicesOnce.Do(func() {
		go func() {
			for range time.Tick(3 * time.Second) {
				devices := handlers.GetDiscoverHandler().GetDiscoverList()
				a.win.Update(func() { a.devices.Set(devices) })
			}
		}()
	})
}
