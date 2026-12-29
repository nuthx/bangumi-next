package anime

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/nuthx/bangumi-next/internal/bangumi"
	"github.com/nuthx/bangumi-next/internal/rename"
)

func TestNativeWorkflow(t *testing.T) {
	base := t.TempDir()
	format := rename.Default
	a := New(bangumi.NewClient(base, nil), &format)
	tt := ui.NewTester(a.View, 1080, 640)
	click := func(label string) {
		t.Helper()
		if err := tt.Click(label); err != nil {
			t.Fatal(err, tt.Texts())
		}
	}
	path := filepath.Join(base, "Kyokou Suiri S2")
	if err := os.Mkdir(path, 0755); err != nil {
		t.Fatal(err)
	}
	a.Add([]string{path, path})
	if len(a.items) != 1 {
		t.Fatal("duplicate")
	}
	a.selected.Anime = bangumi.Anime{ID: 12345, JP: "虚構推理 Season2", First: "虚构推理", Date: "2023-01-08", Platform: "TV"}
	a.selectItem(a.selected)
	tt.Frame()
	click("重命名")
	if a.plan == nil {
		t.Fatal(tt.Texts())
	}
	click("返回")
	if a.plan != nil {
		t.Fatal("plan still active")
	}
	click("重命名")
	click("确认重命名")
	if _, err := os.Stat(filepath.Join(base, "虚构推理", "[01] [230108] 虚構推理 Season2")); err != nil {
		t.Fatal(err)
	}
}
