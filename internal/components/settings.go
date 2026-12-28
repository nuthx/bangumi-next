package components

import (
	"time"

	"github.com/egoist/mygo/ui"
)

// SettingsNav renders subtitle-renamer's top horizontal tab bar with an
// animated sliding accent indicator underline.
func SettingsNav(c *ui.Context, active *int, labels ...string) {
	p := Palette(c)
	nav := ui.Row(c.Key("settings-nav")).
		Height(48).
		Padding(0, 24).
		Gap(24).
		Shrink(0).
		AlignItems(ui.Center).
		BorderColor(p.Border).
		BorderWidth(0, 0, 1, 0)

	var activeRect ui.Rect
	navRect := nav.Bounds()

	nav.Children(func() {
		for i, label := range labels {
			idx := i
			tab := ui.ButtonBase(c.Key(label)).
				Height(48).
				Padding(0, 4).
				Center().
				Cursor(ui.CursorPointer).
				Label(label).
				OnClick(func() { *active = idx })
			color := p.Primary
			if idx != *active && !tab.Hovered() {
				color = p.Primary.Alpha(0.85)
			}
			tab.Children(func() {
				ui.Text(c, label).FontSize(14).TextColor(color).SingleLine()
			})
			if idx == *active {
				activeRect = tab.Bounds()
			}
		}

		if activeRect.W > 0 && navRect.W > 0 {
			targetLeft := activeRect.X - navRect.X
			targetWidth := activeRect.W
			left := nav.AnimateWith("ind-left", targetLeft, 260*time.Millisecond, ui.EaseOut)
			width := nav.AnimateWith("ind-width", targetWidth, 260*time.Millisecond, ui.EaseOut)
			ui.Box(c).
				Absolute().
				Bottom(0).
				Left(left).
				Size(width, 3).
				Radius(3, 3, 0, 0).
				Background(p.Accent).
				PassThrough()
		}
	})
}

func SettingsContent(c *ui.Context, fn func()) {
	ui.Scroll(c).Grow(1).MinHeight(0).Padding(24).Gap(8).AlignItems(ui.Stretch).Children(fn)
}

func SettingsTitle(c *ui.Context, title string, first bool) {
	top := float32(20)
	if first {
		top = 0
	}
	ui.Row(c).Padding(top, 20, 4, 20).AlignItems(ui.Center).Children(func() {
		ui.Text(c, title).FontSize(16).FontWeight(500).TextColor(Palette(c).Primary)
	})
}

// SettingsCard wraps one or more SettingsItems in a bordered rounded-md card.
func SettingsCard(c *ui.Context, fn func()) ui.Element {
	p := Palette(c)
	return ui.Column(c).
		Radius(6).
		Border(1, p.Border).
		Background(p.Background).
		AlignItems(ui.Stretch).
		Clip().
		Children(fn)
}

// SettingsItem renders a single 72px-min-height settings row with optional icon,
// title + secondary subtitle, and right-aligned control slot.
func SettingsItem(c *ui.Context, title, subtitle string, icon *ui.SVG, subitem bool, right func()) {
	p := Palette(c)
	row := ui.Row(c).
		MinHeight(72).
		Padding(14, 20).
		Gap(16).
		AlignItems(ui.Center)
	if subitem {
		row.BorderColor(p.Border).BorderWidth(1, 0, 0, 0)
	}
	row.Children(func() {
		if icon != nil {
			ui.Icon(c, icon).Size(26, 26).Shrink(0).TextColor(p.Primary)
		} else if subitem {
			ui.Box(c).Size(26, 26).Shrink(0)
		}
		ui.Column(c).Grow(1).MinWidth(0).Gap(3).AlignItems(ui.Stretch).Children(func() {
			ui.Text(c, title).FontSize(14).TextColor(p.Primary)
			if subtitle != "" {
				ui.Text(c, subtitle).FontSize(12).TextColor(p.Secondary)
			}
		})
		if right != nil {
			right()
		}
	})
}
