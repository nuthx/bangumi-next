package bangumi

import (
	"archive/zip"
	"bytes"
	"context"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"testing"
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestModelManagerHTTPDownloadAndUpdateCheck(t *testing.T) {
	etag := `"v1"`
	payload := `[{"name":"ちょびっツ","name_cn":"人形电脑天使心","date":"2002-04","bgm_id":"12","anilist_id":"59"}]`

	dir := t.TempDir()
	mgr := NewModelManager(dir)
	mgr.HTTP = &http.Client{
		Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
			hdr := make(http.Header)
			var body io.ReadCloser = http.NoBody
			var cl int64
			if r.URL.Path == "/LICENSE" {
				lic := "MIT License"
				body = io.NopCloser(bytes.NewBufferString(lic))
				cl = int64(len(lic))
			} else if r.Method == "GET" {
				// Simulate CDN returning weak ETag on gzipped GET vs strong ETag on HEAD
				hdr.Set("ETag", "W/"+etag)
				body = io.NopCloser(bytes.NewBufferString(payload))
				cl = int64(len(payload))
			} else {
				hdr.Set("ETag", etag)
				cl = int64(len(payload))
			}
			return &http.Response{
				StatusCode:    http.StatusOK,
				Status:        "200 OK",
				Header:        hdr,
				Body:          body,
				ContentLength: cl,
				Request:       r,
			}, nil
		}),
	}

	spec := ModelSpec{
		ID:         "bangumi-ext-linker",
		Name:       "BangumiExtLinker",
		URL:        "https://example.test/anime_map.json",
		LicenseURL: "https://example.test/LICENSE",
		CheckKind:  CheckHTTPHead,
		RelPath:    filepath.Join("bangumi-ext-linker", "anime_map.json"),
	}

	// Not installed -> should report update available
	hasUpd, _, _, err := mgr.CheckUpdate(context.Background(), spec)
	if err != nil || !hasUpd {
		t.Fatalf("expected update when missing, got (%v, %v)", hasUpd, err)
	}

	// Download
	if err := mgr.Download(context.Background(), spec, nil); err != nil {
		t.Fatalf("Download failed: %v", err)
	}
	if !mgr.IsInstalled(spec) {
		t.Fatal("expected model to be installed")
	}
	if _, err := os.Stat(filepath.Join(filepath.Dir(mgr.FilePath(spec)), "LICENSE")); err != nil {
		t.Fatalf("expected LICENSE to be downloaded alongside model: %v", err)
	}

	// Same ETag -> up to date
	hasUpd, _, _, err = mgr.CheckUpdate(context.Background(), spec)
	if err != nil || hasUpd {
		t.Fatalf("expected up-to-date, got (%v, %v)", hasUpd, err)
	}

	// Remote ETag changes -> update available
	etag = `"v2"`
	hasUpd, _, _, err = mgr.CheckUpdate(context.Background(), spec)
	if err != nil || !hasUpd {
		t.Fatalf("expected update when ETag changed, got (%v, %v)", hasUpd, err)
	}

	// Verify StoreBox hot-reload picks up downloaded data
	box := NewStoreBox(dir)
	cand, ok := box.Get().AniListToBangumi(59)
	if !ok || cand.ID != 12 {
		t.Fatalf("expected AniList 59 -> Bangumi 12, got (%+v, %v)", cand, ok)
	}
}

func TestModelManagerBangumiLinkZipBuild(t *testing.T) {
	var zipBuf bytes.Buffer
	zw := zip.NewWriter(&zipBuf)
	addFile := func(name, content string) {
		w, err := zw.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := w.Write([]byte(content)); err != nil {
			t.Fatal(err)
		}
	}
	addFile("bangumi-link-master/LICENSE", "CC BY 4.0")
	addFile("bangumi-link-master/node/0/8", "8")
	addFile("bangumi-link-master/map/0/8.json", `{"id":8,"node":[{"id":8,"name":"R2","nameCN":"反叛的鲁路修R2","date":"2008-04-06","type":2,"platform":"TV"},{"id":793,"name":"R1","nameCN":"反叛的鲁路修","date":"2006-10-05","type":2,"platform":"TV"}]}`)
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}

	sha := "abc123456"
	dir := t.TempDir()
	mgr := NewModelManager(dir)
	mgr.HTTP = &http.Client{
		Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
			if r.URL.Path == "/commits" {
				body := `[{"sha":"` + sha + `"}]`
				return &http.Response{
					StatusCode:    http.StatusOK,
					Status:        "200 OK",
					Header:        make(http.Header),
					Body:          io.NopCloser(bytes.NewBufferString(body)),
					ContentLength: int64(len(body)),
					Request:       r,
				}, nil
			}
			b := zipBuf.Bytes()
			return &http.Response{
				StatusCode:    http.StatusOK,
				Status:        "200 OK",
				Header:        make(http.Header),
				Body:          io.NopCloser(bytes.NewReader(b)),
				ContentLength: int64(len(b)),
				Request:       r,
			}, nil
		}),
	}

	spec := ModelSpec{
		ID:        "bangumi-link",
		Name:      "Bangumi Link",
		URL:       "https://example.test/zip",
		CheckKind: CheckGitHubCommit,
		CheckURL:  "https://example.test/commits",
		RelPath:   filepath.Join("bangumi-link", "bangumi-link.zip"),
	}

	if err := mgr.Download(context.Background(), spec, nil); err != nil {
		t.Fatalf("Download bangumi-link failed: %v", err)
	}
	if _, err := os.Stat(mgr.FilePath(spec)); err != nil {
		t.Fatalf("expected bangumi-link.zip to exist: %v", err)
	}

	// Commit SHA matches -> no update
	hasUpd, _, _, err := mgr.CheckUpdate(context.Background(), spec)
	if err != nil || hasUpd {
		t.Fatalf("expected up-to-date, got (%v, %v)", hasUpd, err)
	}

	// Commit SHA changes -> update available
	sha = "def987654"
	hasUpd, _, _, err = mgr.CheckUpdate(context.Background(), spec)
	if err != nil || !hasUpd {
		t.Fatalf("expected update when SHA changed, got (%v, %v)", hasUpd, err)
	}

	// LoadStoreOptional should read bangumi-link.zip directly without extracting
	store := LoadStoreOptional(dir)
	defer store.Close()
	rel := store.Related(8)
	if len(rel) != 2 || rel[1].ID != 793 {
		t.Fatalf("unexpected Related(8): %+v", rel)
	}
}
