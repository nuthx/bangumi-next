package components

import (
	"time"

	"github.com/egoist/mygo/ui"
)

var (
	backdropTransition = ui.ElementTransition{
		Duration: 160 * time.Millisecond,
		Enter:    &ui.Motion{},
		Exit:     &ui.Motion{},
	}
	dialogPanelTransition = ui.ElementTransition{
		Duration: 160 * time.Millisecond,
		Enter:    &ui.Motion{Scale: 0.95},
		Exit:     &ui.Motion{Scale: 0.95},
	}
)

// Dialog renders subtitle-renamer's centered animated modal dialog over a dimmed backdrop.
func Dialog(c *ui.Context, open *bool, maxWidth float32, fn func()) ui.Element {
	p := Palette(c)
	if maxWidth <= 0 {
		maxWidth = 540
	}
	return ui.DialogBase(c, open, func(backdrop, panel ui.Element) {
		backdrop.
			Background(ui.RGBA(0, 0, 0, 0.4)).
			Center().
			Padding(24).
			Transition(backdropTransition)
		panel.
			Width(maxWidth).
			MaxWidth(maxWidth).
			Background(p.Background).
			Border(1, p.Border).
			Radius(8).
			Shadow(0, 20, 44, 0, ui.RGBA(0, 0, 0, 0.24)).
			Clip().
			AlignItems(ui.Stretch).
			Transition(dialogPanelTransition)
		fn()
	})
}

func DialogContent(c *ui.Context, title, subtitle string, fn func()) {
	p := Palette(c)
	ui.Column(c).Padding(24).Gap(18).AlignItems(ui.Stretch).Children(func() {
		ui.Column(c).Gap(4).AlignItems(ui.Stretch).Children(func() {
			ui.Text(c, title).FontSize(20).FontWeight(600).TextColor(p.Primary)
			if subtitle != "" {
				ui.Text(c, subtitle).FontSize(12).TextColor(p.Secondary)
			}
		})
		if fn != nil {
			fn()
		}
	})
}

func DialogFooter(c *ui.Context, fn func()) {
	p := Palette(c)
	ui.Row(c).
		Padding(18, 24).
		Gap(8).
		Justify(ui.End).
		AlignItems(ui.Center).
		Background(p.BackgroundDark).
		BorderColor(p.Border).
		BorderWidth(1, 0, 0, 0).
		Children(fn)
}
