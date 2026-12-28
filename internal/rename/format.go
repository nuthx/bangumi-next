package rename

import (
	"fmt"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/nuthx/bangumi-next/internal/bangumi"
)

type Format struct {
	Pattern string `toml:"pattern"`
	Date    string `toml:"date"`
}

var Default = Format{"{fs_name_cn}/[{typecode}] [{release}] {name_jp}", "YYMMDD"}
var dateToken = regexp.MustCompile(`\[[^\]]*\]|YYYY|YY|MMMM|MMM|MM|M|DD|D|dddd|ddd|d`)

func Date(raw, format string) string {
	t, err := time.Parse("2006-1-2", raw)
	if err != nil {
		t = time.Date(1000, 1, 1, 0, 0, 0, 0, time.UTC)
	}
	layouts := map[string]string{"YYYY": "2006", "YY": "06", "MMMM": "January", "MMM": "Jan", "MM": "01", "M": "1", "DD": "02", "D": "2", "dddd": "Monday", "ddd": "Mon"}
	return dateToken.ReplaceAllStringFunc(format, func(k string) string {
		if k[0] == '[' {
			return k[1 : len(k)-1]
		}
		if k == "d" {
			return strconv.Itoa((int(t.Weekday())+6)%7 + 1)
		}
		return t.Format(layouts[k])
	})
}

var field = regexp.MustCompile(`\{[^{}]*\}`)
var clean = strings.NewReplacer("<", " ", ">", " ", ":", " ", "\"", "", "/", " ", "\\", " ", "|", " ", "*", " ", "?", "")

func (f Format) Name(a bangumi.Anime) (string, error) {
	code := map[string]string{"TV": "01", "剧场版": "02", "OVA": "03", "OAD": "03"}[a.Platform]
	if code == "" {
		code = "XBD"
	}
	values := map[string]string{"name_jp": a.JP, "name_cn": a.CN, "fs_name_cn": a.First, "bangumi_id": strconv.Itoa(a.ID), "type": a.Platform, "typecode": code, "episodes": strconv.Itoa(a.Episodes), "score": fmt.Sprintf("%.1f", a.Score), "release": Date(a.Date, f.Date), "release_end": Date(a.End, f.Date), "release_week": a.Week}
	if strings.TrimSpace(f.Date) == "" || strings.ContainsAny(field.ReplaceAllString(f.Pattern, ""), "{}") {
		return "", fmt.Errorf("请检查命名模板和日期格式")
	}
	var err error
	name := field.ReplaceAllStringFunc(f.Pattern, func(token string) string {
		v, ok := values[token[1:len(token)-1]]
		if !ok {
			err = fmt.Errorf("未知变量 %s", token)
		}
		return strings.TrimSpace(clean.Replace(v))
	})
	if err != nil {
		return "", err
	}
	for _, part := range strings.Split(name, "/") {
		if strings.TrimSpace(part) == "" || part == "." || strings.HasSuffix(part, ".") || strings.ContainsAny(part, "<>:\"\\|?*\n\r") {
			return "", fmt.Errorf("无效目录名 %q", part)
		}
	}
	return filepath.FromSlash(name), nil
}
