package components

import "github.com/egoist/mygo/ui"

// Page is the vertical page container (flex-col gap-2 flex-1 min-w-0).
func Page(c *ui.Context) ui.Element {
	return ui.Column(c).Grow(1).MinWidth(0).Gap(8).AlignItems(ui.Stretch)
}

// PageGroup is a horizontal row of PageBlocks (flex gap-2 min-h-0 shrink-0).
func PageGroup(c *ui.Context) ui.Element {
	return ui.Row(c).Gap(8).MinHeight(0).Shrink(0).AlignItems(ui.Stretch)
}

// PageBlock is the translucent surface card matching subtitle-renamer's PageBlock.
// When last is true, bottom corners are square and the bottom border is omitted
// so the block sits flush against the window's bottom edge.
func PageBlock(c *ui.Context, last bool) ui.Element {
	p := Palette(c)
	bg := p.Background
	if c.Vibrancy() {
		bg = p.Background.Alpha(0.7)
	}
	el := ui.Column(c).
		Background(bg).
		BorderColor(p.Border).
		AlignItems(ui.Stretch).
		Clip()
	if last {
		el.Radius(8, 8, 0, 0).BorderWidth(1, 1, 0, 1)
	} else {
		el.Radius(8).BorderWidth(1)
	}
	return el
}

func Line(c *ui.Context, s string) ui.Element {
	return ui.Text(c, s).SingleLine().MinWidth(0).Tooltip(s)
}

func Caption(c *ui.Context, s string) ui.Element {
	return Line(c, s).FontSize(12).TextColor(Palette(c).Secondary)
}

func Selected(t *ui.Theme) ui.Color {
	if t.Dark {
		return darkColors.SelectedRow
	}
	return lightColors.SelectedRow
}
