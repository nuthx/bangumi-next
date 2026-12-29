package anime

import (
	"os"
	"path/filepath"
	"slices"
	"strconv"

	"github.com/egoist/mygo"
)

func (a *Page) selectItem(it *item) {
	a.selected = it
	a.input = ""
	if it != nil && it.ID > 0 {
		a.input = strconv.Itoa(it.ID)
	}
}

func (a *Page) Add(paths []string) {
	if a.cancel != nil || a.plan != nil {
		return
	}
	a.message = ""
	for _, p := range paths {
		p = filepath.Clean(p)
		info, err := os.Lstat(p)
		if err != nil || !info.IsDir() || p == filepath.Dir(p) {
			a.message = "请选择动画文件夹"
			continue
		}
		if slices.ContainsFunc(a.items, func(it *item) bool { return it.path == p }) {
			continue
		}
		res := a.client.RecognizeFolder(filepath.Base(p))
		it := &item{
			path:       p,
			query:      res.Title,
			prefix:     res.Prefix,
			suffix:     res.Suffix,
			lang:       res.Lang,
			cjkQueries: res.CJKQueries,
		}
		a.items = append(a.items, it)
		if a.selected == nil {
			a.selectItem(it)
		}
	}

}

func (a *Page) remove(it *item) {
	a.items = slices.DeleteFunc(a.items, func(x *item) bool { return x == it })
	if a.selected == it {
		a.selectItem(nil)
		if len(a.items) > 0 {
			a.selectItem(a.items[0])
		}
	}
	a.message = ""
}

func (a *Page) choose() {
	go func() {
		paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{Parent: a.Window, Title: "添加动画文件夹", Directory: true, Multiple: true})
		a.Window.Update(func() {
			if err != nil {
				a.message = err.Error()
				return
			}
			a.Add(paths)
		})
	}()
}
