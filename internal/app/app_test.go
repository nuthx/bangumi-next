package app

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/nuthx/bangumi-next/internal/config"
)

func TestNavigationAndFileDrop(t *testing.T) {
	base := t.TempDir()
	a := newApp(base)
	tt := ui.NewTester(a.view, 1080, 640)
	click := func(label string) {
		t.Helper()
		if err := tt.Click(label); err != nil {
			t.Fatal(err, tt.Texts())
		}
	}
	first := filepath.Join(base, "First")
	second := filepath.Join(base, "Second")
	for _, path := range []string{first, second} {
		if err := os.Mkdir(path, 0755); err != nil {
			t.Fatal(err)
		}
	}
	a.drop([]string{first})
	tt.Frame()
	if !tt.HasText("First") {
		t.Fatal(tt.Texts())
	}
	click("设置")
	a.drop([]string{second})
	tt.Frame()
	if !tt.HasText("命名模板") {
		t.Fatal(tt.Texts())
	}
	click("动画命名")
	if !tt.HasText("First") || tt.HasText("Second") {
		t.Fatal(tt.Texts())
	}
}

func TestWindowSettings(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "BangumiNext")
	a := newApp(dir)
	if opts := a.windowOptions(); opts.StateKey != "main" || opts.Vibrancy != windowVibrancy(true) {
		t.Fatal("unexpected default window options")
	}
	tt := ui.NewTester(a.view, 1000, 640)
	click := func(label string) {
		t.Helper()
		if err := tt.Click(label); err != nil {
			t.Fatal(err, tt.Texts())
		}
	}
	click("设置")
	click("通用")
	var changes []bool
	a.settings.SetVibrancy = func(on bool) { changes = append(changes, on) }
	click("窗口材质开关")
	if len(changes) != 1 || changes[0] {
		t.Fatal(changes)
	}
	click("记住窗口尺寸开关")
	states := map[string]mygo.WindowState{"main": {Width: 1100, Height: 700}}
	if err := a.states.SaveWindowStates(states); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(a.states.path); !os.IsNotExist(err) {
		t.Fatal("saved while disabled", err)
	}
	restarted := newApp(dir)
	if restarted.config.General.RememberWindow || restarted.config.General.WindowVibrancy {
		t.Fatal(restarted.config.General)
	}
	restarted.settings.SetVibrancy = func(on bool) { changes = append(changes, on) }
	if restarted.windowOptions().StateKey != "main" {
		t.Fatal("cannot resume saving in this session")
	}
	tt = ui.NewTester(restarted.view, 1000, 640)
	click("设置")
	click("开发者选项")
	click("重置")
	if len(changes) != 2 || !changes[1] || *newApp(dir).config != config.Default || *restarted.config != config.Default {
		t.Fatal("reset failed", changes)
	}
	if err := restarted.states.SaveWindowStates(states); err != nil {
		t.Fatal(err)
	}
	if got, err := newApp(dir).states.LoadWindowStates(); err != nil || got["main"].Width != 1100 {
		t.Fatal(got, err)
	}
	for _, tc := range []struct{ button, text string }{
		{"成功", "操作成功"}, {"警告", "这是一条警告通知"}, {"错误", "这是一条用于测试的错误通知。"},
	} {
		click(tc.button)
		if !tt.HasText(tc.text) {
			t.Fatal(tt.Texts())
		}
	}
	click("加载")
	if !tt.HasText("加载中…") {
		t.Fatal(tt.Texts())
	}
	tt.Advance(2 * time.Second)
	if !tt.HasText("加载完成") {
		t.Fatal(tt.Texts())
	}
}
