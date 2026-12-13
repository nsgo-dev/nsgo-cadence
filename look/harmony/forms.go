package harmony

import (
	"strconv"

	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/icons/lucide"

	"github.com/oneo-dev/test-project-07/look"
)

// stacked is a control under its label, as a list item's title.
func stacked(cx *core.Scope, label func() string, control core.Node) core.Node {
	return item(cx, core.Style{Gap: 12, Padding: core.Edges{Top: 12, Bottom: 12, Left: itemPad, Right: itemPad}}, itemPad,
		core.Text{ContentFunc: func() string { return text(label) }, StyleFunc: textStyle(cx, bodyL, core.FontWeightMedium, "fontPrimary")},
		control)
}

// beside is a list item's title, with its secondary text, beside a
// control at its end.
func beside(cx *core.Scope, title, detail func() string, control core.Node) core.Node {
	return item(cx, core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 12}, itemPad,
		titled(cx, func() string { return text(title) }, detail), control)
}

// Field is HarmonyOS's text input, a capsule on the tertiary component
// background, under its label. ArkUI draws the text, the caret and the
// keyboard.
func (Look) Field(cx *core.Scope, f look.Field) core.Node {
	input := core.Input{TestID: f.TestID, LabelFunc: f.Label, Value: f.Value, OnChange: f.OnChange, PlaceholderFunc: f.Placeholder,
		Style: core.Style{Height: core.Pt(control), CornerRadius: control / 2, Padding: core.Edges{Left: 16, Right: 16}, FontSize: bodyL},
		StyleFunc: func() core.Style {
			return core.Style{Background: color(cx, "compBackgroundTertiary"), Color: color(cx, "fontPrimary"),
				PlaceholderColor: color(cx, "fontTertiary"), CaretColor: color(cx, "brand")}
		}}
	return stacked(cx, f.Label, input)
}

// segmented is HarmonyOS's segment button: the options side by side in a
// capsule on the tertiary component background, the chosen one raised on
// a capsule of its own.
func segmented(cx *core.Scope, testID string, label func() string, options []look.Option, selected func() string, onSelect func(string)) core.Node {
	var buttons []core.Node
	for _, o := range options {
		on := func() bool { return selected() == o.ID }
		buttons = append(buttons, base.Button{TestID: testID + "-" + o.ID, Role: core.RoleRadio, LabelFunc: o.Text, Selected: on,
			OnPress: func(core.PressEvent) {
				if !on() {
					onSelect(o.ID)
				}
			},
			Style: core.Style{FlexGrow: 1, FlexBasis: core.Pt(0), MinWidth: core.Pt(0), MinHeight: core.Pt(32), AlignItems: core.AlignCenter, JustifyContent: core.JustifyCenter,
				CornerRadius: 16, Padding: core.Edges{Top: 4, Bottom: 4, Left: 8, Right: 8}, Transition: friction},
			StyleFunc: func() core.Style {
				if on() {
					return core.Style{Background: color(cx, "segmentSelected"), Color: color(cx, "fontPrimary"),
						ShadowColor: color(cx, "shadow"), ShadowOffset: core.Point{Y: 1}, ShadowRadius: 4}
				}
				return core.Style{Color: color(cx, "fontSecondary"), Pressed: &core.Style{Background: color(cx, "pressed")}}
			},
			Children: []core.Node{core.Text{ContentFunc: o.Text, MaxLines: 1, StyleFunc: func() core.Style {
				st := core.Style{FontSize: bodyM, TextAlign: core.TextAlignCenter}
				if on() {
					st.FontWeight = core.FontWeightMedium
				}
				return st
			}}}})
	}
	return core.View{TestID: testID, Role: core.RoleRadioGroup, LabelFunc: label,
		Style:     core.Style{Direction: core.Row, Gap: 2, Padding: core.Edges{Top: 2, Bottom: 2, Left: 2, Right: 2}, CornerRadius: 18},
		StyleFunc: func() core.Style { return core.Style{Background: color(cx, "compBackgroundTertiary")} },
		Children:  buttons}
}

// Choice is a segment button under its label.
func (Look) Choice(cx *core.Scope, c look.Choice) core.Node {
	return stacked(cx, c.Label, segmented(cx, c.TestID, c.Label, c.Options, c.Selected, c.OnSelect))
}

// Select is a list item of its label and the choice, with a down arrow,
// opening HarmonyOS's menu, whose choice is in the brand color and
// checked.
func (Look) Select(cx *core.Scope, s look.Select) core.Node {
	open := core.NewSignal(cx, false)
	current := func() string {
		for _, o := range s.Options() {
			if o.ID == s.Selected() {
				return text(o.Text)
			}
		}
		return ""
	}
	items := func() []base.SelectItem {
		opts := s.Options()
		out := make([]base.SelectItem, len(opts))
		for i, o := range opts {
			out[i] = base.SelectItem{Value: o.ID, Title: text(o.Text)}
		}
		return out
	}
	trigger := core.View{Style: core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 12, FlexGrow: 1}, Children: []core.Node{
		core.Text{ContentFunc: func() string { return text(s.Label) }, Style: core.Style{FlexGrow: 1, FlexShrink: core.Shrink(1)},
			StyleFunc: textStyle(cx, bodyL, core.FontWeightMedium, "fontPrimary")},
		core.Text{ContentFunc: current, MaxLines: 1, Style: core.Style{FlexShrink: core.Shrink(1)}, StyleFunc: textStyle(cx, bodyM, core.FontWeightNormal, "fontSecondary")},
		core.View{Style: core.Style{Transition: friction}, StyleFunc: func() core.Style {
			st := core.Style{Color: color(cx, "fontTertiary")}
			if open.Get() {
				st.Transform = core.Transform{Rotate: 3.14159}
			}
			return st
		}, Children: []core.Node{icon(lucide.ChevronDown(), 16)}},
	}}
	// In a card's list, the trigger is the item, its divider included.
	row := core.Style{FlexGrow: 1, Direction: core.Row, AlignItems: core.AlignCenter}
	var lead []core.Node
	if placeKey.Use(cx) == inCard {
		row = itemStyle().Merge(row)
		lead = []core.Node{divider(cx, itemPad)}
	}
	return base.Select{TestID: s.TestID, LabelFunc: s.Label, Items: items,
		Value:        func() *string { v := s.Selected(); return &v },
		Open:         open.Get,
		OnOpenChange: func(o bool, _ base.Reason) { open.Set(o) },
		OnChange: func(v *string) {
			if v != nil {
				s.OnSelect(*v)
			}
		},
		Placement: core.PlaceBottom, Align: core.AlignEnd, Offset: 4,
		Style:     core.Style{Direction: core.Row, AlignItems: core.AlignCenter, CornerRadius: itemRadius, Transition: sharp},
		StyleFunc: func() core.Style { return core.Style{Pressed: pressed(cx)} },
		Trigger:   core.View{Style: row, Children: append(lead, trigger)},
		PopupStyle: core.Style{MinWidth: core.Pt(224), MaxWidth: core.Pt(320), Padding: core.Edges{Top: 4, Bottom: 4, Left: 4, Right: 4}, CornerRadius: cardRadius,
			Overflow: core.Hidden, ShadowOffset: core.Point{Y: 10}, ShadowRadius: 30},
		PopupStyleFunc: func() core.Style {
			return core.Style{Background: color(cx, "menu"), ShadowColor: color(cx, "shadow")}
		},
		StartingStyle: core.Style{Opacity: core.Alpha(0), Transform: core.Transform{Scale: 0.9}, Transition: friction},
		EndingStyle:   core.Style{Opacity: core.Alpha(0), Transform: core.Transform{Scale: 0.9}, Transition: sharp},
		ItemStyle:     core.Style{MinHeight: core.Pt(48), Direction: core.Row, AlignItems: core.AlignCenter, Padding: core.Edges{Left: 12, Right: 12}, CornerRadius: itemRadius},
		ItemStyleFunc: func() core.Style {
			return core.Style{FontSize: bodyL, Focus: &core.Style{Background: color(cx, "pressed")}}
		},
		RenderItem: func(e base.SelectEntry) core.Node {
			on := func() bool { return s.Selected() == e.Value }
			return core.View{TestID: s.TestID + "-" + e.Value, Style: core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 12, FlexGrow: 1,
				Margin: core.Edges{Left: -12, Right: -12}, Padding: core.Edges{Left: 12, Right: 12}, MinHeight: core.Pt(48)},
				StyleFunc: func() core.Style {
					if on() {
						return core.Style{Color: color(cx, "brand")}
					}
					return core.Style{Color: color(cx, "fontPrimary")}
				},
				Children: []core.Node{
					core.Text{Content: e.Title, MaxLines: 1, Style: core.Style{FlexGrow: 1, FlexShrink: core.Shrink(1), FontSize: bodyL}},
					core.View{StyleFunc: func() core.Style {
						if !on() {
							return core.Style{Opacity: core.Alpha(0)}
						}
						return core.Style{}
					}, Children: []core.Node{icon(lucide.Check(), 20)}},
				}}
		}}
}

// MarkChoice is a grid of the symbols on circles, the chosen one filled
// with the habit's color, or of the colors as dots, the chosen one
// checked.
func (Look) MarkChoice(cx *core.Scope, mc look.MarkChoice) core.Node {
	var items []core.Node
	if mc.Kind == look.MarkColors {
		for _, name := range look.HabitColors {
			selected := func() bool { return mc.Value().Color == name }
			items = append(items, base.Button{TestID: mc.TestID + "-" + name, Role: core.RoleRadio, Label: name, Selected: selected,
				OnPress: func(core.PressEvent) { mc.OnSelect(name) },
				Style:   core.Style{Width: core.Pt(32), Height: core.Pt(control), AlignItems: core.AlignCenter, JustifyContent: core.JustifyCenter},
				Children: []core.Node{core.View{Style: core.Style{Width: core.Pt(28), Height: core.Pt(28), CornerRadius: 14, AlignItems: core.AlignCenter, JustifyContent: core.JustifyCenter},
					StyleFunc: func() core.Style { return core.Style{Background: habitColor(cx, name), Color: color(cx, "onBrand")} },
					Children: []core.Node{core.View{Style: core.Style{Transition: friction}, StyleFunc: func() core.Style {
						if selected() {
							return core.Style{Opacity: core.Alpha(1), Transform: core.Transform{Scale: 1}}
						}
						return core.Style{Opacity: core.Alpha(0), Transform: core.Transform{Scale: 0.5}}
					}, Children: []core.Node{icon(lucide.Check(), 18)}}}}}})
		}
	} else {
		for _, name := range look.HabitIcons {
			selected := func() bool { return mc.Value().Icon == name }
			items = append(items, base.Button{TestID: mc.TestID + "-" + name, Role: core.RoleRadio, Label: name, Selected: selected,
				OnPress: func(core.PressEvent) { mc.OnSelect(name) },
				Style:   core.Style{Width: core.Pt(control), Height: core.Pt(control), CornerRadius: control / 2, AlignItems: core.AlignCenter, JustifyContent: core.JustifyCenter, Transition: sharp},
				StyleFunc: func() core.Style {
					if selected() {
						return core.Style{Background: habitColor(cx, mc.Value().Color), Color: color(cx, "onBrand")}
					}
					return core.Style{Background: color(cx, "compBackgroundTertiary"), Color: color(cx, "fontSecondary"),
						Pressed: &core.Style{Background: color(cx, "pressedTertiary")}}
				},
				Children: []core.Node{icon(habitIcon(name), 20)}})
		}
	}
	// The colors share one row, spread across it; the symbols wrap.
	style := core.Style{Direction: core.Row, Wrap: core.Wrap, Gap: 8}
	if mc.Kind == look.MarkColors {
		style = core.Style{Direction: core.Row, JustifyContent: core.JustifySpaceBetween}
	}
	grid := core.View{TestID: mc.TestID, Role: core.RoleRadioGroup, LabelFunc: mc.Label, Style: style, Children: items}
	return stacked(cx, mc.Label, grid)
}

// Stepper is its label over the value in words, beside HarmonyOS's
// counter: the number between round buttons that take one away and add
// one.
func (Look) Stepper(cx *core.Scope, s look.Stepper) core.Node {
	at := func(by int) func() { return func() { s.OnChange(min(max(s.Value()+by, s.Min), s.Max)) } }
	step := func(id, label string, svg *core.SVG, disabled func() bool, press func()) core.Node {
		return base.Button{TestID: s.TestID + "-" + id, Label: label, Disabled: disabled, OnPress: func(core.PressEvent) { press() },
			Style: core.Style{Width: core.Pt(32), Height: core.Pt(32), CornerRadius: 16, AlignItems: core.AlignCenter, JustifyContent: core.JustifyCenter, Transition: sharp},
			StyleFunc: func() core.Style {
				st := core.Style{Background: color(cx, "compBackgroundTertiary"), Color: color(cx, "fontPrimary"),
					Pressed: &core.Style{Background: color(cx, "pressedTertiary")}}
				if disabled() {
					st.Opacity = core.Alpha(0.4)
				}
				return st
			},
			Children: []core.Node{icon(svg, 16)}}
	}
	return beside(cx, s.Label, s.Text, core.View{Style: core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 4}, Children: []core.Node{
		step("minus", "−", lucide.Minus(), func() bool { return s.Value() <= s.Min }, at(-1)),
		core.Text{TestID: s.TestID, ContentFunc: func() string { return strconv.Itoa(s.Value()) },
			Style:     core.Style{MinWidth: core.Pt(36), TextAlign: core.TextAlignCenter, FontVariant: core.FontTabularNums},
			StyleFunc: textStyle(cx, bodyL, core.FontWeightMedium, "fontPrimary")},
		step("plus", "+", lucide.Plus(), func() bool { return s.Value() >= s.Max }, at(1)),
	}})
}

// Toggle is its title beside HarmonyOS's switch: a white thumb on a track
// that takes the brand color when on, sliding along the friction curve.
func (Look) Toggle(cx *core.Scope, t look.Toggle) core.Node {
	sw := base.Switch{TestID: t.TestID, LabelFunc: t.Title, Checked: t.On, OnChange: t.OnChange,
		Style: core.Style{Width: core.Pt(36), Height: core.Pt(20), CornerRadius: 10, Padding: core.Edges{Left: 2, Right: 2},
			JustifyContent: core.JustifyCenter, FlexShrink: core.NoShrink, Transition: friction},
		StyleFunc: func() core.Style {
			if t.On() {
				return core.Style{Background: color(cx, "brand")}
			}
			return core.Style{Background: color(cx, "switchOff")}
		},
		ThumbStyle: core.Style{Width: core.Pt(16), Height: core.Pt(16), CornerRadius: 8, Transition: friction,
			ShadowColor: core.RGBA(0, 0.2), ShadowOffset: core.Point{Y: 1}, ShadowRadius: 2},
		ThumbStyleFunc: func() core.Style {
			st := core.Style{Background: core.RGB(0xffffff), AlignSelf: core.AlignStart}
			if t.On() {
				st.AlignSelf = core.AlignEnd
			}
			return st
		}}
	return beside(cx, t.Title, nil, sw)
}

// TimeField is its label beside the hour and the minute in a capsule,
// each set by typing or by the arrow keys.
func (Look) TimeField(cx *core.Scope, t look.TimeField) core.Node {
	field := base.TimeField{TestID: t.TestID, Label: text(t.Label),
		Value:    func() base.TimeOfDay { h, m := t.Value(); return base.TimeOfDay{Hour: h, Minute: m} },
		OnChange: func(v base.TimeOfDay) { t.OnChange(v.Hour, v.Minute) },
		Style:    core.Style{Height: core.Pt(32), CornerRadius: 16, Direction: core.Row, AlignItems: core.AlignCenter, Padding: core.Edges{Left: 10, Right: 10}},
		StyleFunc: func() core.Style {
			return core.Style{Background: color(cx, "compBackgroundTertiary"), Color: color(cx, "fontPrimary"), FontSize: bodyL}
		},
		SegmentStyle: core.Style{Padding: core.Edges{Left: 2, Right: 2}, CornerRadius: 4},
		SegmentStyleFunc: func() core.Style {
			return core.Style{FontSize: bodyL, FontWeight: core.FontWeightMedium, FontVariant: core.FontTabularNums,
				Focus: &core.Style{Background: color(cx, "brand"), Color: color(cx, "onBrand")}}
		}}
	return beside(cx, t.Label, nil, field)
}
