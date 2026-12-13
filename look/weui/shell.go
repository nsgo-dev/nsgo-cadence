package weui

import (
	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/core"

	"github.com/oneo-dev/test-project-07/look"
)

// Shell is WeUI's tab bar under the sections, with WeChat's navigation
// bar above them naming the app. Each section is built when first shown
// and kept after, so it keeps its state as the user moves between them.
func (Look) Shell(cx *core.Scope, s look.Shell) core.Node {
	cx.SetTheme(theme())
	cx.Effect(func() {
		if t := text(s.Title); t != "" {
			cx.SetTitle(t)
		}
	})
	selected := core.NewSignal(cx, 0)

	var sections, tabs []core.Node
	for i, d := range s.Destinations {
		seen := false
		sections = append(sections, core.View{TestID: d.ID, Children: []core.Node{core.Show{
			When: func() bool { seen = seen || selected.Get() == i; return seen },
			Then: d.Content,
		}}, StyleFunc: func() core.Style {
			st := core.Style{FlexGrow: 1}
			if selected.Get() != i {
				st.Display = core.DisplayNone
			}
			return st
		}})
		on := func() bool { return selected.Get() == i }
		tabs = append(tabs, base.Tab{TestID: "tab-" + d.ID, LabelFunc: d.Title, Selected: on,
			OnPress: func(core.PressEvent) { selected.Set(i) },
			Style: core.Style{FlexGrow: 1, FlexBasis: core.Pt(0), AlignItems: core.AlignCenter, Gap: 2,
				Padding: core.Edges{Top: 8, Bottom: 8}},
			StyleFunc: func() core.Style {
				if on() {
					return core.Style{Color: color(cx, "brand")}
				}
				return core.Style{Color: color(cx, "fg0")}
			},
			Children: []core.Node{
				core.View{Style: core.Style{Width: core.Pt(28), Height: core.Pt(28), AlignItems: core.AlignCenter, JustifyContent: core.JustifyCenter},
					Children: []core.Node{icon(iconOf(d.Icon), 26, 26)}},
				core.Text{ContentFunc: d.Title, MaxLines: 1, Style: core.Style{FontSize: tabLabel, LineHeightMultiple: 1.4}},
			}})
	}

	bar := base.Tabs{LabelFunc: s.Label, Style: core.Style{Direction: core.Row, FlexShrink: core.NoShrink,
		PaddingEnv: core.EnvEdges{Bottom: core.EnvSafeArea, Left: core.EnvSafeArea, Right: core.EnvSafeArea}},
		StyleFunc: func() core.Style {
			return core.Style{Background: color(cx, "bg1"), Borders: core.Edges{Top: hairline}, BorderColor: color(cx, "fg3")}
		},
		Children: tabs}
	return core.View{Style: core.Style{FlexGrow: 1},
		StyleFunc: func() core.Style {
			return core.Style{Background: color(cx, "bg0"), Color: color(cx, "fg0")}
		},
		Children: append([]core.Node{
			core.View{Style: core.Style{FlexGrow: 1, FlexShrink: core.Shrink(1)}, Children: sections},
			core.Show{When: func() bool { return cx.Env().KeyboardHeight() == 0 }, Then: func(*core.Scope) core.Node { return bar }},
		}, s.Above...)}
}

// content is a column of the page's width on a phone, centered at a
// readable width on a wide window.
func content(style core.Style, children []core.Node) core.Node {
	return core.View{Style: core.Style{Width: core.Pct(100), MaxWidth: core.Pt(maxWidth), AlignSelf: core.AlignCenter,
		PaddingEnv: core.EnvEdges{Left: core.EnvSafeArea, Right: core.EnvSafeArea}}.Merge(style), Children: children}
}

// Page is a WeUI page under WeChat's navigation bar: its title at the
// size of a WeUI form's, with the page's actions as icon buttons at the
// end of its row, over the page's groups of cells, scrolling as a whole.
func (Look) Page(cx *core.Scope, p look.Page) core.Node {
	header := core.View{Style: core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 8, MinHeight: core.Pt(44),
		Padding: core.Edges{Top: 20, Bottom: 4, Left: gap, Right: 8}},
		Children: []core.Node{
			core.Text{ContentFunc: p.Title, Role: core.RoleHeader, MaxLines: 2, Style: core.Style{FlexGrow: 1, FlexShrink: core.Shrink(1), LineHeightMultiple: 1.36},
				StyleFunc: textStyle(cx, title, core.FontWeightMedium, "fg0")},
			placed(inHeader, core.Style{Direction: core.Row, AlignItems: core.AlignCenter}, p.Actions),
		}}
	return core.View{TestID: p.TestID, Style: core.Style{FlexGrow: 1}, Children: []core.Node{
		core.Scroll{Style: core.Style{FlexGrow: 1}, Children: []core.Node{
			content(core.Style{Padding: core.Edges{Bottom: 32}, PaddingEnv: core.EnvEdges{Top: core.EnvSafeArea}},
				append([]core.Node{header}, p.Children...)),
		}},
	}}
}
