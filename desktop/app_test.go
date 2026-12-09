package desktop

import (
	"fmt"
	"testing"

	"transok/backend/services"
	"transok/backend/utils/mdns/handlers"
	"transok/locales"

	"github.com/egoist/mygo/ui"
)

func newTestApp() *App {
	app := &App{
		dark:        ui.NewSignal(false),
		appInfo:     map[string]string{"name": "Transok", "version": "0.5.2"},
		page:        ui.NewSignal(homeRoute),
		copiedURL:   ui.NewSignal(""),
		scroll:      ui.NewScrollState(),
		port:        ui.NewSignal("9482"),
		device:      ui.NewSignal("transok"),
		language:    ui.NewSignal("en"),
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
		textName:    ui.NewSignal(""),
		textDraft:   ui.NewSignal(""),
	}
	for i := range app.captchaDigits {
		app.captchaDigits[i] = ui.NewSignal("")
	}
	return app
}

func TestHomeShowsEmptyState(t *testing.T) {
	tt := ui.NewTester(newTestApp().View, 380, 620)

	if !tt.HasText("Transok") {
		t.Errorf("header missing, texts %q", tt.Texts())
	}
	for _, want := range []string{locales.HomeEmptyTitle(), locales.HomeEmptyHint()} {
		if !tt.HasText(want) {
			t.Errorf("empty state missing %q, texts %q", want, tt.Texts())
		}
	}
	if !tt.HasText(locales.HomeDropHint()) {
		t.Errorf("drop hint missing, texts %q", tt.Texts())
	}
}

func TestHomeListsSharedFiles(t *testing.T) {
	app := newTestApp()
	app.files.Set([]services.FileInfo{
		{Id: "1", Name: "photo.jpg", Path: "/tmp/photo.jpg", Size: 2048, Type: "jpg"},
	})
	tt := ui.NewTester(app.View, 380, 620)

	if !tt.HasText("photo.jpg") {
		t.Errorf("file name missing, texts %q", tt.Texts())
	}
	if !tt.HasText("2.00KB") {
		t.Errorf("file size missing, texts %q", tt.Texts())
	}
	if !tt.HasText("(1)") {
		t.Errorf("file count missing, texts %q", tt.Texts())
	}
}

func TestSettingsShowsSections(t *testing.T) {
	app := newTestApp()
	app.page.Set(settingsRoute)
	tt := ui.NewTester(app.View, 380, 620)

	for _, want := range []string{
		locales.SettingsTitle(),
		locales.SettingsCommon(),
		locales.SettingsAbout(),
		locales.SettingsPort(),
	} {
		if !tt.HasText(want) {
			t.Errorf("%q missing, texts %q", want, tt.Texts())
		}
	}
}

func TestCaptchaSheetShows(t *testing.T) {
	app := newTestApp()
	app.captchaOpen.Set(true)
	tt := ui.NewTester(app.View, 380, 620)

	for _, want := range []string{
		locales.CaptchaTitle(),
		locales.CaptchaDescription(captchaLength),
		locales.DialogConfirm(),
	} {
		if !tt.HasText(want) {
			t.Errorf("%q missing, texts %q", want, tt.Texts())
		}
	}
}

func TestJoinCode(t *testing.T) {
	if got := joincode([]string{"1", "2", "", "4", "5"}); got != "1245" {
		t.Errorf("code %q, want 1245", got)
	}
}

func TestPureTextCreatedOnlyOnConfirm(t *testing.T) {
	app := newTestApp()

	app.addPureText()
	if got := len(app.files.Peek()); got != 0 {
		t.Fatalf("files %d after opening the drawer, want 0", got)
	}

	// 取消：什么都不留
	app.textOpen.Set(false)
	app.textNew = false
	if got := len(app.files.Peek()); got != 0 {
		t.Fatalf("files %d after canceling, want 0", got)
	}

	// 确认：落成一条
	app.addPureText()
	app.textName.Set("标题")
	app.textDraft.Set("正文")
	app.saveText()
	files := app.files.Peek()
	if len(files) != 1 {
		t.Fatalf("files %d after confirming, want 1", len(files))
	}
	if got := files[0]; got.Name != "标题" || got.Text != "正文" || got.Type != "pure-text" {
		t.Errorf("item %+v", got)
	}
	if files[0].Id == "" {
		t.Error("id is empty")
	}
}

func TestCaptchaBackspaceClearsAllBoxes(t *testing.T) {
	app := newTestApp()
	app.captchaOpen.Set(true)
	tt := ui.NewTester(app.View, 380, 620)
	tt.Frame()
	for _, digit := range "12345" {
		tt.Type(string(digit))
		tt.Frame()
	}
	for i := 0; i < captchaLength; i++ {
		tt.Key(0, ui.KeyBackspace)
		tt.Frame()
	}
	if got := app.joinCode(); got != "" {
		t.Errorf("digits %q after %d backspaces, want empty", got, captchaLength)
	}
}

func TestPageSwitchRebuildsContent(t *testing.T) {
	app := newTestApp()
	tt := ui.NewTester(app.View, 380, 620)

	if !tt.HasText(locales.HomeEmptyTitle()) {
		t.Fatalf("home missing, texts %q", tt.Texts())
	}

	app.page.Set(settingsRoute)
	tt.Frame()
	if !tt.HasText(locales.SettingsTitle()) {
		t.Errorf("settings missing after switching, texts %q", tt.Texts())
	}

	app.page.Set(homeRoute)
	tt.Frame()
	if !tt.HasText(locales.HomeDropHint()) {
		t.Errorf("home missing after switching back, texts %q", tt.Texts())
	}
}

func TestSelectAndDelete(t *testing.T) {
	app := newTestApp()
	app.files.Set([]services.FileInfo{
		{Id: "a", Name: "a.txt", Path: "/tmp/a.txt", Type: "txt"},
		{Id: "b", Name: "b.txt", Path: "/tmp/b.txt", Type: "txt"},
	})

	app.enterSelect()
	app.toggleSelected("a")
	if !app.selected.Has("a") || app.selected.Len() != 1 {
		t.Fatalf("selected %v, want a", app.selected.PeekKeys())
	}
	app.toggleSelected("a")
	if app.selected.Len() != 0 {
		t.Fatalf("selected %v after toggling twice, want none", app.selected.PeekKeys())
	}

	app.toggleSelected("a")
	app.deleteSelected()
	files := app.files.Peek()
	if len(files) != 1 || files[0].Id != "b" {
		t.Fatalf("files %+v after delete, want b only", files)
	}
	if app.selectMode.Peek() {
		t.Error("select mode still on after delete")
	}
}

func TestSaveNote(t *testing.T) {
	app := newTestApp()
	app.files.Set([]services.FileInfo{{Id: "1", Name: "photo.jpg", Path: "/tmp/photo.jpg", Type: "jpg"}})
	app.noteID = "1"
	app.noteDraft.Set("给同事的版本")
	app.saveNote()

	if got := app.files.Peek()[0].Note; got != "给同事的版本" {
		t.Errorf("note %q, want 给同事的版本", got)
	}
	if app.noteOpen.Peek() {
		t.Error("note drawer still open")
	}
}

func TestViewsFollowTheirSignals(t *testing.T) {
	app := newTestApp()
	app.files.Set([]services.FileInfo{
		{Id: "1", Name: "photo.jpg", Path: "/tmp/photo.jpg", Size: 2048, Type: "jpg"},
		{Id: "2", Name: "notes", Path: "/tmp/notes", Type: "pure-text", Text: "备忘"},
	})
	tt := ui.NewTester(app.View, 380, 620)

	check := func(where string) {
		t.Helper()
		tt.Frame()
		if got := tt.Untracked(); len(got) > 0 {
			t.Errorf("%s：信号在视图体里被读一次，%v", where, got)
		}
		if got := tt.OwnedWrites(); len(got) > 0 {
			t.Errorf("%s：绑定里写了信号，%v", where, got)
		}
	}

	for _, r := range []route{homeRoute, settingsRoute, discoverRoute, allURLRoute} {
		app.page.Set(r)
		check(fmt.Sprintf("page %d", r))
	}
	app.page.Set(homeRoute)

	app.enterSelect()
	check("多选")
	app.leaveSelect()

	app.captchaOpen.Set(true)
	check("口令抽屉")
	app.captchaOpen.Set(false)

	app.noteOpen.Set(true)
	check("备注抽屉")
	app.noteOpen.Set(false)

	app.addPureText()
	check("纯文本抽屉")
	app.textOpen.Set(false)

	app.shareOpen.Set(true)
	check("分享抽屉")
	app.shareOpen.Set(false)

	app.qrOpen.Set(true)
	check("二维码抽屉")
	app.qrOpen.Set(false)

	app.dragging.Set(true)
	check("拖拽浮层")
	app.dragging.Set(false)

	app.dark.Set(true)
	check("深色")
	app.dark.Set(false)
}

func TestWindowAcceptsFilesOverIcons(t *testing.T) {
	app := newTestApp()
	tt := ui.NewTester(app.View, 380, 620)
	// 不存在的路径不会写入分享清单，只验证拖放事件是否被窗口接住。
	path := t.TempDir() + "/missing"
	for _, point := range []ui.Point{
		{X: 30, Y: 230},
		{X: 190, Y: 130}, // 上传区。
		{X: 190, Y: 350}, // 空列表。
	} {
		if !tt.DropFiles(point, path) {
			t.Errorf("窗口未接住 (%g, %g) 的文件拖放", point.X, point.Y)
		}
		tt.Frame()
	}
}

func TestDropGlowShowsWhileDragging(t *testing.T) {
	app := newTestApp()
	app.dragging.Set(true)
	tt := ui.NewTester(app.View, 380, 620)

	if !tt.HasText(locales.HomeDropRelease()) {
		t.Errorf("拖拽浮层未显示，texts %q", tt.Texts())
	}
}
