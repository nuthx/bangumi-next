package app

import (
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/nuthx/bangumi-next/internal/components"
)

type PageID int

const (
	PageAnime PageID = iota
	PageSettings
)

var navTransition = ui.ElementTransition{
	Colors:   true,
	Duration: 150 * time.Millisecond,
}

func (a *app) sidebar(c *ui.Context) {
	ui.Column(c).Width(184).Padding(0, 0, 8, 0).Gap(4).Shrink(0).AlignItems(ui.Stretch).Children(func() {
		a.nav(c, "动画命名", components.IconAnime, components.IconAnimeActive, PageAnime)
		ui.Box(c).Grow(1)
		a.nav(c, "设置", components.IconSettings, components.IconSettingsActive, PageSettings)
	})
}

func (a *app) nav(c *ui.Context, title string, ico, activeIcon *ui.SVG, page PageID) {
	p := components.Palette(c)
	active := a.current == page

	btn := ui.ButtonBase(c.Key(title)).
		Height(36).
		Padding(0, 12).
		Gap(8).
		Radius(6).
		Justify(ui.Start).
		AlignItems(ui.Center).
		Cursor(ui.CursorPointer).
		Label(title).
		Transition(navTransition).
		OnClick(func() { a.current = page })

	if active || btn.Hovered() {
		btn.Background(p.Primary.Alpha(0.1))
	}

	pillTarget := float32(0)
	if active {
		ico = activeIcon
		pillTarget = 16
		if btn.Pressed() {
			pillTarget = 12
		}
	}
	pillH := btn.AnimateTo("pill-h", pillTarget, ui.Snappy)

	btn.Children(func() {
		if pillH > 0.5 {
			ui.Box(c).
				Absolute().
				Left(0).
				Top((36 - pillH) / 2).
				Size(3, pillH).
				Radius(999).
				Background(p.Accent).
				PassThrough()
		}
		ui.Icon(c, ico).Size(20, 20).TextColor(p.Primary)
		ui.Text(c, title).FontSize(14).TextColor(p.Primary).SingleLine()
	})
}
