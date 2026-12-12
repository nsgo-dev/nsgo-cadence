package material

import (
	"strconv"

	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/core"

	"github.com/oneo-dev/test-project-07/look"
)

// labelled is a control under its label: a list item's headline, or a
// form's label in title small type.
func labelled(cx *core.Scope, label func() string, control core.Node) core.Node {
	title := core.Text{ContentFunc: func() string { return text(label) }, StyleFunc: textStyle(cx, bodyLarge, core.FontWeightNormal, "onSurface")}
	gap := core.Points(12)
	if placeKey.Use(cx) != inList {
		title.StyleFunc = textStyle(cx, titleSmall, core.FontWeightMedium, "onSurfaceVariant")
	}
	return item(cx, core.Style{Gap: gap}, title, control)
}

// filled is Material's filled text field around content: a container
// with an active indicator along its bottom, thicker and in the primary
// color while focused, and its label inside it, raised over the content
// while raised says so.
func filled(cx *core.Scope, label func() string, raised, focused func() bool, content core.Node) core.Node {
	return core.View{Style: core.Style{Height: core.Pt(56), CornerRadii: core.Corners{TopLeft: shapeXS, TopRight: shapeXS}, Transition: effects},
		StyleFunc: func() core.Style {
			st := core.Style{Background: color(cx, "surfaceContainerHighest"), Borders: core.Edges{Bottom: 1}, BorderColor: color(cx, "onSurfaceVariant")}
			if focused() {
				st.Borders, st.BorderColor = core.Edges{Bottom: 2}, color(cx, "primary")
			}
			return st
		},
		Children: []core.Node{
			core.View{PointerEvents: core.PointerEventsNone, Style: core.Style{Position: core.Absolute, Left: core.Pt(16), Right: core.Pt(16), Transition: effects},
				StyleFunc: func() core.Style {
					if raised() {
						return core.Style{Top: core.Pt(8)}
					}
					return core.Style{Top: core.Pt(16)}
				},
				Children: []core.Node{core.Text{ContentFunc: func() string { return text(label) }, MaxLines: 1, StyleFunc: func() core.Style {
					st := core.Style{FontSize: bodyLarge, Color: color(cx, "onSurfaceVariant"), Transition: effects}
					if raised() {
						st.FontSize = labelMedium
					}
					if focused() {
						st.Color = color(cx, "primary")
					}
					return st
				}}}},
			content,
		}}
}

// Field is Material's filled text field, its label inside it until the
// user types.
func (Look) Field(cx *core.Scope, f look.Field) core.Node {
	focused := core.NewSignal(cx, false)
	raised := func() bool { return focused.Get() || f.Value() != "" }
	input := core.Input{TestID: f.TestID, LabelFunc: f.Label, Value: f.Value, OnChange: f.OnChange,
		OnFocus: func() { focused.Set(true) }, OnBlur: func() { focused.Set(false) },
		PlaceholderFunc: func() string {
			if focused.Get() {
				return text(f.Placeholder)
			}
			return ""
		},
		Style: core.Style{Position: core.Absolute, Left: core.Pt(16), Right: core.Pt(16), Top: core.Pt(24), Bottom: core.Pt(4), FontSize: bodyLarge},
		StyleFunc: func() core.Style {
			return core.Style{Color: color(cx, "onSurface"), PlaceholderColor: color(cx, "onSurfaceVariant"), CaretColor: color(cx, "primary")}
		}}
	return item(cx, core.Style{}, filled(cx, f.Label, raised, focused.Get, input))
}

// connected is Material 3 Expressive's connected button group: the
// options side by side, a little apart, the group's outer corners round
// and its inner ones small, and the selected one in the primary color,
// which springs round as the user picks it.
func connected(cx *core.Scope, testID string, label func() string, options []look.Option, selected func() string, onSelect func(string)) core.Node {
	const full, inner = core.Points(20), core.Points(8)
	var buttons []core.Node
	for i, o := range options {
		on := func() bool { return selected() == o.ID }
		left, right := inner, inner
		if i == 0 {
			left = full
		}
		if i == len(options)-1 {
			right = full
		}
		buttons = append(buttons, base.Button{TestID: testID + "-" + o.ID, Role: core.RoleRadio, LabelFunc: o.Text, Selected: on,
			OnPress: func(core.PressEvent) {
				if !on() {
					onSelect(o.ID)
				}
			},
			Style: core.Style{FlexGrow: 1, FlexBasis: core.Pt(0), MinWidth: core.Pt(0), MinHeight: core.Pt(40), AlignItems: core.AlignCenter, JustifyContent: core.JustifyCenter,
				Padding: core.Edges{Top: 6, Bottom: 6, Left: 12, Right: 12}, Transition: shape},
			StyleFunc: func() core.Style {
				if on() {
					return core.Style{CornerRadii: core.Corners{TopLeft: full, BottomLeft: full, TopRight: full, BottomRight: full},
						Background: color(cx, "primary"), Color: color(cx, "onPrimary")}
				}
				c := color(cx, "onSurfaceVariant")
				return core.Style{CornerRadii: core.Corners{TopLeft: left, BottomLeft: left, TopRight: right, BottomRight: right},
					Background: color(cx, "surfaceContainerHighest"), Color: c,
					Pressed: &core.Style{Background: pressed(color(cx, "surfaceContainerHighest"), c), CornerRadii: core.Corners{TopLeft: full, BottomLeft: full, TopRight: full, BottomRight: full}}}
			},
			Children: []core.Node{core.Text{ContentFunc: o.Text, MaxLines: 2, Style: core.Style{FontSize: labelLarge, FontWeight: core.FontWeightMedium, TextAlign: core.TextAlignCenter}}}})
	}
	return core.View{TestID: testID, Role: core.RoleRadioGroup, LabelFunc: label, Style: core.Style{Direction: core.Row, Gap: 2}, Children: buttons}
}

// Choice is a connected button group under its label.
func (Look) Choice(cx *core.Scope, c look.Choice) core.Node {
	return labelled(cx, c.Label, connected(cx, c.TestID, c.Label, c.Options, c.Selected, c.OnSelect))
}

// Select is an exposed dropdown menu: a list item, or a filled field in
// a form, of its label over the choice and a dropdown arrow, opening a
// menu whose choice shows on the secondary container.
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
	arrow := core.View{Style: core.Style{Transition: shape}, StyleFunc: func() core.Style {
		st := core.Style{Color: color(cx, "onSurfaceVariant")}
		if open.Get() {
			st.Transform = core.Transform{Rotate: 3.14159}
		}
		return st
	}, Children: []core.Node{icon(symbol("arrow_drop_down"), 24)}}
	list := placeKey.Use(cx) == inList
	var trigger core.Node
	triggerStyle := core.Style{}
	if list {
		trigger = core.View{Style: core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 16, FlexGrow: 1}, Children: []core.Node{
			headlined(cx, s.Label, current, nil), arrow}}
		triggerStyle = itemStyle()
	} else {
		trigger = filled(cx, s.Label, func() bool { return true }, open.Get, core.View{
			Style: core.Style{Position: core.Absolute, Left: core.Pt(16), Right: core.Pt(12), Top: core.Pt(24), Bottom: core.Pt(4), Direction: core.Row, AlignItems: core.AlignCenter},
			Children: []core.Node{
				core.Text{ContentFunc: current, MaxLines: 1, Style: core.Style{FlexGrow: 1}, StyleFunc: textStyle(cx, bodyLarge, core.FontWeightNormal, "onSurface")},
				arrow,
			}})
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
		Style: triggerStyle.Merge(core.Style{Transition: effects}),
		StyleFunc: func() core.Style {
			if list {
				return core.Style{Background: color(cx, "surfaceContainer"), Pressed: pressedItem(cx)}
			}
			return core.Style{}
		},
		Trigger:    trigger,
		PopupStyle: core.Style{MinWidth: core.Pt(200), Padding: core.Edges{Top: 4, Bottom: 4, Left: 4, Right: 4}, CornerRadius: shapeL, Overflow: core.Hidden, ShadowOffset: core.Point{Y: 2}, ShadowRadius: 6},
		PopupStyleFunc: func() core.Style {
			return core.Style{Background: color(cx, "surfaceContainer"), ShadowColor: core.RGBA(0, 0.25)}
		},
		StartingStyle: core.Style{Opacity: core.Alpha(0), Transform: core.Transform{ScaleY: 0.8, TranslateY: -8}, Transition: emphasized},
		EndingStyle:   core.Style{Opacity: core.Alpha(0), Transition: effects},
		ItemStyle:     core.Style{MinHeight: core.Pt(48), Direction: core.Row, AlignItems: core.AlignCenter, Gap: 12, Padding: core.Edges{Left: 12, Right: 16}, CornerRadius: shapeM},
		ItemStyleFunc: func() core.Style {
			return core.Style{Color: color(cx, "onSurface"), FontSize: bodyLarge, Focus: &core.Style{Background: color(cx, "onSurface").Faded(0.1)}}
		},
		RenderItem: func(e base.SelectEntry) core.Node {
			on := func() bool { return s.Selected() == e.Value }
			return core.View{TestID: s.TestID + "-" + e.Value, Style: core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 12, FlexGrow: 1,
				Margin: core.Edges{Left: -12, Right: -16}, Padding: core.Edges{Left: 12, Right: 16}, MinHeight: core.Pt(48), CornerRadius: shapeM},
				StyleFunc: func() core.Style {
					if on() {
						return core.Style{Background: color(cx, "secondaryContainer"), Color: color(cx, "onSecondaryContainer")}
					}
					return core.Style{}
				},
				Children: []core.Node{
					core.View{Style: core.Style{Width: core.Pt(24), Height: core.Pt(24)}, StyleFunc: func() core.Style {
						if !on() {
							return core.Style{Opacity: core.Alpha(0)}
						}
						return core.Style{}
					}, Children: []core.Node{icon(symbol("check"), 24)}},
					core.Text{Content: e.Title, MaxLines: 1},
				}}
		}}
}

// MarkChoice is a grid of the symbols on circles, the chosen one in the
// habit's color and morphed to a rounded square, or of the colors as
// dots, the chosen one checked.
func (Look) MarkChoice(cx *core.Scope, mc look.MarkChoice) core.Node {
	var items []core.Node
	if mc.Kind == look.MarkColors {
		for _, name := range look.HabitColors {
			selected := func() bool { return mc.Value().Color == name }
			items = append(items, base.Button{TestID: mc.TestID + "-" + name, Role: core.RoleRadio, Label: name, Selected: selected,
				OnPress: func(core.PressEvent) { mc.OnSelect(name) },
				Style:   core.Style{Width: core.Pt(48), Height: core.Pt(48), AlignItems: core.AlignCenter, JustifyContent: core.JustifyCenter},
				Children: []core.Node{core.View{Style: core.Style{Width: core.Pt(40), Height: core.Pt(40), AlignItems: core.AlignCenter, JustifyContent: core.JustifyCenter, Transition: shape},
					StyleFunc: func() core.Style {
						st := core.Style{Background: habitColor(cx, name, false), Color: habitColor(cx, name, true), CornerRadius: 20}
						if selected() {
							st.CornerRadius = shapeM
						}
						return st
					},
					Children: []core.Node{core.View{Style: core.Style{Transition: shape}, StyleFunc: func() core.Style {
						if selected() {
							return core.Style{Opacity: core.Alpha(1), Transform: core.Transform{Scale: 1}}
						}
						return core.Style{Opacity: core.Alpha(0), Transform: core.Transform{Scale: 0.5}}
					}, Children: []core.Node{icon(symbol("check"), 24)}}}}}})
		}
	} else {
		for _, name := range look.HabitIcons {
			selected := func() bool { return mc.Value().Icon == name }
			items = append(items, base.Button{TestID: mc.TestID + "-" + name, Role: core.RoleRadio, Label: name, Selected: selected,
				OnPress: func(core.PressEvent) { mc.OnSelect(name) },
				Style:   core.Style{Width: core.Pt(48), Height: core.Pt(48), AlignItems: core.AlignCenter, JustifyContent: core.JustifyCenter, Transition: shape},
				StyleFunc: func() core.Style {
					if selected() {
						c := mc.Value().Color
						return core.Style{CornerRadius: shapeL, Background: habitColor(cx, c, false), Color: habitColor(cx, c, true)}
					}
					return core.Style{CornerRadius: 24, Background: color(cx, "surfaceContainerHighest"), Color: color(cx, "onSurfaceVariant")}
				},
				Children: []core.Node{icon(habitSymbol(name), 24)}})
		}
	}
	grid := core.View{TestID: mc.TestID, Role: core.RoleRadioGroup, LabelFunc: mc.Label,
		Style: core.Style{Direction: core.Row, Wrap: core.Wrap, Gap: 8}, Children: items}
	return labelled(cx, mc.Label, grid)
}

// Stepper is its label over the value in words, beside a connected pair
// of tonal icon buttons that take one away and add one.
func (Look) Stepper(cx *core.Scope, s look.Stepper) core.Node {
	at := func(by int) func() { return func() { s.OnChange(min(max(s.Value()+by, s.Min), s.Max)) } }
	step := func(id, symbolName, label string, disabled func() bool, press func(), corners core.Corners) core.Node {
		return base.Button{TestID: s.TestID + "-" + id, Label: label, Disabled: disabled, OnPress: func(core.PressEvent) { press() },
			Style: core.Style{Width: core.Pt(52), Height: core.Pt(40), AlignItems: core.AlignCenter, JustifyContent: core.JustifyCenter, CornerRadii: corners, Transition: shape},
			StyleFunc: func() core.Style {
				bg, fg := color(cx, "secondaryContainer"), color(cx, "onSecondaryContainer")
				st := core.Style{Background: bg, Color: fg, Pressed: &core.Style{Background: pressed(bg, fg), CornerRadii: core.Corners{TopLeft: 20, TopRight: 20, BottomLeft: 20, BottomRight: 20}}}
				if disabled() {
					st.Background, st.Color = color(cx, "onSurface").Faded(0.1), color(cx, "onSurface").Faded(0.38)
				}
				return st
			},
			Children: []core.Node{icon(symbol(symbolName), 24)}}
	}
	return item(cx, core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 16},
		headlined(cx, s.Label, s.Text, nil),
		core.View{TestID: s.TestID, LabelFunc: func() string { return strconv.Itoa(s.Value()) }, Style: core.Style{Direction: core.Row, Gap: 2}, Children: []core.Node{
			step("minus", "remove", "−", func() bool { return s.Value() <= s.Min }, at(-1), core.Corners{TopLeft: 20, BottomLeft: 20, TopRight: 8, BottomRight: 8}),
			step("plus", "add", "+", func() bool { return s.Value() >= s.Max }, at(1), core.Corners{TopLeft: 8, BottomLeft: 8, TopRight: 20, BottomRight: 20}),
		}})
}

// Toggle is its title beside Android's own Material 3 switch, or one
// drawn as it where the system lends none.
func (Look) Toggle(cx *core.Scope, t look.Toggle) core.Node {
	sw := core.Show{When: func() bool { return core.SystemSwitchAvailable(cx) },
		Then: func(*core.Scope) core.Node {
			return core.SystemSwitch{TestID: t.TestID, LabelFunc: t.Title, Checked: t.On, OnChange: t.OnChange}
		},
		Else: func(cx *core.Scope) core.Node {
			return base.Switch{TestID: t.TestID, LabelFunc: t.Title, Checked: t.On, OnChange: t.OnChange,
				Style: core.Style{Width: core.Pt(52), Height: core.Pt(32), CornerRadius: 16, BorderWidth: 2, Padding: core.Edges{Left: 4, Right: 4},
					JustifyContent: core.JustifyCenter, Transition: effects},
				StyleFunc: func() core.Style {
					if t.On() {
						return core.Style{Background: color(cx, "primary"), BorderColor: color(cx, "primary")}
					}
					return core.Style{Background: color(cx, "surfaceContainerHighest"), BorderColor: color(cx, "outline")}
				},
				ThumbStyle: core.Style{Transition: shape},
				ThumbStyleFunc: func() core.Style {
					if t.On() {
						return core.Style{AlignSelf: core.AlignEnd, Width: core.Pt(24), Height: core.Pt(24), CornerRadius: 12, Margin: core.Edges{Right: -2},
							Background: color(cx, "onPrimary")}
					}
					return core.Style{AlignSelf: core.AlignStart, Width: core.Pt(16), Height: core.Pt(16), CornerRadius: 8, Background: color(cx, "outline")}
				}}
		}}
	return item(cx, core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 16},
		core.Text{ContentFunc: t.Title, Style: core.Style{FlexGrow: 1, FlexShrink: core.Shrink(1)}, StyleFunc: textStyle(cx, bodyLarge, core.FontWeightNormal, "onSurface")},
		sw)
}

// TimeField is Material's time input in a filled text field: the hour
// and the minute, each set by typing or by the arrow keys.
func (Look) TimeField(cx *core.Scope, t look.TimeField) core.Node {
	field := base.TimeField{TestID: t.TestID, Label: text(t.Label),
		Value:    func() base.TimeOfDay { h, mm := t.Value(); return base.TimeOfDay{Hour: h, Minute: mm} },
		OnChange: func(v base.TimeOfDay) { t.OnChange(v.Hour, v.Minute) },
		Style:    core.Style{Position: core.Absolute, Left: core.Pt(14), Top: core.Pt(24), Bottom: core.Pt(4)},
		StyleFunc: func() core.Style {
			return core.Style{Color: color(cx, "onSurface"), FontSize: bodyLarge}
		},
		SegmentStyle: core.Style{Padding: core.Edges{Left: 2, Right: 2}, CornerRadius: 4},
		SegmentStyleFunc: func() core.Style {
			return core.Style{FontSize: bodyLarge, FontVariant: core.FontTabularNums,
				Focus: &core.Style{Background: color(cx, "primaryContainer"), Color: color(cx, "onPrimaryContainer")}}
		}}
	return item(cx, core.Style{}, filled(cx, t.Label, func() bool { return true }, func() bool { return false }, field))
}
