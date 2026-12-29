package bangumi

import "testing"

func TestCleanRecognizedTitle(t *testing.T) {
	cases := []struct {
		in   string
		want string
	}{
		// 点号分隔风格 -> 转空格
		{"Sousou.no.Frieren", "Sousou no Frieren"},
		{"Shingeki.no.Kyojin", "Shingeki no Kyojin"},
		{"Kyokou.Suiri.S2", "Kyokou Suiri S2"},
		{"Kyokou.Suiri", "Kyokou Suiri"},
		{"A.Certain.Magical.Index", "A Certain Magical Index"},
		{"葬送的芙莉莲.第二季", "葬送的芙莉莲 第二季"},
		{"Evangelion.3.0+1.0", "Evangelion 3.0+1.0"},
		{"Boku.wa.Tomodachi...", "Boku wa Tomodachi..."},

		// 下划线与全角空格 -> 转空格
		{"Bocchi_the_Rock!", "Bocchi the Rock!"},
		{"Fate_stay_night", "Fate stay night"},
		{"葬送的芙莉莲_第二季", "葬送的芙莉莲 第二季"},
		{"進撃の巨人　Season 2", "進撃の巨人 Season 2"},
		{"Dr._STONE", "Dr. STONE"},

		// 保护规则 -> 保留点号
		{"Dr. STONE", "Dr. STONE"},
		{"Dr.Stone", "Dr.Stone"},
		{"No.6", "No.6"},
		{"A.I.C.O.", "A.I.C.O."},
		{"S.A", "S.A"},
		{"SSSS.GRIDMAN", "SSSS.GRIDMAN"},
		{"SSSS.DYNAZENON", "SSSS.DYNAZENON"},
		{".hack//SIGN", ".hack//SIGN"},
		{"Evangelion 3.0+1.0", "Evangelion 3.0+1.0"},
	}

	for _, tc := range cases {
		if got := cleanRecognizedTitle(tc.in); got != tc.want {
			t.Errorf("cleanRecognizedTitle(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}
