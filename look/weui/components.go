package weui

import (
	"math"

	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/core"

	"github.com/oneo-dev/test-project-07/look"
	"github.com/oneo-dev/test-project-07/look/internal/plain"
)

// inSheetKey says the components below are in a half-screen dialog, on
// the cells' own white, where groups need no lines of their own.
var inSheetKey = core.NewKey[bool]("cadence/weui/sheet", false)

// cells is WeUI's group of cells: full width on BG-2 between hairlines,
// a separator above each cell but the first, which the group hides.
func cells(cx *core.Scope, children []core.Node) core.Node {
	sheet := inSheetKey.Use(cx)
	return core.View{Style: core.Style{Overflow: core.Hidden},
		StyleFunc: func() core.Style {
			if sheet {
				return core.Style{}
			}
			return core.Style{Background: color(cx, "bg2"), Borders: core.Edges{Top: hairline, Bottom: hairline}, BorderColor: color(cx, "fg3")}
		},
		Children: []core.Node{placed(inCells, core.Style{Margin: core.Edges{Top: -hairline}}, children)}}
}

// separator is the line above a cell, from lead points in.
func separator(cx *core.Scope, lead core.Points) core.Node {
	return core.View{PointerEvents: core.PointerEventsNone,
		Style:     core.Style{Position: core.Absolute, Top: core.Pt(0), Right: core.Pt(0), Left: core.Pt(lead), Height: core.Pt(hairline)},
		StyleFunc: func() core.Style { return core.Style{Background: color(cx, "fg3")} }}
}

// cellStyle is a cell's height and padding.
func cellStyle() core.Style {
	return core.Style{MinHeight: core.Pt(cellHeight), Direction: core.Row, AlignItems: core.AlignCenter, Gap: gap,
		Padding: core.Edges{Top: 12, Bottom: 12, Left: gap, Right: gap}}
}

// cell is content laid out as a cell, with its separator lead points in,
// or as style says elsewhere.
func cell(cx *core.Scope, style core.Style, lead core.Points, children ...core.Node) core.Node {
	if placeKey.Use(cx) != inCells {
		return core.View{Style: style, Children: children}
	}
	return core.View{Style: cellStyle().Merge(style), Children: append([]core.Node{separator(cx, lead)}, children...)}
}

// groupTitle is WeUI's title over a group of cells, a header for a
// section's and the group's label for a choice's.
func groupTitle(cx *core.Scope, f func() string, role core.Role) core.Node {
	return core.Text{ContentFunc: f, Role: role,
		Style:     core.Style{Padding: core.Edges{Top: 16, Bottom: 4, Left: gap, Right: gap}, LineHeightMultiple: 1.4},
		StyleFunc: textStyle(cx, tips, core.FontWeightNormal, "fg1")}
}

// standsAlone reports whether c draws a group of its own rather than a
// cell: a choice, under its title, or the buttons of a button area.
func standsAlone(c core.Node) bool {
	switch c.(type) {
	case look.Actions, look.Choice, look.MarkChoice:
		return true
	}
	return false
}

// groups lays children out as WeUI's groups of cells, each 8 points under
// what is above it, with what stands alone between them.
func groups(cx *core.Scope, children []core.Node) []core.Node {
	var out, run []core.Node
	flush := func() {
		if len(run) > 0 {
			out = append(out, core.View{Style: core.Style{Margin: core.Edges{Top: 8}}, Children: []core.Node{cells(cx, run)}})
			run = nil
		}
	}
	for _, c := range children {
		if standsAlone(c) {
			flush()
			out = append(out, c)
			continue
		}
		run = append(run, c)
	}
	flush()
	return out
}

// Section is a group of cells under WeUI's group title. A choice and the
// buttons that act on the group stand apart from it.
func (Look) Section(cx *core.Scope, s look.Section) core.Node {
	children := []core.Node{core.Show{When: func() bool { return text(s.Title) != "" }, Then: func(cx *core.Scope) core.Node {
		// The group sits right under its title.
		return core.View{Style: core.Style{Margin: core.Edges{Bottom: -8}}, Children: []core.Node{groupTitle(cx, s.Title, core.RoleHeader)}}
	}}}
	return core.View{Children: append(children, groups(cx, s.Children)...)}
}

// square is a habit's symbol in white on a rounded square of its color,
// as WeChat draws the entries of its lists.
func square(cx *core.Scope, mark func() look.Mark) core.Node {
	return core.View{Style: core.Style{Width: core.Pt(avatar), Height: core.Pt(avatar), CornerRadius: avatarRadius, FlexShrink: core.NoShrink,
		AlignItems: core.AlignCenter, JustifyContent: core.JustifyCenter},
		StyleFunc: func() core.Style {
			return core.Style{Background: habitColor(cx, mark().Color), Color: color(cx, "onBrand")}
		},
		Children: []core.Node{core.Icon{SVGFunc: func() *core.SVG { return habitIcon(mark().Icon) },
			Style: core.Style{Width: core.Pt(24), Height: core.Pt(24)}}}}
}

// titled is a cell's title over its description, which shows only when
// it says something.
func titled(cx *core.Scope, title, detail func() string) core.Node {
	return core.View{Style: core.Style{FlexGrow: 1, FlexShrink: core.Shrink(1), Gap: 2}, Children: []core.Node{
		core.Text{ContentFunc: title, StyleFunc: textStyle(cx, body, core.FontWeightNormal, "fg0")},
		core.Show{When: func() bool { return text(detail) != "" }, Then: func(cx *core.Scope) core.Node {
			return core.Text{ContentFunc: detail, StyleFunc: textStyle(cx, tips, core.FontWeightNormal, "fg1")}
		}},
	}}
}

// arrow is the arrow of a cell that opens something.
func arrow(cx *core.Scope) core.Node {
	return core.View{StyleFunc: func() core.Style { return core.Style{Color: color(cx, "fg2")} },
		Children: []core.Node{icon(svg("arrow"), 12, 24)}}
}

// pressedCell is a cell's background while pressed.
func pressedCell(cx *core.Scope) *core.Style {
	return &core.Style{Background: color(cx, "cellActive")}
}

// Row is a cell: its mark as a square, its title over its description,
// and WeUI's arrow when it opens something, darkened while pressed.
func (Look) Row(cx *core.Scope, r look.Row) core.Node {
	var content []core.Node
	lead := gap
	if r.Mark != nil {
		content = append(content, square(cx, r.Mark))
		lead = gap + avatar + gap
	}
	content = append(content, titled(cx, r.Title, r.Detail))
	if r.OnPress != nil {
		content = append(content, arrow(cx))
	}
	style := core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: gap}
	if placeKey.Use(cx) == inCells {
		style = cellStyle()
		content = append([]core.Node{separator(cx, lead)}, content...)
	}
	if r.OnPress == nil {
		return core.View{TestID: r.TestID, Style: style, Children: content}
	}
	return base.Button{TestID: r.TestID, LabelFunc: r.Title, Style: style,
		StyleFunc: func() core.Style { return core.Style{Pressed: pressedCell(cx)} },
		OnPress:   func(core.PressEvent) { r.OnPress() }, Children: content}
}

// checkbox is WeUI's round checkbox: a thin ring, which an arc of WeChat's
// green fills as a habit is checked in, and a green disc with a white
// check once it is complete.
func checkbox(cx *core.Scope, r look.CheckRow, done func() bool) core.Node {
	const size core.Points = 24
	progress := func() float64 {
		if r.Progress == nil {
			return 0
		}
		return min(max(r.Progress(), 0), 1)
	}
	ring := func(d *core.Drawing, s core.Size) {
		if done() {
			return
		}
		const line = float32(1.2)
		x, y := float32(s.Width)/2, float32(s.Height)/2
		radius := (float32(min(s.Width, s.Height)) - line) / 2
		d.SetLineWidth(line)
		d.BeginPath().Arc(x, y, radius, 0, 2*math.Pi, false).SetStrokeColor(color(cx, "fg2")).Stroke()
		if p := float32(progress()); p > 0 {
			top := float32(-math.Pi / 2)
			d.SetLineWidth(2).SetLineCap(core.CapRound)
			d.BeginPath().Arc(x, y, radius-0.4, top, top+p*2*math.Pi, false).SetStrokeColor(color(cx, "brand")).Stroke()
		}
	}
	return core.View{Style: core.Style{Width: core.Pt(size), Height: core.Pt(size), FlexShrink: core.NoShrink}, Children: []core.Node{
		core.Canvas{Draw: ring, Style: core.Style{FlexGrow: 1}},
		core.Show{When: done, Then: func(cx *core.Scope) core.Node {
			return core.View{Style: core.Style{Position: core.Absolute, Top: core.Pt(0), Right: core.Pt(0), Bottom: core.Pt(0), Left: core.Pt(0),
				CornerRadius: size / 2, AlignItems: core.AlignCenter, JustifyContent: core.JustifyCenter},
				StyleFunc: func() core.Style { return core.Style{Background: color(cx, "brand"), Color: color(cx, "onBrand")} },
				Children:  []core.Node{icon(svg("checked"), 16, 16)}}
		}},
	}}
}

// iconButton is WeUI's icon button: a glyph in a 44-point target, faded
// while pressed.
func iconButton(cx *core.Scope, testID string, label func() string, disabled func() bool, s *core.SVG, role string, press func()) core.Node {
	return base.Button{TestID: testID, LabelFunc: label, Disabled: disabled, OnPress: func(core.PressEvent) { press() },
		Style: core.Style{Width: core.Pt(44), Height: core.Pt(44), AlignItems: core.AlignCenter, JustifyContent: core.JustifyCenter, FlexShrink: core.NoShrink},
		StyleFunc: func() core.Style {
			st := core.Style{Color: color(cx, role), Pressed: &core.Style{Opacity: core.Alpha(0.5)}}
			if disabled != nil && disabled() {
				st.Color = color(cx, "fg4")
			}
			return st
		},
		Children: []core.Node{icon(s, 24, 24)}}
}

// CheckRow is a cell of WeUI's checkbox list, as WeChat picks contacts:
// the round checkbox, the habit's square, its title over its progress,
// and an icon button at the end that edits it.
func (Look) CheckRow(cx *core.Scope, r look.CheckRow) core.Node {
	done := func() bool { return r.Done != nil && r.Done() }
	mark := func() look.Mark {
		if r.Mark == nil {
			return look.Mark{}
		}
		return r.Mark()
	}
	return core.View{Style: core.Style{Direction: core.Row, AlignItems: core.AlignCenter, MinHeight: core.Pt(64)}, Children: []core.Node{
		separator(cx, gap+24+gap+avatar+12),
		core.View{TestID: r.TestID, Role: core.RoleCheckbox, LabelFunc: r.Title, Checked: done,
			OnPress: func(core.PressEvent) { r.OnPress() },
			Style: core.Style{FlexGrow: 1, FlexShrink: core.Shrink(1), Direction: core.Row, AlignItems: core.AlignCenter,
				Padding: core.Edges{Top: 12, Bottom: 12, Left: gap}},
			StyleFunc: func() core.Style { return core.Style{Pressed: pressedCell(cx)} },
			Children: []core.Node{
				checkbox(cx, r, done),
				core.View{Style: core.Style{Margin: core.Edges{Left: gap, Right: 12}}, Children: []core.Node{square(cx, mark)}},
				titled(cx, r.Title, r.Detail),
			}},
		core.View{Style: core.Style{Padding: core.Edges{Left: 4, Right: 6}}, Children: []core.Node{
			iconButton(cx, r.TestID+"-edit", r.EditLabel, nil, svg("square-pen"), "fg1", func() { r.OnEdit() }),
		}},
	}}
}

// Button is a button in the form of where it is: an icon button beside
// the page's title; a cell of its centered label in a group of cells, red
// when it deletes; and elsewhere WeUI's button, green for the primary
// action, red for a destructive one and grey for the others. One that
// confirms asks with WeChat's own modal.
func (Look) Button(cx *core.Scope, b look.Button) core.Node {
	press := func(core.PressEvent) { plain.Confirmed(cx, b) }
	disabled := func() bool { return b.Disabled != nil && b.Disabled() }
	label := core.Text{ContentFunc: b.Text, MaxLines: 1, Style: core.Style{FontSize: body, FontWeight: core.FontWeightMedium, TextAlign: core.TextAlignCenter}}

	switch placeKey.Use(cx) {
	case inHeader:
		if s := iconOf(b.Icon); s != nil {
			return iconButton(cx, b.TestID, b.Text, b.Disabled, s, "fg0", func() { plain.Confirmed(cx, b) })
		}
	case inCells:
		return base.Button{TestID: b.TestID, LabelFunc: b.Text, Disabled: b.Disabled, OnPress: press,
			Style: cellStyle().Merge(core.Style{JustifyContent: core.JustifyCenter}),
			StyleFunc: func() core.Style {
				st := core.Style{Color: color(cx, "link"), Pressed: pressedCell(cx)}
				switch {
				case disabled():
					st.Color = color(cx, "fg4")
				case b.Kind == look.ButtonDestructive:
					st.Color = color(cx, "red")
				case b.Kind == look.ButtonPrimary:
					st.Color = color(cx, "brand")
				}
				return st
			},
			Children: []core.Node{separator(cx, 0), label}}
	}

	return base.Button{TestID: b.TestID, LabelFunc: b.Text, Disabled: b.Disabled, OnPress: press,
		Style: core.Style{MinWidth: core.Pt(buttonWidth), MaxWidth: core.Pt(280), Height: core.Pt(buttonHeight), AlignSelf: core.AlignCenter,
			Direction: core.Row, AlignItems: core.AlignCenter, JustifyContent: core.JustifyCenter, Padding: core.Edges{Left: 24, Right: 24},
			CornerRadius: buttonRadius},
		StyleFunc: func() core.Style {
			st := core.Style{Background: color(cx, "fg5"), Color: color(cx, "fg0"), Pressed: &core.Style{Background: color(cx, "defaultPressed")}}
			switch {
			case disabled():
				st.Background, st.Color, st.Pressed = color(cx, "fg5"), color(cx, "fg4"), nil
			case b.Kind == look.ButtonPrimary:
				st.Background, st.Color = color(cx, "brand"), color(cx, "onBrand")
				st.Pressed = &core.Style{Background: color(cx, "brandPressed")}
			case b.Kind == look.ButtonDestructive:
				st.Background, st.Color = color(cx, "red"), color(cx, "onBrand")
				st.Pressed = &core.Style{Background: color(cx, "redPressed")}
			}
			return st
		},
		Children: []core.Node{label}}
}

// Actions is WeUI's button area: the buttons stacked and centered, 16
// points apart, under what they act on.
func (Look) Actions(cx *core.Scope, a look.Actions) core.Node {
	return placed(inButtons, core.Style{Gap: 16, AlignItems: core.AlignCenter, Padding: core.Edges{Top: 32, Bottom: 8, Left: gap, Right: gap}}, a.Children)
}

// Empty is its title over its detail, in WeUI's quieter text colors,
// centered in the space left.
func (Look) Empty(cx *core.Scope, e look.Empty) core.Node {
	return core.View{TestID: e.TestID, Style: core.Style{AlignItems: core.AlignCenter, JustifyContent: core.JustifyCenter, Gap: 8,
		Padding: core.Edges{Top: 120, Bottom: 120, Left: 32, Right: 32}}, Children: []core.Node{
		core.Text{ContentFunc: e.Title, StyleFunc: textStyle(cx, body, core.FontWeightNormal, "fg1"), Style: core.Style{TextAlign: core.TextAlignCenter}},
		core.Show{When: func() bool { return text(e.Detail) != "" }, Then: func(cx *core.Scope) core.Node {
			return core.Text{ContentFunc: e.Detail, StyleFunc: textStyle(cx, tips, core.FontWeightNormal, "fg2"), Style: core.Style{TextAlign: core.TextAlignCenter}}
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

// Sheet is WeUI's large half-screen dialog: it slides up from the bottom
// over the mask with its top corners rounded, its title centered with a
// cross at the start that goes back, its form as groups of cells, and the
// primary buttons at its foot.
func (Look) Sheet(cx *core.Scope, s look.Sheet) core.Node {
	primary, others := split(s.Actions)
	var closers []core.Node
	for _, a := range others {
		if b, ok := a.(look.Button); ok {
			closers = append(closers, iconButton(cx, b.TestID, b.Text, b.Disabled, svg("close"), "fg0", func() { plain.Confirmed(cx, b) }))
			continue
		}
		primary = append(primary, a)
	}
	change := func(open bool, _ base.Reason) {
		if !open && s.OnClose != nil {
			s.OnClose()
		}
	}
	return base.Sheet{TestID: s.TestID, Open: s.Open, OnOpenChange: change, LabelFunc: s.Title, CloseOnSwipe: true,
		BackdropStyle:     core.Style{Transition: fade},
		BackdropStyleFunc: func() core.Style { return core.Style{Background: color(cx, "mask")} },
		PopupStyle: core.Style{Width: core.Pct(100), MaxWidth: core.Pt(maxWidth), AlignSelf: core.AlignCenter, Overflow: core.Hidden,
			CornerRadii: core.Corners{TopLeft: dialogRadius, TopRight: dialogRadius}},
		PopupStyleFunc: func() core.Style {
			env := cx.Env()
			return core.Style{Background: color(cx, "bg2"), Color: color(cx, "fg0"),
				Height: core.Pt(max(env.Window().Height-env.SafeArea().Top-16, 320))}
		},
		StartingStyle: core.Style{Transform: core.Transform{TranslateY: 1000}, Transition: slide},
		EndingStyle:   core.Style{Transform: core.Transform{TranslateY: 1000}, Transition: slide},
		Children: []core.Node{core.Dynamic(func(cx *core.Scope) core.Node {
			inSheetKey.Provide(cx, true)
			// The title stays centered between the cross and a space as
			// wide as it.
			side := func(children []core.Node) core.Node {
				return core.View{Style: core.Style{Width: core.Pt(44), Direction: core.Row}, Children: children}
			}
			return core.View{Style: core.Style{FlexGrow: 1}, Children: []core.Node{
				core.View{Style: core.Style{MinHeight: core.Pt(64), Direction: core.Row, AlignItems: core.AlignCenter, Padding: core.Edges{Left: 12, Right: 12}},
					Children: []core.Node{
						side(closers),
						core.Text{ContentFunc: s.Title, Role: core.RoleHeader, MaxLines: 1,
							Style:     core.Style{FlexGrow: 1, FlexShrink: core.Shrink(1), TextAlign: core.TextAlignCenter, Padding: core.Edges{Left: 8, Right: 8}},
							StyleFunc: textStyle(cx, dialogTitle, core.FontWeightMedium, "fg0")},
						side(nil),
					}},
				core.Scroll{Style: core.Style{FlexGrow: 1, FlexShrink: core.Shrink(1)}, Children: []core.Node{
					content(core.Style{Padding: core.Edges{Bottom: 24}}, groups(cx, s.Children)),
				}},
				placed(inButtons, core.Style{Direction: core.Row, JustifyContent: core.JustifyCenter, Gap: 16, Padding: core.Edges{Top: 16, Bottom: 24},
					PaddingEnv: core.EnvEdges{Bottom: core.EnvSafeArea}}, primary),
			}}
		})}}
}
