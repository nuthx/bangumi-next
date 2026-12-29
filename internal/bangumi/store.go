package bangumi

import (
	"archive/zip"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
)

type entryMeta struct {
	title string
	date  string
}

type linkZip struct {
	path  string
	once  sync.Once
	zr    *zip.ReadCloser
	files map[string]*zip.File
}

func (z *linkZip) init() {
	zr, err := zip.OpenReader(z.path)
	if err != nil {
		return
	}
	files := make(map[string]*zip.File, len(zr.File))
	for _, f := range zr.File {
		if f.FileInfo().IsDir() {
			continue
		}
		_, rel, ok := strings.Cut(f.Name, "/")
		if !ok {
			rel = f.Name
		}
		if strings.HasPrefix(rel, "node/") || strings.HasPrefix(rel, "map/") {
			files[rel] = f
		}
	}
	z.zr = zr
	z.files = files
}

func (z *linkZip) read(rel string) ([]byte, error) {
	z.once.Do(z.init)
	f, ok := z.files[rel]
	if !ok {
		return nil, os.ErrNotExist
	}
	rc, err := f.Open()
	if err != nil {
		return nil, err
	}
	defer rc.Close()
	return io.ReadAll(rc)
}

func (z *linkZip) close() {
	if z != nil && z.zr != nil {
		_ = z.zr.Close()
	}
}

type Store struct {
	dir         string
	crf         *CRFModel
	extIndex    *bigramIndex
	dataIndex   *bigramIndex
	extAniList  map[int]int
	dataAniList map[int]int
	extMeta     map[int]entryMeta
	dataMeta    map[int]entryMeta
	linkZip     *linkZip
}

func (s *Store) Close() {
	if s != nil && s.linkZip != nil {
		s.linkZip.close()
	}
}

// StoreBox provides thread-safe hot-reloading of Store after online model downloads.
type StoreBox struct {
	mu    sync.RWMutex
	dir   string
	store *Store
}

func NewStoreBox(dir string) *StoreBox {
	b := &StoreBox{dir: dir}
	b.Reload()
	return b
}

func (b *StoreBox) Reload() {
	s := LoadStoreOptional(b.dir)
	b.mu.Lock()
	old := b.store
	b.store = s
	b.mu.Unlock()
	if old != nil {
		old.Close()
	}
}

func (b *StoreBox) Get() *Store {
	if b == nil {
		return nil
	}
	b.mu.RLock()
	s := b.store
	b.mu.RUnlock()
	return s
}

// LoadStoreOptional loads whichever models are present in dir without failing startup.
func LoadStoreOptional(dir string) *Store {
	s := &Store{
		dir:         dir,
		extAniList:  make(map[int]int),
		dataAniList: make(map[int]int),
		extMeta:     make(map[int]entryMeta),
		dataMeta:    make(map[int]entryMeta),
	}

	if crf, err := LoadCRF(filepath.Join(dir, "ani-title", "model.crfsuite")); err == nil {
		s.crf = crf
	}

	_ = s.loadExtLinker(filepath.Join(dir, "bangumi-ext-linker", "anime_map.json"))
	_ = s.loadBangumiData(filepath.Join(dir, "bangumi-data", "data.json"))
	s.attachLinkZip(filepath.Join(dir, "bangumi-link", "bangumi-link.zip"))
	return s
}

// LoadStore strictly loads all required models from dir (used by tests).
func LoadStore(dir string) (*Store, error) {
	crfPath := filepath.Join(dir, "ani-title", "model.crfsuite")
	crf, err := LoadCRF(crfPath)
	if err != nil {
		return nil, fmt.Errorf("加载 ani-title 模型失败: %w", err)
	}

	s := &Store{
		dir:         dir,
		crf:         crf,
		extAniList:  make(map[int]int),
		dataAniList: make(map[int]int),
		extMeta:     make(map[int]entryMeta),
		dataMeta:    make(map[int]entryMeta),
	}

	if err := s.loadExtLinker(filepath.Join(dir, "bangumi-ext-linker", "anime_map.json")); err != nil {
		return nil, fmt.Errorf("加载 bangumi-ext-linker 失败: %w", err)
	}
	if err := s.loadBangumiData(filepath.Join(dir, "bangumi-data", "data.json")); err != nil {
		return nil, fmt.Errorf("加载 bangumi-data 失败: %w", err)
	}
	s.attachLinkZip(filepath.Join(dir, "bangumi-link", "bangumi-link.zip"))
	return s, nil
}

func (s *Store) HasSearchData() bool {
	return s.extIndex != nil || s.dataIndex != nil
}

// AnalysisReady reports whether all model data required by the main workflow
// has been loaded successfully. The application can start without these files,
// but analysis must wait until all four are available.
func (s *Store) AnalysisReady() bool {
	if s == nil || s.crf == nil || s.extIndex == nil || s.dataIndex == nil || s.linkZip == nil {
		return false
	}
	s.linkZip.once.Do(s.linkZip.init)
	if s.linkZip.files == nil {
		return false
	}
	hasNode, hasMap := false, false
	for name := range s.linkZip.files {
		hasNode = hasNode || strings.HasPrefix(name, "node/")
		hasMap = hasMap || strings.HasPrefix(name, "map/")
	}
	return hasNode && hasMap
}

func (s *Store) attachLinkZip(path string) {
	if info, err := os.Stat(path); err == nil && !info.IsDir() {
		s.linkZip = &linkZip{path: path}
	}
}

func (s *Store) loadExtLinker(path string) error {
	raw, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	var rows []struct {
		Name      string `json:"name"`
		NameCN    string `json:"name_cn"`
		Date      string `json:"date"`
		BgmID     string `json:"bgm_id"`
		AniListID string `json:"anilist_id"`
	}
	if err := json.Unmarshal(raw, &rows); err != nil {
		return err
	}

	entries := make([]searchEntry, 0, len(rows))
	for _, r := range rows {
		bgmID, err := strconv.Atoi(strings.TrimSpace(r.BgmID))
		if err != nil || bgmID <= 0 {
			continue
		}
		display := r.NameCN
		if display == "" {
			display = r.Name
		}
		s.extMeta[bgmID] = entryMeta{title: display, date: r.Date}
		if aid, err := strconv.Atoi(strings.TrimSpace(r.AniListID)); err == nil && aid > 0 {
			if _, exists := s.extAniList[aid]; !exists {
				s.extAniList[aid] = bgmID
			}
		}

		norms := uniqueNorms(r.Name, r.NameCN)
		if len(norms) == 0 {
			continue
		}
		entries = append(entries, searchEntry{
			id:     bgmID,
			title:  display,
			date:   r.Date,
			source: "ext-linker",
			norms:  norms,
		})
	}
	s.extIndex = newBigramIndex(entries)
	return nil
}

func (s *Store) loadBangumiData(path string) error {
	raw, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	var doc struct {
		Items []struct {
			Title          string              `json:"title"`
			TitleTranslate map[string][]string `json:"titleTranslate"`
			Begin          string              `json:"begin"`
			Sites          []struct {
				Site string `json:"site"`
				ID   string `json:"id"`
			} `json:"sites"`
		} `json:"items"`
	}
	if err := json.Unmarshal(raw, &doc); err != nil {
		return err
	}

	entries := make([]searchEntry, 0, len(doc.Items))
	for _, it := range doc.Items {
		var bgmID, aniListID int
		for _, site := range it.Sites {
			switch site.Site {
			case "bangumi":
				if id, err := strconv.Atoi(strings.TrimSpace(site.ID)); err == nil && id > 0 {
					bgmID = id
				}
			case "aniList":
				if id, err := strconv.Atoi(strings.TrimSpace(site.ID)); err == nil && id > 0 {
					aniListID = id
				}
			}
		}
		if bgmID <= 0 {
			continue
		}

		display := it.Title
		if zh := it.TitleTranslate["zh-Hans"]; len(zh) > 0 && zh[0] != "" {
			display = zh[0]
		} else if zh := it.TitleTranslate["zh-Hant"]; len(zh) > 0 && zh[0] != "" {
			display = zh[0]
		}
		date := it.Begin
		if len(date) >= 10 {
			date = date[:10]
		}

		s.dataMeta[bgmID] = entryMeta{title: display, date: date}
		if aniListID > 0 {
			if _, exists := s.dataAniList[aniListID]; !exists {
				s.dataAniList[aniListID] = bgmID
			}
		}

		titles := []string{it.Title}
		for _, langKey := range []string{"zh-Hans", "zh-Hant", "ja"} {
			titles = append(titles, it.TitleTranslate[langKey]...)
		}
		norms := uniqueNorms(titles...)
		if len(norms) == 0 {
			continue
		}
		entries = append(entries, searchEntry{
			id:     bgmID,
			title:  display,
			date:   date,
			source: "bangumi-data",
			norms:  norms,
		})
	}
	s.dataIndex = newBigramIndex(entries)
	return nil
}

func uniqueNorms(titles ...string) []string {
	seen := make(map[string]struct{}, len(titles))
	out := make([]string, 0, len(titles))
	for _, t := range titles {
		n := normalizeTitle(t)
		if n == "" {
			continue
		}
		if _, ok := seen[n]; !ok {
			seen[n] = struct{}{}
			out = append(out, n)
		}
	}
	return out
}

func (s *Store) RecognizeFolder(folder string) RecognizeResult {
	if s.crf == nil {
		return RecognizeResult{Lang: LangLatin}
	}
	return s.crf.RecognizeFolder(folder)
}

func (s *Store) SearchLocal(query string) []Candidate {
	return s.SearchLocalMulti([]string{query})
}

// SearchLocalMulti searches both bangumi-ext-linker and bangumi-data across
// multiple CJK queries (e.g. Japanese + Chinese titles simultaneously),
// merging and deduplicating by Bangumi ID.
func (s *Store) SearchLocalMulti(queries []string) []Candidate {
	var allExt, allData []Candidate
	seen := make(map[string]struct{}, len(queries))
	for _, q := range queries {
		q = strings.TrimSpace(q)
		if q == "" {
			continue
		}
		if _, ok := seen[q]; ok {
			continue
		}
		seen[q] = struct{}{}
		if s.extIndex != nil {
			allExt = append(allExt, s.extIndex.search(q)...)
		}
		if s.dataIndex != nil {
			allData = append(allData, s.dataIndex.search(q)...)
		}
	}
	return mergeCandidates(allExt, allData)
}

// AniListToBangumi maps an AniList ID to a Bangumi ID.
// bangumi-ext-linker takes precedence over bangumi-data when both exist.
func (s *Store) AniListToBangumi(aniListID int) (Candidate, bool) {
	if bgmID, ok := s.extAniList[aniListID]; ok {
		m := s.extMeta[bgmID]
		return Candidate{ID: bgmID, Title: m.title, Date: m.date, Score: 1.0, Source: "ext-linker"}, true
	}
	if bgmID, ok := s.dataAniList[aniListID]; ok {
		m := s.dataMeta[bgmID]
		return Candidate{ID: bgmID, Title: m.title, Date: m.date, Score: 1.0, Source: "bangumi-data"}, true
	}
	return Candidate{}, false
}

// Related queries local bangumi-link data directly from bangumi-link.zip
// without extracting.
func (s *Store) Related(bgmID int) []Related {
	nodeRel := fmt.Sprintf("node/%d/%d", bgmID/1000, bgmID)
	rawKey, err := s.readLinkFile(nodeRel)
	if err != nil {
		return nil
	}
	key, err := strconv.Atoi(strings.TrimSpace(string(rawKey)))
	if err != nil || key <= 0 {
		return nil
	}
	mapRel := fmt.Sprintf("map/%d/%d.json", key/1000, key)
	rawMap, err := s.readLinkFile(mapRel)
	if err != nil {
		return nil
	}
	var group struct {
		Node []Related `json:"node"`
	}
	if err := json.Unmarshal(rawMap, &group); err != nil {
		return nil
	}
	var items []Related
	for _, r := range group.Node {
		if r.Type == 2 && r.Platform != "WEB" {
			if r.NameCN == "" {
				r.NameCN = r.Name
			}
			items = append(items, r)
		}
	}
	return items
}

func (s *Store) readLinkFile(rel string) ([]byte, error) {
	if s.linkZip == nil {
		return nil, os.ErrNotExist
	}
	return s.linkZip.read(rel)
}
