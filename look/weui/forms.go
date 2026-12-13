package weui

import (
	"strconv"

	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/core"

	"github.com/oneo-dev/test-project-07/look"
)

// labelWidth is a form cell's label's, as WeUI's weui-label.
const labelWidth core.Points = 105

// beside is a cell of its title, with its description, beside a control
// at its end.
func beside(cx *core.Scope, title, detail func() string, control core.Node) core.Node {
	return cell(cx, core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: gap}, gap,
		titled(cx, func() string { return text(title) }, detail), control)
}

// Field is a cell of WeUI's form: the label at its fixed width beside the
// input, which WeChat draws with its keyboard.
func (Look) Field(cx *core.Scope, f look.Field) core.Node {
	input := core.Input{TestID: f.TestID, LabelFunc: f.Label, Value: f.Value, OnChange: f.OnChange, PlaceholderFunc: f.Placeholder,
		Style: core.Style{FlexGrow: 1, FlexShrink: core.Shrink(1), MinHeight: core.Pt(24), FontSize: body, Padding: core.All(0)},
		StyleFunc: func() core.Style {
			return core.Style{Color: color(cx, "fg0"), PlaceholderColor: color(cx, "fg2"), CaretColor: color(cx, "brand")}
		}}
	return cell(cx, core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: gap}, gap,
		core.Text{ContentFunc: func() string { return text(f.Label) }, MaxLines: 2, Style: core.Style{Width: core.Pt(labelWidth), FlexShrink: core.NoShrink},
			StyleFunc: textStyle(cx, body, core.FontWeightNormal, "fg0")},
		input)
}

// radios is WeUI's radio list under its group title: a cell for each
// option, the chosen one checked in WeChat's green at its end.
func radios(cx *core.Scope, testID string, label func() string, options func() []look.Option, selected func() string, onSelect func(string)) core.Node {
	list := core.Each(options, func(o look.Option) string { return o.ID }, func(cx *core.Scope, o func() look.Option, _ func() int) core.Node {
		opt := o()
		on := func() bool { return selected() == opt.ID }
		return base.Button{TestID: testID + "-" + opt.ID, Role: core.RoleRadio, LabelFunc: opt.Text, Selected: on,
			OnPress: func(core.PressEvent) {
				if !on() {
					onSelect(opt.ID)
				}
			},
			Style:     cellStyle(),
			StyleFunc: func() core.Style { return core.Style{Pressed: pressedCell(cx)} },
			Children: []core.Node{
				separator(cx, gap),
				core.Text{ContentFunc: opt.Text, Style: core.Style{FlexGrow: 1, FlexShrink: core.Shrink(1)}, StyleFunc: textStyle(cx, body, core.FontWeightNormal, "fg0")},
				core.View{StyleFunc: func() core.Style {
					if on() {
						return core.Style{Color: color(cx, "brand")}
					}
					return core.Style{Opacity: core.Alpha(0)}
				}, Children: []core.Node{icon(svg("checked"), 16, 16)}},
			}}
	})
	return core.View{Children: []core.Node{
		groupTitle(cx, label, core.RoleNone),
		core.View{TestID: testID, Role: core.RoleRadioGroup, LabelFunc: label, Children: []core.Node{cells(cx, []core.Node{list})}},
	}}
}

// Choice is WeUI's radio list under its title.
func (Look) Choice(cx *core.Scope, c look.Choice) core.Node {
	return radios(cx, c.TestID, c.Label, func() []look.Option { return c.Options }, c.Selected, c.OnSelect)
}

// Select is a cell of its label and the choice, with WeUI's arrow,
// opening WeUI's action sheet of the options, the chosen one in WeChat's
// green.
func (Look) Select(cx *core.Scope, s look.Select) core.Node {
	current := func() string {
		for _, o := range s.Options() {
			if o.ID == s.Selected() {
				return text(o.Text)
			}
		}
		return ""
	}
	open := core.NewSignal(cx, false)
	trigger := base.Button{TestID: s.TestID, LabelFunc: s.Label, OnPress: func(core.PressEvent) { open.Set(true) },
		Style:     cellStyle(),
		StyleFunc: func() core.Style { return core.Style{Pressed: pressedCell(cx)} },
		Children: []core.Node{
			separator(cx, gap),
			core.Text{ContentFunc: func() string { return text(s.Label) }, Style: core.Style{FlexShrink: core.NoShrink},
				StyleFunc: textStyle(cx, body, core.FontWeightNormal, "fg0")},
			core.Text{ContentFunc: current, MaxLines: 1, Style: core.Style{FlexGrow: 1, FlexShrink: core.Shrink(1), TextAlign: core.TextAlignEnd},
				StyleFunc: textStyle(cx, body, core.FontWeightNormal, "fg1")},
			core.View{Style: core.Style{Margin: core.Edges{Left: -8}}, Children: []core.Node{arrow(cx)}},
		}}
	options := core.Each(s.Options, func(o look.Option) string { return o.ID }, func(cx *core.Scope, o func() look.Option, _ func() int) core.Node {
		opt := o()
		on := func() bool { return s.Selected() == opt.ID }
		return base.Button{TestID: s.TestID + "-" + opt.ID, Role: core.RoleRadio, LabelFunc: opt.Text, Selected: on,
			OnPress: func(core.PressEvent) {
				s.OnSelect(opt.ID)
				open.Set(false)
			},
			Style:     cellStyle().Merge(core.Style{JustifyContent: core.JustifyCenter}),
			StyleFunc: func() core.Style { return core.Style{Background: color(cx, "bg2"), Pressed: pressedCell(cx)} },
			Children: []core.Node{
				separator(cx, 0),
				core.Text{ContentFunc: opt.Text, MaxLines: 1, Style: core.Style{TextAlign: core.TextAlignCenter}, StyleFunc: func() core.Style {
					if on() {
						return core.Style{FontSize: body, Color: color(cx, "brand")}
					}
					return core.Style{FontSize: body, Color: color(cx, "fg0")}
				}},
			}}
	})
	sheet := base.Sheet{Open: open.Get, OnOpenChange: func(o bool, _ base.Reason) { open.Set(o) }, LabelFunc: s.Label, CloseOnSwipe: true,
		BackdropStyle:     core.Style{Transition: fade},
		BackdropStyleFunc: func() core.Style { return core.Style{Background: color(cx, "mask")} },
		PopupStyle: core.Style{Width: core.Pct(100), MaxWidth: core.Pt(maxWidth), MaxHeight: core.Pct(80), AlignSelf: core.AlignCenter, Overflow: core.Hidden,
			CornerRadii: core.Corners{TopLeft: dialogRadius, TopRight: dialogRadius}, PaddingEnv: core.EnvEdges{Bottom: core.EnvSafeArea}},
		PopupStyleFunc: func() core.Style { return core.Style{Background: color(cx, "bg2")} },
		StartingStyle:  core.Style{Transform: core.Transform{TranslateY: 800}, Transition: slide},
		EndingStyle:    core.Style{Transform: core.Transform{TranslateY: 800}, Transition: slide},
		Children: []core.Node{
			core.View{Style: core.Style{Height: core.Pt(56), AlignItems: core.AlignCenter, JustifyContent: core.JustifyCenter, Padding: core.Edges{Left: 24, Right: 24}},
				Children: []core.Node{core.Text{ContentFunc: func() string { return text(s.Label) }, Role: core.RoleHeader, MaxLines: 2,
					Style: core.Style{TextAlign: core.TextAlignCenter}, StyleFunc: textStyle(cx, desc, core.FontWeightNormal, "fg1")}}},
			core.Scroll{Style: core.Style{FlexShrink: core.Shrink(1)}, Children: []core.Node{
				core.View{Children: []core.Node{options}},
			}},
		}}
	return core.View{Children: []core.Node{trigger, sheet}}
}

// MarkChoice is a cell of every symbol as WeChat's rounded squares, the
// chosen one filled with the habit's color, or of the colors as dots, the
// chosen one checked, under its group title.
func (Look) MarkChoice(cx *core.Scope, mc look.MarkChoice) core.Node {
	var items []core.Node
	if mc.Kind == look.MarkColors {
		for _, name := range look.HabitColors {
			selected := func() bool { return mc.Value().Color == name }
			items = append(items, base.Button{TestID: mc.TestID + "-" + name, Role: core.RoleRadio, Label: name, Selected: selected,
				OnPress: func(core.PressEvent) { mc.OnSelect(name) },
				Style:   core.Style{Width: core.Pt(36), Height: core.Pt(44), AlignItems: core.AlignCenter, JustifyContent: core.JustifyCenter},
				Children: []core.Node{core.View{Style: core.Style{Width: core.Pt(30), Height: core.Pt(30), CornerRadius: 15, AlignItems: core.AlignCenter, JustifyContent: core.JustifyCenter},
					StyleFunc: func() core.Style { return core.Style{Background: habitColor(cx, name), Color: color(cx, "onBrand")} },
					Children:  []core.Node{core.Show{When: selected, Then: func(*core.Scope) core.Node { return icon(svg("checked"), 18, 18) }}}}}})
		}
	} else {
		for _, name := range look.HabitIcons {
			selected := func() bool { return mc.Value().Icon == name }
			items = append(items, base.Button{TestID: mc.TestID + "-" + name, Role: core.RoleRadio, Label: name, Selected: selected,
				OnPress: func(core.PressEvent) { mc.OnSelect(name) },
				Style:   core.Style{Width: core.Pt(44), Height: core.Pt(44), CornerRadius: avatarRadius, AlignItems: core.AlignCenter, JustifyContent: core.JustifyCenter},
				StyleFunc: func() core.Style {
					if selected() {
						return core.Style{Background: habitColor(cx, mc.Value().Color), Color: color(cx, "onBrand")}
					}
					return core.Style{Background: color(cx, "fg5"), Color: color(cx, "fg1"), Pressed: &core.Style{Background: color(cx, "defaultPressed")}}
				},
				Children: []core.Node{icon(habitIcon(name), 24, 24)}})
		}
	}
	// The colors share one row, spread across it; the symbols wrap.
	style := core.Style{Direction: core.Row, Wrap: core.Wrap, Gap: 12}
	if mc.Kind == look.MarkColors {
		style = core.Style{Direction: core.Row, JustifyContent: core.JustifySpaceBetween}
	}
	grid := core.View{TestID: mc.TestID, Role: core.RoleRadioGroup, LabelFunc: mc.Label, Style: style, Children: items}
	return core.View{Children: []core.Node{
		groupTitle(cx, mc.Label, core.RoleNone),
		cells(cx, []core.Node{core.Dynamic(func(cx *core.Scope) core.Node {
			return cell(cx, core.Style{Direction: core.Column, AlignItems: core.AlignStretch}, gap, grid)
		})}),
	}}
}

// stepButton is a stepper's minus or plus: a glyph on WeUI's grey square,
// greyed out at its end of the range.
func stepButton(cx *core.Scope, testID, label, glyph string, disabled func() bool, press func()) core.Node {
	return base.Button{TestID: testID, Label: label, Disabled: disabled, OnPress: func(core.PressEvent) { press() },
		Style: core.Style{Width: core.Pt(32), Height: core.Pt(32), CornerRadius: 4, AlignItems: core.AlignCenter, JustifyContent: core.JustifyCenter},
		StyleFunc: func() core.Style {
			st := core.Style{Background: color(cx, "fg5"), Color: color(cx, "fg0"), Pressed: &core.Style{Background: color(cx, "defaultPressed")}}
			if disabled() {
				st.Color = color(cx, "fg4")
			}
			return st
		},
		Children: []core.Node{icon(svg(glyph), 18, 18)}}
}

// Stepper is a cell of its label over the value in words, beside the
// number between a minus and a plus.
func (Look) Stepper(cx *core.Scope, s look.Stepper) core.Node {
	at := func(by int) func() { return func() { s.OnChange(min(max(s.Value()+by, s.Min), s.Max)) } }
	return beside(cx, s.Label, s.Text, core.View{Style: core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 4}, Children: []core.Node{
		stepButton(cx, s.TestID+"-minus", "−", "minus", func() bool { return s.Value() <= s.Min }, at(-1)),
		core.Text{TestID: s.TestID, ContentFunc: func() string { return strconv.Itoa(s.Value()) },
			Style:     core.Style{MinWidth: core.Pt(40), TextAlign: core.TextAlignCenter, FontVariant: core.FontTabularNums},
			StyleFunc: textStyle(cx, body, core.FontWeightNormal, "fg0")},
		stepButton(cx, s.TestID+"-plus", "+", "plus", func() bool { return s.Value() >= s.Max }, at(1)),
	}})
}

// Toggle is a cell of its title beside WeUI's switch: a white thumb on a
// grey track that turns WeChat's green, the thumb overshooting a little
// as it slides.
func (Look) Toggle(cx *core.Scope, t look.Toggle) core.Node {
	sw := base.Switch{TestID: t.TestID, LabelFunc: t.Title, Checked: t.On, OnChange: t.OnChange,
		Style: core.Style{Width: core.Pt(52), Height: core.Pt(32), CornerRadius: 16, Padding: core.All(2),
			JustifyContent: core.JustifyCenter, FlexShrink: core.NoShrink, Transition: track},
		StyleFunc: func() core.Style {
			if t.On() {
				return core.Style{Background: color(cx, "brand")}
			}
			return core.Style{Background: color(cx, "fg3")}
		},
		ThumbStyle: core.Style{Width: core.Pt(28), Height: core.Pt(28), CornerRadius: 14, Background: core.RGB(0xffffff), Transition: thumb,
			ShadowColor: core.RGBA(0, 0.06), ShadowOffset: core.Point{Y: 2}, ShadowRadius: 3},
		ThumbStyleFunc: func() core.Style {
			if t.On() {
				return core.Style{Transform: core.Transform{TranslateX: 20}}
			}
			return core.Style{}
		}}
	return beside(cx, t.Title, nil, sw)
}

// TimeField is a cell of its label beside the hour and the minute, each
// typed on WeChat's number keyboard, the one being typed in WeChat's
// green.
func (Look) TimeField(cx *core.Scope, t look.TimeField) core.Node {
	field := base.TimeField{TestID: t.TestID, Label: text(t.Label),
		Value:    func() base.TimeOfDay { h, m := t.Value(); return base.TimeOfDay{Hour: h, Minute: m} },
		OnChange: func(v base.TimeOfDay) { t.OnChange(v.Hour, v.Minute) },
		Style:    core.Style{Direction: core.Row, AlignItems: core.AlignCenter},
		StyleFunc: func() core.Style {
			return core.Style{Color: color(cx, "fg0"), FontSize: body}
		},
		SegmentStyle: core.Style{Padding: core.Edges{Left: 2, Right: 2}, CornerRadius: 4},
		SegmentStyleFunc: func() core.Style {
			return core.Style{FontSize: body, FontVariant: core.FontTabularNums,
				Focus: &core.Style{Background: color(cx, "brand"), Color: color(cx, "onBrand")}}
		}}
	return beside(cx, t.Label, nil, field)
}
