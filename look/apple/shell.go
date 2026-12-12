package apple

import (
	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/mobile"

	"github.com/oneo-dev/test-project-07/look"
)

// sidebarWidth is the narrowest iPad window that shows the sidebar
// rather than the tab bar, near where iPadOS gives a window the regular
// width.
const sidebarWidth core.Points = 700

// barInset is how much of a page's bottom the floating tab bar covers.
var barInset = core.NewKey[func() core.Points]("cadence/apple/bar", func() core.Points { return 0 })

// Shell is UIKit's own tab bar, in Liquid Glass, floating over the
// sections on an iPhone and on a narrow iPad window, a sidebar of Liquid
// Glass beside them on a wider iPad window and on a Mac, and a vertical
// page list on a watch. Each section is built when first shown and kept
// after, so it keeps its state as the user moves between sections and the
// window between forms.
func (Look) Shell(cx *core.Scope, s look.Shell) core.Node {
	if isWatch(cx) {
		return watchShell(cx, s)
	}
	if isMac(cx) {
		cx.SetTheme(themes.mac())
	} else {
		cx.SetTheme(themes.ios())
	}
	env := cx.Env()
	selected := core.NewSignal(cx, 0)
	tabs := func() bool {
		if env.OS() != core.OSIOS || isMac(cx) {
			return false
		}
		switch env.Idiom() {
		case core.IdiomPhone:
			return true
		case core.IdiomTablet:
			return env.Window().Width < sidebarWidth
		}
		return false
	}

	height := core.NewSignal(cx, core.Points(0))
	barInset.Provide(cx, func() core.Points {
		if !tabs() || env.KeyboardHeight() > 0 {
			return 0
		}
		return height.Get()
	})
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

	tabBar := func(cx *core.Scope) core.Node {
		items := func() []mobile.TabBarItem {
			out := make([]mobile.TabBarItem, len(s.Destinations))
			for i, d := range s.Destinations {
				sym := symbols[d.Icon]
				out[i] = mobile.TabBarItem{Title: text(d.Title), Icon: sym.name, TestID: "tab-" + d.ID}
				if sym.svg != nil {
					out[i].SVG = sym.svg()
				}
			}
			return out
		}
		return core.View{OnLayout: func(b core.Bounds) { height.Set(b.Size.Height) },
			Style: core.Style{Position: core.Absolute, Right: core.Pt(0), Bottom: core.Pt(0), Left: core.Pt(0)},
			StyleFunc: func() core.Style {
				if env.KeyboardHeight() > 0 {
					return core.Style{Display: core.DisplayNone}
				}
				return core.Style{}
			},
			Children: []core.Node{mobile.TabBar{TestID: "tab-bar", ItemsFunc: items, Selected: selected.Get, OnChange: selected.Set,
				LabelFunc: s.Label, Style: core.Style{FlexGrow: 1}}}}
	}

	return core.View{Style: core.Style{FlexGrow: 1, Direction: core.Row},
		StyleFunc: func() core.Style { return core.Style{Background: cx.Palette().Background, Color: cx.Palette().Text} },
		Children: append([]core.Node{
			core.Show{When: func() bool { return !tabs() }, Then: func(cx *core.Scope) core.Node { return sidebar(cx, s, selected) }},
			core.View{Style: core.Style{FlexGrow: 1, FlexShrink: core.Shrink(1)}, Children: sections},
			core.Show{When: tabs, Then: tabBar},
		}, s.Above...)}
}

// glass is a floating surface of Liquid Glass, rounded by radius, which
// falls back to a frosted bar where the system has no glass.
func glass(cx *core.Scope, radius core.Points, interactive bool) func() core.Style {
	return func() core.Style {
		return core.Style{CornerRadius: radius, BorderCurve: core.BorderCurveContinuous,
			GlassEffect: core.GlassRegular, GlassInteractive: interactive,
			BackdropFilters: []core.Filter{core.Blur(24)}, Background: color(cx, "bar"),
			ShadowColor: core.RGBA(0, 0.12), ShadowOffset: core.Point{Y: 4}, ShadowRadius: 16}
	}
}

// sidebar is the sections as a list in a floating panel of Liquid Glass:
// under the app's name as a large title on an iPad, and in a Mac's
// window, whose title bar names the app, without it.
func sidebar(cx *core.Scope, s look.Shell, selected *core.Signal[int]) core.Node {
	m := sizes(cx)
	width, row, iconSize, radius := core.Points(320), core.Points(44), core.Points(22), core.Points(12)
	if m.mac {
		width, row, iconSize, radius = 220, 30, 16, 8
	}
	var items []core.Node
	for i, d := range s.Destinations {
		on := func() bool { return selected.Get() == i }
		var svg *core.SVG
		if sym, ok := symbols[d.Icon]; ok {
			svg = sym.svg()
		}
		items = append(items, base.Tab{TestID: "tab-" + d.ID, LabelFunc: d.Title, Selected: on,
			OnPress: func(core.PressEvent) { selected.Set(i) },
			Style: core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: m.inset * 0.75, Height: core.Pt(row),
				Padding: core.Edges{Left: m.inset * 0.75, Right: m.inset * 0.75}, CornerRadius: radius, BorderCurve: core.BorderCurveContinuous,
				Transition: quick},
			StyleFunc: func() core.Style {
				if on() {
					return core.Style{Background: color(cx, "sidebarSelected")}
				}
				return core.Style{}
			},
			Children: []core.Node{
				core.View{StyleFunc: func() core.Style { return core.Style{Color: cx.Palette().Accent} },
					Children: []core.Node{icon(svg, iconSize)}},
				core.Text{ContentFunc: d.Title, MaxLines: 1, StyleFunc: func() core.Style {
					w := core.FontWeightNormal
					if on() && !m.mac {
						w = core.FontWeightSemibold
					}
					return core.Style{FontSize: m.body, FontWeight: w, Color: cx.Palette().Text}
				}},
			}})
	}
	var head []core.Node
	if !m.mac {
		head = append(head, core.Text{ContentFunc: s.Title, MaxLines: 1,
			Style:     core.Style{Padding: core.Edges{Top: 12, Bottom: 12, Left: m.inset * 0.75}},
			StyleFunc: textStyle(cx, m.largeTitle, core.FontWeightBold, false)})
	}
	const gap = 8
	return core.View{Style: core.Style{Width: core.Pt(width), MinWidth: core.Pt(width), FlexShrink: core.NoShrink,
		Padding: core.Edges{Top: gap, Bottom: gap, Left: gap}, PaddingEnv: core.EnvEdges{Top: core.EnvSafeArea, Bottom: core.EnvSafeArea, Left: core.EnvSafeArea}},
		Children: []core.Node{core.View{Style: core.Style{FlexGrow: 1, Padding: core.Edges{Top: 10, Left: 10, Right: 10, Bottom: 10}},
			StyleFunc: glass(cx, m.radius+4, false),
			Children:  append(head, base.Tabs{LabelFunc: s.Label, Style: core.Style{Gap: 2}, Children: items})}}}
}

// Page is the title above the content, scrolling on the page's grouped
// background. On an iPhone and an iPad it is a large title, under a
// toolbar of the page's actions that shows the title small, over a
// scroll edge's frosted glass, once it scrolls away. On a Mac the title
// and the actions sit in a toolbar above the content. On a watch it is a
// page of the list.
func (Look) Page(cx *core.Scope, p look.Page) core.Node {
	m := sizes(cx)
	if m.watch {
		return watchPage(cx, p)
	}
	scrolled := core.NewSignal(cx, false)
	const toolbar core.Points = 52
	actions := core.View{Style: core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 8}, Children: func() []core.Node {
		var out []core.Node
		for _, a := range p.Actions {
			out = append(out, core.Dynamic(func(cx *core.Scope) core.Node { placeKey.Provide(cx, inToolbar); return a }))
		}
		return out
	}()}
	inset := barInset.Use(cx)
	// The content keeps clear of the floating tab bar.
	content := core.View{Style: core.Style{Width: core.Pct(100), MaxWidth: core.Pt(760), AlignSelf: core.AlignCenter, Gap: 28,
		PaddingEnv: core.EnvEdges{Left: core.EnvSafeArea, Right: core.EnvSafeArea, Bottom: core.EnvSafeArea}},
		StyleFunc: func() core.Style {
			return core.Style{Padding: core.Edges{Left: m.margin, Right: m.margin, Bottom: 32 + inset()}}
		},
		Children: p.Children}
	onScroll := func(e core.ScrollEvent) { scrolled.Set(e.Offset.Y > 8) }

	if m.mac {
		return core.View{TestID: p.TestID, Style: core.Style{FlexGrow: 1}, Children: []core.Node{
			core.View{Style: core.Style{Height: core.Pt(toolbar), Direction: core.Row, AlignItems: core.AlignCenter, Gap: 12,
				Padding: core.Edges{Left: m.margin, Right: 12}},
				StyleFunc: func() core.Style {
					if scrolled.Get() {
						return core.Style{Borders: core.Edges{Bottom: 0.5}, BorderColor: color(cx, "separator")}
					}
					return core.Style{}
				},
				Children: []core.Node{
					core.Text{ContentFunc: p.Title, Role: core.RoleHeader, MaxLines: 1, Style: core.Style{FlexGrow: 1},
						StyleFunc: textStyle(cx, 15, core.FontWeightBold, false)},
					actions,
				}},
			core.Scroll{Style: core.Style{FlexGrow: 1}, OnScroll: onScroll, Children: []core.Node{
				core.View{Style: core.Style{Padding: core.Edges{Top: 8}}, Children: []core.Node{content}},
			}},
		}}
	}

	return core.View{TestID: p.TestID, Style: core.Style{FlexGrow: 1}, Children: []core.Node{
		core.Scroll{Style: core.Style{FlexGrow: 1}, OnScroll: onScroll, Children: []core.Node{
			core.View{Style: core.Style{Padding: core.Edges{Top: toolbar}, PaddingEnv: core.EnvEdges{Top: core.EnvSafeArea}, Gap: 12}, Children: []core.Node{
				core.Text{ContentFunc: p.Title, Role: core.RoleHeader, MaxLines: 1,
					Style:     core.Style{Width: core.Pct(100), MaxWidth: core.Pt(760), AlignSelf: core.AlignCenter, Padding: core.Edges{Left: m.margin + 4, Right: m.margin}, PaddingEnv: core.EnvEdges{Left: core.EnvSafeArea}},
					StyleFunc: textStyle(cx, m.largeTitle, core.FontWeightBold, false)},
				content,
			}},
		}},
		// The toolbar floats over the content, which shows through a
		// frosted edge once it scrolls under it.
		core.View{Style: core.Style{Position: core.Absolute, Top: core.Pt(0), Right: core.Pt(0), Left: core.Pt(0)}, Children: []core.Node{
			core.View{PointerEvents: core.PointerEventsNone, Style: core.Style{Position: core.Absolute, Top: core.Pt(0), Right: core.Pt(0), Bottom: core.Pt(0), Left: core.Pt(0),
				BackdropFilters: []core.Filter{core.Blur(20)}, Transition: quick},
				StyleFunc: func() core.Style {
					if scrolled.Get() {
						return core.Style{Background: color(cx, "bar"), Opacity: core.Alpha(1)}
					}
					return core.Style{Background: color(cx, "bar"), Opacity: core.Alpha(0)}
				}},
			core.View{Style: core.Style{Height: core.Pt(toolbar), Direction: core.Row, AlignItems: core.AlignCenter, JustifyContent: core.JustifyEnd,
				Padding: core.Edges{Left: m.margin, Right: m.margin}, PaddingEnv: core.EnvEdges{Left: core.EnvSafeArea, Right: core.EnvSafeArea}, MarginEnv: core.EnvEdges{Top: core.EnvSafeArea}},
				Children: []core.Node{
					core.View{PointerEvents: core.PointerEventsNone, Style: core.Style{Position: core.Absolute, Top: core.Pt(0), Right: core.Pt(0), Bottom: core.Pt(0), Left: core.Pt(0),
						AlignItems: core.AlignCenter, JustifyContent: core.JustifyCenter, Transition: quick},
						StyleFunc: func() core.Style {
							if scrolled.Get() {
								return core.Style{Opacity: core.Alpha(1)}
							}
							return core.Style{Opacity: core.Alpha(0)}
						},
						Children: []core.Node{core.Text{ContentFunc: p.Title, MaxLines: 1, StyleFunc: textStyle(cx, m.body, core.FontWeightSemibold, false)}}},
					actions,
				}},
		}},
	}}
}
