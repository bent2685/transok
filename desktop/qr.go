package desktop

import (
	"image"
	"image/color"

	"transok/locales"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	qrcode "github.com/skip2/go-qrcode"
)

const qrSize = 220

// qrBitmap 把地址编成二维码位图（含静区），按像素风渲染以保持边缘锐利。
func qrBitmap(url string) (*ui.Bitmap, error) {
	code, err := qrcode.New(url, qrcode.Medium)
	if err != nil {
		return nil, err
	}
	modules := code.Bitmap()
	img := image.NewGray(image.Rect(0, 0, len(modules), len(modules)))
	for y, row := range modules {
		for x, dark := range row {
			if dark {
				img.SetGray(x, y, color.Gray{Y: 0})
				continue
			}
			img.SetGray(x, y, color.Gray{Y: 255})
		}
	}
	return ui.NewBitmap(img).Pixelated(), nil
}

// showQR 为某个地址生成二维码并打开弹窗；分享抽屉先收起，免得两层叠着。
func (a *App) showQR(url string) {
	bmp, err := qrBitmap(url)
	if err != nil {
		return
	}
	a.qrImage = bmp
	a.qrURL = url
	a.shareOpen.Set(false)
	a.qrOpen.Set(true)
}

// qrDrawer 是扫码弹窗：白底的二维码下面写着对应的地址。
func (a *App) qrDrawer(p Palette) {
	a.drawer(p, a.qrOpen, drawerSpec{
		icon:        "qrcode",
		title:       locales.ShareQRTitle,
		description: locales.ShareQRDesc,
		center:      true,
		body: func() {
			if a.qrImage == nil {
				return
			}
			ui.Column().Style(s.Width(s.Fill), s.Align(s.Center), s.Justify(s.Center), s.Gap(12)).Children(func() {
				ui.Column().Style(s.Radius(12), s.Background(s.RGB(255, 255, 255))).Children(func() {
					ui.Image(a.qrImage).Style(s.Width(qrSize), s.Height(qrSize), s.Radius(12))
				})
				ui.Text(a.qrURL).Style(s.FontSize(12), s.Font("monospace"),
					s.TextColor(p.Muted), s.SingleLine(true))
			})
		},
	})
}

// qrButton 是地址行末尾的二维码按钮。
func (a *App) qrButton(p Palette, url string) {
	hover := ui.NewSignal(false)
	b := ui.ButtonBase().Key("qr"+url).Style(
		s.Width(40), s.Height(40), s.Padding(0), s.Radius(10),
		s.Background(p.Surface), s.BorderWidth(1), s.BorderColor(p.Border),
		s.Cursor(s.CursorPointer),
		s.Hover(s.BorderColor(s.RGBA(124, 126, 44, 0.45))),
	).OnHover(hover.Set).OnClick(func() { a.showQR(url) })
	b.Children(func() {
		ui.Icon(icon("qrcode")).Style(s.FontSize(16), s.TextColor(func() s.Color {
			if hover.Get() {
				return p.Accent
			}
			return p.Muted
		}))
	})
}
