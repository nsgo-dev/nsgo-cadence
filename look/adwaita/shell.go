package adwaita

import (
	"fmt"

	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/desktop"

	"github.com/oneo-dev/test-project-07/look"
)

// The window widths at which the shell changes form: below narrowWidth
// the view switcher moves from the header bar to a bar along the bottom,
// as AdwViewSwitcherBar does, and from splitWidth a sidebar holds the
// sections, as AdwNavigationSplitView does.
const (
	narrowWidth core.Points = 550
	splitWidth  core.Points = 960
)

// AdwNavigationSplitView's sidebar: a quarter of the window, within
// these widths.
const (
	sidebarMin core.Points = 180
	sidebarMax core.Points = 280
)

// shellForm is how the shell arranges the sections.
type shellForm uint8

const (
	// switcherForm has the view switcher in each page's header bar.
	switcherForm shellForm = iota
	// barForm has it in a bar along the bottom, below a narrow page.
	barForm
	// splitForm has a sidebar of the sections beside the page.
	splitForm
)

// section is what a page learns of the shell around it: the form, and
// whether its section shows, with the view switcher it then puts in its
// header bar.
type section struct {
	form     func() shellForm
	shown    func() bool
	switcher func(cx *core.Scope) core.Node
}

var sectionKey = core.NewKey[*section]("cadence/adwaita/section", nil)

// Shell is a GNOME app's top level: on most windows, each section's page
// under its own header bar, which holds the view switcher, as GNOME
// Clocks and Software do; below it on narrow windows; and on wide ones
// AdwNavigationSplitView's sidebar of the sections beside the page. Each
// section is built when first shown and kept after, so it keeps its state
// as the user moves between sections and the window changes form.
func (Look) Shell(cx *core.Scope, s look.Shell) core.Node {
	cx.SetTheme(theme())
	env := cx.Env()
	if desktop.IsAvailable(cx) {
		desktop.SetWindowControls(cx, desktop.WindowControls{Style: desktop.WindowControlsDefault})
	}
	selected := core.NewSignal(cx, 0)
	form := core.NewMemo(cx, func() shellForm {
		switch w := env.Window().Width; {
		case w >= splitWidth:
			return splitForm
		case w < narrowWidth:
			return barForm
		}
		return switcherForm
	})

	var sections []core.Node
	for i, d := range s.Destinations {
		seen := false
		shown := func() bool { return selected.Get() == i }
		ctx := &section{form: form.Get, shown: shown,
			switcher: func(cx *core.Scope) core.Node { return viewSwitcher(cx, s, selected, false) }}
		sections = append(sections, core.View{TestID: d.ID, Style: core.Style{FlexGrow: 1},
			StyleFunc: func() core.Style {
				if !shown() {
					return core.Style{Display: core.DisplayNone}
				}
				return core.Style{}
			},
			Children: []core.Node{core.Show{
				When: func() bool { seen = seen || shown(); return seen },
				Then: func(cx *core.Scope) core.Node {
					sectionKey.Provide(cx, ctx)
					return d.Content(cx)
				},
			}}})
	}

	content := core.View{Style: core.Style{FlexGrow: 1, FlexShrink: core.Shrink(1), MinWidth: core.Pt(0)},
		StyleFunc: func() core.Style { return core.Style{Background: cx.Palette().Background} },
		Children: []core.Node{
			core.View{Style: core.Style{FlexGrow: 1, FlexShrink: core.Shrink(1)}, Children: sections},
			core.Show{When: func() bool { return form.Get() == barForm }, Then: func(cx *core.Scope) core.Node {
				return switcherBar(cx, s, selected)
			}},
		}}

	return core.View{Style: core.Style{FlexGrow: 1, Direction: core.Row},
		StyleFunc: func() core.Style { return core.Style{Background: cx.Palette().Background, Color: cx.Palette().Text} },
		Children: append([]core.Node{
			core.Show{When: func() bool { return form.Get() == splitForm }, Then: func(cx *core.Scope) core.Node {
				return sidebar(cx, s, selected)
			}},
			content,
		}, s.Above...)}
}

// headerBarOf is AdwHeaderBar: start and end widgets around a title
// centered on the whole bar where the sides leave room, moving the
// window, clear of the window buttons the desktop's layout puts at
// either end, which left and right say whether this bar holds.
func headerBarOf(cx *core.Scope, start, title, end core.Node, left, right func() bool) core.Node {
	side := func(justify core.Justify, child core.Node) core.Node {
		var children []core.Node
		if child != nil {
			children = []core.Node{child}
		}
		return core.View{Desktop: core.DesktopViewProps{WindowDrag: core.WindowDragOn},
			Style: core.Style{FlexGrow: 1, FlexBasis: core.Pt(0), MinWidth: core.Pt(0), Direction: core.Row, AlignItems: core.AlignCenter,
				JustifyContent: justify, Gap: 6},
			Children: []core.Node{core.View{Desktop: core.DesktopViewProps{WindowDrag: core.WindowDragOff},
				Style: core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 6}, Children: children}}}
	}
	return core.View{Desktop: core.DesktopViewProps{WindowDrag: core.WindowDragOn},
		Style: core.Style{Height: core.Pt(headerBar), FlexShrink: core.NoShrink, Direction: core.Row, AlignItems: core.AlignCenter,
			Padding: core.Edges{Top: 6, Bottom: 7, Left: 7, Right: 7}},
		StyleFunc: func() core.Style {
			bar := desktop.TitleBar(cx)
			pad := core.Edges{Top: 6, Bottom: 7, Left: 7, Right: 7}
			if left() {
				pad.Left += bar.Left
			}
			if right() {
				pad.Right += bar.Right
			}
			return core.Style{Padding: pad}
		},
		Children: []core.Node{
			side(core.JustifyStart, start),
			core.View{Style: core.Style{FlexShrink: core.Shrink(1), MinWidth: core.Pt(0), Margin: core.Edges{Left: 6, Right: 6}},
				Children: []core.Node{title}},
			side(core.JustifyEnd, end),
		}}
}

// windowTitle is AdwWindowTitle: words in heading type, ellipsized.
func windowTitle(cx *core.Scope, words func() string, role core.Role) core.Node {
	return core.Text{ContentFunc: words, Role: role, MaxLines: 1,
		Style:     core.Style{Padding: core.Edges{Left: 12, Right: 12}, TextAlign: core.TextAlignCenter},
		StyleFunc: textStyle(cx, body, core.FontWeightBold, "text")}
}

// viewSwitcher is AdwViewSwitcher: a flat toggle for each section, its
// icon beside its name, all as wide as the widest, the shown one's
// toggle filled. In a bar, narrow, each shows its icon over its name in
// smaller type.
func viewSwitcher(cx *core.Scope, s look.Shell, selected *core.Signal[int], narrow bool) core.Node {
	var tabs []core.Node
	for i, d := range s.Destinations {
		on := func() bool { return selected.Get() == i }
		label := core.Text{ContentFunc: d.Title, MaxLines: 1, StyleFunc: textStyle(cx, body, core.FontWeightBold, "text")}
		box := core.Style{Direction: core.Row, AlignItems: core.AlignCenter, JustifyContent: core.JustifyCenter, Gap: 6,
			Padding: core.Edges{Left: 12, Right: 12, Top: 2, Bottom: 2}, Height: core.Pt(control)}
		if narrow {
			label.StyleFunc = textStyle(cx, 12, core.FontWeightBold, "text")
			box = core.Style{AlignItems: core.AlignCenter, JustifyContent: core.JustifyCenter, Padding: core.Edges{Top: 4, Left: 3, Right: 3, Bottom: 2},
				MinHeight: core.Pt(control + 6), Gap: 2}
		}
		tabs = append(tabs, base.Tab{TestID: "tab-" + d.ID, LabelFunc: d.Title, Selected: on,
			OnPress: func(core.PressEvent) { selected.Set(i) },
			Style:   box.Merge(core.Style{CornerRadius: controlRadius, Transition: state}),
			StyleFunc: func() core.Style {
				st := core.Style{Color: cx.Palette().Text, Hover: &core.Style{Background: color(cx, "flatHover")},
					Pressed: &core.Style{Background: color(cx, "flatActive")}, FocusVisible: focusRing(cx, -2)}
				if on() {
					st.Background, st.Hover = color(cx, "flatChecked"), &core.Style{Background: color(cx, "flatCheckedHover")}
				}
				return st
			},
			Children: []core.Node{icon(iconOf(d.Icon)), label}})
	}
	// AdwViewSwitcher's toggles are as wide as the widest, and at least
	// 100 points wide in a header bar.
	least := "100px"
	if narrow {
		least = "0"
	}
	return base.Tabs{LabelFunc: s.Label, Children: tabs, Style: core.Style{Display: core.DisplayGrid, ColumnGap: 3,
		GridTemplateColumns: core.GridTracks(fmt.Sprintf("repeat(%d, minmax(%s, 1fr))", len(tabs), least))}}
}

// switcherBar is AdwViewSwitcherBar along the bottom of a narrow window:
// the narrow view switcher across it, under a hairline.
func switcherBar(cx *core.Scope, s look.Shell, selected *core.Signal[int]) core.Node {
	return core.View{Style: core.Style{FlexShrink: core.NoShrink, Padding: core.Edges{Top: 7, Bottom: 6, Left: 6, Right: 6}, Borders: core.Edges{Top: 1}},
		StyleFunc: func() core.Style { return core.Style{BorderColor: color(cx, "headerShade")} },
		Children:  []core.Node{viewSwitcher(cx, s, selected, true)}}
}

// sidebar is AdwNavigationSplitView's sidebar: the app's name in its own
// header bar over a navigation sidebar's rows, each a section's icon and
// name, the shown one's filled, on the sidebar's color.
func sidebar(cx *core.Scope, s look.Shell, selected *core.Signal[int]) core.Node {
	env := cx.Env()
	var rows []core.Node
	for i, d := range s.Destinations {
		on := func() bool { return selected.Get() == i }
		rows = append(rows, base.Tab{TestID: "tab-" + d.ID, LabelFunc: d.Title, Selected: on,
			OnPress: func(core.PressEvent) { selected.Set(i) },
			Style: core.Style{MinHeight: core.Pt(36), Direction: core.Row, AlignItems: core.AlignCenter, Gap: 12,
				Padding: core.Edges{Left: 8, Right: 8}, Margin: core.Edges{Left: 6, Right: 6, Bottom: 2}, CornerRadius: controlRadius, Transition: state},
			StyleFunc: func() core.Style {
				st := core.Style{Color: cx.Palette().Text, Hover: &core.Style{Background: color(cx, "flatHover")},
					Pressed: &core.Style{Background: color(cx, "flatActive")}, FocusVisible: focusRing(cx, -2)}
				if on() {
					st.Background, st.Hover = color(cx, "flatChecked"), &core.Style{Background: color(cx, "flatCheckedHover")}
				}
				return st
			},
			Children: []core.Node{
				icon(iconOf(d.Icon)),
				core.Text{ContentFunc: d.Title, MaxLines: 1, Style: core.Style{FlexShrink: core.Shrink(1)}, StyleFunc: textStyle(cx, body, core.FontWeightNormal, "text")},
			}})
	}
	return core.View{Style: core.Style{FlexShrink: core.NoShrink, Borders: core.Edges{Right: 1}},
		StyleFunc: func() core.Style {
			w := min(max(env.Window().Width/4, sidebarMin), sidebarMax)
			return core.Style{Width: core.Pt(w), Background: color(cx, "sidebar"), BorderColor: color(cx, "sidebarBorder")}
		},
		Children: []core.Node{
			headerBarOf(cx, nil, windowTitle(cx, s.Title, core.RoleNone), nil,
				func() bool { return true }, func() bool { return false }),
			base.Tabs{LabelFunc: s.Label, Style: core.Style{Padding: core.Edges{Top: 6, Bottom: 4}}, Children: rows},
		}}
}

// Page is a page under AdwToolbarView's header bar: the page's actions at
// its start, the view switcher as its title while the shell shows one
// there, else the page's title, and below, the content in an AdwClamp as
// wide as libadwaita's preferences pages, under a shade once it scrolls
// beneath the bar.
func (Look) Page(cx *core.Scope, p look.Page) core.Node {
	sec := sectionKey.Use(cx)
	if sec == nil {
		sec = &section{form: func() shellForm { return barForm }, shown: func() bool { return true }}
	}
	switcher := func() bool { return sec.form() == switcherForm && sec.shown() && sec.switcher != nil }
	scrolled := core.NewSignal(cx, false)
	title := core.View{Children: []core.Node{
		core.Show{When: switcher, Then: sec.switcher},
		core.View{StyleFunc: func() core.Style {
			if switcher() {
				return core.Style{Display: core.DisplayNone}
			}
			return core.Style{}
		}, Children: []core.Node{windowTitle(cx, p.Title, core.RoleHeader)}},
	}}
	bar := headerBarOf(cx, placed(inHeader, core.Style{Direction: core.Row, Gap: 6}, p.Actions), title, nil,
		func() bool { return sec.form() != splitForm }, func() bool { return true })
	return core.View{TestID: p.TestID, Style: core.Style{FlexGrow: 1}, Children: []core.Node{
		core.View{Style: core.Style{ZIndex: 1, Borders: core.Edges{Bottom: 1}, Transition: state},
			StyleFunc: func() core.Style {
				if scrolled.Get() {
					return core.Style{BorderColor: color(cx, "headerShade")}
				}
				return core.Style{BorderColor: core.Transparent}
			},
			Children: []core.Node{bar}},
		core.Scroll{Style: core.Style{FlexGrow: 1, FlexShrink: core.Shrink(1)},
			OnScroll: func(e core.ScrollEvent) { scrolled.Set(e.Offset.Y > 0) },
			Children: []core.Node{
				core.View{Style: core.Style{AlignItems: core.AlignCenter, Padding: core.Edges{Top: 24, Bottom: 24, Left: 12, Right: 12}}, Children: []core.Node{
					core.View{Style: core.Style{Width: core.Pct(100), MaxWidth: core.Pt(600), Gap: 24}, Children: p.Children},
				}},
			}},
	}}
}
