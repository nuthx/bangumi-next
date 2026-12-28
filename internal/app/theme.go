package app

import (
	"github.com/egoist/mygo/ui"
	"github.com/nuthx/bangumi-next/internal/components"
)

func applyTheme(c *ui.Context) components.Colors {
	return components.ApplyTheme(c)
}
