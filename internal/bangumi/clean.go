package bangumi

// 动画标题后处理规则（仅作用于模型识别结果，不干预用户手动改名）：
//
// 1. 下划线与空白规范化：
//    - 在发布名中，下划线 `_` 几乎都是空格或非法路径字符（如 `/`）的替代符，直接转为空格。
//    - 所有 Unicode 空白（含全角空格 `　`）折叠为单个半角空格并去除首尾空白。
//
// 2. 点号 `.` 的两层判断（先全局判定，再局部保护）：
//    - 全局判定：若规范化后的标题中已经包含空格（例如 `Dr. STONE`、`Evangelion 3.0+1.0`），
//      说明原文件名本身以空格分词，点号属于标题自带标点，直接保留所有 `.`。
//    - 局部保护：仅当标题不含任何空格时，遍历每个 `.`，命中以下任一条件则保留：
//      (a) 位于标题开头或结尾（如 `.hack//SIGN`、`A.I.C.O.`）
//      (b) 连续点号 / 省略号（如 `..`、`...`）
//      (c) 左右均为数字的小数或版本号（如 `3.0+1.0`、`1.11`）
//      (d) 单字母缩写串（左右均为单字母，或左侧为点号隔开的单字母，如 `A.I.C.O.`、`S.A`）
//      (e) 常见英文缩写前缀后：
//          - 称谓/词前缀：`Dr.`、`Mr.`、`Mrs.`、`Ms.`、`St.`、`vs.`（如 `Dr.Stone`）
//          - 编号前缀：`No.`、`Vol.`、`Ver.` 仅在右侧紧跟数字时保护（如 `No.6`、`Vol.2`，避免误伤日语助词 `Sousou.no.Frieren`）
//      (f) 全串仅剩 1 个候选点，且左右均为全大写拉丁词（如 `SSSS.GRIDMAN`、`SSSS.DYNAZENON`）
//    - 未命中保护规则的 `.` 替换为空格，并再次折叠多余空白。

import (
	"strings"
	"unicode"
)

var (
	// 称谓/固定缩写前缀（不区分大小写）
	protectedTitlePrefixes = map[string]struct{}{
		"dr":  {},
		"mr":  {},
		"mrs": {},
		"ms":  {},
		"st":  {},
		"vs":  {},
	}
	// 仅在右侧紧跟数字时才视为编号缩写（如 No.6、Vol.2），避免误伤日语助词 no（如 Sousou.no.Frieren）
	protectedNumberPrefixes = map[string]struct{}{
		"no":  {},
		"vol": {},
		"ver": {},
	}
)

// cleanRecognizedTitle 对 CRF 识别出的原始动画名执行分隔符后处理。
func cleanRecognizedTitle(raw string) string {
	// 第 1 步：将 `_` 与各类 Unicode 空白（含全角空格）统一规范化为单个半角空格。
	s := collapseSpaces(strings.ReplaceAll(raw, "_", " "))
	if s == "" {
		return ""
	}

	// 第 2 步：若标题已含空格，说明原名使用空格分词，直接保留所有 `.`。
	if strings.ContainsRune(s, ' ') || !strings.ContainsRune(s, '.') {
		return s
	}

	// 第 3 步：无空格且含 `.`，逐个筛选出非保护的候选分隔点。
	runes := []rune(s)
	var candidates []int

	for i, r := range runes {
		if r != '.' {
			continue
		}
		if isProtectedDot(runes, i) {
			continue
		}
		candidates = append(candidates, i)
	}
	if len(candidates) == 0 {
		return s
	}

	// 单点特例保护：整串仅 1 个候选点且左右均为全大写拉丁词（如 SSSS.GRIDMAN）。
	if len(candidates) == 1 {
		idx := candidates[0]
		if isAllUpperLatin(runes[:idx]) && isAllUpperLatin(runes[idx+1:]) {
			return s
		}
	}

	for _, idx := range candidates {
		runes[idx] = ' '
	}
	return collapseSpaces(string(runes))
}

func isProtectedDot(runes []rune, i int) bool {
	n := len(runes)
	// (a) 首尾点号（如 .hack//SIGN、A.I.C.O.）
	if i == 0 || i == n-1 {
		return true
	}
	prev, next := runes[i-1], runes[i+1]

	// (b) 连续点号（省略号）
	if prev == '.' || next == '.' {
		return true
	}

	// (c) 数字之间的点（小数 / 版本号，如 3.0、1.11）
	if unicode.IsDigit(prev) && unicode.IsDigit(next) {
		return true
	}

	left := dotSegmentLeft(runes, i)
	right := dotSegmentRight(runes, i)

	// (d) 单字母缩写串（如 A.I.C.O.、S.A），但允许 "A.Certain.Magical.Index"
	if isSingleLatinLetter(left) && (isSingleLatinLetter(right) || (i-len(left)-1 >= 0 && runes[i-len(left)-1] == '.')) {
		return true
	}

	// (e) 常见英文缩写前缀（如 Dr.Stone、No.6）
	leftLower := strings.ToLower(string(left))
	if _, ok := protectedTitlePrefixes[leftLower]; ok {
		return true
	}
	if _, ok := protectedNumberPrefixes[leftLower]; ok && len(right) > 0 && unicode.IsDigit(right[0]) {
		return true
	}

	return false
}

func dotSegmentLeft(runes []rune, i int) []rune {
	start := i
	for start > 0 && (unicode.IsLetter(runes[start-1]) || unicode.IsDigit(runes[start-1])) {
		start--
	}
	return runes[start:i]
}

func dotSegmentRight(runes []rune, i int) []rune {
	end := i + 1
	for end < len(runes) && (unicode.IsLetter(runes[end]) || unicode.IsDigit(runes[end])) {
		end++
	}
	return runes[i+1 : end]
}

func isSingleLatinLetter(seg []rune) bool {
	return len(seg) == 1 && ((seg[0] >= 'A' && seg[0] <= 'Z') || (seg[0] >= 'a' && seg[0] <= 'z'))
}

func isAllUpperLatin(seg []rune) bool {
	if len(seg) < 2 {
		return false
	}
	for _, r := range seg {
		if r < 'A' || r > 'Z' {
			return false
		}
	}
	return true
}

func collapseSpaces(s string) string {
	var b strings.Builder
	b.Grow(len(s))
	inSpace := false
	for _, r := range strings.TrimSpace(s) {
		if unicode.IsSpace(r) {
			if !inSpace {
				b.WriteByte(' ')
				inSpace = true
			}
			continue
		}
		inSpace = false
		b.WriteRune(r)
	}
	return b.String()
}
