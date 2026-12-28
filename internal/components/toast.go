package components

import (
	"time"

	"github.com/egoist/mygo/ui"
)

var toastTransition = ui.ElementTransition{
	Duration: 180 * time.Millisecond,
	Enter:    &ui.Motion{Y: -10, Scale: 0.96},
	Exit:     &ui.Motion{Y: -10, Scale: 0.96},
}

// ToastViewport renders top-center floating toasts styled after subtitle-renamer's Sonner toaster.
func ToastViewport(c *ui.Context) {
	p := Palette(c)
	ui.ToastViewportBase(c, func(viewport ui.Element, toasts []ui.Toast) {
		viewport.Padding(36, 16, 16, 16).Justify(ui.Start).AlignItems(ui.Center).Gap(8)
		for _, t := range toasts {
			tb := ui.ToastBase(c, t)
			tb.Root.Row().
				Gap(8).
				Padding(9, 14).
				Radius(8).
				Background(p.Background).
				Border(1, p.Border).
				Shadow(0, 8, 24, 0, ui.RGBA(0, 0, 0, 0.14)).
				AlignItems(ui.Center).
				Transition(toastTransition)
			tb.Root.Children(func() {
				switch t.Type {
				case "error":
					ui.Icon(c, IconWarning).Size(16, 16).TextColor(p.Error)
				case "success":
					ui.Icon(c, IconCheck).Size(16, 16).TextColor(p.Accent)
				}
				ui.Text(c, t.Title).FontSize(13).TextColor(p.Primary).SingleLine()
			})
		}
	})
}
