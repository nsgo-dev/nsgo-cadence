package harmony

import (
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/mobile"

	"github.com/oneo-dev/test-project-07/look"
)

// Shell is HarmonyOS's bottom tab bar, ArkUI's own, under the sections.
// Each section is built when first shown and kept after, so it keeps its
// state as the user moves between them.
func (Look) Shell(cx *core.Scope, s look.Shell) core.Node {
	cx.SetTheme(theme())
	selected := core.NewSignal(cx, 0)
	choose := func(i int) {
		if i != selected.GetUntracked() {
			cx.AnimateLayout(switchTo)
			selected.Set(i)
		}
	}

	var sections []core.Node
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
	}

	items := func() []mobile.TabBarItem {
		out := make([]mobile.TabBarItem, len(s.Destinations))
		for i, d := range s.Destinations {
			out[i] = mobile.TabBarItem{Title: text(d.Title), SVG: iconOf(d.Icon), TestID: "tab-" + d.ID}
		}
		return out
	}
	return core.View{Style: core.Style{FlexGrow: 1},
		StyleFunc: func() core.Style {
			return core.Style{Background: cx.Palette().Background, Color: color(cx, "fontPrimary")}
		},
		Children: append([]core.Node{
			core.View{Style: core.Style{FlexGrow: 1, FlexShrink: core.Shrink(1)}, Children: sections},
			core.Show{When: func() bool { return cx.Env().KeyboardHeight() == 0 }, Then: func(cx *core.Scope) core.Node {
				return mobile.TabBar{TestID: "tab-bar", ItemsFunc: items, Selected: selected.Get, OnChange: choose, LabelFunc: s.Label,
					Style: core.Style{FlexShrink: core.NoShrink}}
			}},
		}, s.Above...)}
}

// content is a page's or a sheet's column, top and bottom points from
// its ends: the window's width less the margins on a phone, and centered
// at a readable width on a wide window.
func content(top, bottom core.Points, children []core.Node) core.Node {
	return core.View{Style: core.Style{Width: core.Pct(100), MaxWidth: core.Pt(maxWidth), AlignSelf: core.AlignCenter, Gap: 24,
		Padding: core.Edges{Top: top, Bottom: bottom, Left: margin, Right: margin}, PaddingEnv: core.EnvEdges{Left: core.EnvSafeArea, Right: core.EnvSafeArea}},
		Children: children}
}

// Page is HarmonyOS's title bar in its full mode over the content: the
// title large at the start, and the page's actions as icon buttons at
// the end of its row. Once the content scrolls under it, the bar takes
// the page's background and the title at its small size.
func (Look) Page(cx *core.Scope, p look.Page) core.Node {
	scrolled := core.NewSignal(cx, false)
	const bar core.Points = 56
	// The large title leaves room for the actions beside it.
	reserve := core.Points(len(p.Actions)) * (control + 8)
	children := []core.Node{
		core.Scroll{Style: core.Style{FlexGrow: 1}, OnScroll: func(e core.ScrollEvent) { scrolled.Set(e.Offset.Y > 24) }, Children: []core.Node{
			core.View{Style: core.Style{PaddingEnv: core.EnvEdges{Top: core.EnvSafeArea}}, Children: []core.Node{
				// The title's row lines up with the bar's.
				core.View{Style: core.Style{Width: core.Pct(100), MaxWidth: core.Pt(maxWidth), MinHeight: core.Pt(bar), AlignSelf: core.AlignCenter, JustifyContent: core.JustifyCenter,
					Margin: core.Edges{Top: 8, Bottom: 12}, Padding: core.Edges{Left: margin, Right: margin + reserve}, PaddingEnv: core.EnvEdges{Left: core.EnvSafeArea}},
					Children: []core.Node{core.Text{ContentFunc: p.Title, Role: core.RoleHeader, MaxLines: 2,
						StyleFunc: textStyle(cx, largeTitle, core.FontWeightBold, "fontPrimary")}}},
				content(0, 24, p.Children),
			}},
		}},
		// The bar stays over the content, which scrolls under it.
		core.View{Style: core.Style{Position: core.Absolute, Top: core.Pt(0), Right: core.Pt(0), Left: core.Pt(0), Transition: sharp},
			StyleFunc: func() core.Style {
				if scrolled.Get() {
					return core.Style{Background: cx.Palette().Background}
				}
				return core.Style{Background: cx.Palette().Background.Faded(0)}
			},
			Children: []core.Node{core.View{Style: core.Style{Height: core.Pt(bar), Direction: core.Row, AlignItems: core.AlignCenter, Gap: 8,
				Padding: core.Edges{Left: margin, Right: margin}, Margin: core.Edges{Top: 8}, MarginEnv: core.EnvEdges{Top: core.EnvSafeArea},
				PaddingEnv: core.EnvEdges{Left: core.EnvSafeArea, Right: core.EnvSafeArea}},
				Children: []core.Node{
					core.Text{ContentFunc: p.Title, MaxLines: 1,
						Style: core.Style{FlexGrow: 1, FlexShrink: core.Shrink(1), Transition: sharp},
						StyleFunc: func() core.Style {
							st := core.Style{FontSize: titleBar, FontWeight: core.FontWeightBold, Color: color(cx, "fontPrimary"), Opacity: core.Alpha(0)}
							if scrolled.Get() {
								st.Opacity = core.Alpha(1)
							}
							return st
						}},
					placed(inBar, core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 8}, p.Actions),
				}}}},
	}
	return core.View{TestID: p.TestID, Style: core.Style{FlexGrow: 1}, Children: children}
}
