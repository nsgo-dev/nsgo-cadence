package material

import (
	"math"

	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/core"

	"github.com/oneo-dev/test-project-07/look"
	"github.com/oneo-dev/test-project-07/look/internal/plain"
)

// Material 3 Expressive's segmented list: items on containers of their
// own, a little apart, the group's outer corners large and its inner
// ones small.
const (
	listOuter core.Points = 20
	listInner core.Points = 4
	listGap   core.Points = 2
)

// item is content laid out as an item of a list, on its own container,
// or as it is elsewhere.
func item(cx *core.Scope, style core.Style, children ...core.Node) core.Node {
	if placeKey.Use(cx) != inList {
		return core.View{Style: style, Children: children}
	}
	return core.View{Style: itemStyle().Merge(style), StyleFunc: func() core.Style {
		return core.Style{Background: color(cx, "surfaceContainer")}
	}, Children: children}
}

// itemStyle is a list item's padding, height and corners.
func itemStyle() core.Style {
	return core.Style{MinHeight: core.Pt(56), JustifyContent: core.JustifyCenter, CornerRadius: listInner,
		Padding: core.Edges{Top: 12, Bottom: 12, Left: 16, Right: 16}}
}

// Section is a segmented list under its header, in title small type and
// the primary color, as Android's Settings heads its groups.
func (Look) Section(cx *core.Scope, s look.Section) core.Node {
	header := core.Show{When: func() bool { return text(s.Title) != "" }, Then: func(cx *core.Scope) core.Node {
		return core.Text{ContentFunc: s.Title, Role: core.RoleHeader, Style: core.Style{Padding: core.Edges{Left: 16, Right: 16}},
			StyleFunc: textStyle(cx, titleSmall, core.FontWeightMedium, "primary")}
	}}
	return core.View{Style: core.Style{Gap: 8}, Children: []core.Node{header,
		placed(inList, core.Style{Gap: listGap, CornerRadius: listOuter, Overflow: core.Hidden}, s.Children)}}
}

// avatar is a habit's symbol in its color on a circle of its container's.
func avatar(cx *core.Scope, mark func() look.Mark) core.Node {
	return core.View{Style: core.Style{Width: core.Pt(40), Height: core.Pt(40), CornerRadius: 20, FlexShrink: core.NoShrink,
		AlignItems: core.AlignCenter, JustifyContent: core.JustifyCenter},
		StyleFunc: func() core.Style {
			m := mark()
			return core.Style{Background: habitColor(cx, m.Color, true), Color: habitColor(cx, m.Color, false)}
		},
		Children: []core.Node{core.Icon{SVGFunc: func() *core.SVG { return habitSymbol(mark().Icon) },
			Style: core.Style{Width: core.Pt(24), Height: core.Pt(24)}}}}
}

// headlined is a list item's headline over its supporting text, which
// shows only when it says something.
func headlined(cx *core.Scope, headline, supporting func() string, done func() bool) core.Node {
	return core.View{Style: core.Style{FlexGrow: 1, FlexShrink: core.Shrink(1), Gap: 2}, Children: []core.Node{
		core.Text{ContentFunc: headline, StyleFunc: func() core.Style {
			st := core.Style{FontSize: bodyLarge, Color: color(cx, "onSurface"), Transition: effects}
			if done != nil && done() {
				st.Color, st.TextDecoration = color(cx, "onSurfaceVariant"), core.TextDecorationLineThrough
			}
			return st
		}},
		core.Show{When: func() bool { return text(supporting) != "" }, Then: func(cx *core.Scope) core.Node {
			return core.Text{ContentFunc: supporting, StyleFunc: textStyle(cx, bodyMedium, core.FontWeightNormal, "onSurfaceVariant")}
		}},
	}}
}

// stateLayer is a pressed control's overlay color: the content's at
// Material's pressed state opacity.
func stateLayer(c core.Color) *core.Style {
	return &core.Style{Background: c.Faded(0.12)}
}

// pressed is a container of bg while pressed: under its content's fg
// at Material's pressed state opacity.
func pressed(bg, fg core.Color) core.Color { return fg.Faded(0.12).Over(bg) }

// pressedItem is a list item's background while it is pressed.
func pressedItem(cx *core.Scope) *core.Style {
	return &core.Style{Background: color(cx, "surfaceContainerHighest")}
}

// Row is a list item: its mark as an avatar, its headline over its
// supporting text, pressable as a whole when it opens something.
func (Look) Row(cx *core.Scope, r look.Row) core.Node {
	var content []core.Node
	if r.Mark != nil {
		content = append(content, avatar(cx, r.Mark))
	}
	content = append(content, headlined(cx, r.Title, r.Detail, nil))
	style := core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 16}
	if placeKey.Use(cx) == inList {
		style = itemStyle().Merge(style)
	}
	bg := func() core.Style {
		if placeKey.Use(cx) != inList {
			return core.Style{}
		}
		return core.Style{Background: color(cx, "surfaceContainer"), Pressed: pressedItem(cx)}
	}
	if r.OnPress == nil {
		return core.View{TestID: r.TestID, Style: style, StyleFunc: bg, Children: content}
	}
	return base.Button{TestID: r.TestID, LabelFunc: r.Title, Style: style.Merge(core.Style{Transition: effects}), StyleFunc: bg,
		OnPress: func(core.PressEvent) { r.OnPress() }, Children: content}
}

// cookie draws Material 3 Expressive's nine-sided cookie shape, filling
// the size it is given.
func cookie(d *core.Drawing, s core.Size, fill core.Color) {
	x, y := float32(s.Width)/2, float32(s.Height)/2
	r := float32(min(s.Width, s.Height)) / 2
	d.BeginPath()
	const steps = 180
	for i := 0; i <= steps; i++ {
		a := float64(i) / steps * 2 * math.Pi
		rr := r * (0.9 + 0.1*float32(math.Cos(9*a)))
		px, py := x+rr*float32(math.Cos(a-math.Pi/2)), y+rr*float32(math.Sin(a-math.Pi/2))
		if i == 0 {
			d.MoveTo(px, py)
		} else {
			d.LineTo(px, py)
		}
	}
	d.ClosePath().SetFillColor(fill).Fill()
}

// checkMark is a CheckRow's leading mark: the habit's symbol inside a
// circular progress indicator in its color, which fills as the habit is
// checked in, and a cookie of its color with a check, which springs in
// once it is complete.
func checkMark(cx *core.Scope, r look.CheckRow, done func() bool) core.Node {
	const size core.Points = 40
	mark := func() look.Mark {
		if r.Mark == nil {
			return look.Mark{}
		}
		return r.Mark()
	}
	progress := func() float64 {
		if r.Progress == nil {
			return 0
		}
		return min(max(r.Progress(), 0), 1)
	}
	ring := func(d *core.Drawing, s core.Size) {
		const line, gap = float32(4), float32(0.35)
		x, y := float32(s.Width)/2, float32(s.Height)/2
		radius := (float32(min(s.Width, s.Height)) - line) / 2
		d.SetLineWidth(line).SetLineCap(core.CapRound)
		start := float32(-math.Pi / 2)
		p := float32(progress())
		tone := habitColor(cx, mark().Color, false)
		if done() {
			// The cookie takes the ring's place.
			return
		}
		if p <= 0 {
			d.BeginPath().Arc(x, y, radius, 0, 2*math.Pi, false).SetStrokeColor(habitColor(cx, mark().Color, true)).Stroke()
			return
		}
		end := start + p*2*math.Pi
		d.BeginPath().Arc(x, y, radius, start, end, false).SetStrokeColor(tone).Stroke()
		// The track keeps a gap from the indicator at each end.
		if p < 1 {
			d.BeginPath().Arc(x, y, radius, end+gap, start+2*math.Pi-gap, false).SetStrokeColor(habitColor(cx, mark().Color, true)).Stroke()
		}
	}
	return core.View{Style: core.Style{Width: core.Pt(size), Height: core.Pt(size), FlexShrink: core.NoShrink}, Children: []core.Node{
		core.Canvas{Draw: ring, Style: core.Style{FlexGrow: 1}},
		core.View{Style: core.Style{Position: core.Absolute, Top: core.Pt(0), Right: core.Pt(0), Bottom: core.Pt(0), Left: core.Pt(0),
			AlignItems: core.AlignCenter, JustifyContent: core.JustifyCenter},
			StyleFunc: func() core.Style { return core.Style{Color: habitColor(cx, mark().Color, false)} },
			Children: []core.Node{core.Icon{SVGFunc: func() *core.SVG { return habitSymbol(mark().Icon) },
				Style: core.Style{Width: core.Pt(20), Height: core.Pt(20)}}}},
		core.View{Style: core.Style{Position: core.Absolute, Top: core.Pt(0), Right: core.Pt(0), Bottom: core.Pt(0), Left: core.Pt(0),
			AlignItems: core.AlignCenter, JustifyContent: core.JustifyCenter, Transition: shape},
			StyleFunc: func() core.Style {
				st := core.Style{Color: habitColor(cx, mark().Color, true)}
				if done() {
					st.Opacity, st.Transform = core.Alpha(1), core.Transform{Scale: 1, Rotate: 0}
				} else {
					st.Opacity, st.Transform = core.Alpha(0), core.Transform{Scale: 0.4, Rotate: -0.6}
				}
				return st
			},
			Children: []core.Node{
				core.Canvas{Draw: func(d *core.Drawing, s core.Size) { cookie(d, s, habitColor(cx, mark().Color, false)) },
					Style: core.Style{Position: core.Absolute, Top: core.Pt(0), Right: core.Pt(0), Bottom: core.Pt(0), Left: core.Pt(0)}},
				icon(symbol("check"), 24),
			}},
	}}
}

// CheckRow is a list item the user checks off: its mark filling as it is
// checked in, its headline struck through once complete, and a trailing
// icon button that edits it.
func (Look) CheckRow(cx *core.Scope, r look.CheckRow) core.Node {
	done := func() bool { return r.Done != nil && r.Done() }
	style := itemStyle().Merge(core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 4, Padding: core.Edges{Top: 8, Bottom: 8, Left: 16, Right: 4}, MinHeight: core.Pt(72)})
	return core.View{Style: style, StyleFunc: func() core.Style { return core.Style{Background: color(cx, "surfaceContainer")} }, Children: []core.Node{
		core.View{TestID: r.TestID, Role: core.RoleCheckbox, LabelFunc: r.Title, Checked: done,
			OnPress:  func(core.PressEvent) { r.OnPress() },
			Style:    core.Style{FlexGrow: 1, FlexShrink: core.Shrink(1), Direction: core.Row, AlignItems: core.AlignCenter, Gap: 16, MinHeight: core.Pt(48)},
			Children: []core.Node{checkMark(cx, r, done), headlined(cx, r.Title, r.Detail, done)}},
		iconButton(cx, r.TestID+"-edit", r.EditLabel, nil, symbol("edit"), func() { r.OnEdit() }),
	}}
}

// iconButton is Material's standard icon button: a symbol in a 48-point
// target, under a circular state layer while it is pressed.
func iconButton(cx *core.Scope, testID string, label func() string, disabled func() bool, svg *core.SVG, press func()) core.Node {
	return base.Button{TestID: testID, LabelFunc: label, Disabled: disabled, OnPress: func(core.PressEvent) { press() },
		Style: core.Style{Width: core.Pt(48), Height: core.Pt(48), CornerRadius: 24, AlignItems: core.AlignCenter, JustifyContent: core.JustifyCenter,
			FlexShrink: core.NoShrink, Transition: effects},
		StyleFunc: func() core.Style {
			c := color(cx, "onSurfaceVariant")
			st := core.Style{Color: c, Pressed: stateLayer(c)}
			if disabled != nil && disabled() {
				st.Opacity = core.Alpha(0.38)
			}
			return st
		},
		Children: []core.Node{icon(svg, 24)}}
}

// Button is a button in the form of where it is: an icon button, or a
// text button, in a top app bar; the extended floating action button for
// a page's primary action; and elsewhere Material 3 Expressive's round
// buttons, filled for the primary action, tonal for the others and
// outlined in the error color for a destructive one, whose corners
// square off a little while pressed. One that confirms asks with the
// system's dialog.
func (Look) Button(cx *core.Scope, b look.Button) core.Node {
	svg := iconOf(b.Icon)
	press := func(core.PressEvent) { plain.Confirmed(cx, b) }
	disabled := func() bool { return b.Disabled != nil && b.Disabled() }
	label := func(size core.Points) core.Node {
		return core.Text{ContentFunc: b.Text, MaxLines: 1, Style: core.Style{FontSize: size, FontWeight: core.FontWeightMedium}}
	}

	switch placeKey.Use(cx) {
	case inBar:
		if svg != nil {
			return iconButton(cx, b.TestID, b.Text, b.Disabled, svg, func() { plain.Confirmed(cx, b) })
		}
		return textButton(cx, b)

	case asFAB:
		children := []core.Node{label(titleMedium)}
		if svg != nil {
			children = append([]core.Node{icon(svg, 24)}, children...)
		}
		return base.Button{TestID: b.TestID, LabelFunc: b.Text, Disabled: b.Disabled, OnPress: press,
			Style: core.Style{Height: core.Pt(56), MinWidth: core.Pt(80), Direction: core.Row, AlignItems: core.AlignCenter, JustifyContent: core.JustifyCenter,
				Gap: 12, Padding: core.Edges{Left: 16, Right: 20}, CornerRadius: shapeL, Transition: shape,
				ShadowOffset: core.Point{Y: 3}, ShadowRadius: 8},
			StyleFunc: func() core.Style {
				return core.Style{Background: color(cx, "primaryContainer"), Color: color(cx, "onPrimaryContainer"),
					ShadowColor: core.RGBA(0, 0.25), Pressed: &core.Style{CornerRadius: shapeM, Background: pressed(color(cx, "primaryContainer"), color(cx, "onPrimaryContainer"))}}
			},
			Children: children}
	}

	if b.Kind == look.ButtonDestructive && placeKey.Use(cx) == inForm {
		return base.Button{TestID: b.TestID, LabelFunc: b.Text, Disabled: b.Disabled, OnPress: press,
			Style: core.Style{Height: core.Pt(40), AlignSelf: core.AlignStart, Direction: core.Row, AlignItems: core.AlignCenter, Gap: 8,
				Padding: core.Edges{Left: 16, Right: 16}, CornerRadius: 20, BorderWidth: 1, Transition: shape},
			StyleFunc: func() core.Style {
				c := color(cx, "error")
				return core.Style{Color: c, BorderColor: color(cx, "outlineVariant"), Pressed: &core.Style{CornerRadius: shapeM, Background: c.Faded(0.12)}}
			},
			Children: []core.Node{label(labelLarge)}}
	}

	// The medium size, 56 points tall, which Expressive gives a page's
	// main actions.
	const height core.Points = 56
	children := []core.Node{label(titleMedium)}
	if svg != nil {
		children = append([]core.Node{icon(svg, 24)}, children...)
	}
	return base.Button{TestID: b.TestID, LabelFunc: b.Text, Disabled: b.Disabled, OnPress: press,
		Style: core.Style{Height: core.Pt(height), MinWidth: core.Pt(120), Direction: core.Row, AlignItems: core.AlignCenter, JustifyContent: core.JustifyCenter,
			Gap: 8, Padding: core.Edges{Left: 24, Right: 24}, CornerRadius: height / 2, Transition: shape},
		StyleFunc: func() core.Style {
			var bg, fg core.Color
			switch b.Kind {
			case look.ButtonPrimary:
				bg, fg = color(cx, "primary"), color(cx, "onPrimary")
			case look.ButtonDestructive:
				bg, fg = color(cx, "errorContainer"), color(cx, "onErrorContainer")
			default:
				bg, fg = color(cx, "secondaryContainer"), color(cx, "onSecondaryContainer")
			}
			st := core.Style{Background: bg, Color: fg, Pressed: &core.Style{CornerRadius: shapeL, Background: pressed(bg, fg)}}
			if disabled() {
				st.Background, st.Color = color(cx, "onSurface").Faded(0.1), color(cx, "onSurface").Faded(0.38)
			}
			return st
		},
		Children: children}
}

// textButton is Material's text button: its label in the primary color,
// under a state layer while pressed.
func textButton(cx *core.Scope, b look.Button) core.Node {
	disabled := func() bool { return b.Disabled != nil && b.Disabled() }
	return base.Button{TestID: b.TestID, LabelFunc: b.Text, Disabled: b.Disabled, OnPress: func(core.PressEvent) { plain.Confirmed(cx, b) },
		Style: core.Style{Height: core.Pt(40), MinWidth: core.Pt(48), AlignItems: core.AlignCenter, JustifyContent: core.JustifyCenter,
			Padding: core.Edges{Left: 12, Right: 12}, CornerRadius: 20, FontSize: labelLarge, FontWeight: core.FontWeightMedium, Transition: effects},
		StyleFunc: func() core.Style {
			c := color(cx, "primary")
			if b.Kind == look.ButtonDestructive {
				c = color(cx, "error")
			}
			if disabled() {
				c = color(cx, "onSurface").Faded(0.38)
			}
			return core.Style{Color: c, Pressed: stateLayer(c)}
		},
		Children: []core.Node{core.Text{ContentFunc: b.Text, MaxLines: 1}}}
}

// Actions is a button group: its buttons side by side, centered under
// what they act on, outside a list's containers.
func (Look) Actions(cx *core.Scope, a look.Actions) core.Node {
	style := core.Style{Direction: core.Row, Wrap: core.Wrap, JustifyContent: core.JustifyCenter, AlignItems: core.AlignCenter, Gap: 8}
	if placeKey.Use(cx) == inList {
		style.Padding = core.Edges{Top: 22}
	}
	return placed(onPage, style, a.Children)
}

// Empty is its headline over its supporting text, centered in the space
// left.
func (Look) Empty(cx *core.Scope, e look.Empty) core.Node {
	return core.View{TestID: e.TestID, Style: core.Style{AlignItems: core.AlignCenter, JustifyContent: core.JustifyCenter, Gap: 8,
		Padding: core.Edges{Top: 96, Bottom: 96, Left: 24, Right: 24}}, Children: []core.Node{
		core.Text{ContentFunc: e.Title, StyleFunc: textStyle(cx, headlineSmall, core.FontWeightNormal, "onSurface"), Style: core.Style{TextAlign: core.TextAlignCenter}},
		core.Show{When: func() bool { return text(e.Detail) != "" }, Then: func(cx *core.Scope) core.Node {
			return core.Text{ContentFunc: e.Detail, StyleFunc: textStyle(cx, bodyMedium, core.FontWeightNormal, "onSurfaceVariant"), Style: core.Style{TextAlign: core.TextAlignCenter}}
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

// Sheet is Material's full-screen dialog on a compact window: a close
// button for the other actions, the title and the primary action as a
// text button in its top app bar, over the form. From the medium window
// class up it is a basic dialog, its actions text buttons at its bottom's
// end.
func (Look) Sheet(cx *core.Scope, s look.Sheet) core.Node {
	primary, others := split(s.Actions)
	change := func(open bool, _ base.Reason) {
		if !open && s.OnClose != nil {
			s.OnClose()
		}
	}
	form := func(pad core.Edges) core.Node {
		return core.Scroll{Style: core.Style{FlexGrow: 1, FlexShrink: core.Shrink(1)}, Children: []core.Node{
			placed(inForm, core.Style{Gap: 24, Padding: pad, PaddingEnv: core.EnvEdges{Bottom: core.EnvSafeArea}}, s.Children),
		}}
	}
	return core.Show{When: func() bool { return isWide(cx) },
		Then: func(cx *core.Scope) core.Node {
			return base.Dialog{TestID: s.TestID, Open: s.Open, OnOpenChange: change, LabelFunc: s.Title,
				Android:           core.AndroidModalProps{StatusBarTranslucent: true},
				BackdropStyleFunc: func() core.Style { return core.Style{Background: color(cx, "scrim")} },
				PopupStyle: core.Style{Width: core.Pt(560), MaxWidth: core.Pct(90), CornerRadius: shapeXL, Overflow: core.Hidden,
					Padding: core.Edges{Top: 24, Bottom: 24}, Gap: 16},
				PopupStyleFunc: func() core.Style {
					return core.Style{Background: color(cx, "surfaceContainerHigh"), Color: color(cx, "onSurface"),
						MaxHeight: core.Pt(max(cx.Env().Window().Height-96, 280))}
				},
				StartingStyle: core.Style{Opacity: core.Alpha(0), Transform: core.Transform{Scale: 0.9}, Transition: emphasized},
				EndingStyle:   core.Style{Opacity: core.Alpha(0), Transform: core.Transform{Scale: 0.9}, Transition: effects},
				Children: []core.Node{
					core.Text{ContentFunc: s.Title, Role: core.RoleHeader, Style: core.Style{Padding: core.Edges{Left: 24, Right: 24}},
						StyleFunc: textStyle(cx, headlineSmall, core.FontWeightNormal, "onSurface")},
					form(core.Edges{Left: 24, Right: 24, Top: 8, Bottom: 8}),
					core.View{Style: core.Style{Direction: core.Row, JustifyContent: core.JustifyEnd, Gap: 8, Padding: core.Edges{Left: 24, Right: 24}},
						Children: textButtons(append(others, primary...))},
				}}
		},
		Else: func(cx *core.Scope) core.Node {
			bar := []core.Node{}
			for _, a := range others {
				if b, ok := a.(look.Button); ok {
					bar = append(bar, iconButton(cx, b.TestID, b.Text, b.Disabled, symbol("close"), func() { plain.Confirmed(cx, b) }))
				}
			}
			bar = append(bar, core.Text{ContentFunc: s.Title, Role: core.RoleHeader, MaxLines: 1,
				Style: core.Style{FlexGrow: 1, FlexShrink: core.Shrink(1), Padding: core.Edges{Left: 4}}, StyleFunc: textStyle(cx, titleLarge, core.FontWeightNormal, "onSurface")})
			bar = append(bar, textButtons(primary)...)
			return base.Dialog{TestID: s.TestID, Open: s.Open, OnOpenChange: change, LabelFunc: s.Title,
				Android:    core.AndroidModalProps{StatusBarTranslucent: true},
				LayerStyle: core.Style{JustifyContent: core.JustifyStart, AlignItems: core.AlignStretch},
				PopupStyle: core.Style{FlexGrow: 1, PaddingEnv: core.EnvEdges{Top: core.EnvSafeArea}},
				PopupStyleFunc: func() core.Style {
					return core.Style{Background: cx.Palette().Background, Color: color(cx, "onSurface")}
				},
				StartingStyle: core.Style{Opacity: core.Alpha(0), Transform: core.Transform{TranslateY: 64}, Transition: emphasized},
				EndingStyle:   core.Style{Opacity: core.Alpha(0), Transform: core.Transform{TranslateY: 64}, Transition: effects},
				Children: []core.Node{
					core.View{Style: core.Style{Height: core.Pt(64), Direction: core.Row, AlignItems: core.AlignCenter, Gap: 4, Padding: core.Edges{Left: 4, Right: 12},
						PaddingEnv: core.EnvEdges{Left: core.EnvSafeArea, Right: core.EnvSafeArea}}, Children: bar},
					form(core.Edges{Left: 24, Right: 24, Top: 8, Bottom: 24}),
				}}
		}}
}

// textButtons are actions drawn as text buttons.
func textButtons(actions []core.Node) []core.Node {
	out := make([]core.Node, 0, len(actions))
	for _, a := range actions {
		if b, ok := a.(look.Button); ok {
			out = append(out, core.Dynamic(func(cx *core.Scope) core.Node { return textButton(cx, b) }))
			continue
		}
		out = append(out, a)
	}
	return out
}
