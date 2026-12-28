package app

import (
	"runtime"

	"github.com/egoist/mygo/ui"
	"github.com/nuthx/bangumi-next/internal/components"
)

func (a *app) view(c *ui.Context) {
	p := applyTheme(c)
	bg := p.BackgroundDark
	if c.Vibrancy() {
		c.Root().Background(ui.Transparent)
		if runtime.GOOS == "darwin" {
			bg = p.BackgroundDark.Alpha(0.8)
		} else {
			bg = ui.Transparent
		}
	}

	ui.Column(c).Fill().Background(bg).AlignItems(ui.Stretch).Children(func() {
		titleBar(c)
		ui.Row(c).Grow(1).MinHeight(0).Padding(0, 8, 0, 8).Gap(8).AlignItems(ui.Stretch).Children(func() {
			a.sidebar(c)
			components.Page(c.Key(a.current)).Children(func() {
				switch a.current {
				case PageAnime:
					a.anime.View(c)
				case PageSettings:
					a.settings.View(c)
				}
			})
		})
	})

	components.ToastViewport(c)
}

func titleBar(c *ui.Context) {
	bar := c.TitleBar()
	h := bar.Height
	switch runtime.GOOS {
	case "darwin":
		if h < 36 {
			h = 36
		}
	case "windows":
		if h < 8 {
			h = 8
		}
	}
	if h > 0 {
		ui.Box(c).FillWidth().Height(h).Shrink(0).DragWindow()
	}
}

func (a *app) drop(paths []string) {
	switch a.current {
	case PageAnime:
		a.anime.Add(paths)
	}
}
