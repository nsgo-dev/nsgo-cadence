package harmony

import (
	"math"

	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/icons/lucide"

	"github.com/oneo-dev/test-project-07/look"
	"github.com/oneo-dev/test-project-07/look/internal/plain"
)

// HarmonyOS's list in a card: items inset a little from the card's
// edges, highlighted with rounded corners while pressed, and parted by
// dividers that line up with their text.
const (
	cardPad    core.Points = 4
	itemPad    core.Points = inset - cardPad
	itemRadius core.Points = cardRadius - cardPad
)

// card is a rounded card of a list of children, a divider above each
// item but the first, which the card hides.
func card(cx *core.Scope, children []core.Node) core.Node {
	return core.View{Style: core.Style{CornerRadius: cardRadius, Padding: core.Edges{Top: cardPad, Bottom: cardPad, Left: cardPad, Right: cardPad}},
		StyleFunc: func() core.Style { return core.Style{Background: cardColor(cx)} },
		Children: []core.Node{core.View{Style: core.Style{Overflow: core.Hidden, CornerRadius: itemRadius}, Children: []core.Node{
			placed(inCard, core.Style{Margin: core.Edges{Top: -0.5}}, children),
		}}}}
}

// divider is the line above an item of a card's list, from lead points
// in.
func divider(cx *core.Scope, lead core.Points) core.Node {
	return core.View{PointerEvents: core.PointerEventsNone,
		Style:     core.Style{Position: core.Absolute, Top: core.Pt(0), Right: core.Pt(itemPad), Left: core.Pt(lead), Height: core.Pt(0.5)},
		StyleFunc: func() core.Style { return core.Style{Background: color(cx, "divider")} }}
}

// item is content laid out as an item of a card's list, with its divider
// lead points in, or as it is elsewhere.
func item(cx *core.Scope, style core.Style, lead core.Points, children ...core.Node) core.Node {
	if placeKey.Use(cx) != inCard {
		return core.View{Style: style, Children: children}
	}
	return core.View{Style: itemStyle().Merge(style), Children: append([]core.Node{divider(cx, lead)}, children...)}
}

// itemStyle is a list item's height and padding.
func itemStyle() core.Style {
	return core.Style{MinHeight: core.Pt(48), JustifyContent: core.JustifyCenter, CornerRadius: itemRadius,
		Padding: core.Edges{Top: 8, Bottom: 8, Left: itemPad, Right: itemPad}}
}

// Section is a list in a card under its subheader, in medium type and the
// secondary color, as HarmonyOS's Settings heads its groups. The buttons
// that act on the list stand under the card.
func (Look) Section(cx *core.Scope, s look.Section) core.Node {
	children := []core.Node{core.Show{When: func() bool { return text(s.Title) != "" }, Then: func(cx *core.Scope) core.Node {
		return core.Text{ContentFunc: s.Title, Role: core.RoleHeader, Style: core.Style{Padding: core.Edges{Left: inset, Right: inset}},
			StyleFunc: textStyle(cx, bodyM, core.FontWeightMedium, "fontSecondary")}
	}}}
	var run []core.Node
	flush := func() {
		if len(run) > 0 {
			children = append(children, card(cx, run))
			run = nil
		}
	}
	for _, c := range s.Children {
		if a, ok := c.(look.Actions); ok {
			flush()
			children = append(children, a)
			continue
		}
		run = append(run, c)
	}
	flush()
	return core.View{Style: core.Style{Gap: 8}, Children: children}
}

// avatar is a habit's symbol in its color on a tint of it.
func avatar(cx *core.Scope, mark func() look.Mark) core.Node {
	return core.View{Style: core.Style{Width: core.Pt(40), Height: core.Pt(40), CornerRadius: 20, FlexShrink: core.NoShrink,
		AlignItems: core.AlignCenter, JustifyContent: core.JustifyCenter},
		StyleFunc: func() core.Style {
			c := habitColor(cx, mark().Color)
			return core.Style{Background: c.Faded(0.12), Color: c}
		},
		Children: []core.Node{core.Icon{SVGFunc: func() *core.SVG { return habitIcon(mark().Icon) },
			Style: core.Style{Width: core.Pt(20), Height: core.Pt(20)}}}}
}

// titled is a list item's title over its secondary text, which shows only
// when it says something.
func titled(cx *core.Scope, title, detail func() string) core.Node {
	return core.View{Style: core.Style{FlexGrow: 1, FlexShrink: core.Shrink(1), Gap: 2}, Children: []core.Node{
		core.Text{ContentFunc: title, StyleFunc: textStyle(cx, bodyL, core.FontWeightMedium, "fontPrimary")},
		core.Show{When: func() bool { return text(detail) != "" }, Then: func(cx *core.Scope) core.Node {
			return core.Text{ContentFunc: detail, StyleFunc: textStyle(cx, bodyM, core.FontWeightNormal, "fontSecondary")}
		}},
	}}
}

// avatarLead is the divider's lead past an avatar.
const avatarLead = itemPad + 40 + 12

// Row is a list item: its mark as an avatar, its title over its secondary
// text, and an arrow when it opens something, highlighted as a whole
// while pressed.
func (Look) Row(cx *core.Scope, r look.Row) core.Node {
	var content []core.Node
	lead := itemPad
	if r.Mark != nil {
		content = append(content, avatar(cx, r.Mark))
		lead = avatarLead
	}
	content = append(content, titled(cx, r.Title, r.Detail))
	if r.OnPress != nil {
		content = append(content, core.View{StyleFunc: func() core.Style { return core.Style{Color: color(cx, "fontTertiary")} },
			Children: []core.Node{icon(lucide.ChevronRight(), 16)}})
	}
	style := core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 12}
	inList := placeKey.Use(cx) == inCard
	if inList {
		style = itemStyle().Merge(style).Merge(core.Style{MinHeight: core.Pt(64)})
		content = append([]core.Node{divider(cx, lead)}, content...)
	}
	if r.OnPress == nil {
		return core.View{TestID: r.TestID, Style: style, Children: content}
	}
	return base.Button{TestID: r.TestID, LabelFunc: r.Title, Style: style.Merge(core.Style{Transition: sharp}),
		StyleFunc: func() core.Style { return core.Style{Pressed: pressed(cx)} },
		OnPress:   func(core.PressEvent) { r.OnPress() }, Children: content}
}

// checkMark is a CheckRow's leading mark: the habit's symbol inside a
// ring in its color, which fills as the habit is checked in, and a
// circle of its color with a check, which grows in once it is complete.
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
		if done() {
			// The filled circle takes the ring's place.
			return
		}
		const line = float32(3)
		x, y := float32(s.Width)/2, float32(s.Height)/2
		radius := (float32(min(s.Width, s.Height)) - line) / 2
		c := habitColor(cx, mark().Color)
		d.SetLineWidth(line).SetLineCap(core.CapRound)
		d.BeginPath().Arc(x, y, radius, 0, 2*math.Pi, false).SetStrokeColor(c.Faded(0.15)).Stroke()
		if p := float32(progress()); p > 0 {
			start := float32(-math.Pi / 2)
			d.BeginPath().Arc(x, y, radius, start, start+p*2*math.Pi, false).SetStrokeColor(c).Stroke()
		}
	}
	fill := core.Style{Position: core.Absolute, Top: core.Pt(0), Right: core.Pt(0), Bottom: core.Pt(0), Left: core.Pt(0),
		AlignItems: core.AlignCenter, JustifyContent: core.JustifyCenter}
	return core.View{Style: core.Style{Width: core.Pt(size), Height: core.Pt(size), FlexShrink: core.NoShrink}, Children: []core.Node{
		core.Canvas{Draw: ring, Style: core.Style{FlexGrow: 1}},
		core.View{Style: fill, StyleFunc: func() core.Style { return core.Style{Color: habitColor(cx, mark().Color)} },
			Children: []core.Node{core.Icon{SVGFunc: func() *core.SVG { return habitIcon(mark().Icon) },
				Style: core.Style{Width: core.Pt(20), Height: core.Pt(20)}}}},
		core.View{Style: fill.Merge(core.Style{CornerRadius: size / 2, Transition: friction}),
			StyleFunc: func() core.Style {
				st := core.Style{Background: habitColor(cx, mark().Color), Color: color(cx, "onBrand")}
				if done() {
					st.Opacity, st.Transform = core.Alpha(1), core.Transform{Scale: 1}
				} else {
					st.Opacity, st.Transform = core.Alpha(0), core.Transform{Scale: 0.6}
				}
				return st
			},
			Children: []core.Node{icon(lucide.Check(), 22)}},
	}}
}

// CheckRow is a list item the user checks off: its mark filling as it is
// checked in, its title and progress, and a trailing icon button that
// edits it.
func (Look) CheckRow(cx *core.Scope, r look.CheckRow) core.Node {
	done := func() bool { return r.Done != nil && r.Done() }
	// The edit button's circle reaches the item's end.
	style := core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 4, MinHeight: core.Pt(64),
		Padding: core.Edges{Top: 8, Bottom: 8, Left: itemPad}}
	return core.View{Style: style, Children: []core.Node{
		divider(cx, avatarLead),
		core.View{TestID: r.TestID, Role: core.RoleCheckbox, LabelFunc: r.Title, Checked: done,
			OnPress:   func(core.PressEvent) { r.OnPress() },
			Style:     core.Style{FlexGrow: 1, FlexShrink: core.Shrink(1), Direction: core.Row, AlignItems: core.AlignCenter, Gap: 12, MinHeight: core.Pt(48)},
			StyleFunc: func() core.Style { return core.Style{Pressed: &core.Style{Opacity: core.Alpha(0.6)}} },
			Children:  []core.Node{checkMark(cx, r, done), titled(cx, r.Title, r.Detail)}},
		iconButton(cx, r.TestID+"-edit", r.EditLabel, nil, lucide.Pencil(), false, func() { r.OnEdit() }),
	}}
}

// iconButton is HarmonyOS's icon button: a symbol in a 40-point circle,
// on the tertiary component background with filled, and darkened while
// pressed.
func iconButton(cx *core.Scope, testID string, label func() string, disabled func() bool, svg *core.SVG, filled bool, press func()) core.Node {
	return base.Button{TestID: testID, LabelFunc: label, Disabled: disabled, OnPress: func(core.PressEvent) { press() },
		Style: core.Style{Width: core.Pt(control), Height: core.Pt(control), CornerRadius: control / 2, AlignItems: core.AlignCenter, JustifyContent: core.JustifyCenter,
			FlexShrink: core.NoShrink, Transition: sharp},
		StyleFunc: func() core.Style {
			st := core.Style{Color: color(cx, "fontSecondary"), Pressed: pressed(cx)}
			if filled {
				st.Color = color(cx, "fontPrimary")
				st.Background = color(cx, "compBackgroundTertiary")
				st.Pressed = &core.Style{Background: color(cx, "pressedTertiary")}
			}
			if disabled != nil && disabled() {
				st.Opacity = core.Alpha(0.4)
			}
			return st
		},
		Children: []core.Node{icon(svg, 24)}}
}

// Button is a button in the form of where it is: an icon button in a
// title bar; a list item of its label in a card's list; and elsewhere
// HarmonyOS's capsule button, filled with the brand color for the
// primary action, and on the tertiary component background in the brand
// color, or the alert color for a destructive one, for the others. One
// that confirms asks with the system's dialog.
func (Look) Button(cx *core.Scope, b look.Button) core.Node {
	press := func(core.PressEvent) { plain.Confirmed(cx, b) }
	disabled := func() bool { return b.Disabled != nil && b.Disabled() }
	fg := func() core.Color {
		switch b.Kind {
		case look.ButtonDestructive:
			return color(cx, "alert")
		}
		return color(cx, "brand")
	}
	label := core.Text{ContentFunc: b.Text, MaxLines: 1, Style: core.Style{FontSize: bodyL, FontWeight: core.FontWeightMedium}}

	switch placeKey.Use(cx) {
	case inBar:
		if svg := iconOf(b.Icon); svg != nil {
			return iconButton(cx, b.TestID, b.Text, b.Disabled, svg, true, func() { plain.Confirmed(cx, b) })
		}
	case inCard:
		return base.Button{TestID: b.TestID, LabelFunc: b.Text, Disabled: b.Disabled, OnPress: press,
			Style: itemStyle().Merge(core.Style{AlignItems: core.AlignCenter, Transition: sharp}),
			StyleFunc: func() core.Style {
				st := core.Style{Color: fg(), Pressed: pressed(cx)}
				if disabled() {
					st.Opacity = core.Alpha(0.4)
				}
				return st
			},
			Children: []core.Node{divider(cx, itemPad), label}}
	}

	style := core.Style{Height: core.Pt(control), MinWidth: core.Pt(120), Direction: core.Row, AlignItems: core.AlignCenter, JustifyContent: core.JustifyCenter,
		Gap: 8, Padding: core.Edges{Left: 16, Right: 16}, CornerRadius: control / 2, Transition: sharp}
	if placeKey.Use(cx) == inActions {
		style.FlexGrow, style.FlexBasis, style.MinWidth = 1, core.Pt(0), core.Pt(0)
	} else {
		style.AlignSelf = core.AlignStart
	}
	return base.Button{TestID: b.TestID, LabelFunc: b.Text, Disabled: b.Disabled, OnPress: press, Style: style,
		StyleFunc: func() core.Style {
			st := core.Style{Background: color(cx, "compBackgroundTertiary"), Color: fg(),
				Pressed: &core.Style{Background: color(cx, "pressedTertiary")}}
			if b.Kind == look.ButtonPrimary {
				st.Background, st.Color = color(cx, "brand"), color(cx, "onBrand")
				st.Pressed = &core.Style{Background: cx.Palette().AccentPressed}
			}
			if disabled() {
				st.Opacity = core.Alpha(0.4)
			}
			return st
		},
		Children: []core.Node{label}}
}

// Actions is HarmonyOS's bottom buttons: side by side at equal widths,
// centered under what they act on at no more than its readable width.
func (Look) Actions(cx *core.Scope, a look.Actions) core.Node {
	return placed(inActions, core.Style{Direction: core.Row, Gap: 12, Width: core.Pct(100), MaxWidth: core.Pt(448), AlignSelf: core.AlignCenter,
		Padding: core.Edges{Top: 8}}, a.Children)
}

// Empty is its title over its detail, in the secondary colors, centered
// in the space left.
func (Look) Empty(cx *core.Scope, e look.Empty) core.Node {
	return core.View{TestID: e.TestID, Style: core.Style{AlignItems: core.AlignCenter, JustifyContent: core.JustifyCenter, Gap: 4,
		Padding: core.Edges{Top: 120, Bottom: 120, Left: 24, Right: 24}}, Children: []core.Node{
		core.Text{ContentFunc: e.Title, StyleFunc: textStyle(cx, bodyL, core.FontWeightNormal, "fontSecondary"), Style: core.Style{TextAlign: core.TextAlignCenter}},
		core.Show{When: func() bool { return text(e.Detail) != "" }, Then: func(cx *core.Scope) core.Node {
			return core.Text{ContentFunc: e.Detail, StyleFunc: textStyle(cx, bodyM, core.FontWeightNormal, "fontTertiary"), Style: core.Style{TextAlign: core.TextAlignCenter}}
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

// barButtons are a sheet's actions as icon buttons of its title bar:
// a cross for the ones that go back and a check for those that finish.
func barButtons(cx *core.Scope, actions []core.Node, svg func() *core.SVG) []core.Node {
	out := make([]core.Node, 0, len(actions))
	for _, a := range actions {
		if b, ok := a.(look.Button); ok {
			out = append(out, iconButton(cx, b.TestID, b.Text, b.Disabled, svg(), true, func() { plain.Confirmed(cx, b) }))
			continue
		}
		out = append(out, a)
	}
	return out
}

// Sheet is HarmonyOS's half-modal sheet at its large height: it rises
// from the bottom with its top corners rounded, a cross and a check on
// either side of its title, over its form as a list in a card.
func (Look) Sheet(cx *core.Scope, s look.Sheet) core.Node {
	primary, others := split(s.Actions)
	change := func(open bool, _ base.Reason) {
		if !open && s.OnClose != nil {
			s.OnClose()
		}
	}
	return base.Sheet{TestID: s.TestID, Open: s.Open, OnOpenChange: change, LabelFunc: s.Title, CloseOnSwipe: true,
		BackdropStyleFunc: func() core.Style { return core.Style{Background: color(cx, "scrim")} },
		PopupStyle: core.Style{Width: core.Pct(100), MaxWidth: core.Pt(maxWidth), AlignSelf: core.AlignCenter, Overflow: core.Hidden,
			CornerRadii: core.Corners{TopLeft: sheetRadius, TopRight: sheetRadius}},
		PopupStyleFunc: func() core.Style {
			env := cx.Env()
			return core.Style{Background: color(cx, "sheet"), Color: color(cx, "fontPrimary"),
				Height: core.Pt(max(env.Window().Height-env.SafeArea().Top-8, 240))}
		},
		StartingStyle: core.Style{Transform: core.Transform{TranslateY: 800}, Transition: sheetIn},
		EndingStyle:   core.Style{Transform: core.Transform{TranslateY: 800}, Transition: sheetOut},
		Children: []core.Node{core.Dynamic(func(cx *core.Scope) core.Node {
			raisedKey.Provide(cx, true)
			return core.View{Style: core.Style{FlexGrow: 1}, Children: []core.Node{
				core.View{Style: core.Style{Height: core.Pt(56), Direction: core.Row, AlignItems: core.AlignCenter, Gap: 8, Padding: core.Edges{Left: margin, Right: margin, Top: 8}},
					Children: append(append(barButtons(cx, others, lucide.X), core.Text{ContentFunc: s.Title, Role: core.RoleHeader, MaxLines: 1,
						Style: core.Style{FlexGrow: 1, FlexShrink: core.Shrink(1), Padding: core.Edges{Left: 4, Right: 4}}, StyleFunc: textStyle(cx, titleBar, core.FontWeightBold, "fontPrimary")}),
						barButtons(cx, primary, lucide.Check)...)},
				core.Scroll{Style: core.Style{FlexGrow: 1, FlexShrink: core.Shrink(1)}, Children: []core.Node{
					core.View{Style: core.Style{PaddingEnv: core.EnvEdges{Bottom: core.EnvSafeArea}}, Children: []core.Node{
						content(8, 24, []core.Node{card(cx, s.Children)}),
					}},
				}},
			}}
		})}}
}
