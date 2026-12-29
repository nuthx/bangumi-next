package bangumi

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
)

func (c Client) searchAniList(ctx context.Context, title string) ([]Candidate, error) {
	body, _ := json.Marshal(map[string]any{
		"query":     "query ($search: String) { Page(perPage: 10) { media(search: $search, type: ANIME) { id title { romaji english native } } } }",
		"variables": map[string]string{"search": title},
	})
	var result struct {
		Data struct {
			Page struct {
				Media []struct {
					ID    int
					Title struct {
						Romaji  string
						English string
						Native  string
					}
				}
			}
		}
	}
	if err := c.request(ctx, "POST", "https://graphql.anilist.co", bytes.NewReader(body), &result); err != nil {
		return nil, err
	}
	media := result.Data.Page.Media
	if len(media) == 0 {
		return nil, fmt.Errorf("AniList 未找到 %s", title)
	}

	store := c.store()
	seen := make(map[int]struct{}, len(media))
	var candidates []Candidate
	for _, m := range media {
		cand, ok := store.AniListToBangumi(m.ID)
		if !ok {
			continue
		}
		if _, dup := seen[cand.ID]; dup {
			continue
		}
		seen[cand.ID] = struct{}{}
		if cand.Title == "" {
			cand.Title = firstNonEmpty(m.Title.Native, m.Title.Romaji, m.Title.English)
		}
		candidates = append(candidates, cand)
	}
	if len(candidates) == 0 {
		return nil, fmt.Errorf("未找到 %s 对应的 Bangumi ID", title)
	}
	return candidates, nil
}

func firstNonEmpty(vals ...string) string {
	for _, v := range vals {
		if v != "" {
			return v
		}
	}
	return ""
}

func (c Client) ResolveCandidates(ctx context.Context, title string, lang Lang, extraCJK ...string) ([]Candidate, error) {
	title = strings.TrimSpace(title)
	if title == "" {
		return nil, fmt.Errorf("无法提取动画名")
	}
	store := c.store()
	if store == nil || !store.HasSearchData() {
		return nil, fmt.Errorf("请先在「设置 → 模型」中下载所需数据")
	}
	switch lang {
	case LangLatin:
		return c.searchAniList(ctx, title)
	case LangChinese, LangJapanese:
		queries := make([]string, 0, 1+len(extraCJK))
		queries = append(queries, title)
		queries = append(queries, extraCJK...)
		candidates := store.SearchLocalMulti(queries)
		if len(candidates) == 0 {
			return nil, fmt.Errorf("本地未匹配到 %s", title)
		}
		return candidates, nil
	default:
		return c.searchAniList(ctx, title)
	}
}

func (c Client) FetchByID(ctx context.Context, id int) (Anime, []byte, error) {
	var s struct {
		Name, Platform, Date string
		CN                   string `json:"name_cn"`
		Eps                  int
		Images               struct{ Medium string }
		Rating               struct{ Score float64 }
		Infobox              []struct {
			Key   string
			Value any
		}
	}
	if err := c.request(ctx, "GET", "https://api.bgm.tv/v0/subjects/"+strconv.Itoa(id), nil, &s); err != nil {
		return Anime{}, nil, err
	}
	if s.Name == "" {
		return Anime{}, nil, fmt.Errorf("条目信息为空")
	}
	a := Anime{
		ID:       id,
		JP:       s.Name,
		CN:       s.CN,
		Date:     s.Date,
		Platform: s.Platform,
		Episodes: s.Eps,
		Score:    s.Rating.Score,
		Week:     "未知星期",
	}
	if a.CN == "" {
		a.CN = a.JP
	}
	for _, info := range s.Infobox {
		v, ok := info.Value.(string)
		if !ok {
			continue
		}
		switch info.Key {
		case "播放结束":
			a.End = strings.NewReplacer("年", "-", "月", "-", "日", "").Replace(v)
		case "放送星期":
			a.Week = v
		}
	}
	if store := c.store(); store != nil {
		a.Related = store.Related(id)
	}
	if len(a.Related) == 0 {
		a.Related = []Related{{ID: id, NameCN: a.CN, Date: a.Date, Platform: a.Platform}}
	}
	a.First = a.Related[0].NameCN
	for _, r := range a.Related {
		if r.Platform == "TV" {
			a.First = r.NameCN
			break
		}
	}
	return a, c.poster(ctx, id, s.Images.Medium), nil
}

func (c Client) Lookup(ctx context.Context, title string, lang Lang, id int, extraCJK ...string) (Anime, []Candidate, []byte, error) {
	var candidates []Candidate
	if id == 0 {
		var err error
		candidates, err = c.ResolveCandidates(ctx, title, lang, extraCJK...)
		if err != nil {
			return Anime{}, nil, nil, err
		}
		id = candidates[0].ID
	}
	a, poster, err := c.FetchByID(ctx, id)
	if err != nil {
		return Anime{}, candidates, nil, err
	}
	return a, candidates, poster, nil
}
