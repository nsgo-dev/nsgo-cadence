package apple

import (
	"math"

	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/icons/lucide"

	"github.com/oneo-dev/test-project-07/look"
	"github.com/oneo-dev/test-project-07/look/internal/plain"
)

// placed draws children where at says, for the components among them to
// take that place's form.
func placed(at place, style core.Style, children []core.Node) core.Node {
	return core.Dynamic(func(cx *core.Scope) core.Node {
		placeKey.Provide(cx, at)
		return core.View{Style: style, Children: children}
	})
}

// raisedKey says a sheet raises what is under it, which takes the
// system's elevated colors.
var raisedKey = core.NewKey[bool]("cadence/apple/raised", false)

// group is rows on a rounded inset group, as UITableView's inset grouped
// style and AppKit's grouped form draw them. The group hides the first
// row's hairline.
func group(cx *core.Scope, children []core.Node) core.Node {
	m := sizes(cx)
	raised := raisedKey.Use(cx)
	return core.View{Style: core.Style{CornerRadius: m.radius, BorderCurve: core.BorderCurveContinuous, Overflow: core.Hidden},
		StyleFunc: func() core.Style {
			s := core.Style{Background: cx.Palette().Surface}
			if raised {
				s.Background = color(cx, "sheetCell")
			}
			if m.mac {
				s.BorderWidth, s.BorderColor = 0.5, cx.Palette().Border
			}
			return s
		},
		Children: []core.Node{placed(inGroup, core.Style{Margin: core.Edges{Top: -0.5}}, children)}}
}

// Section is an inset group of rows under its header: footnote type in
// capitals and the secondary label color on an iPhone and an iPad, and a
// bold label on a Mac, as each system's forms draw it. On a watch it is a
// section of a list.
func (Look) Section(cx *core.Scope, s look.Section) core.Node {
	m := sizes(cx)
	if m.watch {
		return watchSection(cx, s)
	}
	header := core.Show{When: func() bool { return text(s.Title) != "" }, Then: func(cx *core.Scope) core.Node {
		if m.mac {
			return core.Text{ContentFunc: s.Title, Role: core.RoleHeader, Style: core.Style{Padding: core.Edges{Left: 4, Bottom: 2}},
				StyleFunc: textStyle(cx, m.body, core.FontWeightBold, false)}
		}
		return core.Text{ContentFunc: s.Title, Role: core.RoleHeader,
			Style:     core.Style{Padding: core.Edges{Left: m.inset, Right: m.inset}, TextTransform: core.TextTransformUppercase},
			StyleFunc: textStyle(cx, m.footnote, core.FontWeightNormal, true)}
	}}
	return core.View{Style: core.Style{Gap: 8}, Children: []core.Node{header, group(cx, s.Children)}}
}

// rowStyle is a row of a group or of a watch's list, highlighted while
// pressed, or a row elsewhere.
func rowStyle(cx *core.Scope, pressable bool) (core.Style, func() core.Style) {
	m := sizes(cx)
	if placeKey.Use(cx) == inList {
		s := core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 8, MinHeight: core.Pt(m.rowHeight),
			Padding: core.Edges{Top: 6, Bottom: 6, Left: m.inset, Right: m.inset}}
		return s, func() core.Style {
			st := platter(cx, m)
			if pressable {
				st.Pressed = &core.Style{Background: cx.Palette().SurfacePressed}
			}
			return st
		}
	}
	if placeKey.Use(cx) != inGroup {
		return core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: m.inset * 0.75, MinHeight: core.Pt(m.rowHeight)}, nil
	}
	s := core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: m.inset * 0.75, MinHeight: core.Pt(m.rowHeight),
		Padding: core.Edges{Top: 8, Bottom: 8, Left: m.inset, Right: m.inset}}
	if !pressable {
		return s, nil
	}
	return s, func() core.Style { return core.Style{Pressed: &core.Style{Background: cx.Palette().SurfacePressed}} }
}

// markTile is a habit's symbol in white on a rounded square of its color,
// as Settings draws a row's icon.
func markTile(cx *core.Scope, mark func() look.Mark) core.Node {
	m := sizes(cx)
	size, glyph, radius := core.Points(30), core.Points(18), core.Points(8)
	switch {
	case m.mac:
		size, glyph, radius = 22, 13, 6
	case m.watch:
		size, glyph = 24, 15
	}
	return core.View{Style: core.Style{Width: core.Pt(size), Height: core.Pt(size), CornerRadius: radius, BorderCurve: core.BorderCurveContinuous,
		AlignItems: core.AlignCenter, JustifyContent: core.JustifyCenter, FlexShrink: core.NoShrink, Color: core.RGB(0xffffff)},
		StyleFunc: func() core.Style { return core.Style{Background: habitColor(cx, mark().Color)} },
		Children: []core.Node{core.Icon{SVGFunc: func() *core.SVG { return habitIcon(mark().Icon) },
			Style: core.Style{Width: core.Pt(glyph), Height: core.Pt(glyph)}}}}
}

// titled is a row's title over its detail, which shows only when it says
// something.
func titled(cx *core.Scope, title, detail func() string, muted func() bool) core.Node {
	m := sizes(cx)
	return core.View{Style: core.Style{FlexGrow: 1, FlexShrink: core.Shrink(1), Gap: 2}, Children: []core.Node{
		core.Text{ContentFunc: title, StyleFunc: func() core.Style {
			c := cx.Palette().Text
			if muted != nil && muted() {
				c = cx.Palette().TextMuted
			}
			return core.Style{FontSize: m.body, Color: c, Transition: quick}
		}},
		core.Show{When: func() bool { return text(detail) != "" }, Then: func(cx *core.Scope) core.Node {
			return core.Text{ContentFunc: detail, StyleFunc: textStyle(cx, m.small, core.FontWeightNormal, true)}
		}},
	}}
}

// chevron is the disclosure indicator of a row that opens something.
func chevron(cx *core.Scope) core.Node {
	m := sizes(cx)
	return core.View{StyleFunc: func() core.Style { return core.Style{Color: color(cx, "tertiary")} },
		Children: []core.Node{icon(lucide.ChevronRight(), m.body)}}
}

// Row is a row of a group: its mark as a tile, its title over its
// detail, and a disclosure chevron when it opens something.
func (Look) Row(cx *core.Scope, r look.Row) core.Node {
	m := sizes(cx)
	var content []core.Node
	if placeKey.Use(cx) == inGroup {
		content = append(content, separator(cx, separatorLead(m, r.Mark != nil)))
	}
	if r.Mark != nil {
		content = append(content, markTile(cx, r.Mark))
	}
	content = append(content, titled(cx, r.Title, r.Detail, nil))
	style, styleFunc := rowStyle(cx, r.OnPress != nil)
	if r.OnPress == nil {
		return core.View{TestID: r.TestID, Style: style, StyleFunc: styleFunc, Children: content}
	}
	content = append(content, chevron(cx))
	return base.Button{TestID: r.TestID, LabelFunc: r.Title, Style: style, StyleFunc: styleFunc,
		OnPress: func(core.PressEvent) { r.OnPress() }, Children: content}
}

// separatorLead is where a row's hairline starts: under its title, past
// its leading symbol when it has one.
func separatorLead(m metrics, symbol bool) core.Points {
	if !symbol {
		return m.inset
	}
	if m.mac {
		return m.inset + 22 + m.inset*0.75
	}
	return m.inset + 30 + m.inset*0.75
}

// checkCircle is a CheckRow's circle, as Reminders draws it: a ring in
// the habit's color that fills clockwise as the habit is checked in,
// and fills with a checkmark once it is complete.
func checkCircle(cx *core.Scope, r look.CheckRow, done func() bool, tint func() core.Color) core.Node {
	m := sizes(cx)
	size := m.check
	progress := func() float64 {
		if r.Progress == nil {
			return 0
		}
		return min(max(r.Progress(), 0), 1)
	}
	draw := func(d *core.Drawing, s core.Size) {
		dia := float32(min(s.Width, s.Height))
		line := float32(1.5)
		if !m.mac {
			line = 2
		}
		x, y, radius := float32(s.Width)/2, float32(s.Height)/2, (dia-line)/2
		d.SetLineWidth(line).SetLineCap(core.CapRound)
		d.BeginPath().Arc(x, y, radius, 0, 2*math.Pi, false).SetStrokeColor(color(cx, "tertiary")).Stroke()
		if p := float32(progress()); p > 0 {
			start := float32(-math.Pi / 2)
			d.BeginPath().Arc(x, y, radius, start, start+p*2*math.Pi, false).SetStrokeColor(tint()).Stroke()
		}
	}
	return core.View{Style: core.Style{Width: core.Pt(size), Height: core.Pt(size), FlexShrink: core.NoShrink}, Children: []core.Node{
		core.Canvas{Draw: draw, Style: core.Style{FlexGrow: 1}},
		core.View{Style: core.Style{Position: core.Absolute, Top: core.Pt(0), Right: core.Pt(0), Bottom: core.Pt(0), Left: core.Pt(0),
			CornerRadius: size / 2, AlignItems: core.AlignCenter, JustifyContent: core.JustifyCenter, Color: core.RGB(0xffffff),
			Transition: core.Transition{Duration: 250_000_000, Easing: core.EaseOut}},
			StyleFunc: func() core.Style {
				if done() {
					return core.Style{Background: tint(), Opacity: core.Alpha(1), Transform: core.Transform{Scale: 1}}
				}
				return core.Style{Background: tint(), Opacity: core.Alpha(0), Transform: core.Transform{Scale: 0.6}}
			},
			Children: []core.Node{icon(lucide.Check(), size*0.6)}},
	}}
}

// CheckRow is a reminder: a circle in the habit's color, its symbol and
// title over its detail, dimmed once complete, and an info button that
// edits it.
func (Look) CheckRow(cx *core.Scope, r look.CheckRow) core.Node {
	m := sizes(cx)
	done := func() bool { return r.Done != nil && r.Done() }
	tint := func() core.Color {
		if r.Mark == nil {
			return cx.Palette().Accent
		}
		return habitColor(cx, r.Mark().Color)
	}
	title := []core.Node{}
	// A watch's row keeps its narrow width for the title; the circle
	// already shows the habit's color.
	if r.Mark != nil && !m.watch {
		title = append(title, core.View{StyleFunc: func() core.Style { return core.Style{Color: tint()} }, Children: []core.Node{
			core.Icon{SVGFunc: func() *core.SVG { return habitIcon(r.Mark().Icon) }, Style: core.Style{Width: core.Pt(m.small), Height: core.Pt(m.small)}},
		}})
	}
	title = append(title, titled(cx, r.Title, r.Detail, done))
	style, styleFunc := rowStyle(cx, false)
	var content []core.Node
	if placeKey.Use(cx) == inGroup {
		content = append(content, separator(cx, m.inset+m.check+m.inset*0.75))
	}
	infoSize := core.Points(44)
	switch {
	case m.mac:
		infoSize = 24
	case m.watch:
		infoSize = 28
	}
	content = append(content,
		core.View{TestID: r.TestID, Role: core.RoleCheckbox, LabelFunc: r.Title, Checked: done,
			OnPress: func(core.PressEvent) { cx.AnimateLayout(spring); r.OnPress() },
			Style:   core.Style{FlexGrow: 1, FlexShrink: core.Shrink(1), Direction: core.Row, AlignItems: core.AlignCenter, Gap: m.inset * 0.75}, Children: []core.Node{
				checkCircle(cx, r, done, tint),
				core.View{Style: core.Style{FlexGrow: 1, FlexShrink: core.Shrink(1), Direction: core.Row, AlignItems: core.AlignCenter, Gap: 8}, Children: title},
			}},
		base.Button{TestID: r.TestID + "-edit", LabelFunc: r.EditLabel, OnPress: func(core.PressEvent) { r.OnEdit() },
			Style: core.Style{Width: core.Pt(infoSize), Height: core.Pt(infoSize), Margin: core.Edges{Right: -(infoSize - m.body - 4) / 2},
				AlignItems: core.AlignCenter, JustifyContent: core.JustifyCenter, Transition: quick},
			StyleFunc: func() core.Style {
				return core.Style{Color: cx.Palette().Accent, Pressed: &core.Style{Opacity: core.Alpha(0.4)}}
			},
			Children: []core.Node{icon(lucide.Info(), m.body+4)}},
	)
	return core.View{Style: style, StyleFunc: styleFunc, Children: content}
}

// Button is a button in the form of where it is: a capsule of Liquid
// Glass in a toolbar, a circle for a symbol, tinted with the accent for
// the primary action; a row of tinted text in a group, red for a
// destructive one; and a large capsule elsewhere, filled with the accent
// for the primary action. On a watch each is a capsule as wide as the
// screen, a page's action a row of its symbol in the tint and its words.
// One that confirms asks with the system's alert.
func (Look) Button(cx *core.Scope, b look.Button) core.Node {
	m := sizes(cx)
	at := placeKey.Use(cx)
	var svg *core.SVG
	if sym, ok := symbols[b.Icon]; ok {
		svg = sym.svg()
	}
	press := func(core.PressEvent) { plain.Confirmed(cx, b) }
	disabled := func() bool { return b.Disabled != nil && b.Disabled() }
	label := core.Text{ContentFunc: b.Text, MaxLines: 1}
	dim := func(s core.Style) core.Style {
		if disabled() {
			s.Opacity = core.Alpha(0.35)
		}
		s.Pressed = &core.Style{Opacity: core.Alpha(0.6)}
		return s
	}

	switch at {
	case inToolbar:
		if m.watch {
			children := []core.Node{label}
			if svg != nil {
				children = append([]core.Node{core.View{StyleFunc: func() core.Style { return core.Style{Color: cx.Palette().Accent} },
					Children: []core.Node{icon(svg, m.body+2)}}}, children...)
			}
			return base.Button{TestID: b.TestID, LabelFunc: b.Text, Disabled: b.Disabled, OnPress: press,
				Style: core.Style{MinHeight: core.Pt(m.control), Direction: core.Row, AlignItems: core.AlignCenter, Gap: 8,
					Padding: core.Edges{Left: m.inset, Right: m.inset}, FontSize: m.body, Transition: quick},
				StyleFunc: func() core.Style {
					s := platter(cx, m)
					s.CornerRadius, s.Color = m.control/2, cx.Palette().Text
					return dim(s)
				},
				Children: children}
		}
		size := core.Points(44)
		if m.mac {
			size = 28
		}
		style := core.Style{Height: core.Pt(size), MinWidth: core.Pt(size), Direction: core.Row, AlignItems: core.AlignCenter, JustifyContent: core.JustifyCenter,
			Gap: 6, Padding: core.Edges{Left: size * 0.35, Right: size * 0.35}, FontSize: m.body, FontWeight: core.FontWeightMedium, Transition: quick}
		children := []core.Node{label}
		if svg != nil {
			// A symbol says the action alone, as a toolbar's does.
			children = []core.Node{icon(svg, size*0.45)}
			style.Width, style.Padding = core.Pt(size), core.Edges{}
		}
		return base.Button{TestID: b.TestID, LabelFunc: b.Text, Disabled: b.Disabled, OnPress: press, Style: style,
			StyleFunc: func() core.Style {
				s := glass(cx, size/2, true)()
				s.ShadowRadius, s.ShadowColor = 8, core.RGBA(0, 0.08)
				s.Color = cx.Palette().Text
				if b.Kind == look.ButtonPrimary && svg == nil {
					s.GlassEffect, s.BackdropFilters = core.GlassNone, nil
					s.Background, s.Color, s.FontWeight = cx.Palette().Accent, cx.Palette().AccentText, core.FontWeightSemibold
				}
				return dim(s)
			},
			Children: children}

	case inGroup:
		align := core.JustifyStart
		if b.Kind == look.ButtonDestructive {
			align = core.JustifyCenter
		}
		return base.Button{TestID: b.TestID, LabelFunc: b.Text, Disabled: b.Disabled, OnPress: press,
			Style: core.Style{MinHeight: core.Pt(m.rowHeight), Direction: core.Row, AlignItems: core.AlignCenter, JustifyContent: align, Gap: 8,
				Padding: core.Edges{Left: m.inset, Right: m.inset}, FontSize: m.body},
			StyleFunc: func() core.Style {
				c := cx.Palette().Accent
				if b.Kind == look.ButtonDestructive {
					c = cx.Palette().Danger
				}
				s := dim(core.Style{Color: c})
				s.Pressed = &core.Style{Background: cx.Palette().SurfacePressed}
				return s
			},
			Children: []core.Node{separator(cx, m.inset), label}}
	}

	style := core.Style{Height: core.Pt(m.control), MinWidth: core.Pt(m.control * 2.6), Direction: core.Row, AlignItems: core.AlignCenter,
		JustifyContent: core.JustifyCenter, Gap: 8, Padding: core.Edges{Left: m.control * 0.5, Right: m.control * 0.5},
		CornerRadius: m.control / 2, BorderCurve: core.BorderCurveContinuous, FontSize: m.body, FontWeight: core.FontWeightSemibold, Transition: quick}
	switch {
	case m.mac:
		style.MinWidth, style.Padding, style.FontWeight = core.Pt(80), core.Edges{Left: 14, Right: 14}, core.FontWeightNormal
	case m.watch:
		style.MinWidth, style.Padding, style.FontWeight = core.Pt(0), core.Edges{Left: 8, Right: 8}, core.FontWeightMedium
	}
	children := []core.Node{label}
	if svg != nil {
		children = append([]core.Node{icon(svg, m.body)}, children...)
	}
	return base.Button{TestID: b.TestID, LabelFunc: b.Text, Disabled: b.Disabled, OnPress: press, Style: style,
		StyleFunc: func() core.Style {
			p := cx.Palette()
			var s core.Style
			switch b.Kind {
			case look.ButtonPrimary:
				s = core.Style{Background: p.Accent, Color: p.AccentText}
			case look.ButtonDestructive:
				s = core.Style{Background: p.Danger.Faded(0.15), Color: p.Danger}
			default:
				s = glass(cx, m.control/2, true)()
				s.ShadowRadius, s.ShadowColor, s.Color = 8, core.RGBA(0, 0.06), p.Text
				if m.watch {
					s = platter(cx, m)
					s.CornerRadius, s.Color = m.control/2, p.Text
				}
			}
			return dim(s)
		},
		Children: children}
}

// Actions is a row of buttons: large capsules side by side, centered on
// the page, or in a group as a row of their own; on a watch, sharing the
// screen's width.
func (Look) Actions(cx *core.Scope, a look.Actions) core.Node {
	m := sizes(cx)
	if m.watch {
		// Side by side, sharing the screen's width, as a watch's are.
		var cells []core.Node
		for _, c := range a.Children {
			cells = append(cells, core.View{Style: core.Style{FlexGrow: 1, FlexBasis: core.Pt(0), MinWidth: core.Pt(0)}, Children: []core.Node{c}})
		}
		return placed(onPage, core.Style{Direction: core.Row, Gap: 6, Padding: core.Edges{Top: 4}}, cells)
	}
	row := core.Style{Direction: core.Row, Wrap: core.Wrap, JustifyContent: core.JustifyCenter, AlignItems: core.AlignCenter, Gap: 12}
	if placeKey.Use(cx) != inGroup {
		return placed(onPage, row, a.Children)
	}
	if m.mac {
		row.JustifyContent = core.JustifyEnd
	}
	return core.View{Style: core.Style{Padding: core.Edges{Top: 10, Bottom: 10, Left: m.inset, Right: m.inset}}, Children: []core.Node{
		separator(cx, m.inset),
		placed(onPage, row, a.Children),
	}}
}

// Empty is the system's unavailable content view: a bold title over its
// detail, centered in the space left.
func (Look) Empty(cx *core.Scope, e look.Empty) core.Node {
	m := sizes(cx)
	title, room, side := core.Points(22), core.Points(96), core.Points(24)
	switch {
	case m.mac:
		title = 17
	case m.watch:
		title, room, side = 17, 32, 8
	}
	return core.View{TestID: e.TestID, Style: core.Style{AlignItems: core.AlignCenter, JustifyContent: core.JustifyCenter, Gap: 6,
		Padding: core.Edges{Top: room, Bottom: room, Left: side, Right: side}}, Children: []core.Node{
		core.Text{ContentFunc: e.Title, StyleFunc: textStyle(cx, title, core.FontWeightBold, false), Style: core.Style{TextAlign: core.TextAlignCenter}},
		core.Show{When: func() bool { return text(e.Detail) != "" }, Then: func(cx *core.Scope) core.Node {
			return core.Text{ContentFunc: e.Detail, StyleFunc: textStyle(cx, m.small, core.FontWeightNormal, true), Style: core.Style{TextAlign: core.TextAlignCenter}}
		}},
	}}
}

// split is a sheet's actions: the primary ones, which finish its task,
// and the others.
func split(actions []core.Node) (primary, others []core.Node) {
	for _, a := range actions {
		if b, ok := a.(look.Button); ok && b.Kind == look.ButtonPrimary {
			primary = append(primary, a)
		} else {
			others = append(others, a)
		}
	}
	return primary, others
}

// Sheet is UIKit's own sheet on an iPhone and its form sheet on an iPad,
// its title between the actions in a toolbar, the others leading and the
// primary trailing, above its rows in a group. On a Mac it is a sheet
// over the window, its actions at its bottom's trailing end, the
// primary last. On a watch it covers the whole screen.
func (Look) Sheet(cx *core.Scope, s look.Sheet) core.Node {
	m := sizes(cx)
	if m.watch {
		return watchSheet(cx, s)
	}
	primary, others := split(s.Actions)
	change := func(open bool, _ base.Reason) {
		if !open && s.OnClose != nil {
			s.OnClose()
		}
	}
	body := core.Scroll{Style: core.Style{FlexGrow: 1, FlexShrink: core.Shrink(1)}, Children: []core.Node{
		core.View{Style: core.Style{Padding: core.Edges{Top: 8, Bottom: 24, Left: m.margin, Right: m.margin}, PaddingEnv: core.EnvEdges{Bottom: core.EnvSafeArea}},
			Children: []core.Node{core.Dynamic(func(cx *core.Scope) core.Node { raisedKey.Provide(cx, true); return group(cx, s.Children) })}},
	}}

	if m.mac {
		return base.Dialog{TestID: s.TestID, Open: s.Open, OnOpenChange: change, LabelFunc: s.Title,
			BackdropStyleFunc: func() core.Style { return core.Style{Background: core.RGBA(0, 0.18)} },
			PopupStyle: core.Style{Width: core.Pt(480), MaxWidth: core.Pct(92), CornerRadius: 20, BorderCurve: core.BorderCurveContinuous, Overflow: core.Hidden,
				ShadowColor: core.RGBA(0, 0.3), ShadowOffset: core.Point{Y: 12}, ShadowRadius: 40},
			PopupStyleFunc: func() core.Style {
				return core.Style{Background: color(cx, "sheet"), Color: cx.Palette().Text,
					MaxHeight: core.Pt(max(cx.Env().Window().Height-80, 240))}
			},
			StartingStyle: core.Style{Opacity: core.Alpha(0), Transform: core.Transform{TranslateY: -24}, Transition: quick},
			EndingStyle:   core.Style{Opacity: core.Alpha(0), Transform: core.Transform{TranslateY: -24}, Transition: quick},
			Children: []core.Node{
				core.Text{ContentFunc: s.Title, Role: core.RoleHeader, Style: core.Style{Padding: core.Edges{Top: 20, Left: 24, Right: 24, Bottom: 4}},
					StyleFunc: textStyle(cx, 15, core.FontWeightBold, false)},
				body,
				placed(onPage, core.Style{Direction: core.Row, JustifyContent: core.JustifyEnd, Gap: 10, Padding: core.Edges{Left: 24, Right: 24, Bottom: 20}},
					append(others, primary...)),
			}}
	}

	presentation := core.ModalPageSheet
	if cx.Env().Idiom() == core.IdiomTablet {
		presentation = core.ModalFormSheet
	}
	return base.Dialog{TestID: s.TestID, Open: s.Open, OnOpenChange: change, LabelFunc: s.Title, Presentation: presentation,
		LayerStyle: core.Style{JustifyContent: core.JustifyStart, AlignItems: core.AlignStretch},
		PopupStyle: core.Style{FlexGrow: 1},
		PopupStyleFunc: func() core.Style {
			return core.Style{Background: color(cx, "sheet"), Color: cx.Palette().Text}
		},
		Children: []core.Node{
			core.View{Style: core.Style{Height: core.Pt(60), Direction: core.Row, AlignItems: core.AlignCenter, Padding: core.Edges{Left: 16, Right: 16, Top: 8}}, Children: []core.Node{
				placed(inToolbar, core.Style{Direction: core.Row, Gap: 8, FlexGrow: 1, FlexBasis: core.Pt(0)}, others),
				core.Text{ContentFunc: s.Title, Role: core.RoleHeader, MaxLines: 1, StyleFunc: textStyle(cx, m.body, core.FontWeightSemibold, false)},
				placed(inToolbar, core.Style{Direction: core.Row, Gap: 8, FlexGrow: 1, FlexBasis: core.Pt(0), JustifyContent: core.JustifyEnd}, primary),
			}},
			body,
		}}
}
