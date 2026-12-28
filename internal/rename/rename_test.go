package rename

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/nuthx/bangumi-next/internal/bangumi"
)

func TestFormat(t *testing.T) {
	if got := Date("2023-1-8", "YYYY年M月D日 ddd [YY]"); got != "2023年1月8日 Sun YY" {
		t.Fatal(got)
	}
	for _, pattern := range []string{"../{name_jp}", "/absolute", "{unknown}", "{name_cn"} {
		if _, err := (Format{pattern, "YY"}).Name(bangumi.Anime{JP: "Test"}); err == nil {
			t.Error(pattern)
		}
	}
}

func TestConflictsBeforeMove(t *testing.T) {
	root := t.TempDir()
	path := func(s string) string { return filepath.Join(root, s) }
	for _, dir := range []string{"a", "b", "exists"} {
		if err := os.Mkdir(path(dir), 0755); err != nil {
			t.Fatal(err)
		}
	}
	for _, dest := range []string{"new", "new/child", "exists", "b/child", "a/child"} {
		n, err := Apply([]Move{{path("a"), path("new")}, {path("b"), path(dest)}})
		if n != 0 || err == nil {
			t.Errorf("%s moved %d: %v", dest, n, err)
		}
		if _, err := os.Stat(path("a")); err != nil {
			t.Fatal(err)
		}
	}
}
