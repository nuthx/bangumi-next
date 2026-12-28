package bangumi

import (
	"regexp"
	"strings"
)

var tags = regexp.MustCompile(`\[[^\]]*\]|【[^】]*】|\([^)]*\)|（[^）]*）|「[^」]*」|『[^』]*』`)
var metadata = regexp.MustCompile(`(?i)^(?:BD(-BOX)?|DVD|TV|\d{3,4}p|4K|[XH]26[45]|HEVC|AVC|10BIT|8BIT|MA10P|HI10P|FLAC|AAC|AC3|DTS|OPUS|MP3|BDRIP|DVDRIP|WEBRIP|WEB-?DL|HDTV|TVRIP|REMUX|RAWS?|SPECIALS?|OVA|OAD|SP|NCOP|NCED|PV|CM|MENU|BONUS|COMPLETE|BATCH|FIN|END|VER|VERSION|DUAL|MULTI|SUBS?|CHS|CHT|BIG5|GB|JPSC|JPTC|JPN|ENG|(?:19|20)\d\d|EP?\d{1,3}|\d{1,3}-\d{1,3}|Vol\.?\d+|\d{3,4}x\d{3,4})$`)
var season = regexp.MustCompile(`(?i)^S\d{1,2}$`)
var trailingSeason = regexp.MustCompile(`(?i) S0?([1-9]\d?)$`)

func Title(name string) string {
	for _, part := range tags.Split(name, -1) {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		if !strings.Contains(part, " ") {
			part = strings.ReplaceAll(part, ".", " ")
		}
		words := strings.Fields(part)
		for i, w := range words {
			if i > 0 && (metadata.MatchString(w) || (season.MatchString(w) && i+1 < len(words) && metadata.MatchString(words[i+1]))) {
				words = words[:i]
				break
			}
		}
		title := strings.TrimRight(strings.Join(words, " "), " -_+")
		return trailingSeason.ReplaceAllString(title, " $1")
	}
	return ""
}
