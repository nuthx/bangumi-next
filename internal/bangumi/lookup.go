package bangumi

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"strconv"
	"strings"
)

func (c Client) search(ctx context.Context, title string) (int, error) {
	if title == "" {
		return 0, fmt.Errorf("无法提取动画名")
	}
	body, _ := json.Marshal(map[string]any{"query": "query ($id: String) {Media (search: $id, type: ANIME) {title {native}}}", "variables": map[string]string{"id": title}})
	var result struct {
		Data struct {
			Media struct{ Title struct{ Native string } }
		}
	}
	if err := c.request(ctx, "POST", "https://graphql.anilist.co", bytes.NewReader(body), &result); err != nil {
		return 0, err
	}
	name := strings.TrimSpace(strings.NewReplacer("!", " ", "-", " ", "/", " ").Replace(tags.ReplaceAllString(result.Data.Media.Title.Native, "")))
	if name == "" {
		return 0, fmt.Errorf("AniList 未找到 %s", title)
	}
	var matches struct{ List []struct{ ID int } }
	if err := c.request(ctx, "POST", "https://api.bgm.tv/search/subject/"+url.PathEscape(name)+"?type=2&responseGroup=large&max_results=25", nil, &matches); err != nil {
		return 0, err
	}
	if len(matches.List) == 0 {
		return 0, fmt.Errorf("Bangumi 未找到 %s", name)
	}
	return matches.List[0].ID, nil
}

func (c Client) related(ctx context.Context, id int) []Related {
	const base = "https://cdn.jsdelivr.net/gh/ekibot/bangumi-link/"
	var key int
	if c.request(ctx, "GET", fmt.Sprintf("%snode/%d/%d", base, id/1000, id), nil, &key) != nil {
		return nil
	}
	var group struct{ Node []Related }
	if c.request(ctx, "GET", fmt.Sprintf("%smap/%d/%d.json", base, key/1000, key), nil, &group) != nil {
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

func (c Client) Lookup(ctx context.Context, folder string, id int) (Anime, []byte, error) {
	if id == 0 {
		var err error
		id, err = c.search(ctx, Title(folder))
		if err != nil {
			return Anime{}, nil, err
		}
	}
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
	a := Anime{ID: id, JP: s.Name, CN: s.CN, Date: s.Date, Platform: s.Platform, Episodes: s.Eps, Score: s.Rating.Score, Week: "未知星期"}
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
	a.Related = c.related(ctx, id)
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
