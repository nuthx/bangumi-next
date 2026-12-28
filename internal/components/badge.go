package components

import "github.com/egoist/mygo/ui"

// Badge renders subtitle-renamer's pill badge (outline or filled accent).
func Badge(c *ui.Context, label string, outline bool, clickable bool) ui.Element {
	p := Palette(c)
	el := ui.Row(c).
		Height(28).
		Padding(0, 14).
		Gap(4).
		Radius(999).
		BorderWidth(1).
		Shrink(0).
		Center().
		Transition(colorTransition)

	if outline {
		el.BorderColor(p.Muted.Alpha(0.8)).TextColor(p.Primary.Alpha(0.8))
		if clickable {
			el.Cursor(ui.CursorPointer)
			if el.Hovered() {
				el.Background(p.BackgroundDark.Alpha(0.5)).BorderColor(p.Muted)
			}
		}
	} else {
		el.Background(p.Accent).BorderColor(p.Accent).TextColor(p.AccentText)
	}

	el.Children(func() {
		ui.Text(c, label).FontSize(13).SingleLine()
	})
	return el
}
