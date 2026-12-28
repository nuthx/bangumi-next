package components

import (
	"time"

	"github.com/egoist/mygo/ui"
)

type SelectOption[T comparable] struct {
	Value T
	Label string
}

var popupTransition = ui.ElementTransition{
	Duration: 150 * time.Millisecond,
	Enter:    &ui.Motion{Y: -6},
	Exit:     &ui.Motion{Y: -6},
}

// Select renders subtitle-renamer's dropdown select with rotating caret,
// animated popup panel, and a left accent pill on the active option.
func Select[T comparable](c *ui.Context, value *T, options []SelectOption[T], width float32) ui.Element {
	p := Palette(c)
	sel := ui.SelectBase(c, value)

	selectedLabel := ""
	for _, opt := range options {
		if opt.Value == *value {
			selectedLabel = opt.Label
			break
		}
	}

	open := sel.Open()
	trig := sel.Trigger.
		Height(32).
		Padding(0, 12).
		Gap(8).
		Radius(4).
		BorderWidth(1).
		AlignItems(ui.Center).
		Cursor(ui.CursorPointer).
		Transition(colorTransition)
	if width > 0 {
		trig.Width(width)
	}

	bg := p.Background
	border := p.Border
	bevel := p.Muted
	if open {
		bg = p.BackgroundDark.Alpha(0.5)
		border = p.Muted
	} else if trig.Pressed() {
		border = p.Muted
	} else if trig.Hovered() {
		bg = p.BackgroundDark.Alpha(0.5)
	}
	trig.Background(bg).BorderColor(border).InsetShadow(0, -1, 0, 0, bevel)

	targetDeg := float32(0)
	if open {
		targetDeg = 180
	}
	rot := trig.AnimateTo("caret", targetDeg, ui.Snappy)

	trig.Children(func() {
		ui.Text(c, selectedLabel).FontSize(14).SingleLine().Grow(1).MinWidth(0)
		ui.Icon(c, IconCaretDown).Size(16, 16).TextColor(p.Secondary).Rotate(rot)
	})

	sel.Popup(func(panel ui.Element) {
		pw := width
		if pw <= 0 {
			pw = trig.Bounds().W
		}
		panel.
			Width(pw).
			Margin(4, 0, 0, 0).
			Padding(4).
			Gap(4).
			Radius(6).
			BorderWidth(1).
			BorderColor(p.Border).
			Background(p.Background.Alpha(0.95)).
			Shadow(0, 10, 24, 0, ui.RGBA(0, 0, 0, 0.14)).
			Transition(popupTransition)

		for _, opt := range options {
			isSelected := opt.Value == *value
			item := sel.Item(opt.Value).
				Height(32).
				Padding(0, 12).
				Radius(4).
				AlignItems(ui.Center).
				Cursor(ui.CursorPointer).
				Transition(colorTransition)
			if isSelected || item.Highlighted() || item.Hovered() {
				item.Background(p.BackgroundDark)
			}
			item.Children(func() {
				if isSelected {
					ui.Box(c).Absolute().Left(0).Top(9).Size(3, 14).Radius(999).Background(p.Accent)
				}
				ui.Text(c, opt.Label).FontSize(14).SingleLine()
			})
		}
	})

	return trig
}
