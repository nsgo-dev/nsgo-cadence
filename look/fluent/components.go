package fluent

import (
	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/core"

	"github.com/oneo-dev/test-project-07/look"
	"github.com/oneo-dev/test-project-07/look/internal/plain"
)

// Section is a group of Windows 11's Settings: its header in body strong
// type over settings cards a little apart.
func (Look) Section(cx *core.Scope, s look.Section) core.Node {
	head := core.Show{When: func() bool { return text(s.Title) != "" }, Then: func(cx *core.Scope) core.Node {
		return core.Text{ContentFunc: s.Title, Role: core.RoleHeader, Style: core.Style{Padding: core.Edges{Left: 1, Bottom: 4}},
			StyleFunc: textStyle(cx, body, core.FontWeightSemibold, "text")}
	}}
	return core.View{Style: core.Style{Gap: 4}, Children: []core.Node{head, placed(inCard, core.Style{Gap: 4}, s.Children)}}
}

// markIcon is a habit's icon in its color.
func markIcon(cx *core.Scope, mark func() look.Mark) core.Node {
	return core.View{StyleFunc: func() core.Style { return core.Style{Color: habitColor(cx, mark().Color)} },
		Children: []core.Node{core.Icon{SVGFunc: func() *core.SVG { return habitIcon(mark().Icon) },
			Style: core.Style{Width: core.Pt(20), Height: core.Pt(20), FlexShrink: core.NoShrink}}}}
}

// Row is a settings card: its mark as the card's icon, its title over its
// description, and a chevron when it opens something, as the whole card
// does.
func (Look) Row(cx *core.Scope, r look.Row) core.Node {
	var content []core.Node
	if r.Mark != nil {
		content = append(content, markIcon(cx, r.Mark))
	}
	content = append(content, headed(cx, r.Title, r.Detail, nil))
	style := core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 16, MinHeight: core.Pt(40)}
	if placeKey.Use(cx) == inCard {
		style = cardShape
	}
	if r.OnPress == nil {
		return core.View{TestID: r.TestID, Style: style, StyleFunc: func() core.Style {
			if placeKey.Use(cx) != inCard {
				return core.Style{}
			}
			return cardStyle(cx)
		}, Children: content}
	}
	content = append(content, core.View{StyleFunc: func() core.Style { return core.Style{Color: cx.Palette().Text} },
		Children: []core.Node{icon(svg("chevron_right"), 16)}})
	return base.Button{TestID: r.TestID, LabelFunc: r.Title, Style: style.Merge(core.Style{Transition: fast}),
		StyleFunc: func() core.Style {
			st := core.Style{Hover: &core.Style{Background: color(cx, "subtleFillSecondary")}, Pressed: &core.Style{Background: color(cx, "subtleFillTertiary")}}
			if placeKey.Use(cx) == inCard {
				st = cardStyle(cx)
				st.Hover, st.Pressed = &core.Style{Background: color(cx, "controlFillSecondary")}, &core.Style{Background: color(cx, "controlFillTertiary")}
			}
			return st
		},
		OnPress: func(core.PressEvent) { r.OnPress() }, Children: content}
}

// checkBox is WinUI's check box: a rounded square that fills with the
// accent under a checkmark once done, and under a dash, its third state,
// while partly done. It follows the presses of the group named group.
func checkBox(cx *core.Scope, group string, done, partly func() bool) core.Node {
	glyph := func(child core.Node, shown func() bool) core.Node {
		return core.View{Style: core.Style{Position: core.Absolute, Top: core.Pt(0), Right: core.Pt(0), Bottom: core.Pt(0), Left: core.Pt(0),
			AlignItems: core.AlignCenter, JustifyContent: core.JustifyCenter, Transition: enter},
			StyleFunc: func() core.Style {
				st := core.Style{Color: color(cx, "textOnAccent")}
				if shown() {
					st.Opacity, st.Transform = core.Alpha(1), core.Transform{Scale: 1}
				} else {
					st.Opacity, st.Transform = core.Alpha(0), core.Transform{Scale: 0.6}
				}
				return st
			},
			Children: []core.Node{child}}
	}
	dash := core.View{Style: core.Style{Width: core.Pt(8), Height: core.Pt(1)},
		StyleFunc: func() core.Style { return core.Style{Background: color(cx, "textOnAccent")} }}
	return core.View{Style: core.Style{Width: core.Pt(20), Height: core.Pt(20), CornerRadius: controlRadius, BorderWidth: 1, FlexShrink: core.NoShrink, Transition: fast},
		StyleFunc: func() core.Style {
			if done() || partly() {
				return core.Style{Background: cx.Palette().Accent, BorderColor: cx.Palette().Accent,
					GroupStyle: &core.GroupStyle{Name: group, Hover: &core.Style{Background: cx.Palette().AccentHover, BorderColor: cx.Palette().AccentHover},
						Pressed: &core.Style{Background: cx.Palette().AccentPressed, BorderColor: cx.Palette().AccentPressed}}}
			}
			return core.Style{Background: color(cx, "controlAltFillSecondary"), BorderColor: color(cx, "controlStrongStroke"),
				GroupStyle: &core.GroupStyle{Name: group, Hover: &core.Style{Background: color(cx, "controlAltFillTertiary")},
					Pressed: &core.Style{Background: color(cx, "controlAltFillQuarternary"), BorderColor: color(cx, "controlStrongStroke").Faded(0.6)}}}
		},
		Children: []core.Node{
			glyph(icon(svg("checkmark"), 14), done),
			glyph(dash, func() bool { return partly() && !done() }),
		}}
}

// CheckRow is a settings card the user checks off, as Microsoft To Do's
// tasks: a check box, partly checked while the habit is under way, the
// habit's icon, its title struck through once complete, and a subtle
// button that edits it.
func (Look) CheckRow(cx *core.Scope, r look.CheckRow) core.Node {
	done := func() bool { return r.Done != nil && r.Done() }
	partly := func() bool { return r.Progress != nil && r.Progress() > 0 }
	const group = "check-row"
	mark := func() look.Mark {
		if r.Mark == nil {
			return look.Mark{}
		}
		return r.Mark()
	}
	return core.View{Style: cardShape.Merge(core.Style{Padding: core.Edges{Left: 0, Right: 12, Top: 0, Bottom: 0}, Gap: 8}),
		StyleFunc: func() core.Style { return cardStyle(cx) },
		Children: []core.Node{
			core.View{TestID: r.TestID, Role: core.RoleCheckbox, LabelFunc: r.Title, Checked: done,
				OnPress: func(core.PressEvent) { r.OnPress() },
				Style: core.Style{Group: group, FlexGrow: 1, FlexShrink: core.Shrink(1), AlignSelf: core.AlignStretch, Direction: core.Row, AlignItems: core.AlignCenter,
					Gap: 16, Padding: core.Edges{Left: 16, Top: 12, Bottom: 12}, CornerRadii: core.Corners{TopLeft: controlRadius, BottomLeft: controlRadius}, Transition: fast},
				Children: []core.Node{checkBox(cx, group, done, partly), markIcon(cx, mark), headed(cx, r.Title, r.Detail, done)}},
			subtleButton(cx, r.TestID+"-edit", r.EditLabel, svg("edit"), 16, func() { r.OnEdit() },
				core.Style{Width: core.Pt(control + 4), Height: core.Pt(control + 4)}),
		}}
}

// subtleButton is WinUI's subtle button around an icon: no fill until the
// pointer rests on it or presses it.
func subtleButton(cx *core.Scope, testID string, label func() string, s *core.SVG, size core.Points, press func(), style core.Style) core.Node {
	return base.Button{TestID: testID, LabelFunc: label, OnPress: func(core.PressEvent) { press() },
		Tooltip: tooltip(cx, label),
		Style: core.Style{AlignItems: core.AlignCenter, JustifyContent: core.JustifyCenter, CornerRadius: controlRadius, FlexShrink: core.NoShrink,
			Transition: fast}.Merge(style),
		StyleFunc: func() core.Style {
			return core.Style{Color: cx.Palette().Text, Hover: &core.Style{Background: color(cx, "subtleFillSecondary")},
				Pressed: &core.Style{Background: color(cx, "subtleFillTertiary"), Color: cx.Palette().TextMuted}}
		},
		Children: []core.Node{icon(s, size)}}
}

// buttonStyle is a WinUI button's colors: the accent button's for accent,
// the standard button's otherwise, each over its elevation border, which
// is darker along the bottom.
func buttonStyle(cx *core.Scope, accent, disabled bool) core.Style {
	edges := func(top, bottom core.Color) core.EdgeColors {
		return core.EdgeColors{Top: top, Right: top, Bottom: bottom, Left: top}
	}
	if accent {
		if disabled {
			return core.Style{Background: color(cx, "accentDisabled"), Color: color(cx, "textOnAccentDisabled"), BorderColors: edges(core.Transparent, core.Transparent)}
		}
		return core.Style{Background: cx.Palette().Accent, Color: color(cx, "textOnAccent"),
			BorderColors: edges(color(cx, "accentStrokeTop"), color(cx, "accentStrokeBottom")),
			Hover:        &core.Style{Background: cx.Palette().AccentHover},
			Pressed: &core.Style{Background: cx.Palette().AccentPressed, Color: color(cx, "textOnAccentSecondary"),
				BorderColors: edges(color(cx, "accentStrokeTop"), color(cx, "accentStrokeTop"))}}
	}
	if disabled {
		return core.Style{Background: color(cx, "controlFillDisabled"), Color: color(cx, "textDisabled"),
			BorderColors: edges(color(cx, "controlStroke"), color(cx, "controlStroke"))}
	}
	return core.Style{Background: color(cx, "controlFill"), Color: cx.Palette().Text,
		BorderColors: edges(color(cx, "controlStroke"), color(cx, "controlStrokeSecondary")),
		Hover:        &core.Style{Background: color(cx, "controlFillSecondary")},
		Pressed: &core.Style{Background: color(cx, "controlFillTertiary"), Color: cx.Palette().TextMuted,
			BorderColors: edges(color(cx, "controlStroke"), color(cx, "controlStroke"))}}
}

// Button is WinUI's button: the accent button for a page's main action
// and the standard button otherwise, a destructive one too, as Windows
// asks before deleting rather than coloring the button. A page's header
// and a dialog show its icon beside its words. One that confirms asks
// with the system's dialog.
func (Look) Button(cx *core.Scope, b look.Button) core.Node {
	return button(cx, b, core.Style{})
}

// button is b in style over its own.
func button(cx *core.Scope, b look.Button, style core.Style) core.Node {
	disabled := func() bool { return b.Disabled != nil && b.Disabled() }
	accent := b.Kind == look.ButtonPrimary
	var children []core.Node
	if s := iconOf(b.Icon, false); s != nil {
		children = append(children, icon(s, 16))
	}
	children = append(children, core.Text{ContentFunc: b.Text, MaxLines: 1, Style: core.Style{FontSize: body, FontFamily: textFont}})
	frame := core.Style{Height: core.Pt(control), Direction: core.Row, AlignItems: core.AlignCenter, JustifyContent: core.JustifyCenter, Gap: 8,
		Padding: core.Edges{Left: 11, Right: 11}, CornerRadius: controlRadius, BorderWidth: 1, Transition: fast}
	switch placeKey.Use(cx) {
	case inHeader:
	case inForm:
		frame.AlignSelf = core.AlignStart
	default:
		frame.MinWidth = core.Pt(120)
	}
	return base.Button{TestID: b.TestID, LabelFunc: b.Text, Disabled: b.Disabled, OnPress: func(core.PressEvent) { plain.Confirmed(cx, b) },
		Style:     frame.Merge(style),
		StyleFunc: func() core.Style { return buttonStyle(cx, accent, disabled()) },
		Children:  children}
}

// Actions are buttons side by side, centered under what they act on, as
// Clock's focus sessions put theirs.
func (Look) Actions(cx *core.Scope, a look.Actions) core.Node {
	style := core.Style{Direction: core.Row, Wrap: core.Wrap, JustifyContent: core.JustifyCenter, AlignItems: core.AlignCenter, Gap: 8}
	if placeKey.Use(cx) == inCard {
		style.Padding = core.Edges{Top: 20}
	}
	return placed(onPage, style, a.Children)
}

// Empty is its title in subtitle type over its detail, centered in the
// space left.
func (Look) Empty(cx *core.Scope, e look.Empty) core.Node {
	return core.View{TestID: e.TestID, Style: core.Style{AlignItems: core.AlignCenter, JustifyContent: core.JustifyCenter, Gap: 8,
		Padding: core.Edges{Top: 96, Bottom: 96, Left: 24, Right: 24}}, Children: []core.Node{
		core.Text{ContentFunc: e.Title, StyleFunc: textStyle(cx, subtitle, core.FontWeightSemibold, "text"), Style: core.Style{TextAlign: core.TextAlignCenter}},
		core.Show{When: func() bool { return text(e.Detail) != "" }, Then: func(cx *core.Scope) core.Node {
			return core.Text{ContentFunc: e.Detail, StyleFunc: textStyle(cx, body, core.FontWeightNormal, "textMuted"), Style: core.Style{TextAlign: core.TextAlignCenter}}
		}},
	}}
}

// Sheet is WinUI's ContentDialog over smoke: its title in subtitle type
// over the form, and its buttons sharing a row along the bottom, on the
// dialog's command area, the primary one in the accent. It comes in as
// ContentDialog does, settling from a little larger as it fades in.
func (Look) Sheet(cx *core.Scope, s look.Sheet) core.Node {
	var others, primary []core.Node
	for _, a := range s.Actions {
		if b, ok := a.(look.Button); ok && b.Kind == look.ButtonPrimary {
			primary = append(primary, a)
		} else {
			others = append(others, a)
		}
	}
	var commands []core.Node
	for _, a := range append(primary, others...) {
		if b, ok := a.(look.Button); ok {
			commands = append(commands, core.Dynamic(func(cx *core.Scope) core.Node {
				return button(cx, b, core.Style{FlexGrow: 1, FlexBasis: core.Pt(0), MinWidth: core.Pt(0)})
			}))
			continue
		}
		commands = append(commands, a)
	}
	return base.Dialog{TestID: s.TestID, Open: s.Open, LabelFunc: s.Title,
		OnOpenChange: func(open bool, _ base.Reason) {
			if !open && s.OnClose != nil {
				s.OnClose()
			}
		},
		BackdropStyleFunc: func() core.Style { return core.Style{Background: color(cx, "smoke")} },
		PopupStyle: core.Style{Width: core.Pt(548), MaxWidth: core.Pct(90), CornerRadius: overlayRadius, Overflow: core.Hidden, BorderWidth: 1,
			ShadowOffset: core.Point{Y: 32}, ShadowRadius: 64, FontFamily: textFont},
		PopupStyleFunc: func() core.Style {
			return core.Style{Background: color(cx, "solidBase"), Color: cx.Palette().Text, BorderColor: color(cx, "surfaceStroke"),
				ShadowColor: core.RGBA(0, 0.37), MaxHeight: core.Pt(max(cx.Env().Window().Height-48, 280))}
		},
		StartingStyle:         core.Style{Opacity: core.Alpha(faint), Transform: core.Transform{Scale: 1.05}, Transition: enter},
		EndingStyle:           core.Style{Opacity: core.Alpha(0), Transform: core.Transform{Scale: 1.05}, Transition: leave},
		BackdropStartingStyle: core.Style{Opacity: core.Alpha(faint), Transition: enter},
		BackdropEndingStyle:   core.Style{Opacity: core.Alpha(0), Transition: leave},
		Children: []core.Node{
			core.View{Style: core.Style{FlexShrink: core.Shrink(1), Gap: 12, Padding: core.Edges{Top: 24, Left: 24, Right: 24}},
				StyleFunc: func() core.Style { return core.Style{Background: color(cx, "dialog")} },
				Children: []core.Node{
					core.Text{ContentFunc: s.Title, Role: core.RoleHeader, StyleFunc: textStyle(cx, subtitle, core.FontWeightSemibold, "text")},
					core.Scroll{Style: core.Style{FlexShrink: core.Shrink(1)}, Children: []core.Node{
						placed(inForm, core.Style{Gap: 20, Padding: core.Edges{Top: 4, Bottom: 24}}, s.Children),
					}},
				}},
			core.View{Style: core.Style{Direction: core.Row, Gap: 8, Padding: core.Edges{Top: 24, Bottom: 24, Left: 24, Right: 24}, Borders: core.Edges{Top: 1}},
				StyleFunc: func() core.Style { return core.Style{BorderColor: color(cx, "cardStroke")} },
				Children:  commands},
		}}
}
