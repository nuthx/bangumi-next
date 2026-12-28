package app

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/egoist/mygo/ui"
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
