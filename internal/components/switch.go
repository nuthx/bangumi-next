package components

import "github.com/egoist/mygo/ui"

// Switch renders subtitle-renamer's pill toggle switch with smooth thumb glide
// and subtle active press stretch.
func Switch(c *ui.Context, checked *bool) ui.Element {
	p := Palette(c)
	sw := ui.SwitchBase(c, checked).
		Size(40, 20).
		Radius(999).
		BorderWidth(1).
		Cursor(ui.CursorPointer).
		Clip().
		Transition(colorTransition)

	on := *checked
	hovered := sw.Hovered()
	pressed := sw.Pressed()

	if on {
		bg := p.Accent
		if pressed {
			bg = p.Accent.Alpha(0.8)
		} else if hovered {
			bg = p.Accent.Alpha(0.9)
		}
		sw.Background(bg).BorderColor(p.Accent)
	} else {
		bg := p.Background
		if pressed {
			bg = p.BackgroundDark.Alpha(0.7)
		} else if hovered {
			bg = p.BackgroundDark.Alpha(0.5)
		}
		sw.Background(bg).BorderColor(p.Secondary.Alpha(0.7))
	}

	thumbWTarget := float32(14)
	if pressed {
		thumbWTarget = 20
	}
	thumbW := sw.AnimateTo("w", thumbWTarget, ui.Snappy)

	leftTarget := float32(2)
	if on {
		leftTarget = 36 - thumbW
	}
	thumbX := sw.AnimateTo("x", leftTarget, ui.Snappy)

	sw.Children(func() {
		thumb := ui.Box(c).
			Absolute().
			Left(thumbX).
			Top(2).
			Size(thumbW, 14).
			Radius(999)
		if on {
			thumb.Background(p.AccentText).Shadow(0, 1, 2, 0, p.Primary.Alpha(0.2))
		} else {
			thumb.Background(p.Secondary.Alpha(0.7))
		}
	})

	return sw
}
