package apple

import (
	"strconv"

	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/icons/lucide"

	"github.com/oneo-dev/test-project-07/look"
)

// labelled is a control in a form's row: beside its label, at the row's
// trailing end, or under it when stacked, as a control as wide as the
// row is on a phone.
func labelled(cx *core.Scope, label func() string, stacked bool, control core.Node) core.Node {
	m := sizes(cx)
	title := core.Text{ContentFunc: func() string { return text(label) }, StyleFunc: textStyle(cx, m.body, core.FontWeightNormal, false)}
	if stacked {
		return cell(cx, core.Style{Gap: 10}, title, control)
	}
	// A control too wide to trail its label goes under it.
	return cell(cx, core.Style{Direction: core.Row, Wrap: core.Wrap, AlignItems: core.AlignCenter, JustifyContent: core.JustifySpaceBetween, Gap: 8},
		core.View{Style: core.Style{FlexShrink: core.NoShrink, Margin: core.Edges{Right: 4}}, Children: []core.Node{title}},
		core.View{Style: core.Style{FlexShrink: core.Shrink(1), MaxWidth: core.Pct(100), AutoMargin: core.SideLeft}, Children: []core.Node{control}})
}

// Field is a text field in a form's row: the text trailing its label on
// an iPhone and an iPad, as Settings' fields are, in a rounded, bordered
// field on a Mac, and under its label on a watch, whose system opens its
// own input when the row is tapped.
func (Look) Field(cx *core.Scope, f look.Field) core.Node {
	m := sizes(cx)
	placeholder := f.Placeholder
	if placeholder == nil {
		placeholder = f.Label
	}
	input := core.Input{TestID: f.TestID, LabelFunc: f.Label, PlaceholderFunc: placeholder, Value: f.Value, OnChange: f.OnChange,
		Style: core.Style{FlexGrow: 1, FlexShrink: core.Shrink(1), MinWidth: core.Pt(80), FontSize: m.body, TextAlign: core.TextAlignEnd},
		StyleFunc: func() core.Style {
			s := core.Style{Color: cx.Palette().Text, PlaceholderColor: color(cx, "tertiary"), CaretColor: cx.Palette().Accent}
			if m.mac {
				s.TextAlign = core.TextAlignStart
				s.Background, s.BorderWidth, s.BorderColor = cx.Palette().Background, 0.5, color(cx, "separator")
				s.CornerRadius, s.Padding, s.Height = 6, core.Edges{Left: 6, Right: 6}, core.Pt(22)
				s.Focus = &core.Style{OutlineWidth: 3, OutlineColor: cx.Palette().Focus}
			}
			if m.watch {
				s.TextAlign = core.TextAlignStart
			}
			return s
		}}
	if m.watch {
		input.Style.MinWidth = core.Pt(0)
		return cell(cx, core.Style{Gap: 2}, core.Text{ContentFunc: func() string { return text(f.Label) },
			StyleFunc: textStyle(cx, m.footnote, core.FontWeightNormal, true)}, input)
	}
	return cell(cx, core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 12}, core.Text{ContentFunc: func() string { return text(f.Label) },
		StyleFunc: textStyle(cx, m.body, core.FontWeightNormal, false)}, input)
}

// segmented is UISegmentedControl, or NSSegmentedControl on a Mac: the
// options side by side on a capsule track, the selected one on a raised
// thumb that springs to the option the user picks.
func segmented(cx *core.Scope, testID string, label func() string, options []look.Option, selected func() string, onSelect func(string)) core.Node {
	m := sizes(cx)
	height, size := core.Points(36), core.Points(14)
	if m.mac {
		height, size = 24, 12
	}
	index := func() int {
		for i, o := range options {
			if o.ID == selected() {
				return i
			}
		}
		return -1
	}
	n := float32(len(options))
	segments := []core.Node{core.View{PointerEvents: core.PointerEventsNone,
		Style: core.Style{Position: core.Absolute, Top: core.Pt(0), Bottom: core.Pt(0), CornerRadius: (height - 4) / 2, BorderCurve: core.BorderCurveContinuous,
			ShadowColor: core.RGBA(0, 0.12), ShadowOffset: core.Point{Y: 2}, ShadowRadius: 6},
		StyleFunc: func() core.Style {
			i := index()
			s := core.Style{Left: core.Pct(float32(max(i, 0)) * 100 / n), Width: core.Pct(100 / n), Background: color(cx, "thumb")}
			if i < 0 {
				s.Display = core.DisplayNone
			}
			return s
		}}}
	for _, o := range options {
		on := func() bool { return selected() == o.ID }
		segments = append(segments, base.Button{TestID: testID + "-" + o.ID, Role: core.RoleRadio, LabelFunc: o.Text, Selected: on,
			OnPress: func(core.PressEvent) {
				if !on() {
					cx.AnimateLayout(spring)
					onSelect(o.ID)
				}
			},
			Style: core.Style{FlexGrow: 1, FlexBasis: core.Pt(0), MinWidth: core.Pt(0), AlignItems: core.AlignCenter, JustifyContent: core.JustifyCenter, Padding: core.Edges{Left: 8, Right: 8}},
			Children: []core.Node{core.Text{ContentFunc: o.Text, MaxLines: 1, StyleFunc: func() core.Style {
				w := core.FontWeightMedium
				if on() {
					w = core.FontWeightSemibold
				}
				return core.Style{FontSize: size, FontWeight: w, Color: cx.Palette().Text}
			}}}})
	}
	style := core.Style{Height: core.Pt(height), Padding: core.Edges{Top: 2, Bottom: 2, Left: 2, Right: 2}, CornerRadius: height / 2, BorderCurve: core.BorderCurveContinuous}
	if m.mac {
		// Segments as wide as each other and their words, as AppKit sizes
		// them, narrower only where the row is.
		style.Width, style.MaxWidth = core.Pt(84*core.Points(len(options))), core.Pct(100)
	} else {
		style.AlignSelf = core.AlignStretch
	}
	return core.View{TestID: testID, Role: core.RoleRadioGroup, LabelFunc: label, Style: style,
		StyleFunc: func() core.Style { return core.Style{Background: color(cx, "fill")} },
		Children:  []core.Node{core.View{Style: core.Style{FlexGrow: 1, Direction: core.Row}, Children: segments}}}
}

// Choice is a segmented control: under its label, as wide as the row,
// on an iPhone and an iPad, and trailing its label on a Mac. A watch has
// none, so there it is an inline picker.
func (Look) Choice(cx *core.Scope, c look.Choice) core.Node {
	if sizes(cx).watch {
		return watchChoice(cx, c)
	}
	return labelled(cx, c.Label, !sizes(cx).mac, segmented(cx, c.TestID, c.Label, c.Options, c.Selected, c.OnSelect))
}

// Select is a pop-up button trailing its label: the choice and an up and
// down chevron, opening a menu of Liquid Glass whose choice is checked.
// On a watch it is a row that pushes its options.
func (Look) Select(cx *core.Scope, s look.Select) core.Node {
	m := sizes(cx)
	if m.watch {
		return watchSelect(cx, s)
	}
	rowHeight, radius := core.Points(44), core.Points(22)
	if m.mac {
		rowHeight, radius = 24, 12
	}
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
	trigger := core.View{Style: core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 4}, Children: []core.Node{
		core.Text{ContentFunc: current, MaxLines: 1, StyleFunc: func() core.Style {
			if m.mac {
				return core.Style{FontSize: m.body, Color: cx.Palette().Text}
			}
			return core.Style{FontSize: m.body, Color: cx.Palette().TextMuted}
		}},
		core.View{StyleFunc: func() core.Style {
			if m.mac {
				return core.Style{Color: cx.Palette().Accent}
			}
			return core.Style{Color: cx.Palette().TextMuted}
		}, Children: []core.Node{icon(lucide.ChevronsUpDown(), m.body-2)}},
	}}
	triggerStyle := core.Style{MinHeight: core.Pt(32), JustifyContent: core.JustifyCenter, Transition: quick}
	if m.mac {
		triggerStyle = core.Style{Height: core.Pt(22), JustifyContent: core.JustifyCenter, Padding: core.Edges{Left: 8, Right: 4}, CornerRadius: 11}
	}
	return labelled(cx, s.Label, false, base.Select{TestID: s.TestID, LabelFunc: s.Label, Items: items,
		Value: func() *string { v := s.Selected(); return &v },
		OnChange: func(v *string) {
			if v != nil {
				s.OnSelect(*v)
			}
		},
		Placement: core.PlaceBottom, Align: core.AlignEnd, Offset: 6,
		Style: triggerStyle,
		StyleFunc: func() core.Style {
			if m.mac {
				return core.Style{Background: color(cx, "thumb"), ShadowColor: core.RGBA(0, 0.15), ShadowOffset: core.Point{Y: 0.5}, ShadowRadius: 1.5}
			}
			return core.Style{Pressed: &core.Style{Opacity: core.Alpha(0.5)}}
		},
		Trigger:        trigger,
		PopupStyle:     core.Style{MinWidth: core.Pt(200), Padding: core.Edges{Top: 6, Bottom: 6, Left: 6, Right: 6}},
		PopupStyleFunc: glass(cx, radius, false),
		StartingStyle:  core.Style{Opacity: core.Alpha(0), Transform: core.Transform{Scale: 0.9}, Transition: quick},
		EndingStyle:    core.Style{Opacity: core.Alpha(0), Transform: core.Transform{Scale: 0.9}, Transition: quick},
		ItemStyle: core.Style{MinHeight: core.Pt(rowHeight), Direction: core.Row, AlignItems: core.AlignCenter, Gap: 8,
			Padding: core.Edges{Left: 10, Right: 16}, CornerRadius: radius - 6, BorderCurve: core.BorderCurveContinuous},
		ItemStyleFunc: func() core.Style {
			s := core.Style{Color: cx.Palette().Text, FontSize: m.body}
			s.Focus = &core.Style{Background: color(cx, "fill")}
			if m.mac {
				s.Focus = &core.Style{Background: cx.Palette().Accent, Color: cx.Palette().AccentText}
			}
			return s
		},
		RenderItem: func(e base.SelectEntry) core.Node {
			return core.View{TestID: s.TestID + "-" + e.Value, Style: core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 8, FlexGrow: 1}, Children: []core.Node{
				core.View{Style: core.Style{Width: core.Pt(m.body), Height: core.Pt(m.body)}, StyleFunc: func() core.Style {
					if s.Selected() != e.Value {
						return core.Style{Opacity: core.Alpha(0)}
					}
					return core.Style{}
				}, Children: []core.Node{icon(lucide.Check(), m.body)}},
				core.Text{Content: e.Title, MaxLines: 1},
			}}
		}})
}

// MarkChoice is a grid of the symbols in circles, the chosen one filled
// with the habit's color, or of the colors as dots, the chosen one
// ringed, as Reminders picks a list's.
func (Look) MarkChoice(cx *core.Scope, mc look.MarkChoice) core.Node {
	m := sizes(cx)
	size, glyph, dot, gap := core.Points(44), core.Points(20), core.Points(30), core.Points(12)
	switch {
	case m.mac:
		size, glyph, dot, gap = 28, 14, 18, 8
	case m.watch:
		size, glyph, dot, gap = 32, 16, 22, 6
	}
	var items []core.Node
	if mc.Kind == look.MarkColors {
		for _, name := range look.HabitColors {
			selected := func() bool { return mc.Value().Color == name }
			items = append(items, base.Button{TestID: mc.TestID + "-" + name, Role: core.RoleRadio, Label: name, Selected: selected,
				OnPress: func(core.PressEvent) { mc.OnSelect(name) },
				Style: core.Style{Width: core.Pt(size), Height: core.Pt(size), CornerRadius: size / 2, BorderWidth: 2.5,
					AlignItems: core.AlignCenter, JustifyContent: core.JustifyCenter, Transition: quick},
				StyleFunc: func() core.Style {
					ring := core.Color(core.Transparent)
					if selected() {
						ring = habitColor(cx, name).Faded(0.5)
					}
					return core.Style{BorderColor: ring}
				},
				Children: []core.Node{core.View{Style: core.Style{Width: core.Pt(dot), Height: core.Pt(dot), CornerRadius: dot / 2},
					StyleFunc: func() core.Style { return core.Style{Background: habitColor(cx, name)} }}}})
		}
	} else {
		for _, name := range look.HabitIcons {
			selected := func() bool { return mc.Value().Icon == name }
			items = append(items, base.Button{TestID: mc.TestID + "-" + name, Role: core.RoleRadio, Label: name, Selected: selected,
				OnPress: func(core.PressEvent) { mc.OnSelect(name) },
				Style: core.Style{Width: core.Pt(size), Height: core.Pt(size), CornerRadius: size / 2,
					AlignItems: core.AlignCenter, JustifyContent: core.JustifyCenter, Transition: quick},
				StyleFunc: func() core.Style {
					if selected() {
						return core.Style{Background: habitColor(cx, mc.Value().Color), Color: core.RGB(0xffffff)}
					}
					return core.Style{Background: color(cx, "fill"), Color: cx.Palette().TextMuted}
				},
				Children: []core.Node{icon(habitIcon(name), glyph)}})
		}
	}
	grid := core.View{TestID: mc.TestID, Role: core.RoleRadioGroup, LabelFunc: mc.Label,
		Style: core.Style{Direction: core.Row, Wrap: core.Wrap, Gap: gap}, Children: items}
	return labelled(cx, mc.Label, true, grid)
}

// Stepper is its label over the value in words, beside UIStepper's minus
// and plus on a capsule, or NSStepper's arrows on a Mac.
func (Look) Stepper(cx *core.Scope, s look.Stepper) core.Node {
	m := sizes(cx)
	at := func(by int) func() { return func() { s.OnChange(min(max(s.Value()+by, s.Min), s.Max)) } }
	low := func() bool { return s.Value() <= s.Min }
	high := func() bool { return s.Value() >= s.Max }
	step := func(id string, svg *core.SVG, label string, disabled func() bool, press func(), style core.Style, glyph core.Points) core.Node {
		return base.Button{TestID: s.TestID + "-" + id, Label: label, Disabled: disabled, OnPress: func(core.PressEvent) { press() },
			Style: core.Style{AlignItems: core.AlignCenter, JustifyContent: core.JustifyCenter, Transition: quick}.Merge(style),
			StyleFunc: func() core.Style {
				st := core.Style{Color: cx.Palette().Text, Pressed: &core.Style{Background: color(cx, "fillStrong")}}
				if disabled() {
					st.Color = color(cx, "tertiary")
				}
				return st
			},
			Children: []core.Node{icon(svg, glyph)}}
	}
	var control core.Node
	if m.mac {
		control = core.View{Style: core.Style{Width: core.Pt(16), Height: core.Pt(22), CornerRadius: 5, Overflow: core.Hidden},
			StyleFunc: func() core.Style {
				return core.Style{Background: color(cx, "thumb"), ShadowColor: core.RGBA(0, 0.15), ShadowOffset: core.Point{Y: 0.5}, ShadowRadius: 1.5}
			},
			Children: []core.Node{
				step("plus", lucide.ChevronUp(), "+", high, at(1), core.Style{FlexGrow: 1}, 10),
				step("minus", lucide.ChevronDown(), "−", low, at(-1), core.Style{FlexGrow: 1}, 10),
			}}
	} else if m.watch {
		// Round buttons apart from each other, as a watch's are.
		round := core.Style{Width: core.Pt(30), Height: core.Pt(30), CornerRadius: 15}
		fill := func(svg *core.SVG, id, label string, disabled func() bool, press func()) core.Node {
			b := step(id, svg, label, disabled, press, round, 16).(base.Button)
			inner := b.StyleFunc
			b.StyleFunc = func() core.Style { s := inner(); s.Background = color(cx, "fill"); return s }
			return b
		}
		control = core.View{Style: core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 6, FlexShrink: core.NoShrink}, Children: []core.Node{
			fill(lucide.Minus(), "minus", "−", low, at(-1)),
			fill(lucide.Plus(), "plus", "+", high, at(1)),
		}}
	} else {
		half := core.Style{Width: core.Pt(47), Height: core.Pt(32)}
		control = core.View{Style: core.Style{Direction: core.Row, AlignItems: core.AlignCenter, CornerRadius: 16, Overflow: core.Hidden, FlexShrink: core.NoShrink},
			StyleFunc: func() core.Style { return core.Style{Background: color(cx, "fill")} },
			Children: []core.Node{
				step("minus", lucide.Minus(), "−", low, at(-1), half, 18),
				core.View{Style: core.Style{Width: core.Pt(1), Height: core.Pt(18)}, StyleFunc: func() core.Style { return core.Style{Background: color(cx, "separator")} }},
				step("plus", lucide.Plus(), "+", high, at(1), half, 18),
			}}
	}
	return cell(cx, core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 12},
		titled(cx, s.Label, s.Text, nil),
		core.View{TestID: s.TestID, LabelFunc: func() string { return strconv.Itoa(s.Value()) }, Children: []core.Node{control}})
}

// Toggle is its title beside the system's own switch, UISwitch or
// NSSwitch, or one drawn as UISwitch where the system lends none.
func (Look) Toggle(cx *core.Scope, t look.Toggle) core.Node {
	m := sizes(cx)
	sw := core.Show{When: func() bool { return core.SystemSwitchAvailable(cx) },
		Then: func(*core.Scope) core.Node {
			return core.SystemSwitch{TestID: t.TestID, LabelFunc: t.Title, Checked: t.On, OnChange: t.OnChange}
		},
		Else: func(cx *core.Scope) core.Node {
			width, height := core.Points(64), core.Points(28)
			switch {
			case m.mac:
				width, height = 38, 22
			case m.watch:
				width, height = 44, 26
			}
			return base.Switch{TestID: t.TestID, LabelFunc: t.Title, Checked: t.On, OnChange: t.OnChange,
				Style: core.Style{Width: core.Pt(width), Height: core.Pt(height), CornerRadius: height / 2, Padding: core.Edges{Left: 2, Right: 2},
					JustifyContent: core.JustifyCenter, Transition: quick},
				StyleFunc: func() core.Style {
					s := core.Style{Background: color(cx, "fillStrong")}
					s.Checked = &core.Style{Background: cx.Palette().Success}
					if m.mac {
						s.Checked = &core.Style{Background: cx.Palette().Accent}
					}
					if t.On() {
						s.Background = s.Checked.Background
					}
					return s
				},
				ThumbStyle: core.Style{Width: core.Pt(height + 10 - 4), Height: core.Pt(height - 4), CornerRadius: (height - 4) / 2, Background: core.RGB(0xffffff),
					ShadowColor: core.RGBA(0, 0.15), ShadowOffset: core.Point{Y: 2}, ShadowRadius: 4},
				ThumbStyleFunc: func() core.Style {
					if t.On() {
						return core.Style{AlignSelf: core.AlignEnd}
					}
					return core.Style{AlignSelf: core.AlignStart}
				}}
		}}
	return cell(cx, core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 12},
		core.Text{ContentFunc: t.Title, Style: core.Style{FlexGrow: 1, FlexShrink: core.Shrink(1)}, StyleFunc: textStyle(cx, m.body, core.FontWeightNormal, false)},
		sw)
}

// TimeField is its label beside the time on a gray capsule, as the
// compact date picker shows it, each part of the time set by typing or
// by the arrow keys. On a watch, the Digital Crown sets it.
func (Look) TimeField(cx *core.Scope, t look.TimeField) core.Node {
	m := sizes(cx)
	if m.watch {
		return watchTimeField(cx, t)
	}
	field := base.TimeField{TestID: t.TestID, Label: text(t.Label),
		Value:    func() base.TimeOfDay { h, mm := t.Value(); return base.TimeOfDay{Hour: h, Minute: mm} },
		OnChange: func(v base.TimeOfDay) { t.OnChange(v.Hour, v.Minute) },
		Style:    core.Style{Padding: core.Edges{Top: 6, Bottom: 6, Left: 10, Right: 10}, CornerRadius: 8, BorderCurve: core.BorderCurveContinuous},
		StyleFunc: func() core.Style {
			return core.Style{Background: color(cx, "fill"), Color: cx.Palette().Text, FontSize: m.body}
		},
		SegmentStyle: core.Style{Padding: core.Edges{Left: 1, Right: 1}, CornerRadius: 4},
		SegmentStyleFunc: func() core.Style {
			return core.Style{FontSize: m.body, FontVariant: core.FontTabularNums, Focus: &core.Style{Background: cx.Palette().Accent, Color: cx.Palette().AccentText}}
		}}
	return labelled(cx, t.Label, false, field)
}
