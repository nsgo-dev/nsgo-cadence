package fluent

import (
	"strconv"

	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/core"

	"github.com/oneo-dev/test-project-07/look"
)

// stacked is a settings card of label over control, for a control too
// wide to sit at its end, or control under label as its header
// elsewhere.
func stacked(cx *core.Scope, label func() string, control core.Node) core.Node {
	if placeKey.Use(cx) == inCard {
		return core.View{Style: cardShape.Merge(core.Style{Direction: core.Column, AlignItems: core.AlignStretch, Gap: 12, Padding: core.Edges{Top: 16, Bottom: 16, Left: 16, Right: 16}}),
			StyleFunc: func() core.Style { return cardStyle(cx) }, Children: []core.Node{headed(cx, label, nil, nil), control}}
	}
	return core.View{Style: core.Style{Gap: 8}, Children: []core.Node{header(cx, label), control}}
}

// textBox is WinUI's text box around content: a control's fill inside a
// hairline that darkens along the bottom, where the accent underlines it
// while focused, on the input's own fill.
func textBox(cx *core.Scope, focused func() bool, style core.Style, children ...core.Node) core.Node {
	underline := core.View{PointerEvents: core.PointerEventsNone,
		Style: core.Style{Position: core.Absolute, Left: core.Pt(0), Right: core.Pt(0), Bottom: core.Pt(0), Height: core.Pt(1)},
		StyleFunc: func() core.Style {
			if focused() {
				return core.Style{Background: cx.Palette().Accent}
			}
			return core.Style{Display: core.DisplayNone}
		}}
	return core.View{Style: core.Style{Height: core.Pt(control), Direction: core.Row, AlignItems: core.AlignCenter, CornerRadius: controlRadius, BorderWidth: 1,
		Overflow: core.Hidden, Transition: fast}.Merge(style),
		StyleFunc: func() core.Style {
			stroke := color(cx, "controlStroke")
			if focused() {
				return core.Style{Background: color(cx, "controlFillInputActive"),
					BorderColors: core.EdgeColors{Top: stroke, Right: stroke, Bottom: cx.Palette().Accent, Left: stroke}}
			}
			return core.Style{Background: color(cx, "controlFill"),
				BorderColors: core.EdgeColors{Top: stroke, Right: stroke, Bottom: color(cx, "controlStrongStroke"), Left: stroke},
				Hover:        &core.Style{Background: color(cx, "controlFillSecondary")}}
		},
		Children: append(children, underline)}
}

// Field is WinUI's text box under its header.
func (Look) Field(cx *core.Scope, f look.Field) core.Node {
	focused := core.NewSignal(cx, false)
	input := core.Input{TestID: f.TestID, LabelFunc: f.Label, Value: f.Value, OnChange: f.OnChange, PlaceholderFunc: f.Placeholder,
		OnFocus: func() { focused.Set(true) }, OnBlur: func() { focused.Set(false) },
		Style: core.Style{FlexGrow: 1, AlignSelf: core.AlignStretch, Padding: core.Edges{Left: 10, Right: 10}, FontSize: body, FontFamily: textFont,
			Background: core.Transparent, BorderWidth: 0},
		StyleFunc: func() core.Style {
			return core.Style{Color: cx.Palette().Text, PlaceholderColor: cx.Palette().TextMuted, CaretColor: cx.Palette().Text}
		}}
	width := core.Style{AlignSelf: core.AlignStretch}
	if placeKey.Use(cx) == inCard {
		width = core.Style{Width: core.Pt(280)}
	}
	return labelled(cx, f.Label, nil, textBox(cx, focused.Get, width, input))
}

// radio is WinUI's radio button: a ring that fills with the accent around
// a dot once chosen, the dot growing while the pointer rests on it and
// shrinking while it presses it, beside its words.
func radio(cx *core.Scope, testID string, words func() string, on func() bool, choose func()) core.Node {
	group := "radio-" + testID
	dot := core.View{Style: core.Style{Width: core.Pt(12), Height: core.Pt(12), CornerRadius: 6, Transition: move},
		StyleFunc: func() core.Style {
			if !on() {
				return core.Style{Background: color(cx, "textOnAccent"), Transform: core.Transform{Scale: 0}, Opacity: core.Alpha(0)}
			}
			return core.Style{Background: color(cx, "textOnAccent"), Transform: core.Transform{Scale: 1}, Opacity: core.Alpha(1),
				GroupStyle: &core.GroupStyle{Name: group, Hover: &core.Style{Transform: core.Transform{Scale: 14.0 / 12}},
					Pressed: &core.Style{Transform: core.Transform{Scale: 10.0 / 12}}}}
		}}
	ring := core.View{Style: core.Style{Width: core.Pt(20), Height: core.Pt(20), CornerRadius: 10, BorderWidth: 1, AlignItems: core.AlignCenter,
		JustifyContent: core.JustifyCenter, FlexShrink: core.NoShrink, Transition: fast},
		StyleFunc: func() core.Style {
			if on() {
				return core.Style{Background: cx.Palette().Accent, BorderColor: cx.Palette().Accent,
					GroupStyle: &core.GroupStyle{Name: group, Hover: &core.Style{Background: cx.Palette().AccentHover, BorderColor: cx.Palette().AccentHover}}}
			}
			return core.Style{Background: color(cx, "controlAltFillSecondary"), BorderColor: color(cx, "controlStrongStroke"),
				GroupStyle: &core.GroupStyle{Name: group, Hover: &core.Style{Background: color(cx, "controlAltFillTertiary")},
					Pressed: &core.Style{Background: color(cx, "controlAltFillQuarternary")}}}
		},
		Children: []core.Node{dot}}
	return base.Button{TestID: testID, Role: core.RoleRadio, LabelFunc: words, Selected: on,
		OnPress: func(core.PressEvent) {
			if !on() {
				choose()
			}
		},
		Style:    core.Style{Group: group, Direction: core.Row, AlignItems: core.AlignCenter, Gap: 8, MinHeight: core.Pt(control), Padding: core.Edges{Right: 8}},
		Children: []core.Node{ring, core.Text{ContentFunc: words, MaxLines: 2, StyleFunc: textStyle(cx, body, core.FontWeightNormal, "text")}}}
}

// Choice is WinUI's radio buttons, side by side under the choice's
// label.
func (Look) Choice(cx *core.Scope, c look.Choice) core.Node {
	var radios []core.Node
	for _, o := range c.Options {
		radios = append(radios, radio(cx, c.TestID+"-"+o.ID, o.Text, func() bool { return c.Selected() == o.ID }, func() { c.OnSelect(o.ID) }))
	}
	return stacked(cx, c.Label, core.View{TestID: c.TestID, Role: core.RoleRadioGroup, LabelFunc: c.Label,
		Style: core.Style{Direction: core.Row, Wrap: core.Wrap, ColumnGap: 24, RowGap: 4}, Children: radios})
}

// Select is WinUI's combo box: the choice and a chevron on a standard
// button's fill, at the end of a settings card or under its header,
// opening a list on Acrylic's color whose choice shows the accent pill.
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
	frame := core.Style{Height: core.Pt(control), MinWidth: core.Pt(200), Direction: core.Row, AlignItems: core.AlignCenter,
		Padding: core.Edges{Left: 11}, CornerRadius: controlRadius, BorderWidth: 1, Transition: fast}
	if placeKey.Use(cx) != inCard {
		frame.AlignSelf = core.AlignStart
	}
	trigger := core.View{Style: core.Style{FlexGrow: 1, Direction: core.Row, AlignItems: core.AlignCenter}, Children: []core.Node{
		core.Text{ContentFunc: current, MaxLines: 1, Style: core.Style{FlexGrow: 1, FlexShrink: core.Shrink(1), FontSize: body, FontFamily: textFont}},
		core.View{Style: core.Style{Width: core.Pt(control), AlignItems: core.AlignCenter}, StyleFunc: func() core.Style { return core.Style{Color: cx.Palette().TextMuted} },
			Children: []core.Node{icon(svg("chevron_down"), 12)}},
	}}
	combo := base.Select{TestID: s.TestID, LabelFunc: s.Label, Items: items,
		Value:        func() *string { v := s.Selected(); return &v },
		Open:         open.Get,
		OnOpenChange: func(o bool, _ base.Reason) { open.Set(o) },
		OnChange: func(v *string) {
			if v != nil {
				s.OnSelect(*v)
			}
		},
		Placement: core.PlaceBottom, Align: core.AlignStart, Offset: 4,
		Style:     frame,
		StyleFunc: func() core.Style { return buttonStyle(cx, false, false) },
		Trigger:   trigger,
		PopupStyle: core.Style{MinWidth: core.Pt(200), Padding: core.Edges{Top: 2, Bottom: 2}, CornerRadius: overlayRadius, BorderWidth: 1, Overflow: core.Hidden,
			ShadowOffset: core.Point{Y: 8}, ShadowRadius: 16, FontFamily: textFont},
		PopupStyleFunc: func() core.Style {
			return core.Style{Background: color(cx, "flyout"), BorderColor: color(cx, "flyoutStroke"), ShadowColor: core.RGBA(0, 0.14)}
		},
		StartingStyle: core.Style{Opacity: core.Alpha(faint), Transform: core.Transform{TranslateY: -12}, Transition: enter},
		EndingStyle:   core.Style{Opacity: core.Alpha(0), Transition: leave},
		ItemStyle:     core.Style{MinHeight: core.Pt(control + 4), Direction: core.Row, AlignItems: core.AlignCenter, Margin: core.Edges{Top: 2, Bottom: 2, Left: 5, Right: 5}, CornerRadius: controlRadius},
		ItemStyleFunc: func() core.Style {
			return core.Style{Color: cx.Palette().Text, FontSize: body, Hover: &core.Style{Background: color(cx, "subtleFillSecondary")},
				Focus: &core.Style{Background: color(cx, "subtleFillSecondary")}, Pressed: &core.Style{Background: color(cx, "subtleFillTertiary")}}
		},
		RenderItem: func(e base.SelectEntry) core.Node {
			on := func() bool { return s.Selected() == e.Value }
			return core.View{TestID: s.TestID + "-" + e.Value, Style: core.Style{FlexGrow: 1, AlignSelf: core.AlignStretch, Direction: core.Row, AlignItems: core.AlignCenter,
				Padding: core.Edges{Left: 11, Right: 11}, CornerRadius: controlRadius},
				StyleFunc: func() core.Style {
					if on() {
						return core.Style{Background: color(cx, "subtleFillSecondary")}
					}
					return core.Style{}
				},
				Children: []core.Node{
					core.View{Style: core.Style{Position: core.Absolute, Left: core.Pt(0), Top: core.Pt((control + 4 - indicator) / 2), Width: core.Pt(3), Height: core.Pt(indicator), CornerRadius: 1.5},
						StyleFunc: func() core.Style {
							if !on() {
								return core.Style{Display: core.DisplayNone}
							}
							return core.Style{Background: cx.Palette().Accent}
						}},
					core.Text{Content: e.Title, MaxLines: 1},
				}}
		}}
	return labelled(cx, s.Label, nil, combo)
}

// MarkChoice is WinUI's grid view: the icons on tiles, the chosen one
// framed in the accent and drawn in the habit's color, or the colors as
// swatches, as Settings shows the accent colors, the chosen one ringed
// and checked.
func (Look) MarkChoice(cx *core.Scope, mc look.MarkChoice) core.Node {
	var items []core.Node
	if mc.Kind == look.MarkColors {
		for _, name := range look.HabitColors {
			selected := func() bool { return mc.Value().Color == name }
			items = append(items, base.Button{TestID: mc.TestID + "-" + name, Role: core.RoleRadio, Label: name, Selected: selected,
				OnPress: func(core.PressEvent) { mc.OnSelect(name) },
				Style:   core.Style{Width: core.Pt(48), Height: core.Pt(48), Padding: core.All(3), CornerRadius: 7, BorderWidth: 2, Transition: fast},
				StyleFunc: func() core.Style {
					if selected() {
						return core.Style{BorderColor: cx.Palette().Text}
					}
					return core.Style{BorderColor: core.Transparent, Hover: &core.Style{BorderColor: color(cx, "controlStrongStroke").Faded(0.5)}}
				},
				Children: []core.Node{core.View{Style: core.Style{FlexGrow: 1, CornerRadius: controlRadius, AlignItems: core.AlignCenter, JustifyContent: core.JustifyCenter},
					StyleFunc: func() core.Style {
						return core.Style{Background: habitColor(cx, name), Color: color(cx, "textOnAccent")}
					},
					Children: []core.Node{core.View{Style: core.Style{Transition: enter}, StyleFunc: func() core.Style {
						if selected() {
							return core.Style{Opacity: core.Alpha(1), Transform: core.Transform{Scale: 1}}
						}
						return core.Style{Opacity: core.Alpha(0), Transform: core.Transform{Scale: 0.6}}
					}, Children: []core.Node{icon(svg("checkmark"), 16)}}}}}})
		}
	} else {
		for _, name := range look.HabitIcons {
			selected := func() bool { return mc.Value().Icon == name }
			items = append(items, base.Button{TestID: mc.TestID + "-" + name, Role: core.RoleRadio, Label: name, Selected: selected,
				OnPress: func(core.PressEvent) { mc.OnSelect(name) },
				Style: core.Style{Width: core.Pt(44), Height: core.Pt(44), AlignItems: core.AlignCenter, JustifyContent: core.JustifyCenter,
					CornerRadius: controlRadius, BorderWidth: 2, Transition: fast},
				StyleFunc: func() core.Style {
					if selected() {
						return core.Style{BorderColor: cx.Palette().Accent, Background: color(cx, "subtleFillSecondary"), Color: habitColor(cx, mc.Value().Color)}
					}
					return core.Style{BorderColor: core.Transparent, Color: cx.Palette().Text,
						Hover: &core.Style{Background: color(cx, "subtleFillSecondary")}, Pressed: &core.Style{Background: color(cx, "subtleFillTertiary")}}
				},
				Children: []core.Node{icon(habitIcon(name), 20)}})
		}
	}
	return stacked(cx, mc.Label, core.View{TestID: mc.TestID, Role: core.RoleRadioGroup, LabelFunc: mc.Label,
		Style: core.Style{Direction: core.Row, Wrap: core.Wrap, Gap: 4}, Children: items})
}

// Stepper is WinUI's number box with its spin buttons inline: the value
// in a text box, with buttons that add one and take one away at its end,
// and the value in words beside it.
func (Look) Stepper(cx *core.Scope, s look.Stepper) core.Node {
	at := func(by int) func() { return func() { s.OnChange(min(max(s.Value()+by, s.Min), s.Max)) } }
	spin := func(id, name, label string, disabled func() bool, press func()) core.Node {
		return base.Button{TestID: s.TestID + "-" + id, Label: label, Disabled: disabled, OnPress: func(core.PressEvent) { press() },
			Style: core.Style{Width: core.Pt(28), Height: core.Pt(24), AlignItems: core.AlignCenter, JustifyContent: core.JustifyCenter,
				CornerRadius: controlRadius, Transition: fast},
			StyleFunc: func() core.Style {
				if disabled() {
					return core.Style{Color: color(cx, "textDisabled")}
				}
				return core.Style{Color: cx.Palette().TextMuted, Hover: &core.Style{Background: color(cx, "subtleFillSecondary")},
					Pressed: &core.Style{Background: color(cx, "subtleFillTertiary"), Color: color(cx, "textTertiary")}}
			},
			Children: []core.Node{icon(svg(name), 12)}}
	}
	box := core.View{TestID: s.TestID, LabelFunc: func() string { return strconv.Itoa(s.Value()) }, Children: []core.Node{
		textBox(cx, func() bool { return false }, core.Style{Width: core.Pt(120), Padding: core.Edges{Left: 11, Right: 3}, Gap: 2},
			core.Text{ContentFunc: func() string { return strconv.Itoa(s.Value()) }, Style: core.Style{FlexGrow: 1, FontVariant: core.FontTabularNums},
				StyleFunc: textStyle(cx, body, core.FontWeightNormal, "text")},
			spin("plus", "chevron_up", "+", func() bool { return s.Value() >= s.Max }, at(1)),
			spin("minus", "chevron_down", "−", func() bool { return s.Value() <= s.Min }, at(-1)),
		)}}
	if placeKey.Use(cx) == inCard {
		return labelled(cx, s.Label, s.Text, box)
	}
	return labelled(cx, s.Label, nil, core.View{Style: core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 12}, Children: []core.Node{
		box, core.Text{ContentFunc: func() string { return text(s.Text) }, StyleFunc: textStyle(cx, body, core.FontWeightNormal, "textMuted")},
	}})
}

// Toggle is WinUI's toggle switch: a pill that fills with the accent as
// its knob slides across, at the end of a settings card or under its
// header.
func (Look) Toggle(cx *core.Scope, t look.Toggle) core.Node {
	const group = "toggle"
	sw := base.Switch{TestID: t.TestID, LabelFunc: t.Title, Checked: t.On, OnChange: t.OnChange,
		Style: core.Style{Group: group, Width: core.Pt(40), Height: core.Pt(20), CornerRadius: 10, BorderWidth: 1, Padding: core.Edges{Left: 3, Right: 3},
			JustifyContent: core.JustifyCenter, FlexShrink: core.NoShrink, Transition: fast},
		StyleFunc: func() core.Style {
			if t.On() {
				return core.Style{Background: cx.Palette().Accent, BorderColor: cx.Palette().Accent,
					Hover:   &core.Style{Background: cx.Palette().AccentHover, BorderColor: cx.Palette().AccentHover},
					Pressed: &core.Style{Background: cx.Palette().AccentPressed, BorderColor: cx.Palette().AccentPressed}}
			}
			return core.Style{Background: color(cx, "controlAltFillSecondary"), BorderColor: color(cx, "controlStrongStroke"),
				Hover: &core.Style{Background: color(cx, "controlAltFillTertiary")}, Pressed: &core.Style{Background: color(cx, "controlAltFillQuarternary")}}
		},
		ThumbStyle: core.Style{Width: core.Pt(12), Height: core.Pt(12), CornerRadius: 6, Transition: core.Transition{Duration: move.Duration, Easing: move.Easing, Properties: everything}},
		ThumbStyleFunc: func() core.Style {
			st := core.Style{AlignSelf: core.AlignStart, Background: color(cx, "controlStrongFill")}
			if t.On() {
				st = core.Style{AlignSelf: core.AlignEnd, Background: color(cx, "textOnAccent")}
			}
			st.GroupStyle = &core.GroupStyle{Name: group, Hover: &core.Style{Transform: core.Transform{Scale: 14.0 / 12}},
				Pressed: &core.Style{Transform: core.Transform{ScaleX: 17.0 / 12, ScaleY: 14.0 / 12}}}
			return st
		}}
	return labelled(cx, t.Title, nil, sw)
}

// TimeField is WinUI's time picker: the hour and the minute in columns
// of a standard button's fill, between hairlines, each set by typing or
// by the arrow keys.
func (Look) TimeField(cx *core.Scope, t look.TimeField) core.Node {
	picker := core.Dynamic(func(cx *core.Scope) core.Node {
		// The hairlines take the appearance's color as the picker is
		// built again for it.
		line := core.RGBA(0, 0.0588)
		if cx.Env().Dark() {
			line = core.RGBA(0xffffff, 0.0837)
		}
		return base.TimeField{TestID: t.TestID, Label: text(t.Label),
			Value:    func() base.TimeOfDay { h, m := t.Value(); return base.TimeOfDay{Hour: h, Minute: m} },
			OnChange: func(v base.TimeOfDay) { t.OnChange(v.Hour, v.Minute) },
			Style:    core.Style{FlexGrow: 1, AlignSelf: core.AlignStretch, Direction: core.Row, AlignItems: core.AlignStretch},
			StyleFunc: func() core.Style {
				return core.Style{Color: cx.Palette().Text, FontSize: body, FontFamily: textFont}
			},
			SegmentStyle: core.Style{FlexGrow: 1, FlexBasis: core.Pt(0), AlignItems: core.AlignCenter, JustifyContent: core.JustifyCenter, Transition: fast},
			SegmentStyleFunc: func() core.Style {
				return core.Style{FontSize: body, FontVariant: core.FontTabularNums, Hover: &core.Style{Background: color(cx, "subtleFillSecondary")},
					Focus: &core.Style{Background: cx.Palette().Accent, Color: color(cx, "textOnAccent")}}
			},
			SeparatorStyle: core.Style{Width: core.Pt(1), Overflow: core.Hidden, Color: core.Transparent, Background: line}}
	})
	box := core.View{Style: core.Style{Width: core.Pt(242), Height: core.Pt(control), Direction: core.Row, CornerRadius: controlRadius, BorderWidth: 1, Overflow: core.Hidden},
		StyleFunc: func() core.Style { return buttonStyle(cx, false, false) },
		Children:  []core.Node{picker}}
	return labelled(cx, t.Label, nil, box)
}
