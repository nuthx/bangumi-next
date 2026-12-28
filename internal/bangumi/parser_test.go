package bangumi

import (
	"testing"
)

func TestTitle(t *testing.T) {
	for folder, want := range map[string]string{
		"[Moozzi2] Kyokou Suiri S2 [ HEVC ] - TV + SP":                    "Kyokou Suiri 2",
		"[VCB-Studio] Kage no Jitsuryokusha ni Naritakute! [Ma10p_1080p]": "Kage no Jitsuryokusha ni Naritakute!",
		"Pandora.Hearts.S01.Specials.2009":                                "Pandora Hearts",
		"[1080p]":                                                         "",
	} {
		if got := Title(folder); got != want {
			t.Errorf("%s → %q, want %q", folder, got, want)
		}
	}
}
