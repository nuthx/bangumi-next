package anime

import (
	"fmt"
	"path/filepath"

	"github.com/egoist/mygo/ui"
	"github.com/nuthx/bangumi-next/internal/bangumi"
	"github.com/nuthx/bangumi-next/internal/components"
	"github.com/nuthx/bangumi-next/internal/rename"
)

func (a *Page) details(c *ui.Context) {
	p := components.Palette(c)
	it := a.selected
	busy := a.cancel != nil
	poster := a.empty
	title, subtitle := "暂无动画", "选中动画查看详情"
	platform, date, score, path, target := "—", "—", "—", "—", "—"
	var links []bangumi.Related
	if it != nil {
		path = filepath.Base(it.path)
		if it.poster != nil {
			poster = it.poster
		}
		if it.ID > 0 {
			title, subtitle = it.CN, it.JP
			platform, date, score = it.Platform, it.Date, fmt.Sprintf("%.1f", it.Score)
			targetName, err := a.config.Name(it.Anime)
			target = targetName
			if err != nil {
				target = err.Error()
			}
			links = it.Related
		} else {
			if it.query != "" {
				title = it.query
				subtitle = fmt.Sprintf("语言：%s · 点击开始分析，或输入 Bangumi ID 手动识别", langLabel(it.lang))
			} else {
				title = path
				subtitle = "开始分析，或输入 Bangumi ID 手动识别"
			}
		}
		if it.status != "" {
			subtitle = it.status
		}
	}

	components.PageGroup(c).Height(224).Children(func() {
		components.PageBlock(c, false).Grow(1).Basis(0).MinWidth(0).Padding(16).Children(func() {
			ui.Row(c).Grow(1).Gap(16).AlignItems(ui.Stretch).Children(func() {
				ui.Image(c, poster).Size(136, 190).Shrink(0).Radius(6).Fit(ui.Cover).Border(1, p.Border)
				ui.Column(c).Grow(1).MinWidth(0).Gap(10).AlignItems(ui.Stretch).Justify(ui.Center).Children(func() {
					ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
						ui.Column(c).Grow(1).Basis(0).MinWidth(0).Gap(3).Children(func() {
							components.Line(c, title).FontSize(16).FontWeight(600).TextColor(p.Primary)
							components.Caption(c, subtitle)
						})
						disabled := it == nil || busy
						if components.Input(c.Key("id"), &a.input, disabled).Placeholder("Bangumi ID").Width(116).Submitted() {
							a.manual()
						}
						components.StyledButton(c, "更正", components.ButtonDefault, disabled).OnClick(a.manual)
					})
					ui.Box(c).Height(1).Background(p.Border)
					ui.Row(c).Gap(20).AlignItems(ui.Center).Children(func() {
						metaPair(c, "类型", platform)
						metaPair(c, "放送日期", date)
						metaPair(c, "当前评分", score)
					})
					metaLine(c, "文件名", path, false)
					metaLine(c, "重命名结果", target, true)
				})
			})
		})

		components.PageBlock(c, false).Width(292).Shrink(0).Children(func() {
			ui.Row(c).
				Height(36).
				Padding(0, 12).
				Shrink(0).
				AlignItems(ui.Center).
				BorderColor(p.Border).
				BorderWidth(0, 0, 1, 0).
				Children(func() {
					ui.Text(c, "关联动画").FontSize(13).TextColor(p.Secondary).Grow(1)
					if len(links) > 0 {
						ui.Textf(c, "%d 项", len(links)).FontSize(12).TextColor(p.Secondary)
					}
				})
			if len(links) == 0 {
				ui.Column(c).Grow(1).Center().Children(func() {
					ui.Text(c, "暂无搜索结果").FontSize(13).TextColor(p.Secondary)
				})
				return
			}
			ui.Scroll(c).Grow(1).Padding(4).Gap(4).AlignItems(ui.Stretch).Children(func() {
				for i, r := range links {
					selected := it.ID == r.ID
					row := ui.Row(c.Key(r.ID)).
						Height(30).
						Padding(0, 10).
						AlignItems(ui.Center).
						Radius(4).
						Cursor(ui.CursorPointer).
						Transition(rowTransition)
					if selected {
						row.Background(p.SelectedRow)
					} else if row.Hovered() {
						row.Background(p.Muted.Alpha(0.4))
					} else if i%2 == 0 {
						row.Background(p.Muted.Alpha(0.2))
					}
					row.Children(func() {
						if selected {
							ui.Box(c).Absolute().Left(0).Top(8).Size(3, 14).Radius(999).Background(p.Accent).PassThrough()
						}
						components.Line(c, "["+rename.Date(r.Date, "YY-MM-DD")+"]  "+r.NameCN).FontSize(13).TextColor(p.Primary)
					})
					row.ContextMenu(func(m *ui.Menu) {
						if !busy && m.Item("更正为这个动画").Chosen() {
							a.analyze([]*item{it}, r.ID)
						}
						if m.Item("在 Bangumi 中查看").Chosen() {
							a.open(r.ID)
						}
					})
				}
			})
		})
	})
}

func metaPair(c *ui.Context, label, value string) {
	p := components.Palette(c)
	ui.Row(c).Gap(6).AlignItems(ui.Center).Children(func() {
		ui.Text(c, label).FontSize(12).TextColor(p.Secondary).SingleLine()
		ui.Text(c, value).FontSize(13).TextColor(p.Primary).SingleLine()
	})
}

func metaLine(c *ui.Context, label, value string, emphasize bool) {
	p := components.Palette(c)
	ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
		ui.Text(c, label).FontSize(12).TextColor(p.Secondary).Shrink(0).SingleLine()
		val := components.Line(c, value).FontSize(13).Grow(1)
		if emphasize {
			val.TextColor(p.Primary).FontWeight(500)
		} else {
			val.TextColor(p.Secondary)
		}
	})
}
