package components

import "github.com/egoist/mygo/ui"

// Colors mirrors subtitle-renamer's design tokens with Bangumi's pink accent.
type Colors struct {
	Dark           bool
	Primary        ui.Color
	Secondary      ui.Color
	Muted          ui.Color
	Border         ui.Color
	Background     ui.Color
	BackgroundDark ui.Color
	Accent         ui.Color
	AccentText     ui.Color
	Error          ui.Color
	SelectedRow    ui.Color
}

var (
	lightColors = Colors{
		Dark:           false,
		Primary:        ui.RGB(51, 51, 51),       // hsl(0 0% 20%)
		Secondary:      ui.RGBA(51, 51, 51, 0.6), // hsl(0 0% 20% / 0.6)
		Muted:          ui.RGBA(51, 51, 51, 0.24),
		Border:         ui.RGBA(0, 0, 0, 0.1),
		Background:     ui.RGB(255, 255, 255), // hsl(0 0% 100%)
		BackgroundDark: ui.RGB(245, 245, 245), // hsl(0 0% 96%)
		Accent:         ui.Hex("#f09199"),
		AccentText:     ui.RGB(255, 255, 255),
		Error:          ui.Hex("#fb2c37"),
		SelectedRow:    ui.Hex("#f09199").Alpha(0.14),
	}

	darkColors = Colors{
		Dark:           true,
		Primary:        ui.RGB(230, 230, 230),     // hsl(0 0% 90%)
		Secondary:      ui.RGBA(230, 230, 230, 0.5),
		Muted:          ui.RGBA(230, 230, 230, 0.2),
		Border:         ui.RGBA(255, 255, 255, 0.1),
		Background:     ui.RGB(31, 31, 31), // hsl(0 0% 12%)
		BackgroundDark: ui.RGB(51, 51, 51), // hsl(0 0% 20%)
		Accent:         ui.Hex("#f09199"),
		AccentText:     ui.RGB(255, 255, 255),
		Error:          ui.Hex("#ff6467"),
		SelectedRow:    ui.Hex("#f09199").Alpha(0.22),
	}
)

func Palette(c *ui.Context) Colors {
	if c.Theme().Dark {
		return darkColors
	}
	return lightColors
}

func ApplyTheme(c *ui.Context) Colors {
	p := Palette(c)
	t := *c.Theme()
	t.Text = p.Primary
	t.TextMuted = p.Secondary
	t.Border = p.Border
	t.Background = p.Background
	t.Surface = p.Background
	t.SurfaceHover = p.BackgroundDark.Alpha(0.5)
	t.SurfacePressed = p.Primary.Alpha(0.1)
	t.Accent = p.Accent
	t.AccentHover = p.Accent.Alpha(0.9)
	t.AccentPressed = p.Accent.Alpha(0.8)
	t.AccentText = p.AccentText
	t.InactiveAccent = p.Accent
	t.Danger = p.Error
	t.Selection = p.Accent.Alpha(0.28)
	t.Focus = p.Accent.Alpha(0.6)
	t.FontSize = 14
	t.Radius = 6
	c.SetTheme(&t)
	return p
}
