package components

import (
	"time"

	"github.com/egoist/mygo/ui"
)

// DropArea mirrors subtitle-renamer's DropArea: when files are dragged over it,
// the inner content dims & blurs and an accented dashed/solid drop overlay fades in.
func DropArea(c *ui.Context, title string, onDrop func([]string), children func()) {
	p := Palette(c)
	wrap := ui.Box(c.Key("drop-area")).Grow(1).MinHeight(0).Clip()
	if paths := wrap.DroppedFiles(); len(paths) > 0 && onDrop != nil {
		onDrop(paths)
	}
	dragging := wrap.FileDragOver()
	progress := wrap.Animate("drag", boolFloat(dragging), 150*time.Millisecond)

	wrap.Children(func() {
		content := ui.Column(c).Fill().AlignItems(ui.Stretch)
		if progress > 0.01 {
			content.Opacity(1 - 0.8*progress).Blur(4 * progress)
		}
		content.Children(children)

		if progress > 0.01 {
			ui.Column(c).
				Absolute().Top(0).Left(0).Right(0).Bottom(0).
				ZIndex(20).
				Center().
				Gap(8).
				Radius(8).
				Background(p.Accent.Alpha(0.06)).
				Border(2, p.Accent).
				TextColor(p.Accent).
				Opacity(progress).
				PassThrough().
				Children(func() {
					ui.Icon(c, IconFilePlus).Size(32, 32).TextColor(p.Accent)
					ui.Text(c, title).FontSize(14).TextColor(p.Accent)
				})
		}
	})
}

func boolFloat(b bool) float32 {
	if b {
		return 1
	}
	return 0
}
