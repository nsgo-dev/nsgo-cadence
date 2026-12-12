// Package web draws Cadence in a modern web app look, based on shadcn/ui,
// in the browser. It wraps NSGo's ui components in shadcn/ui's neutral
// theme, and draws what ui has no form of, such as the shell and the
// charts, with shadcn/ui's tokens.
package web

import (
	_ "embed"
	"sync"

	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/icons/lucide"
	"github.com/nsgo-dev/nsgo/ui"

	"github.com/oneo-dev/test-project-07/look"
)

// Look implements look.Look.
type Look struct{}

var _ look.Look = Look{}

//go:embed theme.yaml
var themeFile []byte

var theme = sync.OnceValue(func() *core.Theme {
	t, err := core.ParseTheme(themeFile)
	if err != nil {
		panic(err)
	}
	return t
})

// wideWidth is the narrowest window that shows the sidebar, Tailwind's md.
const wideWidth core.Points = 768

// icons are the symbols of look's icons.
var icons = map[look.Icon]func() *core.SVG{
	look.IconToday:      lucide.CalendarCheck,
	look.IconFocus:      lucide.Timer,
	look.IconStatistics: lucide.ChartColumn,
	look.IconSettings:   lucide.Settings,
	look.IconAdd:        lucide.Plus,
}

// icon draws svg size points wide in the text's color.
func icon(svg func() *core.SVG, class string) core.Node {
	return core.Icon{SVG: svg(), Class: class}
}

// Shell is a sidebar beside the content, which collapses into a bottom
// bar on windows narrower than wideWidth.
func (Look) Shell(cx *core.Scope, s look.Shell) core.Node {
	cx.SetTheme(theme())
	ui.SetAdapt(cx, ui.Adapt{Compact: ui.CompactAuto})
	selected := core.NewSignal(cx, 0)
	wide := func() bool { return cx.Env().Window().Width >= wideWidth }

	var pages []core.Node
	for i, d := range s.Destinations {
		pages = append(pages, core.Show{
			When: func() bool { return selected.Get() == i },
			Then: func(cx *core.Scope) core.Node {
				return core.View{TestID: d.ID, Class: "flex-1", Children: []core.Node{d.Content(cx)}}
			},
		})
	}
	tabs := func(class, itemClass string, item func(d look.Destination) []core.Node) core.Node {
		var items []core.Node
		for i, d := range s.Destinations {
			items = append(items, base.Tab{
				TestID: "tab-" + d.ID, LabelFunc: d.Title, Class: itemClass,
				Selected: func() bool { return selected.Get() == i },
				OnPress:  func(core.PressEvent) { selected.Set(i) },
				Children: item(d),
			})
		}
		return base.Tabs{LabelFunc: s.Label, Class: class, Children: items}
	}
	sidebar := func(*core.Scope) core.Node {
		return core.View{Class: "w-64 shrink-0 gap-2 border-r border-sidebar-border bg-sidebar p-2 text-sidebar-foreground", Children: []core.Node{
			core.View{Class: "h-12 flex-row items-center gap-2 px-2", Children: []core.Node{
				core.View{Class: "size-8 items-center justify-center rounded-lg bg-primary text-primary-foreground", Children: []core.Node{
					icon(lucide.CalendarCheck, "size-4"),
				}},
				core.Text{ContentFunc: s.Title, Class: "text-sm font-semibold"},
			}},
			tabs("gap-1", "h-8 flex-row items-center gap-2 rounded-md px-2 text-sm selected:bg-sidebar-accent selected:font-medium",
				func(d look.Destination) []core.Node {
					return []core.Node{icon(icons[d.Icon], "size-4"), core.Text{ContentFunc: d.Title}}
				}),
		}}
	}
	bottomBar := func(*core.Scope) core.Node {
		return core.View{Class: "border-t border-border bg-background", Style: core.Style{PaddingEnv: core.EnvEdges{Bottom: core.EnvSafeArea}}, Children: []core.Node{
			tabs("h-16 flex-row", "flex-1 items-center justify-center gap-1 text-muted-foreground selected:text-foreground",
				func(d look.Destination) []core.Node {
					return []core.Node{icon(icons[d.Icon], "size-5"), core.Text{ContentFunc: d.Title, Class: "text-xs font-medium"}}
				}),
		}}
	}
	return core.View{Class: "flex-1 flex-row bg-background text-foreground", Children: append([]core.Node{
		core.Show{When: wide, Then: sidebar},
		core.View{Class: "flex-1", Children: []core.Node{
			core.View{Class: "flex-1", Children: pages},
			core.Show{When: func() bool { return !wide() }, Then: bottomBar},
		}},
	}, s.Above...)}
}

// Page is a header of the title and its actions above the content, which
// scrolls in a centered column.
func (Look) Page(cx *core.Scope, p look.Page) core.Node {
	return core.View{TestID: p.TestID, Class: "flex-1", Children: []core.Node{
		core.View{Class: "h-14 shrink-0 flex-row items-center gap-2 border-b border-border px-4 md:px-6", Children: []core.Node{
			core.Text{ContentFunc: p.Title, Role: core.RoleHeader, Class: "flex-1 text-lg font-semibold"},
			core.View{Class: "flex-row items-center gap-2", Children: p.Actions},
		}},
		core.Scroll{Class: "flex-1", Children: []core.Node{
			core.View{Class: "w-full max-w-3xl self-center gap-6 p-4 md:p-6", Children: p.Children},
		}},
	}}
}
