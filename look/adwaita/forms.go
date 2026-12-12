package adwaita

import (
	"strconv"

	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/core"

	"github.com/oneo-dev/test-project-07/look"
)

// listed is row as a boxed list draws it, in a list of its own when its
// place is not one.
func listed(cx *core.Scope, row core.Node) core.Node {
	if placeKey.Use(cx) == inList {
		return row
	}
	return boxedList(cx, []core.Node{row})
}

// Field is AdwEntryRow: the row is the text field, its title resting in
// it while it is empty and rising above the text as the user types,
// under the accent's focus ring.
func (Look) Field(cx *core.Scope, f look.Field) core.Node {
	focused := core.NewSignal(cx, false)
	raised := func() bool { return focused.Get() || f.Value() != "" }
	input := core.Input{TestID: f.TestID, LabelFunc: f.Label, Value: f.Value, OnChange: f.OnChange, PlaceholderFunc: f.Placeholder,
		OnFocus: func() { focused.Set(true) }, OnBlur: func() { focused.Set(false) },
		Style: core.Style{FlexGrow: 1, AlignSelf: core.AlignStretch, Padding: core.Edges{Top: 22, Bottom: 6}, FontSize: body,
			Background: core.Transparent, BorderWidth: 0},
		StyleFunc: func() core.Style {
			return core.Style{Color: cx.Palette().Text, PlaceholderColor: cx.Palette().TextMuted, CaretColor: cx.Palette().Text}
		}}
	title := core.Text{ContentFunc: func() string { return text(f.Label) }, MaxLines: 1, PointerEvents: core.PointerEventsNone,
		Style: core.Style{Position: core.Absolute, Left: core.Pt(12), Right: core.Pt(12), Transition: state},
		StyleFunc: func() core.Style {
			if raised() {
				return core.Style{Top: core.Pt(8), FontSize: subtitle, Color: cx.Palette().TextMuted}
			}
			return core.Style{Top: core.Pt(18), FontSize: body, Color: cx.Palette().TextMuted}
		}}
	return listed(cx, core.View{Style: rowFrame.Merge(core.Style{MinHeight: core.Pt(58)}),
		StyleFunc: func() core.Style {
			st := rowStyle(cx, false)
			if focused.Get() {
				st.OutlineWidth, st.OutlineOffset, st.OutlineColor = 2, -2, color(cx, "focus")
			}
			return st
		},
		Children: []core.Node{input, title}})
}

// suffixed is a row of title with control at its end, wrapping it under
// the title where the row is too narrow for both.
func suffixed(cx *core.Scope, title, detail func() string, control core.Node) core.Node {
	return listed(cx, core.View{Style: rowFrame.Merge(core.Style{Wrap: core.Wrap, ColumnGap: 12, Padding: core.Edges{Top: 6, Bottom: 6, Left: 12, Right: 12}}),
		StyleFunc: func() core.Style { return rowStyle(cx, false) },
		Children: []core.Node{
			core.View{Style: core.Style{FlexGrow: 1, FlexShrink: core.Shrink(1), MinWidth: core.Pt(80)}, Children: []core.Node{titled(cx, title, detail, nil)}},
			control,
		}})
}

// Choice is an AdwActionRow ending in AdwToggleGroup: the options side by
// side in a sunken track, the chosen one raised on a card.
func (Look) Choice(cx *core.Scope, c look.Choice) core.Node {
	const pad = 3
	var toggles []core.Node
	for _, o := range c.Options {
		on := func() bool { return c.Selected() == o.ID }
		toggles = append(toggles, base.Button{TestID: c.TestID + "-" + o.ID, Role: core.RoleRadio, LabelFunc: o.Text, Selected: on,
			OnPress: func(core.PressEvent) {
				if !on() {
					c.OnSelect(o.ID)
				}
			},
			Style: core.Style{FlexGrow: 1, MinHeight: core.Pt(control - 2*pad), MinWidth: core.Pt(control), AlignItems: core.AlignCenter, JustifyContent: core.JustifyCenter,
				Padding: core.Edges{Left: 11 - pad, Right: 11 - pad}, CornerRadius: controlRadius - pad, Transition: state},
			StyleFunc: func() core.Style {
				st := core.Style{Color: cx.Palette().Text, FocusVisible: focusRing(cx, 0)}
				if on() {
					st.Background, st.Color = color(cx, "activeToggle"), color(cx, "activeToggleText")
					st.Shadows = []core.BoxShadow{{Offset: core.Point{Y: 1}, Blur: 3, Spread: 1, Color: core.RGBA(0x000006, 0.07)},
						{Offset: core.Point{Y: 2}, Blur: 6, Spread: 2, Color: core.RGBA(0x000006, 0.03)}}
				} else {
					st.Hover, st.Pressed = &core.Style{Background: color(cx, "flatHover")}, &core.Style{Background: color(cx, "flatActive")}
				}
				return st
			},
			Children: []core.Node{core.Text{ContentFunc: o.Text, MaxLines: 1, Style: core.Style{FontSize: body, FontWeight: core.FontWeightBold}}}})
	}
	group := core.View{TestID: c.TestID, Role: core.RoleRadioGroup, LabelFunc: c.Label,
		Style:     core.Style{Direction: core.Row, Padding: core.All(pad), CornerRadius: controlRadius, Gap: 0},
		StyleFunc: func() core.Style { return core.Style{Background: color(cx, "fill")} },
		Children:  toggles}
	return suffixed(cx, c.Label, nil, group)
}

// Select is AdwComboRow: the row shows the choice beside a drop-down
// arrow and opens a popover of the options, the chosen one checked.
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
	trigger := core.View{Style: core.Style{FlexGrow: 1, Direction: core.Row, AlignItems: core.AlignCenter, Gap: 6}, Children: []core.Node{
		titled(cx, s.Label, nil, nil),
		core.Text{ContentFunc: current, MaxLines: 1, Style: core.Style{FlexShrink: core.Shrink(1)}, StyleFunc: textStyle(cx, body, core.FontWeightNormal, "dim")},
		core.View{StyleFunc: func() core.Style { return core.Style{Color: cx.Palette().Text} }, Children: []core.Node{icon(svg("pan-down"))}},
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
		Placement: core.PlaceBottom, Align: core.AlignEnd, Offset: 4,
		Style:      rowFrame,
		StyleFunc:  func() core.Style { return rowStyle(cx, true) },
		Trigger:    trigger,
		PopupStyle: core.Style{MinWidth: core.Pt(200), Padding: core.All(6), CornerRadius: dialogRadius, BorderWidth: 1, Overflow: core.Hidden},
		PopupStyleFunc: func() core.Style {
			return core.Style{Background: color(cx, "popover"), Color: cx.Palette().Text, BorderColor: color(cx, "popoverBorder"),
				Shadows: []core.BoxShadow{{Offset: core.Point{Y: 1}, Blur: 5, Spread: 1, Color: core.RGBA(0, 0.09)}, {Offset: core.Point{Y: 2}, Blur: 14, Spread: 3, Color: core.RGBA(0, 0.05)}}}
		},
		StartingStyle: core.Style{Opacity: core.Alpha(faint), Transform: core.Transform{Scale: 0.95}, Transition: enter},
		EndingStyle:   core.Style{Opacity: core.Alpha(0), Transition: leave},
		ItemStyle:     core.Style{MinHeight: core.Pt(32), Direction: core.Row, AlignItems: core.AlignCenter, CornerRadius: controlRadius},
		ItemStyleFunc: func() core.Style {
			return core.Style{Color: cx.Palette().Text, FontSize: body, Hover: &core.Style{Background: color(cx, "flatHover")},
				Focus: &core.Style{Background: color(cx, "flatHover")}, Pressed: &core.Style{Background: color(cx, "flatActive")}}
		},
		RenderItem: func(e base.SelectEntry) core.Node {
			on := func() bool { return s.Selected() == e.Value }
			return core.View{TestID: s.TestID + "-" + e.Value, Style: core.Style{FlexGrow: 1, AlignSelf: core.AlignStretch, Direction: core.Row, AlignItems: core.AlignCenter,
				Gap: 12, Padding: core.Edges{Left: 12, Right: 12}},
				Children: []core.Node{
					core.Text{Content: e.Title, MaxLines: 1, Style: core.Style{FlexGrow: 1}},
					core.View{StyleFunc: func() core.Style {
						if !on() {
							return core.Style{Opacity: core.Alpha(0)}
						}
						return core.Style{}
					}, Children: []core.Node{icon(svg("object-select"))}},
				}}
		}}
	return listed(cx, combo)
}

// MarkChoice is a group of a habit's symbols or colors: the symbols as
// flat round toggles, the chosen one filled with the habit's color, or
// the colors as GNOME Settings shows its accent colors, round swatches,
// the chosen one ringed and checked.
func (Look) MarkChoice(cx *core.Scope, mc look.MarkChoice) core.Node {
	var items []core.Node
	perRow := 6
	if mc.Kind == look.MarkColors {
		perRow = len(look.HabitColors)
		for _, name := range look.HabitColors {
			selected := func() bool { return mc.Value().Color == name }
			items = append(items, base.Button{TestID: mc.TestID + "-" + name, Role: core.RoleRadio, Label: name, Selected: selected,
				OnPress: func(core.PressEvent) { mc.OnSelect(name) },
				Style: core.Style{Width: core.Pt(32), Height: core.Pt(32), CornerRadius: 16, AlignItems: core.AlignCenter, JustifyContent: core.JustifyCenter,
					Margin: core.All(4), Transition: state},
				StyleFunc: func() core.Style {
					fill := habitColor(cx, name, true)
					st := core.Style{Background: fill, Color: core.RGB(0xffffff), OutlineColor: fill, OutlineWidth: 0, OutlineOffset: 2,
						Hover: &core.Style{OutlineWidth: 2, OutlineColor: fill.Faded(0.4)}}
					if selected() {
						st.OutlineWidth, st.Hover = 2, nil
					}
					st.FocusVisible = focusRing(cx, 2)
					return st
				},
				Children: []core.Node{core.View{Style: core.Style{Transition: state}, StyleFunc: func() core.Style {
					if selected() {
						return core.Style{Opacity: core.Alpha(1), Transform: core.Transform{Scale: 1}}
					}
					return core.Style{Opacity: core.Alpha(0), Transform: core.Transform{Scale: 0.6}}
				}, Children: []core.Node{icon(svg("object-select"))}}}})
		}
	} else {
		for _, name := range look.HabitIcons {
			selected := func() bool { return mc.Value().Icon == name }
			items = append(items, base.Button{TestID: mc.TestID + "-" + name, Role: core.RoleRadio, Label: name, Selected: selected,
				OnPress: func(core.PressEvent) { mc.OnSelect(name) },
				Style: core.Style{Width: core.Pt(40), Height: core.Pt(40), CornerRadius: 20, AlignItems: core.AlignCenter, JustifyContent: core.JustifyCenter,
					Transition: state},
				StyleFunc: func() core.Style {
					st := core.Style{Color: cx.Palette().Text, Hover: &core.Style{Background: color(cx, "flatHover")},
						Pressed: &core.Style{Background: color(cx, "flatActive")}, FocusVisible: focusRing(cx, -2)}
					if selected() {
						st.Background, st.Color, st.Hover = habitColor(cx, mc.Value().Color, true), core.RGB(0xffffff), nil
					}
					return st
				},
				Children: []core.Node{icon(habitIcon(name))}})
		}
	}
	var lines []core.Node
	for i := 0; i < len(items); i += perRow {
		lines = append(lines, core.View{Style: core.Style{Direction: core.Row, JustifyContent: core.JustifySpaceEvenly},
			Children: items[i:min(i+perRow, len(items))]})
	}
	grid := core.View{TestID: mc.TestID, Role: core.RoleRadioGroup, LabelFunc: mc.Label,
		Style: core.Style{Gap: 6, Padding: core.All(12)}, Children: lines}
	if placeKey.Use(cx) == inList {
		return core.View{Style: core.Style{Padding: core.Edges{Top: 12}, Borders: core.Edges{Top: 1}}, StyleFunc: func() core.Style { return rowStyle(cx, false) },
			Children: []core.Node{core.View{Style: core.Style{Padding: core.Edges{Left: 12, Right: 12}}, Children: []core.Node{
				core.Text{ContentFunc: func() string { return text(mc.Label) }, StyleFunc: textStyle(cx, body, core.FontWeightNormal, "text")},
			}}, grid}}
	}
	return core.View{Children: []core.Node{
		heading(cx, mc.Label),
		core.View{Style: core.Style{CornerRadius: cardRadius}, StyleFunc: func() core.Style { return cardStyle(cx) }, Children: []core.Node{grid}},
	}}
}

// Stepper is AdwSpinRow: its title over the value in words, and at its
// end the value between round buttons that take one away and add one.
func (Look) Stepper(cx *core.Scope, s look.Stepper) core.Node {
	at := func(by int) func() { return func() { s.OnChange(min(max(s.Value()+by, s.Min), s.Max)) } }
	spin := func(id, name, label string, disabled func() bool, press func()) core.Node {
		return base.Button{TestID: s.TestID + "-" + id, Label: label, Disabled: disabled, OnPress: func(core.PressEvent) { press() },
			Style: core.Style{Width: core.Pt(30), Height: core.Pt(30), CornerRadius: 15, AlignItems: core.AlignCenter, JustifyContent: core.JustifyCenter,
				Margin: core.Edges{Left: 2, Right: 2}, Transition: state},
			StyleFunc: func() core.Style {
				st := buttonStyle(cx, look.ButtonDefault)
				st.FocusVisible = focusRing(cx, -2)
				if disabled() {
					st.Opacity = core.Alpha(0.5)
				}
				return st
			},
			Children: []core.Node{icon(svg(name))}}
	}
	value := core.View{TestID: s.TestID, LabelFunc: func() string { return strconv.Itoa(s.Value()) },
		Style: core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 4}, Children: []core.Node{
			core.Text{ContentFunc: func() string { return strconv.Itoa(s.Value()) },
				Style:     core.Style{MinWidth: core.Pt(28), TextAlign: core.TextAlignCenter, FontVariant: core.FontTabularNums, Margin: core.Edges{Right: 4}},
				StyleFunc: textStyle(cx, body, core.FontWeightNormal, "text")},
			spin("minus", "minus", "−", func() bool { return s.Value() <= s.Min }, at(-1)),
			spin("plus", "plus", "+", func() bool { return s.Value() >= s.Max }, at(1)),
		}}
	return suffixed(cx, s.Label, s.Text, value)
}

// Toggle is AdwSwitchRow: the whole row is the switch, its title beside
// GTK's switch, a pill that fills with the accent as its knob slides.
func (Look) Toggle(cx *core.Scope, t look.Toggle) core.Node {
	const group = "switch"
	track := core.View{Style: core.Style{Width: core.Pt(46), Height: core.Pt(26), CornerRadius: 14, Padding: core.All(3), FlexShrink: core.NoShrink,
		Direction: core.Row, Transition: state},
		StyleFunc: func() core.Style {
			if t.On() {
				return core.Style{Background: cx.Palette().Accent, JustifyContent: core.JustifyEnd,
					GroupStyle: &core.GroupStyle{Name: group, Hover: &core.Style{Background: cx.Palette().AccentHover}, Pressed: &core.Style{Background: cx.Palette().AccentPressed}}}
			}
			return core.Style{Background: color(cx, "trough"), JustifyContent: core.JustifyStart,
				GroupStyle: &core.GroupStyle{Name: group, Hover: &core.Style{Background: color(cx, "switchHover")}, Pressed: &core.Style{Background: color(cx, "switchActive")}}}
		},
		Children: []core.Node{core.View{Style: core.Style{Width: core.Pt(20), Height: core.Pt(20), CornerRadius: 10,
			Transition: core.Transition{Duration: state.Duration, Easing: state.Easing, Properties: core.TransitionLayout | core.TransitionBackground}},
			StyleFunc: func() core.Style {
				st := core.Style{Background: color(cx, "sliderOff"), Shadows: []core.BoxShadow{{Offset: core.Point{Y: 2}, Blur: 4, Color: core.RGBA(0x000006, 0.2)}},
					GroupStyle: &core.GroupStyle{Name: group, Hover: &core.Style{Background: color(cx, "slider")}}}
				if t.On() {
					st.Background = color(cx, "slider")
				}
				return st
			}}}}
	return listed(cx, core.View{TestID: t.TestID, Role: core.RoleSwitch, LabelFunc: t.Title, Checked: t.On,
		OnPress: func(core.PressEvent) { t.OnChange(!t.On()) },
		Style:   rowFrame.Merge(core.Style{Group: group, ColumnGap: 12}),
		StyleFunc: func() core.Style {
			return rowStyle(cx, true)
		},
		Children: []core.Node{titled(cx, t.Title, nil, nil), track}})
}

// TimeField is an AdwActionRow ending in the hour and the minute in an
// entry's sunken fill, each set by typing or by the arrow keys, the one
// being set in the accent.
func (Look) TimeField(cx *core.Scope, t look.TimeField) core.Node {
	picker := base.TimeField{TestID: t.TestID, Label: text(t.Label),
		Value:    func() base.TimeOfDay { h, m := t.Value(); return base.TimeOfDay{Hour: h, Minute: m} },
		OnChange: func(v base.TimeOfDay) { t.OnChange(v.Hour, v.Minute) },
		Style:    core.Style{Height: core.Pt(control), Direction: core.Row, AlignItems: core.AlignCenter, Padding: core.Edges{Left: 6, Right: 6}, CornerRadius: controlRadius},
		StyleFunc: func() core.Style {
			return core.Style{Background: color(cx, "fill"), Color: cx.Palette().Text, FontSize: body}
		},
		SegmentStyle: core.Style{Padding: core.Edges{Left: 4, Right: 4, Top: 2, Bottom: 2}, CornerRadius: 6, Transition: state},
		SegmentStyleFunc: func() core.Style {
			return core.Style{FontSize: body, FontVariant: core.FontTabularNums, Hover: &core.Style{Background: color(cx, "flatHover")},
				Focus: &core.Style{Background: cx.Palette().Accent, Color: cx.Palette().AccentText}}
		},
		SeparatorStyle: core.Style{FontSize: body}}
	return suffixed(cx, t.Label, nil, picker)
}
