package material

import (
	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/mobile"

	"github.com/oneo-dev/test-project-07/look"
)

// railWidth is the navigation rail's.
const railWidth core.Points = 96

// Shell is Android's own navigation bar, Material 3's, under the sections
// on a compact window, and a navigation rail beside them from the medium
// window class up. Each section is built when first shown and kept after,
// so it keeps its state as the user moves between sections and the window
// between forms. It shows the device's dynamic colors where it has them,
// following a new wallpaper in place.
func (Look) Shell(cx *core.Scope, s look.Shell) core.Node {
	// The theme is set before what it colors is built, then set again as
	// the device's colors change.
	cx.SetTheme(themeIn(cx.Env().DynamicColors()))
	cx.Effect(func() { cx.SetTheme(themeIn(cx.Env().DynamicColors())) })
	selected := core.NewSignal(cx, 0)
	choose := func(i int) {
		if i != selected.GetUntracked() {
			cx.AnimateLayout(fadeThrough)
			selected.Set(i)
		}
	}
	rail := func() bool { return isWide(cx) }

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

	bar := func(cx *core.Scope) core.Node {
		items := func() []mobile.TabBarItem {
			out := make([]mobile.TabBarItem, len(s.Destinations))
			for i, d := range s.Destinations {
				out[i] = mobile.TabBarItem{Title: text(d.Title), SVG: iconOf(d.Icon), TestID: "tab-" + d.ID}
			}
			return out
		}
		return mobile.TabBar{TestID: "tab-bar", ItemsFunc: items, Selected: selected.Get, OnChange: choose, LabelFunc: s.Label,
			Style: core.Style{FlexShrink: core.NoShrink}}
	}

	return core.View{Style: core.Style{FlexGrow: 1},
		StyleFunc: func() core.Style { return core.Style{Background: cx.Palette().Background, Color: cx.Palette().Text} },
		Children: append([]core.Node{
			core.View{Style: core.Style{FlexGrow: 1, FlexShrink: core.Shrink(1), Direction: core.Row}, Children: []core.Node{
				core.Show{When: rail, Then: func(cx *core.Scope) core.Node { return navigationRail(cx, s, selected, choose) }},
				core.View{Style: core.Style{FlexGrow: 1, FlexShrink: core.Shrink(1)}, Children: sections},
			}},
			core.Show{When: func() bool { return !rail() && cx.Env().KeyboardHeight() == 0 }, Then: bar},
		}, s.Above...)}
}

// navigationRail is Material 3 Expressive's collapsed navigation rail:
// each section's symbol in a pill indicator, which grows out from its
// middle as the section is chosen, over its label.
func navigationRail(cx *core.Scope, s look.Shell, selected *core.Signal[int], choose func(int)) core.Node {
	var items []core.Node
	for i, d := range s.Destinations {
		on := func() bool { return selected.Get() == i }
		pill := core.View{PointerEvents: core.PointerEventsNone,
			Style: core.Style{Position: core.Absolute, Top: core.Pt(0), Right: core.Pt(0), Bottom: core.Pt(0), Left: core.Pt(0), CornerRadius: 16, Transition: emphasized},
			StyleFunc: func() core.Style {
				st := core.Style{Background: color(cx, "secondaryContainer")}
				if on() {
					st.Opacity, st.Transform = core.Alpha(1), core.Transform{ScaleX: 1}
				} else {
					st.Opacity, st.Transform = core.Alpha(0), core.Transform{ScaleX: 0.4}
				}
				return st
			}}
		items = append(items, base.Tab{TestID: "tab-" + d.ID, LabelFunc: d.Title, Selected: on,
			OnPress: func(core.PressEvent) { choose(i) },
			Style:   core.Style{Width: core.Pt(railWidth), AlignItems: core.AlignCenter, Gap: 4, Padding: core.Edges{Top: 6, Bottom: 6}},
			Children: []core.Node{
				core.View{Style: core.Style{Width: core.Pt(56), Height: core.Pt(32), AlignItems: core.AlignCenter, JustifyContent: core.JustifyCenter},
					StyleFunc: func() core.Style {
						if on() {
							return core.Style{Color: color(cx, "onSecondaryContainer")}
						}
						return core.Style{Color: color(cx, "onSurfaceVariant"), Pressed: &core.Style{Opacity: core.Alpha(0.7)}}
					},
					Children: []core.Node{pill, icon(iconOf(d.Icon), 24)}},
				core.Text{ContentFunc: d.Title, MaxLines: 1, StyleFunc: func() core.Style {
					if on() {
						return core.Style{FontSize: labelMedium, FontWeight: core.FontWeightSemibold, Color: color(cx, "secondary")}
					}
					return core.Style{FontSize: labelMedium, FontWeight: core.FontWeightMedium, Color: color(cx, "onSurfaceVariant")}
				}},
			}})
	}
	return core.View{Style: core.Style{Width: core.Pt(railWidth), MinWidth: core.Pt(railWidth), FlexShrink: core.NoShrink, AlignItems: core.AlignCenter,
		Padding: core.Edges{Top: 44}, PaddingEnv: core.EnvEdges{Top: core.EnvSafeArea, Left: core.EnvSafeArea, Bottom: core.EnvSafeArea}},
		Children: []core.Node{base.Tabs{LabelFunc: s.Label, Style: core.Style{Gap: 4}, Children: items}}}
}

// fabOf is a page's action that floats as its button, a primary one with
// a symbol, and the others.
func fabOf(actions []core.Node) (fab core.Node, others []core.Node) {
	for _, a := range actions {
		if b, ok := a.(look.Button); ok && fab == nil && b.Kind == look.ButtonPrimary && b.Icon != look.IconNone {
			fab = a
			continue
		}
		others = append(others, a)
	}
	return fab, others
}

// Page is Material 3 Expressive's large flexible top app bar over the
// content: the title large under a bar of the page's actions as icon
// buttons, which takes the title small and a container's color once the
// content scrolls under it. The page's primary action with a symbol is
// its extended floating action button, at the bottom's end.
func (Look) Page(cx *core.Scope, p look.Page) core.Node {
	scrolled := core.NewSignal(cx, false)
	fab, others := fabOf(p.Actions)
	const bar core.Points = 64
	side := func() core.Points {
		if isWide(cx) {
			return 24
		}
		return margin
	}
	content := core.View{Style: core.Style{Width: core.Pct(100), MaxWidth: core.Pt(840), AlignSelf: core.AlignCenter, Gap: 24,
		PaddingEnv: core.EnvEdges{Left: core.EnvSafeArea, Right: core.EnvSafeArea}},
		StyleFunc: func() core.Style {
			bottom := core.Points(24)
			if fab != nil {
				// Clear of the floating button.
				bottom = 104
			}
			return core.Style{Padding: core.Edges{Left: side(), Right: side(), Bottom: bottom}}
		},
		Children: p.Children}
	children := []core.Node{
		core.Scroll{Style: core.Style{FlexGrow: 1}, OnScroll: func(e core.ScrollEvent) { scrolled.Set(e.Offset.Y > 48) }, Children: []core.Node{
			core.View{Style: core.Style{Padding: core.Edges{Top: bar}, PaddingEnv: core.EnvEdges{Top: core.EnvSafeArea}}, Children: []core.Node{
				core.Text{ContentFunc: p.Title, Role: core.RoleHeader, MaxLines: 2,
					Style: core.Style{Width: core.Pct(100), MaxWidth: core.Pt(840), AlignSelf: core.AlignCenter, PaddingEnv: core.EnvEdges{Left: core.EnvSafeArea}},
					StyleFunc: func() core.Style {
						return core.Style{FontSize: displaySmall, Color: color(cx, "onSurface"), Padding: core.Edges{Top: 16, Bottom: 28, Left: side(), Right: side()}}
					}},
				content,
			}},
		}},
		// The bar stays over the content, which scrolls under it.
		core.View{Style: core.Style{Position: core.Absolute, Top: core.Pt(0), Right: core.Pt(0), Left: core.Pt(0), Transition: effects},
			StyleFunc: func() core.Style {
				if scrolled.Get() {
					return core.Style{Background: color(cx, "surfaceContainer")}
				}
				return core.Style{Background: cx.Palette().Background}
			},
			Children: []core.Node{core.View{Style: core.Style{Height: core.Pt(bar), Direction: core.Row, AlignItems: core.AlignCenter, Gap: 4,
				Padding: core.Edges{Left: margin, Right: 4}, MarginEnv: core.EnvEdges{Top: core.EnvSafeArea},
				PaddingEnv: core.EnvEdges{Left: core.EnvSafeArea, Right: core.EnvSafeArea}},
				Children: []core.Node{
					core.Text{ContentFunc: p.Title, MaxLines: 1,
						Style: core.Style{FlexGrow: 1, FlexShrink: core.Shrink(1), Transition: effects},
						StyleFunc: func() core.Style {
							st := core.Style{FontSize: titleLarge, Color: color(cx, "onSurface"), Opacity: core.Alpha(0)}
							if scrolled.Get() {
								st.Opacity = core.Alpha(1)
							}
							return st
						}},
					placed(inBar, core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 0}, others),
				}}}},
	}
	if fab != nil {
		children = append(children, placed(asFAB, core.Style{Position: core.Absolute, Right: core.Pt(16), Bottom: core.Pt(16),
			PaddingEnv: core.EnvEdges{Right: core.EnvSafeArea}}, []core.Node{fab}))
	}
	return core.View{TestID: p.TestID, Style: core.Style{FlexGrow: 1}, Children: children}
}
