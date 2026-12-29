package settings

import (
	"log"
	"os"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/nuthx/bangumi-next/assets"
	"github.com/nuthx/bangumi-next/internal/bangumi"
	"github.com/nuthx/bangumi-next/internal/components"
	"github.com/nuthx/bangumi-next/internal/config"
)

type Page struct {
	Window               *mygo.Window
	config               *config.Settings
	draft                config.Settings
	path, cache, message string
	tab                  int
	logo                 *ui.Bitmap

	manager           *bangumi.ModelManager
	onReload          func()
	models            map[string]*modelState
	modelsAutoChecked bool
	checkingAll       bool
	modelMessage      string
}

func New(cfg *config.Settings, path, cache string, manager *bangumi.ModelManager, onReload func()) *Page {
	logo, err := ui.DecodeBitmap(assets.Icon)
	if err != nil {
		log.Fatal(err)
	}
	p := &Page{
		config:   cfg,
		draft:    *cfg,
		path:     path,
		cache:    cache,
		logo:     logo,
		manager:  manager,
		onReload: onReload,
		models:   make(map[string]*modelState, len(bangumi.ModelSpecs)),
	}
	p.refreshModels()
	return p
}

func (a *Page) report(err error) {
	if err != nil {
		a.message = err.Error()
	}
}

var (
	sample = bangumi.Anime{
		ID:       12345,
		JP:       "虚構推理 Season2",
		CN:       "虚构推理 第二季",
		First:    "虚构推理",
		Date:     "2023-01-08",
		Platform: "TV",
		Episodes: 12,
	}
	themeOptions = []components.SelectOption[mygo.ThemeSource]{
		{Value: mygo.ThemeSystem, Label: "跟随系统"},
		{Value: mygo.ThemeLight, Label: "浅色"},
		{Value: mygo.ThemeDark, Label: "深色"},
	}
)

func (a *Page) save() error {
	if _, err := a.draft.Anime.Name(sample); err != nil {
		return err
	}
	if err := config.Save(a.path, a.draft); err != nil {
		return err
	}
	*a.config = a.draft
	mygo.Theme.SetSource(a.config.General.Theme)
	return nil
}

func (a *Page) View(c *ui.Context) {
	p := components.Palette(c)
	components.PageBlock(c, true).Grow(1).MinHeight(0).Children(func() {
		components.SettingsNav(c, &a.tab, "动画命名", "模型", "通用", "关于")
		components.SettingsContent(c, func() {
			switch a.tab {
			case 0:
				a.viewAnime(c)
			case 1:
				a.viewModels(c)
			case 2:
				a.viewGeneral(c)
			case 3:
				a.viewAbout(c)
			}
		})
		if a.tab == 0 || a.tab == 2 {
			ui.Row(c).
				Padding(14, 24).
				Gap(10).
				Shrink(0).
				AlignItems(ui.Center).
				BorderColor(p.Border).
				BorderWidth(1, 0, 0, 0).
				Children(func() {
					components.Caption(c, a.message).Grow(1)
					components.Button(c, "恢复默认").OnClick(func() {
						a.draft = config.Default
						a.message = "已恢复默认设置，点击保存生效"
					})
					components.PrimaryButton(c, "保存设置").OnClick(func() {
						if err := a.save(); err != nil {
							a.report(err)
							c.AddToast(ui.Toast{Title: err.Error(), Type: "error"})
							return
						}
						a.message = "设置已保存"
						c.AddToast(ui.Toast{Title: "设置已保存", Type: "success"})
					})
				})
		} else if a.tab == 1 {
			a.viewModelsFooter(c)
		}
	})
}

func (a *Page) viewAnime(c *ui.Context) {
	components.SettingsTitle(c, "重命名规则", true)

	components.SettingsCard(c, func() {
		components.SettingsItem(
			c,
			"命名模板",
			"{name_jp} {name_cn} {fs_name_cn} {bangumi_id} {type} {typecode} {episodes} {score} {release} {release_end} {release_week} · 用 / 分隔多级目录",
			components.IconTextT,
			false,
			func() {
				components.Input(c.Key("pattern"), &a.draft.Anime.Pattern, false).Width(340)
			},
		)
	})

	components.SettingsCard(c, func() {
		components.SettingsItem(
			c,
			"日期格式",
			"例如 YYMMDD、YYYY-MM-DD、YYYY年MM月DD日",
			components.IconCalendar,
			false,
			func() {
				components.Input(c.Key("date"), &a.draft.Anime.Date, false).Width(200)
			},
		)
	})

	preview, err := a.draft.Anime.Name(sample)
	if err != nil {
		preview = err.Error()
	}
	components.SettingsCard(c, func() {
		components.SettingsItem(c, "命名预览", preview, components.IconEye, false, nil)
	})
}

func (a *Page) viewGeneral(c *ui.Context) {
	components.SettingsTitle(c, "个性化", true)

	components.SettingsCard(c, func() {
		components.SettingsItem(c, "主题模式", "选择界面的显示风格", components.IconSun, false, func() {
			if components.Select(c.Key("theme"), &a.draft.General.Theme, themeOptions, 192).Changed() {
				if err := a.save(); err != nil {
					a.report(err)
				} else {
					a.message = ""
				}
			}
		})
	})

	components.SettingsTitle(c, "缓存", false)

	components.SettingsCard(c, func() {
		components.SettingsItem(c, "缓存目录", a.cache, components.IconFolder, false, func() {
			components.Button(c, "打开目录").OnClick(func() {
				_ = os.MkdirAll(a.cache, 0755)
				a.report(mygo.Shell.OpenPath(a.cache))
			})
		})
	})
}

func (a *Page) viewAbout(c *ui.Context) {
	p := components.Palette(c)
	ui.Column(c).Padding(32, 0).Gap(10).Center().Children(func() {
		ui.Image(c, a.logo).Size(96, 96).Radius(20)
		ui.Text(c, "BangumiNext").FontSize(22).FontWeight(600).TextColor(p.Primary).Padding(8, 0, 0, 0)
		ui.Text(c, "基于 AniList 和 Bangumi 的动画文件夹重命名工具").FontSize(14).TextColor(p.Secondary)
	})

	links := []struct {
		title, subtitle, button, path string
		icon                          *ui.SVG
	}{
		{"Github", "看看作者今天 Work 了没，顺手来个 Star 吧", "打开", "", components.IconGithub},
		{"反馈", "欢迎反馈软件问题，或提出功能建议", "反馈", "/issues", components.IconChats},
		{"更新记录", "查看 BangumiNext 的更新日志", "查看", "/releases", components.IconFileText},
	}
	for _, l := range links {
		link := l
		components.SettingsCard(c, func() {
			components.SettingsItem(c, link.title, link.subtitle, link.icon, false, func() {
				components.Button(c, link.button).OnClick(func() {
					a.report(mygo.Shell.OpenExternal("https://github.com/nuthx/bangumi-next" + link.path))
				})
			})
		})
	}
}
