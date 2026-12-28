package anime

import (
	"path/filepath"
	"strconv"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/nuthx/bangumi-next/internal/components"
)

var rowTransition = ui.ElementTransition{
	Colors:   true,
	Duration: 120 * time.Millisecond,
}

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
						tableCells(c, strconv.Itoa(i+1), name, title, it.First)
					})
					row.OnClick(func() { a.selectItem(it) })
					row.ContextMenu(func(m *ui.Menu) {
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

func tableCells(c *ui.Context, id, path, name, first string) {
	p := components.Palette(c)
	ui.Row(c).FillWidth().AlignItems(ui.Center).Children(func() {
		ui.Row(c).Width(46).Shrink(0).Padding(0, 12).Justify(ui.Center).Children(func() {
			ui.Text(c, id).FontSize(13).TextColor(p.Secondary).SingleLine()
		})
		for i, s := range []string{path, name, first} {
			ui.Row(c).Basis(0).Grow([]float32{44, 27, 24}[i]).MinWidth(0).Padding(0, 12).Children(func() {
				components.Line(c, s).FontSize(13).TextColor(p.Primary)
			})
		}
	})
}
