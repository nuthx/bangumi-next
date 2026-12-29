package bangumi

import (
	"os"
	"path/filepath"
	"testing"
)

func loadTestStore(t *testing.T) *Store {
	t.Helper()
	modelDir := filepath.Join("..", "..", "model")
	if _, err := os.Stat(filepath.Join(modelDir, "ani-title", "model.crfsuite")); err != nil {
		t.Skip("local model fixtures are not installed")
	}
	store, err := LoadStore(modelDir)
	if err != nil {
		t.Fatalf("LoadStore failed: %v", err)
	}
	return store
}

func TestCRFRecognize(t *testing.T) {
	store := loadTestStore(t)

	cases := []struct {
		folder   string
		wantLang Lang
	}{
		{"[Moozzi2] Kyokou Suiri S2 [BD 1920x1080 x265 FLAC]", LangLatin},
		{"[ANi] 葬送的芙莉莲 - 01 [1080P][Baha][WEB-DL]", LangChinese},
		{"[VCB-Studio] 魔法少女まどか☆マギカ [Ma10p_1080p]", LangJapanese},
	}

	for _, tc := range cases {
		res := store.RecognizeFolder(tc.folder)
		if res.Title == "" {
			t.Errorf("RecognizeFolder(%q) returned empty title", tc.folder)
		}
		if res.Lang != tc.wantLang {
			t.Errorf("RecognizeFolder(%q) = (%q, %q), want lang %q", tc.folder, res.Title, res.Lang, tc.wantLang)
		}
		if res.Prefix+res.Title+res.Suffix != tc.folder {
			t.Errorf("Prefix+Title+Suffix = %q, want %q", res.Prefix+res.Title+res.Suffix, tc.folder)
		}
	}

	// 多语言优先级：日文 > 中文 > 英文
	if langPriority(LangJapanese) <= langPriority(LangChinese) || langPriority(LangChinese) <= langPriority(LangLatin) {
		t.Fatal("expected priority Japanese > Chinese > Latin")
	}

	// 双语标题同步检索（日文 + 中文）
	multi := store.SearchLocalMulti([]string{"ちょびっツ", "人形电脑天使心"})
	if len(multi) == 0 || multi[0].ID != 12 {
		t.Fatalf("SearchLocalMulti = %+v, want top ID 12", multi)
	}
}

func TestSearchLocal(t *testing.T) {
	store := loadTestStore(t)

	cands := store.SearchLocal("人形电脑天使心")
	if len(cands) == 0 {
		t.Fatal("expected candidates for 人形电脑天使心")
	}
	if cands[0].ID != 12 {
		t.Fatalf("top candidate = %+v, want ID 12", cands[0])
	}

	// Ensure deduplication by BangumiID
	seen := make(map[int]bool)
	for _, c := range cands {
		if seen[c.ID] {
			t.Fatalf("duplicate candidate ID %d in %+v", c.ID, cands)
		}
		seen[c.ID] = true
		if c.Score < minSearchConfidence {
			t.Fatalf("candidate below confidence threshold: %+v", c)
		}
	}

	// Unrelated gibberish should fail confidence filter
	if bad := store.SearchLocal("zzzzz不存在的随机测试字符串99999"); len(bad) != 0 {
		t.Fatalf("expected no candidates for gibberish, got %+v", bad)
	}
}

func TestAniListToBangumiPrecedence(t *testing.T) {
	s := &Store{
		extAniList:  map[int]int{100: 111, 200: 222},
		dataAniList: map[int]int{100: 999, 300: 333},
		extMeta:     map[int]entryMeta{111: {title: "ExtTitle"}, 222: {title: "ExtOnly"}},
		dataMeta:    map[int]entryMeta{999: {title: "DataConflict"}, 333: {title: "DataOnly"}},
	}

	// Conflict: ext-linker must win over bangumi-data
	c, ok := s.AniListToBangumi(100)
	if !ok || c.ID != 111 || c.Source != "ext-linker" {
		t.Fatalf("conflict mapping = (%+v, %v), want ID 111 from ext-linker", c, ok)
	}

	// Fallback to bangumi-data when ext-linker has no match
	c, ok = s.AniListToBangumi(300)
	if !ok || c.ID != 333 || c.Source != "bangumi-data" {
		t.Fatalf("fallback mapping = (%+v, %v), want ID 333 from bangumi-data", c, ok)
	}

	// Miss in both
	if _, ok := s.AniListToBangumi(404); ok {
		t.Fatal("expected miss for unknown AniList ID")
	}
}

func TestLocalRelated(t *testing.T) {
	if _, err := os.Stat(filepath.Join("..", "..", "model", "bangumi-link", "bangumi-link.zip")); err != nil {
		t.Skip("bangumi-link model is not installed")
	}
	store := loadTestStore(t)

	rel := store.Related(8)
	if len(rel) == 0 {
		t.Fatal("expected local bangumi-link related entries for ID 8")
	}
	found793 := false
	for _, r := range rel {
		if r.ID == 793 {
			found793 = true
			break
		}
	}
	if !found793 {
		t.Fatalf("expected related ID 793 in %+v", rel)
	}
}
