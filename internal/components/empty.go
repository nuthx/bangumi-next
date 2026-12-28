package components

import "github.com/egoist/mygo/ui"

// Empty renders subtitle-renamer's calm empty drop state with light-weight icons,
// secondary guidance text, and an optional folder picker button.
func Empty(c *ui.Context, title, button string, choose func()) {
	p := Palette(c)
	ui.Column(c).Grow(1).Center().Gap(12).Children(func() {
		ui.Row(c).Gap(12).Center().TextColor(p.Secondary).Children(func() {
			ui.Icon(c, IconFilm).Size(28, 28).TextColor(p.Secondary)
			ui.Icon(c, IconFolder).Size(28, 28).TextColor(p.Secondary)
		})
		ui.Text(c, title).FontSize(14).TextColor(p.Secondary)
		if button != "" && choose != nil {
			Button(c, button).OnClick(choose)
		}
	})
}
