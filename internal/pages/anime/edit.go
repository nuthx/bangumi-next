package anime

import (
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/nuthx/bangumi-next/internal/bangumi"
	"github.com/nuthx/bangumi-next/internal/components"
)

var langOptions = []components.SelectOption[bangumi.Lang]{
	{Value: bangumi.LangLatin, Label: "Latin (英文 / 罗马音)"},
	{Value: bangumi.LangChinese, Label: "Chinese (中文)"},
	{Value: bangumi.LangJapanese, Label: "Japanese (日文)"},
}

func (a *Page) openEdit(it *item) {
	a.editing = it
	a.editTitle = it.query
	a.editLang = it.lang
	if a.editLang == "" {
		a.editLang = bangumi.LangLatin
	}
}

func (a *Page) commitEdit() {
	if a.editing == nil {
		return
	}
	it := a.editing
	it.query = strings.TrimSpace(a.editTitle)
	it.lang = a.editLang
	it.prefix = ""
	it.suffix = ""
	it.cjkQueries = nil
	it.status = ""
	it.Anime = bangumi.Anime{}
	it.poster = nil
	it.candidates = nil
	if it == a.selected {
		a.selectItem(it)
	}
	a.editing = nil
}

func (a *Page) editView(c *ui.Context) {
	open := a.editing != nil
	if !open {
		components.Dialog(c, &open, 440, func() {})
		return
	}

	p := components.Palette(c)
	components.Dialog(c, &open, 440, func() {
		components.DialogContent(
			c,
			"修改识别名称",
			"手动输入动画名并选择语言类型，点击「开始分析」时将按新设置检索。",
			func() {
				ui.Column(c).Gap(12).AlignItems(ui.Stretch).Children(func() {
					ui.Column(c).Gap(6).AlignItems(ui.Stretch).Children(func() {
						ui.Text(c, "动画名").FontSize(12).TextColor(p.Secondary)
						if components.Input(c.Key("edit-title"), &a.editTitle, false).Placeholder("输入动画名").Submitted() {
							a.commitEdit()
						}
					})
					ui.Column(c).Gap(6).AlignItems(ui.Stretch).Children(func() {
						ui.Text(c, "语言类型").FontSize(12).TextColor(p.Secondary)
						components.Select(c.Key("edit-lang"), &a.editLang, langOptions, 240)
					})
				})
			},
		)
		components.DialogFooter(c, func() {
			components.Button(c, "取消").OnClick(func() { a.editing = nil })
			components.PrimaryButton(c, "确定").OnClick(a.commitEdit)
		})
	})

	if !open {
		a.editing = nil
	}
}
