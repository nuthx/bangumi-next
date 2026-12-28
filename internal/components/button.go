package components

import (
	"time"

	"github.com/egoist/mygo/ui"
)

type ButtonVariant int

const (
	ButtonDefault ButtonVariant = iota
	ButtonPrimary
)

var colorTransition = ui.ElementTransition{
	Colors:   true,
	Shadows:  true,
	Duration: 150 * time.Millisecond,
}

// Button renders subtitle-renamer's default push button with tactile bottom bevel
// and smooth hover/pressed color transitions.
func Button(c *ui.Context, label string) ui.Element {
	return StyledButton(c, label, ButtonDefault, false)
}

// PrimaryButton renders subtitle-renamer's accent push button.
func PrimaryButton(c *ui.Context, label string) ui.Element {
	return StyledButton(c, label, ButtonPrimary, false)
}

// StyledButton builds a button with explicit variant and disabled state so styling
// matches subtitle-renamer's button.jsx states accurately.
func StyledButton(c *ui.Context, label string, variant ButtonVariant, disabled bool) ui.Element {
	p := Palette(c)
	btn := ui.ButtonBase(c).
		Height(32).
		Padding(0, 16).
		Gap(8).
		Radius(4).
		Shrink(0).
		Center().
		Disabled(disabled).
		BorderWidth(1).
		Transition(colorTransition)

	if disabled {
		btn.Cursor(ui.CursorNotAllowed)
	} else {
		btn.Cursor(ui.CursorPointer)
	}

	hovered := !disabled && btn.Hovered()
	pressed := !disabled && btn.Pressed()

	switch variant {
	case ButtonPrimary:
		if disabled {
			btn.Background(p.Muted.Alpha(0.7)).
				BorderColor(ui.Transparent).
				TextColor(p.Secondary.Alpha(0.7))
		} else {
			bg := p.Accent
			bevel := p.Secondary.Alpha(0.45)
			if p.Dark {
				bevel = p.Muted.Alpha(0.7)
			}
			if pressed {
				bg = p.Accent.Alpha(0.8)
				bevel = p.Secondary.Alpha(0.18)
			} else if hovered {
				bg = p.Accent.Alpha(0.9)
			}
			btn.Background(bg).
				BorderColor(ui.Transparent).
				InsetShadow(0, -1, 0, 0, bevel).
				TextColor(p.AccentText)
		}
	default:
		if disabled {
			btn.Background(ui.Transparent).
				BorderColor(p.Border).
				TextColor(p.Secondary.Alpha(0.7))
		} else {
			bg := p.Background
			if p.Dark {
				bg = p.BackgroundDark
			}
			bevel := p.Muted
			if pressed {
				bg = p.BackgroundDark.Alpha(0.3)
				bevel = p.Border.Alpha(0.7)
			} else if hovered {
				if p.Dark {
					bg = p.BackgroundDark.Alpha(0.7)
				} else {
					bg = p.BackgroundDark.Alpha(0.5)
				}
			}
			btn.Background(bg).
				BorderColor(p.Border).
				InsetShadow(0, -1, 0, 0, bevel).
				TextColor(p.Primary)
		}
	}

	if label != "" {
		btn.Label(label).Children(func() {
			ui.Text(c, label).FontSize(14).SingleLine()
		})
	}
	return btn
}
