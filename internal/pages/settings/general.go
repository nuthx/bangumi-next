package settings

import (
	"os"
	"path/filepath"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/nuthx/bangumi-next/internal/components"
	"github.com/nuthx/bangumi-next/internal/config"
)

func (a *Page) saveGeneral(c *ui.Context) {
	cfg := *a.config
	cfg.General = a.draft.General
	if err := a.save(cfg); err != nil {
		a.draft.General = a.config.General
		c.AddToast(ui.Toast{Type: "error", Title: "保存设置失败", Description: err.Error()})
	}
}

func (a *Page) viewGeneral(c *ui.Context) {
	g := &a.draft.General
	components.SettingsTitle(c, "个性化", true)
	components.SettingsCard(c, func() {
		components.SettingsItem(c, "主题模式", "选择界面的显示风格", components.IconSun, false, func() {
			if components.Select(c.Key("theme"), &g.Theme, themeOptions, 192).Changed() {
				a.saveGeneral(c)
			}
		})
	})
	components.SettingsTitle(c, "窗口", false)
	components.SettingsCard(c, func() {
		components.SettingsItem(c, "启用窗口材质", "立即切换系统支持的窗口效果", components.IconEye, false, func() {
			if components.Switch(c.Key("vibrancy"), &g.WindowVibrancy).Label("窗口材质开关").Changed() {
				a.saveGeneral(c)
			}
		})
	})
	components.SettingsCard(c, func() {
		components.SettingsItem(c, "记住窗口尺寸", "关闭时保存窗口大小和位置，下次启动时恢复", components.IconSettings, false, func() {
			if components.Switch(c.Key("remember"), &g.RememberWindow).Label("记住窗口尺寸开关").Changed() {
				a.saveGeneral(c)
			}
		})
	})
}

func (a *Page) openConfig() error {
	if _, err := os.Stat(a.path); os.IsNotExist(err) {
		if err := config.Save(a.path, *a.config); err != nil {
			return err
		}
	} else if err != nil {
		return err
	}
	return mygo.Shell.OpenPath(filepath.Dir(a.path))
}

func (a *Page) resetConfig() error {
	if err := a.save(config.Default); err != nil {
		return err
	}
	a.draft = config.Default
	a.message = ""
	return nil
}

func (a *Page) viewDeveloper(c *ui.Context) {
	components.SettingsTitle(c, "配置管理", true)
	components.SettingsCard(c, func() {
		components.SettingsItem(c, "浏览配置文件", a.path, components.IconFolder, false, func() {
			components.Button(c, "打开").OnClick(func() {
				if err := a.openConfig(); err != nil {
					c.AddToast(ui.Toast{Type: "error", Title: "打开配置目录失败", Description: err.Error()})
				}
			})
		})
	})
	components.SettingsCard(c, func() {
		components.SettingsItem(c, "重置配置文件", "立即恢复所有默认设置，保留模型和海报缓存", components.IconSettings, false, func() {
			components.Button(c, "重置").OnClick(func() {
				if err := a.resetConfig(); err != nil {
					c.AddToast(ui.Toast{Type: "error", Title: "重置配置失败", Description: err.Error()})
					return
				}
				c.AddToast(ui.Toast{Type: "success", Title: "配置已重置"})
			})
		})
	})
	components.SettingsTitle(c, "软件测试", false)
	components.SettingsCard(c, func() {
		components.SettingsItem(c, "发送通知", "测试应用内通知效果", components.IconChats, false, func() {
			ui.Row(c).Gap(8).Children(func() {
				components.Button(c, "成功").OnClick(func() { c.AddToast(ui.Toast{Type: "success", Title: "操作成功"}) })
				components.Button(c, "警告").OnClick(func() { c.AddToast(ui.Toast{Type: "warning", Title: "这是一条警告通知"}) })
				components.Button(c, "错误").OnClick(func() {
					c.AddToast(ui.Toast{Type: "error", Title: "操作失败", Description: "这是一条用于测试的错误通知。"})
				})
				components.Button(c, "加载").OnClick(func() {
					c.AddToast(ui.Toast{ID: "test-loading", Type: "loading", Title: "加载中…", Timeout: 1500 * time.Millisecond, OnClose: func() { c.AddToast(ui.Toast{Type: "success", Title: "加载完成"}) }})
				})
			})
		})
	})
}
