package bangumi

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"
)

type ModelCheckKind string

const (
	CheckHTTPHead     ModelCheckKind = "http-head"
	CheckGitHubCommit ModelCheckKind = "github-commit"
)

type ModelSpec struct {
	ID          string
	Name        string
	Description string
	RepoURL     string
	License     string
	LicenseURL  string
	URL         string
	CheckKind   ModelCheckKind
	CheckURL    string
	RelPath     string
}

type ModelRecord struct {
	Version     string    `json:"version,omitempty"`
	VersionDate string    `json:"version_date,omitempty"`
	SHA256      string    `json:"sha256,omitempty"`
	Size        int64     `json:"size,omitempty"`
	UpdatedAt   time.Time `json:"updated_at,omitempty"`
}

type ModelManifest map[string]ModelRecord

type ProgressFunc func(downloaded, total int64, stage string)

var ModelSpecs = []ModelSpec{
	{
		ID:          "ani-title",
		Name:        "AniTitle",
		Description: "动画发布名标题切分与语言识别模型",
		RepoURL:     "https://github.com/nuthx/ani-title",
		License:     "MIT",
		LicenseURL:  "https://raw.githubusercontent.com/nuthx/ani-title/main/LICENSE",
		URL:         "https://raw.githubusercontent.com/nuthx/ani-title/main/models/joint/model.crfsuite",
		CheckKind:   CheckHTTPHead,
		RelPath:     filepath.Join("ani-title", "model.crfsuite"),
	},
	{
		ID:          "bangumi-ext-linker",
		Name:        "BangumiExtLinker",
		Description: "Bangumi 与 AniList 等跨站 ID 映射及中日文标题库",
		RepoURL:     "https://github.com/Rhilip/BangumiExtLinker",
		License:     "CC BY 4.0",
		LicenseURL:  "https://raw.githubusercontent.com/Rhilip/BangumiExtLinker/main/LICENSE",
		URL:         "https://raw.githubusercontent.com/Rhilip/BangumiExtLinker/main/data/anime_map.json",
		CheckKind:   CheckHTTPHead,
		RelPath:     filepath.Join("bangumi-ext-linker", "anime_map.json"),
	},
	{
		ID:          "bangumi-data",
		Name:        "bangumi-data",
		Description: "番组多语言译名与站点映射补充数据集",
		RepoURL:     "https://github.com/bangumi-data/bangumi-data",
		License:     "CC BY 4.0",
		LicenseURL:  "https://raw.githubusercontent.com/bangumi-data/bangumi-data/master/LICENSE",
		URL:         "https://raw.githubusercontent.com/bangumi-data/bangumi-data/master/dist/data.json",
		CheckKind:   CheckHTTPHead,
		RelPath:     filepath.Join("bangumi-data", "data.json"),
	},
	{
		ID:          "bangumi-link",
		Name:        "Bangumi Link",
		Description: "本地条目关联图谱，用于离线查询关联动画与首季名称",
		RepoURL:     "https://github.com/ekibot/bangumi-link",
		License:     "CC BY 4.0",
		URL:         "https://codeload.github.com/ekibot/bangumi-link/zip/HEAD",
		CheckKind:   CheckGitHubCommit,
		CheckURL:    "https://api.github.com/repos/ekibot/bangumi-link/commits?per_page=1",
		RelPath:     filepath.Join("bangumi-link", "bangumi-link.zip"),
	},
}

type ModelManager struct {
	Dir  string
	HTTP *http.Client
	mu   sync.Mutex
}

func NewModelManager(dir string) *ModelManager {
	return &ModelManager{
		Dir:  dir,
		HTTP: &http.Client{Timeout: 5 * time.Minute},
	}
}

func (m *ModelManager) manifestPath() string {
	return filepath.Join(m.Dir, "manifest.json")
}

func (m *ModelManager) LoadManifest() ModelManifest {
	raw, err := os.ReadFile(m.manifestPath())
	if err != nil {
		return make(ModelManifest)
	}
	var out ModelManifest
	if err := json.Unmarshal(raw, &out); err != nil || out == nil {
		return make(ModelManifest)
	}
	return out
}

func (m *ModelManager) saveRecord(id string, rec ModelRecord) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if err := os.MkdirAll(m.Dir, 0755); err != nil {
		return err
	}
	manifest := m.LoadManifest()
	manifest[id] = rec
	raw, err := json.MarshalIndent(manifest, "", "  ")
	if err != nil {
		return err
	}
	tmp := m.manifestPath() + ".tmp"
	if err := os.WriteFile(tmp, raw, 0644); err != nil {
		return err
	}
	return os.Rename(tmp, m.manifestPath())
}

func (m *ModelManager) removeRecord(id string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	manifest := m.LoadManifest()
	delete(manifest, id)
	raw, err := json.MarshalIndent(manifest, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(m.Dir, 0755); err != nil {
		return err
	}
	tmp := m.manifestPath() + ".tmp"
	if err := os.WriteFile(tmp, raw, 0644); err != nil {
		return err
	}
	return os.Rename(tmp, m.manifestPath())
}

func (m *ModelManager) Delete(spec ModelSpec) error {
	dst := m.FilePath(spec)
	if err := os.Remove(dst); err != nil && !os.IsNotExist(err) {
		return err
	}
	_ = os.Remove(filepath.Join(filepath.Dir(dst), "LICENSE"))
	_ = os.Remove(filepath.Dir(dst))
	return m.removeRecord(spec.ID)
}

func (m *ModelManager) FilePath(spec ModelSpec) string {
	return filepath.Join(m.Dir, spec.RelPath)
}

func (m *ModelManager) IsInstalled(spec ModelSpec) bool {
	if info, err := os.Stat(m.FilePath(spec)); err == nil && !info.IsDir() {
		return true
	}
	return false
}

func (m *ModelManager) CheckUpdate(ctx context.Context, spec ModelSpec) (bool, string, string, error) {
	manifest := m.LoadManifest()
	local := manifest[spec.ID]
	installed := m.IsInstalled(spec)

	var remoteVer, remoteDate string
	var err error
	switch spec.CheckKind {
	case CheckHTTPHead:
		remoteVer, remoteDate, _, err = m.headMeta(ctx, spec.URL)
	case CheckGitHubCommit:
		remoteVer, remoteDate, err = m.githubCommitMeta(ctx, spec.CheckURL)
	}
	if err != nil {
		return false, "", "", err
	}
	if !installed {
		return true, remoteVer, remoteDate, nil
	}
	if remoteVer != "" && normalizeVersion(local.Version) != normalizeVersion(remoteVer) {
		return true, remoteVer, remoteDate, nil
	}
	return false, remoteVer, remoteDate, nil
}

func normalizeVersion(v string) string {
	v = strings.TrimSpace(v)
	v = strings.TrimPrefix(v, "W/")
	return v
}

func headerVersion(h http.Header) string {
	if etag := normalizeVersion(h.Get("ETag")); etag != "" {
		return etag
	}
	if lm := strings.TrimSpace(h.Get("Last-Modified")); lm != "" {
		return lm
	}
	if cl := strings.TrimSpace(h.Get("Content-Length")); cl != "" {
		return "len:" + cl
	}
	return ""
}

func headerDate(h http.Header) string {
	lm := strings.TrimSpace(h.Get("Last-Modified"))
	if lm == "" {
		return ""
	}
	if t, err := http.ParseTime(lm); err == nil {
		return t.Local().Format("2006-01-02")
	}
	return ""
}

func (m *ModelManager) headMeta(ctx context.Context, address string) (string, string, int64, error) {
	req, err := http.NewRequestWithContext(ctx, "HEAD", address, nil)
	if err != nil {
		return "", "", -1, err
	}
	req.Header.Set("User-Agent", "nuthx/bangumi-next")
	res, err := m.HTTP.Do(req)
	if err != nil {
		return "", "", -1, err
	}
	res.Body.Close()
	if res.StatusCode != 200 {
		return "", "", -1, fmt.Errorf("%s %s", req.Host, res.Status)
	}
	return headerVersion(res.Header), headerDate(res.Header), res.ContentLength, nil
}

func (m *ModelManager) githubCommitMeta(ctx context.Context, address string) (string, string, error) {
	req, err := http.NewRequestWithContext(ctx, "GET", address, nil)
	if err != nil {
		return "", "", err
	}
	req.Header.Set("User-Agent", "nuthx/bangumi-next")
	req.Header.Set("Accept", "application/vnd.github+json")
	res, err := m.HTTP.Do(req)
	if err != nil {
		return "", "", err
	}
	defer res.Body.Close()
	if res.StatusCode != 200 {
		return "", "", fmt.Errorf("%s %s", req.Host, res.Status)
	}
	var commits []struct {
		SHA    string `json:"sha"`
		Commit struct {
			Committer struct {
				Date string `json:"date"`
			} `json:"committer"`
			Author struct {
				Date string `json:"date"`
			} `json:"author"`
		} `json:"commit"`
	}
	if err := json.NewDecoder(res.Body).Decode(&commits); err != nil {
		return "", "", err
	}
	if len(commits) == 0 {
		return "", "", fmt.Errorf("未获取到提交记录")
	}
	rawDate := commits[0].Commit.Committer.Date
	if rawDate == "" {
		rawDate = commits[0].Commit.Author.Date
	}
	dateStr := ""
	if t, err := time.Parse(time.RFC3339, rawDate); err == nil {
		dateStr = t.Local().Format("2006-01-02")
	}
	return commits[0].SHA, dateStr, nil
}

func (m *ModelManager) Download(ctx context.Context, spec ModelSpec, onProgress ProgressFunc) error {
	if spec.URL == "" {
		return fmt.Errorf("%s 暂不支持在线下载", spec.Name)
	}
	dst := m.FilePath(spec)
	if err := os.MkdirAll(filepath.Dir(dst), 0755); err != nil {
		return err
	}

	var remoteVer, remoteDate string
	var headLen int64 = -1
	switch spec.CheckKind {
	case CheckGitHubCommit:
		if spec.CheckURL != "" {
			remoteVer, remoteDate, _ = m.githubCommitMeta(ctx, spec.CheckURL)
		}
	case CheckHTTPHead:
		// 使用与 CheckUpdate 完全一致的 HEAD 请求获取版本标识、日期和未压缩总大小
		remoteVer, remoteDate, headLen, _ = m.headMeta(ctx, spec.URL)
	}

	req, err := http.NewRequestWithContext(ctx, "GET", spec.URL, nil)
	if err != nil {
		return err
	}
	req.Header.Set("User-Agent", "nuthx/bangumi-next")
	res, err := m.HTTP.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	if res.StatusCode != 200 {
		return fmt.Errorf("%s %s", req.Host, res.Status)
	}

	total := res.ContentLength
	if total <= 0 && headLen > 0 {
		total = headLen
	}

	tmp := dst + ".tmp"
	f, err := os.Create(tmp)
	if err != nil {
		return err
	}
	hasher := sha256.New()
	n, err := copyWithProgress(f, res.Body, hasher, total, "下载中", onProgress)
	closeErr := f.Close()
	if err != nil {
		os.Remove(tmp)
		return err
	}
	if closeErr != nil {
		os.Remove(tmp)
		return closeErr
	}
	if err := os.Rename(tmp, dst); err != nil {
		os.Remove(tmp)
		return err
	}
	if spec.LicenseURL != "" {
		m.downloadLicense(ctx, spec.LicenseURL, filepath.Join(filepath.Dir(dst), "LICENSE"))
	}

	ver := remoteVer
	verDate := remoteDate
	if ver == "" {
		ver = headerVersion(res.Header)
	}
	if ver == "" {
		ver = "len:" + strconv.FormatInt(n, 10)
	}
	if verDate == "" {
		verDate = headerDate(res.Header)
	}
	now := time.Now()
	if verDate == "" {
		verDate = now.Format("2006-01-02")
	}
	return m.saveRecord(spec.ID, ModelRecord{
		Version:     ver,
		VersionDate: verDate,
		SHA256:      hex.EncodeToString(hasher.Sum(nil)),
		Size:        n,
		UpdatedAt:   now,
	})
}

func (m *ModelManager) downloadLicense(ctx context.Context, url, dst string) {
	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return
	}
	req.Header.Set("User-Agent", "nuthx/bangumi-next")
	res, err := m.HTTP.Do(req)
	if err != nil {
		return
	}
	defer res.Body.Close()
	if res.StatusCode != 200 {
		return
	}
	raw, err := io.ReadAll(io.LimitReader(res.Body, 256*1024))
	if err != nil || len(raw) == 0 {
		return
	}
	_ = os.WriteFile(dst, raw, 0644)
}

func copyWithProgress(dst io.Writer, src io.Reader, hasher io.Writer, total int64, stage string, onProgress ProgressFunc) (int64, error) {
	buf := make([]byte, 32*1024)
	var written int64
	lastReport := time.Time{}

	for {
		nr, er := src.Read(buf)
		if nr > 0 {
			chunk := buf[:nr]
			if _, ew := dst.Write(chunk); ew != nil {
				return written, ew
			}
			if hasher != nil {
				_, _ = hasher.Write(chunk)
			}
			written += int64(nr)
			if onProgress != nil && (time.Since(lastReport) >= 80*time.Millisecond || er == io.EOF) {
				onProgress(written, total, stage)
				lastReport = time.Now()
			}
		}
		if er == io.EOF {
			if onProgress != nil {
				onProgress(written, total, stage)
			}
			return written, nil
		}
		if er != nil {
			return written, er
		}
	}
}
