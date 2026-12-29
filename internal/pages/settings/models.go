package settings

import (
	"context"
	"fmt"
	"os"
	"sync"

	"github.com/egoist/mygo/ui"
	"github.com/nuthx/bangumi-next/internal/bangumi"
	"github.com/nuthx/bangumi-next/internal/components"
)

type modelState struct {
	installed   bool
	hasUpdate   bool
	checking    bool
	downloading bool
	progress    float64
	stage       string
	errMsg      string
	remoteDate  string
	record      bangumi.ModelRecord
	cancel      context.CancelFunc
}

func (a *Page) refreshModels() {
	if a.manager == nil {
		return
	}
	manifest := a.manager.LoadManifest()
	for _, spec := range bangumi.ModelSpecs {
		st, ok := a.models[spec.ID]
		if !ok {
			st = &modelState{}
			a.models[spec.ID] = st
		}
		st.installed = a.manager.IsInstalled(spec)
		st.record = manifest[spec.ID]
		if st.installed && st.record.UpdatedAt.IsZero() {
			if info, err := os.Stat(a.manager.FilePath(spec)); err == nil {
				st.record.Size = info.Size()
				st.record.UpdatedAt = info.ModTime()
			}
		}
	}
}

func (a *Page) uiUpdate(fn func()) {
	if a.Window != nil {
		a.Window.Update(fn)
		return
	}
	fn()
}

func (a *Page) checkAllUpdates() {
	if a.manager == nil || a.checkingAll {
		return
	}
	a.checkingAll = true
	a.modelMessage = "正在检查更新…"
	for _, spec := range bangumi.ModelSpecs {
		st := a.models[spec.ID]
		st.checking = true
		st.errMsg = ""
	}

	go func() {
		var wg sync.WaitGroup
		var mu sync.Mutex
		updatable := 0
		failed := 0

		for _, s := range bangumi.ModelSpecs {
			spec := s
			wg.Go(func() {
				hasUpdate, _, remoteDate, err := a.manager.CheckUpdate(context.Background(), spec)
				mu.Lock()
				if err != nil {
					failed++
				} else if hasUpdate {
					updatable++
				}
				mu.Unlock()

				a.uiUpdate(func() {
					st := a.models[spec.ID]
					st.checking = false
					if err != nil {
						st.errMsg = "检查失败：" + err.Error()
						return
					}
					st.hasUpdate = hasUpdate
					st.remoteDate = remoteDate
					st.errMsg = ""
				})
			})
		}
		wg.Wait()
		a.uiUpdate(func() {
			a.checkingAll = false
			switch {
			case failed > 0:
				a.modelMessage = fmt.Sprintf("检查完成，%d 项可更新，%d 项检查失败", updatable, failed)
			case updatable > 0:
				a.modelMessage = fmt.Sprintf("发现 %d 项可下载或更新", updatable)
			default:
				a.modelMessage = "全部在线数据已是最新"
			}
		})
	}()
}

func (a *Page) downloadModel(spec bangumi.ModelSpec) {
	if a.manager == nil {
		return
	}
	st := a.models[spec.ID]
	if st.downloading {
		return
	}
	ctx, cancel := context.WithCancel(context.Background())
	st.downloading = true
	st.cancel = cancel
	st.progress = 0
	st.stage = "正在连接…"
	st.errMsg = ""

	go func() {
		err := a.manager.Download(ctx, spec, func(downloaded, total int64, stage string) {
			a.uiUpdate(func() {
				if total > 0 {
					st.progress = float64(downloaded) / float64(total)
					st.stage = fmt.Sprintf("%s · %s / %s", stage, formatBytes(downloaded), formatBytes(total))
				} else if downloaded > 0 {
					st.progress = 0.5
					st.stage = fmt.Sprintf("%s · %s", stage, formatBytes(downloaded))
				} else {
					st.progress = 0
					st.stage = stage
				}
			})
		})
		if err == nil && a.onReload != nil {
			a.uiUpdate(func() { st.stage = "正在加载数据…" })
			a.onReload()
		}
		a.uiUpdate(func() {
			st.downloading = false
			st.cancel = nil
			st.stage = ""
			if err != nil {
				if ctx.Err() != nil {
					st.errMsg = "已取消下载"
				} else {
					st.errMsg = "下载失败：" + err.Error()
				}
				return
			}
			st.hasUpdate = false
			st.errMsg = ""
			a.refreshModels()
			a.modelMessage = spec.Name + " 已更新并加载"
		})
	}()
}

func (a *Page) deleteModel(spec bangumi.ModelSpec) {
	if a.manager == nil {
		return
	}
	st := a.models[spec.ID]
	if st.downloading {
		return
	}
	if err := a.manager.Delete(spec); err != nil {
		st.errMsg = "删除失败：" + err.Error()
		return
	}
	st.hasUpdate = false
	st.errMsg = ""
	a.refreshModels()
	a.modelMessage = spec.Name + " 已删除"
	if a.onReload != nil {
		go a.onReload()
	}
}

func (a *Page) downloadMissingOrUpdates() {
	for _, spec := range bangumi.ModelSpecs {
		st := a.models[spec.ID]
		if !st.downloading && (!st.installed || st.hasUpdate) {
			a.downloadModel(spec)
		}
	}
}

func (a *Page) viewModels(c *ui.Context) {
	if !a.modelsAutoChecked && a.Window != nil {
		a.modelsAutoChecked = true
		a.checkAllUpdates()
	}
	components.SettingsTitle(c, "在线数据与模型", true)

	for _, s := range bangumi.ModelSpecs {
		spec := s
		st := a.models[spec.ID]
		subtitle := modelSubtitle(spec, st)
		components.SettingsCard(c, func() {
			components.SettingsItem(c, spec.Name, subtitle, components.IconFileText, false, func() {
				ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
					switch {
					case st.downloading:
						components.Button(c.Key("cancel-"+spec.ID), "取消").OnClick(func() {
							if st.cancel != nil {
								st.cancel()
							}
						})
					case !st.installed:
						components.PrimaryButton(c.Key("dl-"+spec.ID), "下载").OnClick(func() {
							a.downloadModel(spec)
						})
					case st.hasUpdate:
						components.PrimaryButton(c.Key("upd-"+spec.ID), "更新").OnClick(func() {
							a.downloadModel(spec)
						})
						components.Button(c.Key("del-"+spec.ID), "删除").OnClick(func() {
							a.deleteModel(spec)
						})
					default:
						components.Button(c.Key("redl-"+spec.ID), "重新下载").OnClick(func() {
							a.downloadModel(spec)
						})
						components.Button(c.Key("del-"+spec.ID), "删除").OnClick(func() {
							a.deleteModel(spec)
						})
					}
				})
			})
		})
	}
}

func (a *Page) viewModelsFooter(c *ui.Context) {
	p := components.Palette(c)
	needBatch := false
	for _, spec := range bangumi.ModelSpecs {
		st := a.models[spec.ID]
		if !st.installed || st.hasUpdate {
			needBatch = true
			break
		}
	}

	ui.Row(c).
		Padding(14, 24).
		Gap(10).
		Shrink(0).
		AlignItems(ui.Center).
		BorderColor(p.Border).
		BorderWidth(1, 0, 0, 0).
		Children(func() {
			components.Caption(c, a.modelMessage).Grow(1)
			components.StyledButton(c.Key("check-updates"), "检查更新", components.ButtonDefault, a.checkingAll).
				OnClick(a.checkAllUpdates)
			if needBatch {
				components.PrimaryButton(c.Key("download-all"), "全部下载").
					OnClick(a.downloadMissingOrUpdates)
			}
		})
}

func modelSubtitle(spec bangumi.ModelSpec, st *modelState) string {
	if st.downloading && st.stage != "" {
		return st.stage
	}
	if st.errMsg != "" {
		return st.errMsg
	}
	if st.checking {
		return "正在检查更新…"
	}
	if !st.installed {
		return "未下载"
	}

	verDate := st.record.VersionDate
	if verDate == "" && !st.record.UpdatedAt.IsZero() {
		verDate = st.record.UpdatedAt.Format("2006-01-02")
	}
	base := fmt.Sprintf("%.2f MB · 版本 %s", float64(st.record.Size)/(1024*1024), verDate)
	if st.hasUpdate && st.remoteDate != "" {
		return base + " · 新版本 " + st.remoteDate
	}
	return base
}

func formatBytes(n int64) string {
	const (
		kb = 1024
		mb = 1024 * kb
	)
	switch {
	case n >= mb:
		return fmt.Sprintf("%.1f MB", float64(n)/float64(mb))
	case n >= kb:
		return fmt.Sprintf("%.1f KB", float64(n)/float64(kb))
	default:
		return fmt.Sprintf("%d B", n)
	}
}
