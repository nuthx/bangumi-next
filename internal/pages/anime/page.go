package anime

import (
	"context"
	"fmt"
	"log"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/nuthx/bangumi-next/assets"
	"github.com/nuthx/bangumi-next/internal/bangumi"
	"github.com/nuthx/bangumi-next/internal/rename"
)

type item struct {
	path, status string
	query        string
	prefix       string
	suffix       string
	lang         bangumi.Lang
	cjkQueries   []string
	candidates   []bangumi.Candidate
	animInit     bool
	prefixW      float32
	suffixW      float32
	bangumi.Anime
	poster *ui.Bitmap
}

type Page struct {
	Window         *mygo.Window
	client         bangumi.Client
	config         *rename.Format
	empty          *ui.Bitmap
	items          []*item
	selected       *item
	input, message string

	editing   *item
	editTitle string
	editLang  bangumi.Lang

	cancel      context.CancelFunc
	total, done int
	plan        []rename.Move
}

func New(client bangumi.Client, format *rename.Format) *Page {
	empty, err := ui.DecodeBitmap(assets.EmptyPoster)
	if err != nil {
		log.Fatal(err)
	}
	return &Page{client: client, config: format, empty: empty}
}

func (a *Page) View(c *ui.Context) {
	a.list(c)
	a.details(c)
	a.actions(c)
	a.confirmView(c)
	a.editView(c)
}

func (a *Page) Report(err error) {
	if err != nil {
		a.message = err.Error()
	}
}

func (a *Page) open(id int) {
	a.Report(mygo.Shell.OpenExternal(fmt.Sprintf("https://bgm.tv/subject/%d", id)))
}

func langLabel(l bangumi.Lang) string {
	switch l {
	case bangumi.LangChinese:
		return "Chinese"
	case bangumi.LangJapanese:
		return "Japanese"
	default:
		return "Latin"
	}
}
