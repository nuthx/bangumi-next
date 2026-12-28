package anime

import (
	"fmt"

	"github.com/egoist/mygo/ui"
	"github.com/nuthx/bangumi-next/internal/components"
)

func (a *Page) confirmView(c *ui.Context) {
	open := a.plan != nil
	if !open {
		components.Dialog(c, &open, 560, func() {})
		return
	}

	p := components.Palette(c)
	components.Dialog(c, &open, 560, func() {
		components.DialogContent(
			c,
			fmt.Sprintf("确认重命名 %d 个文件夹", len(a.plan)),
			"请核对完整路径，操作完成后无法自动撤销。",
			func() {
				ui.Scroll(c).MaxHeight(300).Radius(6).Border(1, p.Border).Padding(8).Gap(8).AlignItems(ui.Stretch).Children(func() {
					for i, m := range a.plan {
						if i > 0 {
							ui.Box(c).Height(1).Background(p.Border)
						}
						ui.Column(c).Gap(2).Padding(2, 4).AlignItems(ui.Stretch).Children(func() {
							components.Line(c, m.From).FontSize(12).TextColor(p.Secondary)
							components.Line(c, "→  "+m.To).FontSize(13).FontWeight(500).TextColor(p.Primary)
						})
					}
				})
			},
		)
		components.DialogFooter(c, func() {
			components.Button(c, "返回").OnClick(func() { a.plan = nil })
			components.PrimaryButton(c, "确认重命名").OnClick(a.apply)
		})
	})

	if !open {
		a.plan = nil
	}
}
