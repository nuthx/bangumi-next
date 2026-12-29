package bangumi

import (
	"encoding/binary"
	"fmt"
	"math"
	"os"
	"regexp"
	"strings"
	"unicode"
)

type Lang string

const (
	LangLatin    Lang = "latin"
	LangChinese  Lang = "chinese"
	LangJapanese Lang = "japanese"
)

type TitleSpan struct {
	Start int
	End   int
	Text  string
	Lang  Lang
}

type stateWeight struct {
	dst uint32
	w   float64
}

type CRFModel struct {
	labels []string
	attrs  map[string]uint32
	state  [][]stateWeight
	trans  [][]float64
}

func LoadCRF(path string) (*CRFModel, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	if len(data) < 48 || string(data[0:4]) != "lCRF" || string(data[8:12]) != "FOMC" {
		return nil, fmt.Errorf("无效的 CRFsuite 模型文件: %s", path)
	}
	nlbl := binary.LittleEndian.Uint32(data[20:24])
	nattr := binary.LittleEndian.Uint32(data[24:28])
	offFeat := binary.LittleEndian.Uint32(data[28:32])
	offLbl := binary.LittleEndian.Uint32(data[32:36])
	offAttr := binary.LittleEndian.Uint32(data[36:40])

	labels, err := readCQDB(data, offLbl, nlbl)
	if err != nil {
		return nil, err
	}
	attrList, err := readCQDB(data, offAttr, nattr)
	if err != nil {
		return nil, err
	}
	attrs := make(map[string]uint32, len(attrList))
	for i, s := range attrList {
		attrs[s] = uint32(i)
	}

	if int(offFeat)+12 > len(data) || string(data[offFeat:offFeat+4]) != "FEAT" {
		return nil, fmt.Errorf("无效的 FEAT 数据块")
	}
	fnum := binary.LittleEndian.Uint32(data[offFeat+8 : offFeat+12])
	pos := int(offFeat) + 12
	if pos+int(fnum)*20 > len(data) {
		return nil, fmt.Errorf("FEAT 数据截断")
	}

	state := make([][]stateWeight, nattr)
	trans := make([][]float64, nlbl)
	for i := range trans {
		trans[i] = make([]float64, nlbl)
	}

	for range fnum {
		ft := binary.LittleEndian.Uint32(data[pos : pos+4])
		src := binary.LittleEndian.Uint32(data[pos+4 : pos+8])
		dst := binary.LittleEndian.Uint32(data[pos+8 : pos+12])
		w := math.Float64frombits(binary.LittleEndian.Uint64(data[pos+12 : pos+20]))
		pos += 20

		switch ft {
		case 0:
			if src < nattr && dst < nlbl {
				state[src] = append(state[src], stateWeight{dst: dst, w: w})
			}
		case 1:
			if src < nlbl && dst < nlbl {
				trans[src][dst] = w
			}
		}
	}

	return &CRFModel{
		labels: labels,
		attrs:  attrs,
		state:  state,
		trans:  trans,
	}, nil
}

func readCQDB(data []byte, off, expected uint32) ([]string, error) {
	base := int(off)
	if base+24 > len(data) || string(data[base:base+4]) != "CQDB" {
		return nil, fmt.Errorf("无效的 CQDB 数据块")
	}
	bwdSize := binary.LittleEndian.Uint32(data[base+16 : base+20])
	bwdOff := binary.LittleEndian.Uint32(data[base+20 : base+24])
	if bwdSize != expected {
		return nil, fmt.Errorf("CQDB 项数不匹配: %d != %d", bwdSize, expected)
	}
	out := make([]string, bwdSize)
	for i := range bwdSize {
		entryPos := base + int(bwdOff) + int(i)*4
		p := binary.LittleEndian.Uint32(data[entryPos : entryPos+4])
		strPos := base + int(p)
		id := binary.LittleEndian.Uint32(data[strPos : strPos+4])
		slen := binary.LittleEndian.Uint32(data[strPos+4 : strPos+8])
		if id >= bwdSize || slen == 0 || strPos+8+int(slen) > len(data) {
			return nil, fmt.Errorf("CQDB 条目损坏")
		}
		out[id] = string(data[strPos+8 : strPos+8+int(slen)-1])
	}
	return out, nil
}

func (m *CRFModel) Tag(seq [][]string) []string {
	T := len(seq)
	if T == 0 {
		return nil
	}
	L := len(m.labels)

	scores := make([]float64, L)
	prev := make([]float64, L)
	back := make([][]int, T)

	for t := range T {
		for l := range L {
			scores[l] = 0
		}
		for _, attr := range seq[t] {
			if aid, ok := m.attrs[attr]; ok {
				for _, sw := range m.state[aid] {
					scores[sw.dst] += sw.w
				}
			}
		}
		if t == 0 {
			copy(prev, scores)
			continue
		}
		back[t] = make([]int, L)
		next := make([]float64, L)
		for dst := range L {
			bestScore := math.Inf(-1)
			bestSrc := 0
			for src := range L {
				s := prev[src] + m.trans[src][dst] + scores[dst]
				if s > bestScore {
					bestScore = s
					bestSrc = src
				}
			}
			next[dst] = bestScore
			back[t][dst] = bestSrc
		}
		prev = next
	}

	bestLast := 0
	bestScore := prev[0]
	for l := 1; l < L; l++ {
		if prev[l] > bestScore {
			bestScore = prev[l]
			bestLast = l
		}
	}

	tags := make([]string, T)
	cur := bestLast
	for t := T - 1; t >= 0; t-- {
		tags[t] = m.labels[cur]
		if t > 0 {
			cur = back[t][cur]
		}
	}
	return tags
}

var (
	crfMetaMain = regexp.MustCompile(`(?i)\b(?:19\d\d|20\d\d|\d{3,4}[pi]|\d{3,4}x\d{3,4}|[xh]\.?26[45]|hevc|avc|flac|aac|opus|bd(?:rip|mv)?|bluray|web(?:-dl)?|\d+bit|raws?|subs?|movie|vostfr|multi|dual|audio|complete|[a-f0-9]{8})\b|E\d{2,3}\b`)
	crfMetaDash = regexp.MustCompile(` - (\d{1,4})\b`)
)

func crfShape(r rune) string {
	if r >= 'ぁ' && r <= 'ヿ' {
		return "kana"
	}
	if r >= '一' && r <= '鿿' {
		return "han"
	}
	if unicode.IsDigit(r) {
		return "digit"
	}
	if unicode.IsUpper(r) {
		return "upper"
	}
	if unicode.IsLetter(r) {
		return "letter"
	}
	return string(r)
}

func crfBracketClose(r rune) (rune, bool) {
	switch r {
	case '[':
		return ']', true
	case '(':
		return ')', true
	case '【':
		return '】', true
	case '（':
		return '）', true
	default:
		return 0, false
	}
}

func crfFeatures(text string) [][]string {
	runes := []rune(text)
	n := len(runes)
	if n == 0 {
		return nil
	}

	byteToRune := make([]int, len(text)+1)
	ri := 0
	for bi := range text {
		byteToRune[bi] = ri
		ri++
	}
	byteToRune[len(text)] = n

	flags := make([]string, n)
	for i := range flags {
		flags[i] = "plain"
	}
	for _, loc := range crfMetaMain.FindAllStringIndex(text, -1) {
		for i := byteToRune[loc[0]]; i < byteToRune[loc[1]]; i++ {
			flags[i] = "spec"
		}
	}
	for _, loc := range crfMetaDash.FindAllStringSubmatchIndex(text, -1) {
		for i := byteToRune[loc[2]]; i < byteToRune[loc[3]]; i++ {
			flags[i] = "spec"
		}
	}

	type bracket struct {
		open  rune
		close rune
		pos   int
	}
	var stack []bracket
	blocks := make([]string, n)
	shapes := make([]string, n)
	lower := make([]string, n)

	for i, r := range runes {
		shapes[i] = crfShape(r)
		lower[i] = string(unicode.ToLower(r))
		if cl, ok := crfBracketClose(r); ok {
			stack = append(stack, bracket{open: r, close: cl, pos: i})
		}
		if len(stack) > 0 {
			top := stack[len(stack)-1]
			if top.pos == 0 {
				blocks[i] = "prefix"
			} else {
				blocks[i] = string(top.open)
			}
			if r == top.close {
				stack = stack[:len(stack)-1]
			}
		} else {
			blocks[i] = "out"
		}
	}

	result := make([][]string, n)
	for i := range n {
		f := make([]string, 0, 24)
		f = append(f, "bias", "block="+blocks[i])
		for d := -3; d <= 3; d++ {
			j := i + d
			if j >= 0 && j < n {
				ds := fmt.Sprintf("%d", d)
				f = append(f, "s"+ds+"="+shapes[j], "m"+ds+"="+flags[j])
				if d >= -1 && d <= 1 {
					f = append(f, "c"+ds+"="+lower[j])
				}
			} else {
				f = append(f, fmt.Sprintf("edge=%d", d))
			}
		}
		for _, j := range [2]int{i - 1, i} {
			if j >= 0 && j < n-1 {
				f = append(f, fmt.Sprintf("pair%d=%s/%s", j-i, shapes[j], shapes[j+1]))
			}
		}
		result[i] = f
	}
	return result
}

func normalizeLang(raw string, text string) Lang {
	switch raw {
	case "chinese":
		return LangChinese
	case "japanese":
		return LangJapanese
	case "latin", "romaji", "english":
		return LangLatin
	default:
		return detectLang(text)
	}
}

func detectLang(text string) Lang {
	hasHan := false
	for _, r := range text {
		if r >= 'ぁ' && r <= 'ヿ' {
			return LangJapanese
		}
		if r >= '一' && r <= '鿿' {
			hasHan = true
		}
	}
	if hasHan {
		return LangChinese
	}
	return LangLatin
}

func (m *CRFModel) RecognizeAll(text string) []TitleSpan {
	runes := []rune(text)
	if len(runes) == 0 {
		return nil
	}
	tags := m.Tag(crfFeatures(text))
	var spans []TitleSpan
	for i, tag := range tags {
		if tag == "O" || len(tag) < 3 {
			continue
		}
		rawLang := tag[2:]
		if strings.HasPrefix(tag, "I-") && len(spans) > 0 && spans[len(spans)-1].End == i && string(spans[len(spans)-1].Lang) == rawLang {
			spans[len(spans)-1].End++
		} else {
			spans = append(spans, TitleSpan{Start: i, End: i + 1, Lang: Lang(rawLang)})
		}
	}
	for i := range spans {
		spans[i].Text = strings.TrimSpace(string(runes[spans[i].Start:spans[i].End]))
		spans[i].Lang = normalizeLang(string(spans[i].Lang), spans[i].Text)
	}
	out := spans[:0]
	for _, s := range spans {
		if s.Text != "" {
			out = append(out, s)
		}
	}
	return out
}

type RecognizeResult struct {
	Title      string
	Lang       Lang
	Prefix     string
	Suffix     string
	CJKQueries []string
}

func (m *CRFModel) RecognizeFolder(text string) RecognizeResult {
	spans := m.RecognizeAll(text)
	if len(spans) == 0 {
		return RecognizeResult{Lang: LangLatin}
	}
	// 优先级：日文 > 中文 > 英文
	best := spans[0]
	bestRank := langPriority(best.Lang)
	for _, s := range spans[1:] {
		if r := langPriority(s.Lang); r > bestRank {
			best = s
			bestRank = r
		}
	}

	runes := []rune(text)
	var jpQueries, cnQueries []string
	seen := make(map[string]struct{}, len(spans))
	for _, s := range spans {
		if s.Lang != LangJapanese && s.Lang != LangChinese {
			continue
		}
		cleaned := cleanRecognizedTitle(s.Text)
		if cleaned == "" {
			continue
		}
		if _, ok := seen[cleaned]; ok {
			continue
		}
		seen[cleaned] = struct{}{}
		if s.Lang == LangJapanese {
			jpQueries = append(jpQueries, cleaned)
		} else {
			cnQueries = append(cnQueries, cleaned)
		}
	}
	cjkQueries := append(jpQueries, cnQueries...)

	return RecognizeResult{
		Title:      cleanRecognizedTitle(best.Text),
		Lang:       best.Lang,
		Prefix:     string(runes[:best.Start]),
		Suffix:     string(runes[best.End:]),
		CJKQueries: cjkQueries,
	}
}

func langPriority(l Lang) int {
	switch l {
	case LangJapanese:
		return 3
	case LangChinese:
		return 2
	case LangLatin:
		return 1
	default:
		return 0
	}
}
