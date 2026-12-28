package components

import "github.com/egoist/mygo/ui"

// Input renders a single-line text input styled after subtitle-renamer's input.jsx.
func Input(c *ui.Context, value *string, disabled bool) ui.Element {
	p := Palette(c)
	in := ui.TextInputBase(c, value).
		Height(32).
		Padding(0, 12).
		Radius(4).
		FontSize(14).
		TextColor(p.Primary).
		PlaceholderColor(p.Muted).
		Disabled(disabled).
		BorderWidth(1).
		Transition(colorTransition)

	bg := p.Background
	border := p.Border
	bevel := p.Muted
	if disabled {
		bg = p.BackgroundDark.Alpha(0.4)
		bevel = ui.Transparent
	} else if in.Focused() {
		border = p.Muted
		bevel = p.Accent
	} else if in.Hovered() {
		bg = p.BackgroundDark.Alpha(0.5)
	}

	in.Background(bg).BorderColor(border)
	if bevel.A > 0 {
		in.InsetShadow(0, -1, 0, 0, bevel)
	}
	return in
}
