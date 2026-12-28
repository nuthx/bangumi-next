package anime

import (
	"fmt"
	"path/filepath"

	"github.com/egoist/mygo/ui"
	"github.com/nuthx/bangumi-next/internal/components"
	"github.com/nuthx/bangumi-next/internal/rename"
)

func (a *Page) preview() error {
	var moves []rename.Move
	for _, it := range a.items {
		if it.ID == 0 || it.status != "" {
			return fmt.Errorf("请先完成分析或移除失败项：%s", filepath.Base(it.path))
		}
		name, err := a.config.Name(it.Anime)
		if err != nil {
			return err
		}
		moves = append(moves, rename.Move{From: it.path, To: filepath.Join(filepath.Dir(it.path), name)})
	}
	if err := rename.Check(moves); err != nil {
		return err
	}
	a.plan = moves
	return nil
}

func (a *Page) apply() {
	n, err := rename.Apply(a.plan)
	a.plan = nil
	a.items = a.items[n:]
	a.selectItem(nil)
	if len(a.items) > 0 {
		a.selectItem(a.items[0])
	}
	a.message = fmt.Sprintf("已重命名 %d 个文件夹", n)
	if err != nil {
		a.message += " · " + err.Error()
	}
}

func (a *Page) actions(c *ui.Context) {
	busy := a.cancel != nil
	empty := len(a.items) == 0
	components.PageBlock(c, true).Padding(16).Shrink(0).Children(func() {
		ui.Row(c).Gap(12).AlignItems(ui.Center).Children(func() {
			if busy {
				ui.Progress(c, float64(a.done)/float64(a.total)).Width(100)
				components.Caption(c, fmt.Sprintf("分析中  %d / %d", a.done, a.total)).Grow(1)
				components.Button(c, "取消分析").OnClick(a.cancel)
				return
			}
			ui.Row(c).Grow(1).Basis(0).MinWidth(0).Gap(8).AlignItems(ui.Center).Children(func() {
				if !empty {
					components.Badge(c, fmt.Sprintf("已添加 %d 个动画", len(a.items)), true, false)
				}
				if a.message != "" {
					components.Caption(c, a.message).Grow(1)
				}
			})
			if !empty {
				components.Button(c.Key("add"), "添加文件夹").OnClick(a.choose)
			}
			components.StyledButton(c.Key("clear"), "清空列表", components.ButtonDefault, empty).Width(104).OnClick(func() {
				a.items = nil
				a.selectItem(nil)
				a.message = ""
			})
			components.StyledButton(c.Key("analyze"), "开始分析", components.ButtonDefault, empty).Width(104).OnClick(func() {
				a.analyze(a.items, 0)
			})
			components.StyledButton(c.Key("rename"), "重命名", components.ButtonPrimary, empty).Width(104).OnClick(func() {
				a.Report(a.preview())
			})
		})
	})
}
