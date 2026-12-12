package fluent

import (
	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/desktop"

	"github.com/oneo-dev/test-project-07/look"
)

// NavigationView's measures: the title bar the shell draws, the pane open
// and compact, the window width from which it stays open, and its items.
const (
	titleBar      core.Points = 48
	paneOpen      core.Points = 320
	paneCompact   core.Points = 48
	expandedWidth core.Points = 1008
	itemHeight    core.Points = 36
	itemGap       core.Points = 4
	itemInset     core.Points = 4
	indicator     core.Points = 16
)

// everything is what a transition animates, layout included.
const everything = core.TransitionOpacity | core.TransitionBackground | core.TransitionTransform |
	core.TransitionBorder | core.TransitionShadow | core.TransitionLayout

// Shell is WinUI's NavigationView in Windows 11's form: the app's title
// bar, with the pane's toggle, over a pane of the sections on the left
// and the selected one on a layer beside it, all on Mica where the window
// has it. The pane stays open from NavigationView's expanded width and
// is compact below it, opening over the content. Each section is built
// when first shown and kept after, so it keeps its state as the user
// moves between sections.
func (Look) Shell(cx *core.Scope, s look.Shell) core.Node {
	cx.SetTheme(theme())
	env := cx.Env()
	if desktop.IsAvailable(cx) {
		desktop.SetWindowControls(cx, desktop.WindowControls{Style: desktop.WindowControlsSystem})
	}
	selected := core.NewSignal(cx, 0)
	wide := core.NewMemo(cx, func() bool { return env.Window().Width >= expandedWidth })
	// toggled closes the open pane on a wide window and opens the compact
	// one on a narrower window, until the window crosses between them.
	toggled := core.NewSignal(cx, false)
	cx.Effect(func() { wide.Get(); toggled.Set(false) })
	open := func() bool { return wide.Get() != toggled.Get() }
	over := func() bool { return !wide.Get() && toggled.Get() }
	choose := func(i int) {
		if over() {
			toggled.Set(false)
		}
		selected.Set(i)
	}

	var sections []core.Node
	for i, d := range s.Destinations {
		seen := false
		sections = append(sections, core.View{TestID: d.ID, Children: []core.Node{core.Show{
			When: func() bool { seen = seen || selected.Get() == i; return seen },
			Then: d.Content,
		}}, Style: core.Style{FlexGrow: 1, Transition: enter}, StyleFunc: func() core.Style {
			// A section comes in as WinUI's entrance does, rising and
			// fading in.
			if selected.Get() != i {
				return core.Style{Display: core.DisplayNone, Opacity: core.Alpha(0), Transform: core.Transform{TranslateY: 24}}
			}
			return core.Style{Opacity: core.Alpha(1), Transform: core.Transform{}}
		}})
	}

	layer := core.View{Style: core.Style{FlexGrow: 1, FlexShrink: core.Shrink(1), Overflow: core.Hidden,
		CornerRadii: core.Corners{TopLeft: overlayRadius}, Borders: core.Edges{Top: 1, Left: 1}},
		StyleFunc: func() core.Style {
			return core.Style{Background: color(cx, "layer"), BorderColor: color(cx, "cardStroke")}
		},
		Children: sections}

	return core.View{Style: core.Style{FlexGrow: 1, FontFamily: textFont},
		StyleFunc: func() core.Style {
			st := core.Style{Background: color(cx, "solidBase"), Color: cx.Palette().Text}
			if desktop.ShowsMaterial(cx) {
				// Mica shows through.
				st.Background = core.Transparent
			}
			return st
		},
		Children: append([]core.Node{
			titleBarOf(cx, s, toggled),
			core.View{Style: core.Style{FlexGrow: 1, FlexShrink: core.Shrink(1), Direction: core.Row}, Children: []core.Node{
				pane(cx, s, selected, choose, open, over),
				layer,
			}},
		}, s.Above...)}
}

// titleBarOf is Windows 11's tall title bar, which moves the window: the
// pane's toggle, the app's icon and its name in caption type, clear of
// the system's caption buttons.
func titleBarOf(cx *core.Scope, s look.Shell, toggled *core.Signal[bool]) core.Node {
	toggle := core.View{Desktop: core.DesktopViewProps{WindowDrag: core.WindowDragOff}, Children: []core.Node{
		subtleButton(cx, "pane-toggle", s.Label, svg("line_horizontal_3"), 16, func() { toggled.Update(func(b bool) bool { return !b }) },
			core.Style{Width: core.Pt(40), Height: core.Pt(itemHeight)}),
	}}
	return core.View{Desktop: core.DesktopViewProps{WindowDrag: core.WindowDragOn},
		Style: core.Style{Height: core.Pt(titleBar), FlexShrink: core.NoShrink, Direction: core.Row, AlignItems: core.AlignCenter,
			Padding: core.Edges{Left: itemInset}},
		StyleFunc: func() core.Style { return core.Style{Padding: core.Edges{Right: desktop.TitleBar(cx).Right}} },
		Children: []core.Node{
			toggle,
			core.Image{Source: core.ImageSource{Data: appIcon}, Style: core.Style{Width: core.Pt(16), Height: core.Pt(16), Margin: core.Edges{Left: 12, Right: 16}}},
			core.Text{ContentFunc: s.Title, MaxLines: 1, StyleFunc: textStyle(cx, caption, core.FontWeightNormal, "text")},
		}}
}

// pane is NavigationView's left pane: an item for each section, its icon
// filled while it is selected, under an accent pill that slides to the
// item the user picks. Compact, it shows only the icons, each naming its
// section in a tooltip, and opens over the content on Acrylic's color.
func pane(cx *core.Scope, s look.Shell, selected *core.Signal[int], choose func(int), open, over func() bool) core.Node {
	var items []core.Node
	for i, d := range s.Destinations {
		on := func() bool { return selected.Get() == i }
		items = append(items, base.Tab{TestID: "tab-" + d.ID, LabelFunc: d.Title, Selected: on,
			OnPress: func(core.PressEvent) { choose(i) },
			Tooltip: core.Show{When: func() bool { return !open() }, Then: func(cx *core.Scope) core.Node { return tooltip(cx, d.Title) }},
			Style: core.Style{Height: core.Pt(itemHeight), Direction: core.Row, AlignItems: core.AlignCenter, CornerRadius: controlRadius,
				Overflow: core.Hidden, Transition: fast},
			StyleFunc: func() core.Style {
				st := core.Style{Hover: &core.Style{Background: color(cx, "subtleFillSecondary")},
					Pressed: &core.Style{Background: color(cx, "subtleFillTertiary"), Color: cx.Palette().TextMuted}}
				if on() {
					st.Background = color(cx, "subtleFillSecondary")
				}
				return st
			},
			Children: []core.Node{
				core.View{Style: core.Style{Width: core.Pt(paneCompact - 2*itemInset), AlignItems: core.AlignCenter, FlexShrink: core.NoShrink},
					Children: []core.Node{core.Icon{SVGFunc: func() *core.SVG { return iconOf(d.Icon, on()) },
						Style: core.Style{Width: core.Pt(16), Height: core.Pt(16)}}}},
				core.Text{ContentFunc: d.Title, MaxLines: 1, Style: core.Style{FlexShrink: core.Shrink(1)},
					StyleFunc: textStyle(cx, body, core.FontWeightNormal, "text")},
			}})
	}
	pill := core.View{PointerEvents: core.PointerEventsNone,
		Style: core.Style{Position: core.Absolute, Top: core.Pt((itemHeight - indicator) / 2), Left: core.Pt(0), Width: core.Pt(3), Height: core.Pt(indicator),
			CornerRadius: 1.5, Transition: move},
		StyleFunc: func() core.Style {
			return core.Style{Background: cx.Palette().Accent, Transform: core.Transform{TranslateY: core.Points(selected.Get()) * (itemHeight + itemGap)}}
		}}
	list := core.View{Style: core.Style{Margin: core.Edges{Left: itemInset, Right: itemInset}}, Children: []core.Node{
		base.Tabs{LabelFunc: s.Label, Style: core.Style{Gap: itemGap}, Children: items},
		pill,
	}}
	width := func() core.Points {
		if open() {
			return paneOpen
		}
		return paneCompact
	}
	return core.View{Style: core.Style{FlexShrink: core.NoShrink, ZIndex: 1, Transition: core.Transition{Duration: move.Duration, Easing: move.Easing, Properties: core.TransitionLayout}},
		StyleFunc: func() core.Style {
			if over() {
				return core.Style{Width: core.Pt(paneCompact)}
			}
			return core.Style{Width: core.Pt(width())}
		},
		Children: []core.Node{core.View{
			Style: core.Style{Position: core.Absolute, Top: core.Pt(0), Bottom: core.Pt(0), Left: core.Pt(0), Padding: core.Edges{Top: 4},
				CornerRadii: core.Corners{TopRight: overlayRadius, BottomRight: overlayRadius},
				Transition:  core.Transition{Duration: move.Duration, Easing: move.Easing, Properties: everything}},
			StyleFunc: func() core.Style {
				st := core.Style{Width: core.Pt(width())}
				if over() {
					st.Background, st.Borders, st.BorderColor = color(cx, "flyout"), core.Edges{Top: 1, Right: 1, Bottom: 1}, color(cx, "flyoutStroke")
					st.ShadowColor, st.ShadowOffset, st.ShadowRadius = core.RGBA(0, 0.26), core.Point{X: 0, Y: 8}, 32
				}
				return st
			},
			Children: []core.Node{list}}}}
}

// tooltip is WinUI's tooltip of words: caption type on Acrylic's color.
func tooltip(cx *core.Scope, words func() string) core.Node {
	return base.Tooltip{Placement: core.PlaceRight, Offset: 8,
		PopupStyle: core.Style{Padding: core.Edges{Top: 5, Bottom: 7, Left: 8, Right: 8}, CornerRadius: controlRadius, BorderWidth: 1,
			ShadowOffset: core.Point{Y: 4}, ShadowRadius: 8, FontFamily: textFont},
		PopupStyleFunc: func() core.Style {
			return core.Style{Background: color(cx, "flyout"), BorderColor: color(cx, "flyoutStroke"), ShadowColor: core.RGBA(0, 0.14)}
		},
		StartingStyle: core.Style{Opacity: core.Alpha(0), Transition: enter},
		EndingStyle:   core.Style{Opacity: core.Alpha(0), Transition: leave},
		Children:      []core.Node{core.Text{ContentFunc: words, StyleFunc: textStyle(cx, caption, core.FontWeightNormal, "text")}}}
}

// Page is a NavigationView page: its title in title type at the top left
// beside the page's actions, over the content in a column as wide as
// Windows 11's Settings keeps it.
func (Look) Page(cx *core.Scope, p look.Page) core.Node {
	const side core.Points = 36
	return core.View{TestID: p.TestID, Style: core.Style{FlexGrow: 1}, Children: []core.Node{
		core.Scroll{Style: core.Style{FlexGrow: 1}, Children: []core.Node{
			core.View{Style: core.Style{Width: core.Pct(100), MaxWidth: core.Pt(1000 + 2*side), Gap: 28,
				Padding: core.Edges{Top: 28, Bottom: side, Left: side, Right: side}},
				Children: append([]core.Node{
					core.View{Style: core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 8, MinHeight: core.Pt(40)}, Children: []core.Node{
						core.Text{ContentFunc: p.Title, Role: core.RoleHeader, MaxLines: 1, Style: core.Style{FlexGrow: 1, FlexShrink: core.Shrink(1)},
							StyleFunc: textStyle(cx, title, core.FontWeightSemibold, "text")},
						placed(inHeader, core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 8}, p.Actions),
					}},
				}, p.Children...)},
		}},
	}}
}
