package anime

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"sync"

	"github.com/egoist/mygo/ui"
)

func (a *Page) manual() {
	id, err := strconv.Atoi(strings.TrimSpace(a.input))
	if err != nil || id <= 0 {
		a.message = "请输入有效的 Bangumi ID"
		return
	}
	a.analyze([]*item{a.selected}, id)
}

func (a *Page) analyze(items []*item, id int) {
	if a.cancel != nil || len(items) == 0 {
		return
	}
	if !a.client.AnalysisReady() {
		a.message = "请先在「设置 → 模型」中下载全部模型"
		return
	}
	ctx, cancel := context.WithCancel(context.Background())
	a.cancel = cancel
	a.total, a.done = len(items), 0
	a.message = ""
	for _, it := range items {
		it.status = "等待分析"
	}
	jobs := make(chan *item, len(items))
	for _, it := range items {
		jobs <- it
	}
	close(jobs)
	var workers sync.WaitGroup
	for range min(3, len(items)) {
		workers.Go(func() {
			for it := range jobs {
				if ctx.Err() != nil {
					return
				}
				a.Window.Update(func() { it.status = "正在查询…" })
				result, candidates, data, err := a.client.Lookup(ctx, it.query, it.lang, id, it.cjkQueries...)
				var poster *ui.Bitmap
				if len(data) > 0 {
					poster, _ = ui.DecodeBitmapScaled(data, 600)
				}
				a.Window.Update(func() {
					if ctx.Err() != nil {
						return
					}
					a.done++
					it.status = ""
					if err != nil {
						it.status = err.Error()
						if id == 0 {
							it.candidates = candidates
						}
						return
					}
					it.Anime, it.poster = result, poster
					if id == 0 {
						it.candidates = candidates
					}
					if it == a.selected {
						a.selectItem(it)
					}
				})
			}
		})
	}
	go func() {
		workers.Wait()
		a.Window.Update(func() {
			failed := 0
			for _, it := range items {
				if it.status != "" {
					failed++
				}
			}
			a.message = fmt.Sprintf("分析完成，成功 %d 项，失败 %d 项", a.done-failed, failed)
			if ctx.Err() != nil {
				a.message = "已取消分析"
				for _, it := range items {
					if it.status == "等待分析" || it.status == "正在查询…" {
						it.status = ""
					}
				}
			}
			cancel()
			a.cancel = nil
		})
	}()
}
