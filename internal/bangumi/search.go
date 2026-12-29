package bangumi

import (
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode"

	"golang.org/x/text/unicode/norm"
)

const (
	minSearchConfidence = 0.55
	maxSearchCandidates = 8
	recallPoolSize      = 200
)

type searchEntry struct {
	id     int
	title  string
	date   string
	source string
	norms  []string
}

type bigramIndex struct {
	entries []searchEntry
	exact   map[string][]int
	post    map[string][]int
}

func newBigramIndex(entries []searchEntry) *bigramIndex {
	idx := &bigramIndex{
		entries: entries,
		exact:   make(map[string][]int, len(entries)*2),
		post:    make(map[string][]int, len(entries)*4),
	}
	for i, e := range entries {
		seenGram := make(map[string]struct{})
		for _, t := range e.norms {
			if t == "" {
				continue
			}
			idx.exact[t] = append(idx.exact[t], i)
			for _, g := range charBigrams(t) {
				if _, ok := seenGram[g]; !ok {
					seenGram[g] = struct{}{}
					idx.post[g] = append(idx.post[g], i)
				}
			}
		}
	}
	return idx
}

func (idx *bigramIndex) search(query string) []Candidate {
	qn := normalizeTitle(query)
	if qn == "" {
		return nil
	}
	qSeason := extractSeasonNum(query)

	counts := make(map[int]int)
	for _, i := range idx.exact[qn] {
		counts[i] += 100
	}
	qGrams := charBigrams(qn)
	for _, g := range qGrams {
		for _, i := range idx.post[g] {
			counts[i]++
		}
	}
	if len(counts) == 0 {
		return nil
	}

	type hit struct {
		idx   int
		count int
	}
	hits := make([]hit, 0, len(counts))
	for i, c := range counts {
		hits = append(hits, hit{idx: i, count: c})
	}
	slices.SortFunc(hits, func(a, b hit) int {
		if a.count != b.count {
			return b.count - a.count
		}
		return a.idx - b.idx
	})
	if len(hits) > recallPoolSize {
		hits = hits[:recallPoolSize]
	}

	qRunes := []rune(qn)
	qGramSet := sliceToSet(qGrams)

	var results []Candidate
	for _, h := range hits {
		e := idx.entries[h.idx]
		best := 0.0
		for _, cn := range e.norms {
			s := scoreTitle(qn, qRunes, qGramSet, qSeason, cn)
			if s > best {
				best = s
			}
		}
		if best >= minSearchConfidence {
			results = append(results, Candidate{
				ID:     e.id,
				Title:  e.title,
				Date:   e.date,
				Score:  best,
				Source: e.source,
			})
		}
	}
	slices.SortFunc(results, func(a, b Candidate) int {
		if a.Score != b.Score {
			if a.Score > b.Score {
				return -1
			}
			return 1
		}
		return a.ID - b.ID
	})
	if len(results) > maxSearchCandidates {
		results = results[:maxSearchCandidates]
	}
	return results
}

func normalizeTitle(s string) string {
	s = norm.NFKC.String(s)
	s = strings.ToLower(s)
	var b strings.Builder
	b.Grow(len(s))
	for _, r := range s {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			b.WriteRune(r)
		}
	}
	return b.String()
}

func charBigrams(s string) []string {
	runes := []rune(s)
	if len(runes) == 0 {
		return nil
	}
	if len(runes) == 1 {
		return []string{string(runes)}
	}
	out := make([]string, 0, len(runes)-1)
	for i := 0; i < len(runes)-1; i++ {
		out = append(out, string(runes[i:i+2]))
	}
	return out
}

func sliceToSet(items []string) map[string]struct{} {
	m := make(map[string]struct{}, len(items))
	for _, s := range items {
		m[s] = struct{}{}
	}
	return m
}

func scoreTitle(qn string, qRunes []rune, qGramSet map[string]struct{}, qSeason int, cn string) float64 {
	if qn == cn {
		return 1.0
	}
	cRunes := []rune(cn)
	if len(cRunes) == 0 {
		return 0
	}

	// Bigram Dice 系数
	cGrams := sliceToSet(charBigrams(cn))
	inter := 0
	for g := range qGramSet {
		if _, ok := cGrams[g]; ok {
			inter++
		}
	}
	dice := 0.0
	if denom := len(qGramSet) + len(cGrams); denom > 0 {
		dice = 2.0 * float64(inter) / float64(denom)
	}

	// 规范化 Levenshtein 相似度
	maxLen := max(len(qRunes), len(cRunes))
	lev := 1.0 - float64(levenshtein(qRunes, cRunes))/float64(maxLen)

	score := 0.55*dice + 0.45*lev

	// 包含/前缀匹配加权
	minLen := min(len(qRunes), len(cRunes))
	if minLen >= 2 && (strings.Contains(cn, qn) || strings.Contains(qn, cn)) {
		ratio := float64(minLen) / float64(maxLen)
		contain := 0.35 + 0.63*ratio
		if strings.HasPrefix(cn, qn) || strings.HasPrefix(qn, cn) {
			contain += 0.02
		}
		if contain > 0.98 {
			contain = 0.98
		}
		if contain > score {
			score = contain
		}
	}

	// 季数一致性调整
	cSeason := extractSeasonNum(cn)
	if qSeason > 0 && cSeason > 0 && qSeason != cSeason {
		score *= 0.72
	} else if qSeason >= 2 && cSeason == 0 {
		score *= 0.80
	} else if qSeason == 0 && cSeason >= 2 {
		score *= 0.85
	}

	return score
}

func levenshtein(a, b []rune) int {
	if len(a) == 0 {
		return len(b)
	}
	if len(b) == 0 {
		return len(a)
	}
	prev := make([]int, len(b)+1)
	curr := make([]int, len(b)+1)
	for j := range prev {
		prev[j] = j
	}
	for i := 1; i <= len(a); i++ {
		curr[0] = i
		for j := 1; j <= len(b); j++ {
			cost := 1
			if a[i-1] == b[j-1] {
				cost = 0
			}
			curr[j] = min(prev[j]+1, curr[j-1]+1, prev[j-1]+cost)
		}
		prev, curr = curr, prev
	}
	return prev[len(b)]
}

var (
	reSeasonCN    = regexp.MustCompile(`第([0-9二三四五六七八九十]+)[季期部]`)
	reSeasonLatin = regexp.MustCompile(`(?i)(?:season|s)\s*0?([1-9]\d?)\b`)
	reTrailingNum = regexp.MustCompile(`(\d+)$`)
)

func extractSeasonNum(s string) int {
	s = norm.NFKC.String(s)
	if m := reSeasonCN.FindStringSubmatch(s); len(m) == 2 {
		return parseChineseOrArabic(m[1])
	}
	if m := reSeasonLatin.FindStringSubmatch(s); len(m) == 2 {
		if n, err := strconv.Atoi(m[1]); err == nil && n <= 20 {
			return n
		}
	}
	if m := reTrailingNum.FindStringSubmatch(strings.TrimSpace(s)); len(m) == 2 {
		if n, err := strconv.Atoi(m[1]); err == nil && n >= 2 && n <= 12 {
			return n
		}
	}
	return 0
}

func parseChineseOrArabic(s string) int {
	if n, err := strconv.Atoi(s); err == nil {
		return n
	}
	switch s {
	case "一":
		return 1
	case "二":
		return 2
	case "三":
		return 3
	case "四":
		return 4
	case "五":
		return 5
	case "六":
		return 6
	case "七":
		return 7
	case "八":
		return 8
	case "九":
		return 9
	case "十":
		return 10
	default:
		return 0
	}
}

func mergeCandidates(extList, dataList []Candidate) []Candidate {
	byID := make(map[int]Candidate, len(extList)+len(dataList))
	for _, c := range extList {
		if existing, ok := byID[c.ID]; !ok || c.Score > existing.Score {
			byID[c.ID] = c
		}
	}
	for _, c := range dataList {
		if existing, ok := byID[c.ID]; ok {
			if c.Score > existing.Score {
				existing.Score = c.Score
			}
			if existing.Source == "ext-linker" {
				existing.Score = min(1.0, existing.Score+0.03)
				existing.Source = "both"
			}
			byID[c.ID] = existing
		} else {
			byID[c.ID] = c
		}
	}
	out := make([]Candidate, 0, len(byID))
	for _, c := range byID {
		out = append(out, c)
	}
	slices.SortFunc(out, func(a, b Candidate) int {
		if a.Score != b.Score {
			if a.Score > b.Score {
				return -1
			}
			return 1
		}
		if a.Source != b.Source {
			return sourceRank(b.Source) - sourceRank(a.Source)
		}
		return a.ID - b.ID
	})
	if len(out) > maxSearchCandidates {
		out = out[:maxSearchCandidates]
	}
	return out
}

func sourceRank(src string) int {
	switch src {
	case "both":
		return 3
	case "ext-linker":
		return 2
	case "bangumi-data":
		return 1
	default:
		return 0
	}
}
