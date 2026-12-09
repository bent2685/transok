package desktop

import (
	"sync"
	"time"

	"transok/backend/services"
	"transok/backend/utils/mdns/handlers"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type route int

const (
	homeRoute route = iota
	settingsRoute
	discoverRoute
	allURLRoute
)

// App 是窗口的状态：视图只构建一次，能变的都放在 signal 里，
// 元素本身只用于在 handler 里操作（聚焦、滚动）。
type App struct {
	win  *mygo.Window
	dark *ui.Signal[bool]

	appInfo   map[string]string
	page      *ui.Signal[route]
	copiedURL *ui.Signal[string]
	scroll    *ui.ScrollState
	port      *ui.Signal[string]
	device    *ui.Signal[string]
	captcha   string
	language  *ui.Signal[string]

	files *ui.Signal[[]services.FileInfo]
	share *ui.Signal[bool]

	applied     string
	devices     *ui.Signal[[]handlers.DiscoverDevice]
	devicesOnce sync.Once

	dragging *ui.Signal[bool]

	selectMode *ui.Signal[bool]
	selected   *ui.Set[string]
	deleteAsk  *ui.Signal[bool]

	shareOpen     *ui.Signal[bool]
	qrOpen        *ui.Signal[bool]
	qrURL         string
	qrImage       *ui.Bitmap
	captchaOpen   *ui.Signal[bool]
	captchaDigits [captchaLength]*ui.Signal[string]
	captchaInputs [captchaLength]ui.Element

	noteOpen  *ui.Signal[bool]
	noteID    string
	noteDraft *ui.Signal[string]

	textOpen  *ui.Signal[bool]
	textNew   bool
	textID    string
	textName  *ui.Signal[string]
	textDraft *ui.Signal[string]
}

// New 读取已持久化的状态，视图第一帧就能显示正确的内容。
func New() *App {
	app := &App{
		dark:        ui.NewSignal(false),
		appInfo:     services.System().GetAppInfo(),
		page:        ui.NewSignal(homeRoute),
		copiedURL:   ui.NewSignal(""),
		scroll:      ui.NewScrollState(),
		port:        ui.NewSignal("9482"),
		device:      ui.NewSignal("transok"),
		language:    ui.NewSignal(mygo.App.Locale()),
		files:       ui.NewSignalFunc([]services.FileInfo(nil), nil),
		share:       ui.NewSignal(false),
		devices:     ui.NewSignalFunc([]handlers.DiscoverDevice(nil), nil),
		dragging:    ui.NewSignal(false),
		selectMode:  ui.NewSignal(false),
		selected:    ui.NewSet[string](),
		deleteAsk:   ui.NewSignal(false),
		shareOpen:   ui.NewSignal(false),
		qrOpen:      ui.NewSignal(false),
		captchaOpen: ui.NewSignal(false),
		noteOpen:    ui.NewSignal(false),
		noteDraft:   ui.NewSignal(""),
		textOpen:    ui.NewSignal(false),

		textName:  ui.NewSignal(""),
		textDraft: ui.NewSignal(""),
	}

	for i := range app.captchaDigits {
		app.captchaDigits[i] = ui.NewSignal("")
	}

	if port, ok := services.Storage().Get("port"); ok {
		app.port.Set(port.(string))
	}
	if share, ok := services.Storage().Get("is-share"); ok {
		app.share.Set(share.(bool))
	}
	if uname, ok := services.Storage().Get("uname"); ok {
		if name, ok := uname.(string); ok {
			app.device.Set(name)
		}
	}
	app.files.Set(services.File().GetShareList())
	app.captcha = services.Share().GetCaptcha()
	return app
}

func (a *App) Attach(win *mygo.Window) {
	a.win = win
	a.dark.Set(mygo.Theme.IsDark())
	a.applied = mygo.App.Locale()
	a.watchDevices()
	// 元素没接住的落点（浮层之上）由窗口兜底。
	win.OnFileDrop(func(e *mygo.FileDropEvent) { a.addPaths(e.Paths) })
}

func (a *App) View() {
	c := ui.Current()
	c.Root().OnFileDrop(a.addPaths).OnFileDragOver(a.dragging.Set)
	ui.Watch(a.language.Get, func(tag, _ string) {
		if tag == "" || a.applied == "" || tag == a.applied {
			return
		}
		a.applied = tag
		// 改语言会让视图重新构建，放到这一轮之后再做。
		c.Post(func() { mygo.App.SetLocale(tag) })
	})
	a.root()
}

// root 按深浅色重建整棵界面：调色板换成另一套时要重算所有颜色。
func (a *App) root() {
	c := ui.Current()
	ui.DynamicOn(a.dark.Get, func(dark bool) {
		p := PaletteFor(dark)
		c.SetTheme(Theme(p))
		a.content(p)
	})
}

func (a *App) content(p Palette) {
	// 内容与 Overlay 共用窗口根节点，图标等覆盖层子元素也能沿祖先链找到拖放目标。
	root := ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill))
	root.Children(func() {
		// 顶部原本是系统标题栏的区域：整条都能拖动窗口，双击则缩放/最小化。
		ui.Box().Style(s.Width(s.Fill), s.Height(a.titleBarStrip())).DragWindow()
		ui.Column().Style(s.Grow(1)).Children(func() {
			// 切页时新页淡入上移，旧页淡出，像共享轴转场。
			ui.DynamicOn(a.page.Get, func(r route) {
				page := ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill),
					ui.Animate(pageTransition),
					s.Enter(s.Opacity(0), s.Y(10)),
					s.Exit(s.Opacity(0), s.Y(-8)))
				page.Children(func() {
					switch r {
					case settingsRoute:
						a.settings(p)
					case discoverRoute:
						a.discover(p)
					case allURLRoute:
						a.allURLs(p)
					default:
						a.home(p)
					}
				})
			})
		})
	})

	a.dropGlow(p)
}

// pageTransition 是页面之间的转场：进来时从下方淡入，离开时向上淡出。
var pageTransition = &ui.Transition{
	Animation:    ui.Animation{Duration: 200 * time.Millisecond, Ease: ui.EaseOut},
	ExitDuration: 140 * time.Millisecond,
	Colors:       true,
	Opacity:      true,
	Pose:         true,
}

// titleBarStrip 是留给窗口按钮的那条空白带，再加上一点呼吸。
func (a *App) titleBarStrip() float32 {
	h := ui.Current().TitleBar().Peek().Height + 6
	if h < 34 {
		h = 34
	}
	return h
}

// languages 是 locales/ 里提供的语言，与目录文件保持一致。
var languages = []string{"en", "zh-Hans", "zh-Hant", "ja"}

// SetDark 跟随系统外观，主题换了要重画。
func (a *App) SetDark(dark bool) {
	if a.dark.Peek() == dark {
		return
	}
	if a.win == nil {
		a.dark.Set(dark)
		return
	}
	a.win.Update(func() { a.dark.Set(dark) })
}
