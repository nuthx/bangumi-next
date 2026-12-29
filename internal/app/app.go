package app

import (
	"log"
	"os"
	"path/filepath"
	"runtime"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/nuthx/bangumi-next/internal/bangumi"
	"github.com/nuthx/bangumi-next/internal/config"
	"github.com/nuthx/bangumi-next/internal/pages/anime"
	"github.com/nuthx/bangumi-next/internal/pages/settings"
)

type app struct {
	current  PageID
	anime    *anime.Page
	settings *settings.Page
	config   *config.Settings
	states   windowStateStore
}

func newApp(dir string) *app {
	path := filepath.Join(dir, "config.toml")
	cfg, err := config.Load(path)
	modelsDir := filepath.Join(dir, "models")
	box := bangumi.NewStoreBox(modelsDir)
	manager := bangumi.NewModelManager(modelsDir)
	client := bangumi.NewClient(filepath.Join(dir, "posters"), box)
	a := &app{
		config:   &cfg,
		states:   windowStateStore{filepath.Join(dir, "window-state.json"), &cfg.General},
		anime:    anime.New(client, &cfg.Anime),
		settings: settings.New(&cfg, path, manager, box.Reload),
	}
	a.anime.Report(err)
	return a
}

func Run() {
	dir, err := os.UserConfigDir()
	if err != nil {
		log.Fatal(err)
	}
	a := newApp(filepath.Join(dir, "BangumiNext"))
	mygo.App.SetName("BangumiNext")
	mygo.App.SetWindowStateStore(a.states)
	mygo.App.WhenReady(func() {
		mygo.Theme.SetSource(a.config.General.Theme)
		win := mygo.NewWindow(a.windowOptions())
		a.settings.SetVibrancy = func(enabled bool) { win.SetVibrancy(windowVibrancy(enabled)) }
		if runtime.GOOS == "windows" && !a.config.General.WindowVibrancy {
			a.settings.SetVibrancy(false)
		}
		a.anime.Window = win
		a.settings.Window = win
		win.OnFileDrop(func(e *mygo.FileDropEvent) { a.drop(e.Paths); win.Invalidate() })
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}

func (a *app) windowOptions() mygo.WindowOptions {
	// Windows needs a material at creation to support later changes.
	return mygo.WindowOptions{
		Title:         "BangumiNext",
		Width:         1200,
		Height:        720,
		MinWidth:      1000,
		MinHeight:     640,
		TitleBarStyle: mygo.TitleBarHidden,
		Vibrancy:      windowVibrancy(runtime.GOOS == "windows" || a.config.General.WindowVibrancy),
		StateKey:      "main",
		Content:       ui.View(a.view),
	}
}

func windowVibrancy(enabled bool) mygo.Vibrancy {
	if !enabled {
		return mygo.VibrancyNone
	}
	switch runtime.GOOS {
	case "darwin":
		return mygo.VibrancyGlass
	case "windows":
		return mygo.VibrancyMica
	default:
		return mygo.VibrancyNone
	}
}
