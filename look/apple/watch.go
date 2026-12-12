package apple

import (
	"fmt"

	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/icons/lucide"

	"github.com/oneo-dev/test-project-07/look"
	"github.com/oneo-dev/test-project-07/look/internal/plain"
)

// This file holds the forms only a watch has: its shell of vertical pages,
// a page under its title, the inline and pushed pickers, the sheet over
// the whole screen and the time set with the Digital Crown.

// indicatorWidth is the room the page indicator keeps at the screen's
// trailing edge, beside the Digital Crown.
const indicatorWidth core.Points = 10

// watchShell is a vertical page list, as SwiftUI's vertically paged tab
// view draws one: the sections one under the other, each at least a
// screen tall, which the Digital Crown and a swipe scroll through and
// which come to rest on a whole page once a page's edge shows; and the
// page indicator beside the crown.
func watchShell(cx *core.Scope, s look.Shell) core.Node {
	cx.SetTheme(themes.watch())
	cx.SetSubtreeAppearance(core.AppearanceDark)
	ref := new(core.Ref)
	n := len(s.Destinations)
	viewport := core.NewSignal(cx, cx.Env().Window().Height)
	offset := core.NewSignal(cx, core.Points(0))
	tops := make([]*core.Signal[core.Points], n)
	for i := range tops {
		tops[i] = core.NewSignal(cx, core.Points(0))
	}
	heights := make([]core.Points, n)
	// moved says the user scrolled since the pages last came to rest, so
	// a scroll the app asked for stays where it was sent; resting is the
	// page they came to rest on.
	moved, resting := false, 0
	// pageAt is the page the middle of a screen at offset y shows.
	pageAt := func(y, h core.Points, top func(int) core.Points) int {
		for i := n - 1; i > 0; i-- {
			if top(i) <= y+h/2 {
				return i
			}
		}
		return 0
	}
	untracked := func(i int) core.Points { return tops[i].GetUntracked() }
	current := func() int {
		return pageAt(offset.Get(), viewport.Get(), func(i int) core.Points { return tops[i].Get() })
	}
	// settle brings the pages to rest as the vertical page style does:
	// when the edge between two pages shows, onto the one showing more,
	// at its top or, for a page taller than the screen, its bottom.
	settle := func(e core.ScrollEvent) {
		y, h := e.Offset.Y, e.Size.Height
		to := y
		if moved {
			for i := 0; i+1 < n; i++ {
				edge := untracked(i + 1)
				if edge <= y+0.5 || edge >= y+h-0.5 {
					continue
				}
				to = max(untracked(i), edge-h)
				if y+h-edge > h/2 {
					to = edge
				}
				break
			}
		}
		moved, resting = false, pageAt(to, h, untracked)
		if to != y {
			ref.ScrollTo(core.Point{Y: to}, true)
		}
	}
	// keep holds the list within the page it rests on as that page
	// changes height, such as Focus once a session starts, so the next
	// page does not move in under the user.
	keep := func() {
		if moved {
			return
		}
		y, h := offset.GetUntracked(), viewport.GetUntracked()
		top := untracked(resting)
		if to := min(max(y, top), max(top, top+heights[resting]-h)); to != y {
			ref.ScrollTo(core.Point{Y: to}, true)
		}
	}

	var pages []core.Node
	for i, d := range s.Destinations {
		pages = append(pages, core.View{TestID: d.ID,
			OnLayout: func(b core.Bounds) {
				tops[i].Set(b.Origin.Y)
				heights[i] = b.Size.Height
				keep()
			},
			StyleFunc: func() core.Style { return core.Style{MinHeight: core.Pt(viewport.Get())} },
			Children:  []core.Node{core.Dynamic(d.Content)}})
	}

	var dots []core.Node
	for i, d := range s.Destinations {
		on := func() bool { return current() == i }
		dots = append(dots, base.Tab{TestID: "tab-" + d.ID, LabelFunc: d.Title, Selected: on,
			// The indicator is for assistive technology to choose a page
			// with, so the page shows at once.
			OnPress: func(core.PressEvent) {
				resting = i
				ref.ScrollTo(core.Point{Y: untracked(i)}, false)
			},
			Style: core.Style{Width: core.Pt(indicatorWidth), Height: core.Pt(9), AlignItems: core.AlignCenter, JustifyContent: core.JustifyCenter},
			Children: []core.Node{core.View{Style: core.Style{Width: core.Pt(5), Height: core.Pt(5), CornerRadius: 2.5, Transition: quick},
				StyleFunc: func() core.Style {
					if on() {
						return core.Style{Background: cx.Palette().Text}
					}
					return core.Style{Background: color(cx, "tertiary")}
				}}}})
	}

	return core.View{Style: core.Style{FlexGrow: 1},
		OnLayout:  func(b core.Bounds) { viewport.Set(b.Size.Height) },
		StyleFunc: func() core.Style { return core.Style{Background: cx.Palette().Background, Color: cx.Palette().Text} },
		Children: append([]core.Node{
			core.Scroll{Ref: ref, HideIndicator: true, Style: core.Style{FlexGrow: 1},
				OnScroll:          func(e core.ScrollEvent) { offset.Set(e.Offset.Y) },
				OnScrollDragStart: func(core.ScrollEvent) { moved = true },
				OnScrollEnd:       settle,
				Children:          pages},
			core.View{Style: core.Style{Position: core.Absolute, Top: core.Pt(0), Right: core.Pt(0), Bottom: core.Pt(0), JustifyContent: core.JustifyCenter},
				Children: []core.Node{base.Tabs{LabelFunc: s.Label, Children: dots}}},
		}, s.Above...)}
}

// clockRoom is how far from the screen's trailing edge the system's time
// reaches into a watch's top line, which keeps it clear.
const clockRoom core.Points = 64

// topLine is the room above a watch's top line and its height, where the
// system's time shows at the trailing end.
const topLine, topLineHeight core.Points = 6, 32

// watchPage is a page of the list: its title in the app's tint on the
// time's line, as a navigation title shows, then the page's actions as
// rows, as Reminders offers to add one, over its content.
func watchPage(cx *core.Scope, p look.Page) core.Node {
	m := sizes(cx)
	title := core.Text{ContentFunc: p.Title, Role: core.RoleHeader, MaxLines: 1,
		Style: core.Style{Padding: core.Edges{Left: 10, Right: clockRoom - indicatorWidth}},
		StyleFunc: func() core.Style {
			return core.Style{FontSize: m.largeTitle, FontWeight: core.FontWeightSemibold, Color: cx.Palette().Accent}
		}}
	children := []core.Node{core.View{Style: core.Style{MinHeight: core.Pt(topLineHeight), JustifyContent: core.JustifyCenter}, Children: []core.Node{title}}}
	if len(p.Actions) > 0 {
		children = append(children, placed(inToolbar, core.Style{Gap: 4}, p.Actions))
	}
	return core.View{TestID: p.TestID, Style: core.Style{Gap: 8,
		Padding:    core.Edges{Top: topLine, Bottom: 16, Left: m.margin, Right: indicatorWidth},
		PaddingEnv: core.EnvEdges{Top: core.EnvSafeArea, Left: core.EnvSafeArea, Bottom: core.EnvSafeArea}},
		Children: append(children, p.Children...)}
}

// platter is the rounded gray ground of a watch's row or button.
func platter(cx *core.Scope, m metrics) core.Style {
	return core.Style{Background: cx.Palette().Surface, CornerRadius: m.radius, BorderCurve: core.BorderCurveContinuous}
}

// watchHeader is a list section's header, or with role none, a picker's
// label: footnote type in the secondary label color, in line with the
// rows' text.
func watchHeader(cx *core.Scope, title func() string, role core.Role) core.Node {
	m := sizes(cx)
	return core.Show{When: func() bool { return text(title) != "" }, Then: func(cx *core.Scope) core.Node {
		return core.Text{ContentFunc: title, Role: role, Style: core.Style{Padding: core.Edges{Left: m.inset, Right: m.inset}},
			StyleFunc: textStyle(cx, m.footnote, core.FontWeightNormal, true)}
	}}
}

// watchSection is a list's section: its header over its rows, each on a
// platter of its own.
func watchSection(cx *core.Scope, s look.Section) core.Node {
	return core.View{Style: core.Style{Gap: 6}, Children: []core.Node{
		watchHeader(cx, s.Title, core.RoleHeader),
		placed(inList, core.Style{Gap: 4}, s.Children),
	}}
}

// checkMark is a list row's checkmark, shown while on says so.
func checkMark(cx *core.Scope, on func() bool) core.Node {
	m := sizes(cx)
	return core.View{Style: core.Style{Transition: quick}, StyleFunc: func() core.Style {
		s := core.Style{Color: cx.Palette().Accent}
		if !on() {
			s.Opacity = core.Alpha(0)
		}
		return s
	}, Children: []core.Node{icon(lucide.Check(), m.body+2)}}
}

// optionRow is one option of a watch's picker: its text on a platter, the
// chosen one checked.
func optionRow(cx *core.Scope, testID string, o look.Option, on func() bool, pick func()) core.Node {
	m := sizes(cx)
	return base.Button{TestID: testID, Role: core.RoleRadio, LabelFunc: o.Text, Selected: on,
		OnPress: func(core.PressEvent) { pick() },
		Style: core.Style{MinHeight: core.Pt(m.rowHeight), Direction: core.Row, AlignItems: core.AlignCenter, Gap: 8,
			Padding: core.Edges{Left: m.inset, Right: m.inset, Top: 6, Bottom: 6}},
		StyleFunc: func() core.Style {
			s := platter(cx, m)
			s.Pressed = &core.Style{Background: cx.Palette().SurfacePressed}
			return s
		},
		Children: []core.Node{
			core.Text{ContentFunc: o.Text, Style: core.Style{FlexGrow: 1, FlexShrink: core.Shrink(1)}, StyleFunc: textStyle(cx, m.body, core.FontWeightNormal, false)},
			checkMark(cx, on),
		}}
}

// watchChoice is SwiftUI's inline picker: its label as a header over
// each option on a row of its own, the chosen one checked.
func watchChoice(cx *core.Scope, c look.Choice) core.Node {
	var rows []core.Node
	for _, o := range c.Options {
		on := func() bool { return c.Selected() == o.ID }
		rows = append(rows, optionRow(cx, c.TestID+"-"+o.ID, o, on, func() {
			if !on() {
				c.OnSelect(o.ID)
			}
		}))
	}
	return core.View{TestID: c.TestID, Role: core.RoleRadioGroup, LabelFunc: c.Label, Style: core.Style{Gap: 4, Padding: core.Edges{Top: 6}},
		Children: append([]core.Node{watchHeader(cx, c.Label, core.RoleNone)}, rows...)}
}

// watchSelect is SwiftUI's navigation link picker: a row of its label
// over the choice, which pushes the options over the whole screen and
// goes back once one is picked.
func watchSelect(cx *core.Scope, s look.Select) core.Node {
	open := core.NewSignal(cx, false)
	current := func() string {
		for _, o := range s.Options() {
			if o.ID == s.Selected() {
				return text(o.Text)
			}
		}
		return ""
	}
	style, styleFunc := rowStyle(cx, true)
	row := base.Button{TestID: s.TestID, LabelFunc: s.Label, OnPress: func(core.PressEvent) { open.Set(true) }, Style: style, StyleFunc: styleFunc,
		Children: []core.Node{titled(cx, s.Label, current, nil), chevron(cx)}}
	list := screen(cx, s.TestID+"-options", s.Label, open.Get, func() { open.Set(false) }, nil, nil, []core.Node{
		core.Dynamic(func(cx *core.Scope) core.Node {
			var rows []core.Node
			for _, o := range s.Options() {
				rows = append(rows, optionRow(cx, s.TestID+"-"+o.ID, o, func() bool { return s.Selected() == o.ID }, func() {
					s.OnSelect(o.ID)
					open.Set(false)
				}))
			}
			return core.View{Style: core.Style{Gap: 4}, Children: rows}
		}),
	})
	return core.View{Children: []core.Node{row, list}}
}

// screen is what a watch shows over the whole screen while open says so:
// a close button, which runs cancel where there is one, and the title on
// the time's line, the content scrolling under them, and the confirming
// action, where there is one, floating in the bottom corner, as a
// watch's bottom toolbar does.
func screen(cx *core.Scope, testID string, title func() string, open func() bool, onClose func(), cancel, confirm *look.Button, content []core.Node) core.Node {
	m := sizes(cx)
	closeID, closeLabel, closePress := testID+"-close", title, onClose
	if cancel != nil {
		b := *cancel
		closeID, closeLabel, closePress = b.TestID, b.Text, func() { plain.Confirmed(cx, b) }
	}
	head := core.View{Style: core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 8, MinHeight: core.Pt(topLineHeight),
		Margin:  core.Edges{Top: topLine, Bottom: 6},
		Padding: core.Edges{Left: 6, Right: clockRoom}, PaddingEnv: core.EnvEdges{Top: core.EnvSafeArea, Left: core.EnvSafeArea}},
		Children: []core.Node{
			circle(cx, closeID, closeLabel, lucide.X(), false, nil, closePress),
			core.Text{ContentFunc: title, Role: core.RoleHeader, MaxLines: 1, Style: core.Style{FlexGrow: 1, FlexShrink: core.Shrink(1)},
				StyleFunc: textStyle(cx, m.body, core.FontWeightSemibold, false)},
		}}
	bottom := core.Points(16)
	var float []core.Node
	if confirm != nil {
		b := *confirm
		const size core.Points = 44
		bottom += size
		float = append(float, core.View{Style: core.Style{Position: core.Absolute, Right: core.Pt(8), Bottom: core.Pt(6),
			MarginEnv: core.EnvEdges{Bottom: core.EnvSafeArea, Right: core.EnvSafeArea}},
			Children: []core.Node{circleSized(cx, b.TestID, b.Text, lucide.Check(), true, b.Disabled, func() { plain.Confirmed(cx, b) }, size)}})
	}
	return base.Dialog{TestID: testID, Open: open, LabelFunc: title, Presentation: core.ModalFullScreen,
		OnOpenChange: func(o bool, _ base.Reason) {
			if !o {
				onClose()
			}
		},
		LayerStyle: core.Style{JustifyContent: core.JustifyStart, AlignItems: core.AlignStretch},
		PopupStyle: core.Style{FlexGrow: 1},
		PopupStyleFunc: func() core.Style {
			return core.Style{Background: cx.Palette().Background, Color: cx.Palette().Text}
		},
		Children: append([]core.Node{
			head,
			core.Scroll{Style: core.Style{FlexGrow: 1, FlexShrink: core.Shrink(1)}, Children: []core.Node{
				core.View{Style: core.Style{Gap: 4, Padding: core.Edges{Left: m.margin, Right: m.margin, Bottom: bottom}, PaddingEnv: core.EnvEdges{Bottom: core.EnvSafeArea}},
					Children: content},
			}},
		}, float...)}
}

// circle is a round button of Liquid Glass with a symbol, as a watch's
// toolbar draws one, tinted for the action that confirms.
func circle(cx *core.Scope, testID string, label func() string, svg *core.SVG, tinted bool, disabled func() bool, press func()) core.Node {
	return circleSized(cx, testID, label, svg, tinted, disabled, press, 32)
}

// circleSized is a circle size points wide.
func circleSized(cx *core.Scope, testID string, label func() string, svg *core.SVG, tinted bool, disabled func() bool, press func(), size core.Points) core.Node {
	return base.Button{TestID: testID, LabelFunc: label, Disabled: disabled, OnPress: func(core.PressEvent) { press() },
		Style: core.Style{Width: core.Pt(size), Height: core.Pt(size), FlexShrink: core.NoShrink, AlignItems: core.AlignCenter, JustifyContent: core.JustifyCenter, Transition: quick},
		StyleFunc: func() core.Style {
			s := glass(cx, size/2, true)()
			s.ShadowRadius, s.Color = 0, cx.Palette().Text
			if tinted {
				s.GlassEffect, s.BackdropFilters = core.GlassNone, nil
				s.Background, s.Color = cx.Palette().Accent, cx.Palette().AccentText
			}
			if disabled != nil && disabled() {
				s.Opacity = core.Alpha(0.35)
			}
			s.Pressed = &core.Style{Opacity: core.Alpha(0.6)}
			return s
		},
		Children: []core.Node{icon(svg, size*0.5)}}
}

// watchSheet is a sheet over the whole screen, as watchOS presents one:
// its cancelling action the close button, its primary one a check in the
// bottom corner, and its rows on platters.
func watchSheet(cx *core.Scope, s look.Sheet) core.Node {
	primary, others := split(s.Actions)
	var cancel, confirm *look.Button
	if len(primary) == 1 {
		if b, ok := primary[0].(look.Button); ok {
			confirm = &b
		}
	}
	if len(others) == 1 {
		if b, ok := others[0].(look.Button); ok {
			cancel = &b
		}
	}
	closeIt := func() {
		if s.OnClose != nil {
			s.OnClose()
		}
	}
	return screen(cx, s.TestID, s.Title, s.Open, closeIt, cancel, confirm, []core.Node{placed(inList, core.Style{Gap: 4}, s.Children)})
}

// watchTimeField is the time as a watch's picker shows it: its hour and
// minute side by side, the one tapped ringed in green and set by turning
// the Digital Crown.
func watchTimeField(cx *core.Scope, t look.TimeField) core.Node {
	m := sizes(cx)
	focused := core.NewSignal(cx, -1)
	set := func(part, by int) {
		h, mm := t.Value()
		if part == 0 {
			h = (h + by + 24) % 24
		} else {
			mm = (mm + by + 60) % 60
		}
		t.OnChange(h, mm)
	}
	segment := func(part int, id string, value func() int) core.Node {
		return core.View{TestID: t.TestID + "-" + id, Role: core.RoleSpinButton, LabelFunc: t.Label,
			AccessibilityValue:   func() core.AccessibilityValue { return core.AccessibilityValue{Text: fmt.Sprintf("%02d", value())} },
			AccessibilityActions: []core.AccessibilityAction{{Name: core.ActionIncrement}, {Name: core.ActionDecrement}},
			OnAccessibilityAction: func(name string) {
				focused.Set(part)
				if name == core.ActionIncrement {
					set(part, 1)
				} else if name == core.ActionDecrement {
					set(part, -1)
				}
			},
			OnPress: func(core.PressEvent) { focused.Set(part) },
			Style: core.Style{FlexGrow: 1, FlexBasis: core.Pt(0), Height: core.Pt(40), AlignItems: core.AlignCenter, JustifyContent: core.JustifyCenter,
				CornerRadius: 10, BorderCurve: core.BorderCurveContinuous, BorderWidth: 2, Transition: quick},
			StyleFunc: func() core.Style {
				ring := core.Color(core.Transparent)
				if focused.Get() == part {
					ring = cx.Palette().Success
				}
				return core.Style{BorderColor: ring, Background: color(cx, "fill")}
			},
			Children: []core.Node{core.Text{ContentFunc: func() string { return fmt.Sprintf("%02d", value()) }, StyleFunc: func() core.Style {
				return core.Style{FontSize: 20, FontWeight: core.FontWeightMedium, FontVariant: core.FontTabularNums, Color: cx.Palette().Text}
			}}}}
	}
	return cell(cx, core.Style{Gap: 8},
		core.Text{ContentFunc: func() string { return text(t.Label) }, StyleFunc: textStyle(cx, m.body, core.FontWeightNormal, false)},
		core.View{TestID: t.TestID, Style: core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 4}, Children: []core.Node{
			segment(0, "hour", func() int { h, _ := t.Value(); return h }),
			core.Text{Content: ":", StyleFunc: textStyle(cx, 20, core.FontWeightMedium, false)},
			segment(1, "minute", func() int { _, mm := t.Value(); return mm }),
		}})
}
