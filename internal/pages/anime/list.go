package anime

import (
	"fmt"
	"path/filepath"
	"strconv"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/nuthx/bangumi-next/internal/bangumi"
	"github.com/nuthx/bangumi-next/internal/components"
)

var (
	rowTransition = ui.ElementTransition{
		Colors:   true,
		Duration: 120 * time.Millisecond,
	}
	titleRevealAnimation = ui.Animation{
		Duration: 420 * time.Millisecond,
		Delay:    420 * time.Millisecond,
		Ease:     ui.EaseInOut,
	}
)

func (a *Page) list(c *ui.Context) {
	p := components.Palette(c)
	components.PageBlock(c, false).Grow(1).Basis(0).MinHeight(0).Children(func() {
		components.DropArea(c, "松手以添加所选内容", a.Add, func() {
			if len(a.items) == 0 {
				components.Empty(c, "将动画文件夹拖入窗口中开始", "选择文件夹", a.choose)
				return
			}
			tableHeader(c)
			ui.Scroll(c).Grow(1).Padding(4).Gap(4).AlignItems(ui.Stretch).Children(func() {
				for i, it := range a.items {
					name := filepath.Base(it.path)
					selected := it == a.selected
					row := ui.Row(c.Key(it.path)).
						Height(32).
						Shrink(0).
						Radius(4).
						Label(name).
						AlignItems(ui.Center).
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
							ui.Box(c).Absolute().Left(0).Top(8).Size(3, 16).Radius(999).Background(p.Accent).PassThrough()
						}
						title := it.CN
						if it.status != "" {
							title = it.status
						}
						tableCells(c, strconv.Itoa(i+1), it, name, title, it.First)
					})
					row.OnClick(func() { a.selectItem(it) })
					row.ContextMenu(func(m *ui.Menu) {
						if a.cancel == nil && m.Item("修改识别名称").Chosen() {
							a.openEdit(it)
							c.Invalidate()
						}
						if a.cancel == nil && len(it.candidates) > 1 {
							m.Submenu("选择搜索结果", func(sub *ui.Menu) {
								for _, cand := range it.candidates {
									label := candidateLabel(cand)
									if cand.ID == it.ID {
										label = "✓ " + label
									}
									if sub.Item(label).Chosen() && cand.ID != it.ID {
										a.analyze([]*item{it}, cand.ID)
									}
								}
							})
						}
						if a.cancel == nil {
							m.Separator()
						}
						if it.ID > 0 && m.Item("在 Bangumi 中查看").Chosen() {
							a.open(it.ID)
						}
						if m.Item("打开此文件夹").Chosen() {
							a.Report(mygo.Shell.OpenPath(it.path))
						}
						if m.Item("打开上级文件夹").Chosen() {
							a.Report(mygo.Shell.OpenPath(filepath.Dir(it.path)))
						}
						if a.cancel == nil && m.Item("删除此动画").Chosen() {
							a.remove(it)
							c.Invalidate()
						}
					})
				}
			})
		})
	})
}

func tableHeader(c *ui.Context) {
	p := components.Palette(c)
	ui.Row(c).
		Height(36).
		Padding(0, 4).
		Shrink(0).
		AlignItems(ui.Stretch).
		BorderColor(p.Border).
		BorderWidth(0, 0, 1, 0).
		Children(func() {
			headerCell(c, "ID", 46, 0, true)
			headerCell(c, "动画文件夹", 0, 44, true)
			headerCell(c, "动画名", 0, 27, true)
			headerCell(c, "首季动画名", 0, 24, false)
		})
}

func headerCell(c *ui.Context, title string, width, grow float32, divider bool) {
	p := components.Palette(c)
	cell := ui.Row(c).Padding(0, 12).AlignItems(ui.Center)
	if width > 0 {
		cell.Width(width).Shrink(0).Justify(ui.Center)
	} else {
		cell.Basis(0).Grow(grow).MinWidth(0)
	}
	if divider {
		cell.BorderColor(p.Border).BorderWidth(0, 1, 0, 0)
	}
	cell.Children(func() {
		ui.Text(c, title).FontSize(13).TextColor(p.Secondary).SingleLine()
	})
}

func tableCells(c *ui.Context, id string, it *item, folder, name, first string) {
	p := components.Palette(c)
	ui.Row(c).FillWidth().AlignItems(ui.Center).Children(func() {
		ui.Row(c).Width(46).Shrink(0).Padding(0, 12).Justify(ui.Center).Children(func() {
			ui.Text(c, id).FontSize(13).TextColor(p.Secondary).SingleLine()
		})
		folderCell(c, it, folder)
		for i, s := range []string{name, first} {
			ui.Row(c).Basis(0).Grow([]float32{27, 24}[i]).MinWidth(0).Padding(0, 12).Children(func() {
				components.Line(c, s).FontSize(13).TextColor(p.Primary)
			})
		}
	})
}

func folderCell(c *ui.Context, it *item, folder string) {
	p := components.Palette(c)
	cell := ui.Row(c).Basis(0).Grow(44).MinWidth(0).Padding(0, 12).AlignItems(ui.Center).Clip()

	if it.query == "" {
		cell.Children(func() {
			components.Line(c, folder).FontSize(13).TextColor(p.Primary)
		})
		return
	}
	if it.prefix == "" && it.suffix == "" {
		cell.Children(func() {
			components.Line(c, it.query).FontSize(13).TextColor(p.Primary)
		})
		return
	}

	if !it.animInit {
		cell.Jump("reveal", 1.0)
		it.animInit = true
	}
	t := cell.AnimateTo("reveal", 0.0, titleRevealAnimation)
	if t <= 0.001 {
		cell.Children(func() {
			components.Line(c, it.query).FontSize(13).TextColor(p.Primary)
		})
		return
	}

	cell.Children(func() {
		if it.prefix != "" {
			pre := ui.Box(c).Shrink(0).Clip().Opacity(t)
			if t < 0.999 && it.prefixW > 0 {
				pre.MaxWidth(it.prefixW * t)
			}
			pre.Children(func() {
				ui.Text(c, it.prefix).FontSize(13).TextColor(p.Secondary).SingleLine()
			})
			if t >= 0.999 {
				if w := pre.Bounds().W; w > 0 {
					it.prefixW = w
				}
			}
		}
		ui.Text(c, it.query).FontSize(13).TextColor(p.Primary).SingleLine().Shrink(0)
		if it.suffix != "" {
			suf := ui.Box(c).Shrink(0).Clip().Opacity(t)
			if t < 0.999 && it.suffixW > 0 {
				suf.MaxWidth(it.suffixW * t)
			}
			suf.Children(func() {
				ui.Text(c, it.suffix).FontSize(13).TextColor(p.Secondary).SingleLine()
			})
			if t >= 0.999 {
				if w := suf.Bounds().W; w > 0 {
					it.suffixW = w
				}
			}
		}
	})
}

func candidateLabel(c bangumi.Candidate) string {
	label := c.Title
	if label == "" {
		label = fmt.Sprintf("Bangumi #%d", c.ID)
	}
	if c.Date != "" && c.Score > 0 && c.Score < 1.0 {
		return fmt.Sprintf("%s (%s · %.0f%%)", label, c.Date, c.Score*100)
	}
	if c.Date != "" {
		return fmt.Sprintf("%s (%s)", label, c.Date)
	}
	if c.Score > 0 && c.Score < 1.0 {
		return fmt.Sprintf("%s (%.0f%%)", label, c.Score*100)
	}
	return label
}
