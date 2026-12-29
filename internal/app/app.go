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
		anime:    anime.New(client, &cfg.Anime),
		settings: settings.New(&cfg, path, dir, manager, box.Reload),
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
	mygo.App.WhenReady(func() {
		mygo.Theme.SetSource(a.config.General.Theme)
		win := mygo.NewWindow(mygo.WindowOptions{
			Title:         "BangumiNext",
			Width:         1200,
			Height:        720,
			MinWidth:      1000,
			MinHeight:     640,
			TitleBarStyle: mygo.TitleBarHidden,
			Vibrancy:      windowVibrancy(),
			StateKey:      "main",
			Content:       ui.View(a.view),
		})
		a.anime.Window = win
		a.settings.Window = win
		win.OnFileDrop(func(e *mygo.FileDropEvent) { a.drop(e.Paths); win.Invalidate() })
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}

func windowVibrancy() mygo.Vibrancy {
	switch runtime.GOOS {
	case "darwin":
		return mygo.VibrancyGlass
	case "windows":
		return mygo.VibrancyMica
	default:
		return mygo.VibrancyNone
	}
}
