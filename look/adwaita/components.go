package adwaita

import (
	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/core"

	"github.com/oneo-dev/test-project-07/look"
)

// cardStyle is a boxed list's or a card's: the card's color on
// libadwaita's three shadows, the outer one a hairline.
func cardStyle(cx *core.Scope) core.Style {
	shadow := color(cx, "cardShade")
	return core.Style{Background: color(cx, "card"), Shadows: []core.BoxShadow{
		{Spread: 1, Color: core.RGBA(0x000006, 0.03)},
		{Offset: core.Point{Y: 1}, Blur: 3, Spread: 1, Color: shadow},
		{Offset: core.Point{Y: 2}, Blur: 6, Spread: 2, Color: core.RGBA(0x000006, 0.03)},
	}}
}

// boxedList is libadwaita's boxed list around rows, each of which draws
// a hairline along its top: the list clips the first one's, so only those
// between rows show, whichever rows show.
func boxedList(cx *core.Scope, rows []core.Node) core.Node {
	return core.View{Style: core.Style{CornerRadius: cardRadius}, StyleFunc: func() core.Style { return cardStyle(cx) },
		Children: []core.Node{core.View{Style: core.Style{CornerRadius: cardRadius, Overflow: core.Hidden}, Children: []core.Node{
			placed(inList, core.Style{Margin: core.Edges{Top: -1}}, rows),
		}}}}
}

// rowFrame is a row's shape in a boxed list: AdwActionRow's height and
// margins, under the hairline between rows.
var rowFrame = core.Style{MinHeight: core.Pt(50), Direction: core.Row, AlignItems: core.AlignCenter, Gap: 6,
	Padding: core.Edges{Left: 12, Right: 12}, Borders: core.Edges{Top: 1}, Transition: state}

// rowStyle colors a row's hairline and, where it acts, its hover and
// press; read it in a StyleFunc.
func rowStyle(cx *core.Scope, acts bool) core.Style {
	st := core.Style{BorderColor: color(cx, "cardShade")}
	if acts {
		st.Hover, st.Pressed, st.FocusVisible = &core.Style{Background: cx.Palette().SurfaceHover},
			&core.Style{Background: cx.Palette().SurfacePressed}, focusRing(cx, -2)
	}
	return st
}

// titled is a row's title over its subtitle, which shows only when it
// says something, dimmed and struck through once done.
func titled(cx *core.Scope, title, detail func() string, done func() bool) core.Node {
	return core.View{Style: core.Style{FlexGrow: 1, FlexShrink: core.Shrink(1), Gap: 3, Margin: core.Edges{Top: 6, Bottom: 6}}, Children: []core.Node{
		core.Text{ContentFunc: func() string { return text(title) }, StyleFunc: func() core.Style {
			st := core.Style{FontSize: body, Color: cx.Palette().Text, Transition: state}
			if done != nil && done() {
				st.Color, st.TextDecoration = cx.Palette().TextMuted, core.TextDecorationLineThrough
			}
			return st
		}},
		core.Show{When: func() bool { return text(detail) != "" }, Then: func(cx *core.Scope) core.Node {
			return core.Text{ContentFunc: detail, StyleFunc: textStyle(cx, subtitle, core.FontWeightNormal, "dim")}
		}},
	}}
}

// heading is a group's title in heading type.
func heading(cx *core.Scope, words func() string) core.Node {
	return core.Text{ContentFunc: words, Role: core.RoleHeader, Style: core.Style{Margin: core.Edges{Bottom: 6}},
		StyleFunc: textStyle(cx, body, core.FontWeightBold, "text")}
}

// Section is AdwPreferencesGroup: its title in heading type over its rows
// in a boxed list, and the buttons that act on them below it.
func (Look) Section(cx *core.Scope, s look.Section) core.Node {
	var rows, after []core.Node
	for _, c := range s.Children {
		if _, ok := c.(look.Actions); ok {
			after = append(after, c)
			continue
		}
		rows = append(rows, c)
	}
	var children []core.Node
	if s.Title != nil {
		children = append(children, core.Show{When: func() bool { return text(s.Title) != "" }, Then: func(cx *core.Scope) core.Node {
			return heading(cx, s.Title)
		}})
	}
	if len(rows) > 0 {
		children = append(children, boxedList(cx, rows))
	}
	if len(after) > 0 {
		children = append(children, placed(onPage, core.Style{Gap: 12, Margin: core.Edges{Top: 18}}, after))
	}
	return core.View{Children: children}
}

// markIcon is a habit's symbol in its color.
func markIcon(cx *core.Scope, mark func() look.Mark) core.Node {
	return core.View{StyleFunc: func() core.Style { return core.Style{Color: habitColor(cx, mark().Color, false)} },
		Children: []core.Node{core.Icon{SVGFunc: func() *core.SVG { return habitIcon(mark().Icon) },
			Style: core.Style{Width: core.Pt(16), Height: core.Pt(16), FlexShrink: core.NoShrink}}}}
}

// Row is AdwActionRow: its mark as the row's icon, its title over its
// subtitle, and, when it opens something, as the whole row does, the
// arrow GNOME's rows lead on with.
func (Look) Row(cx *core.Scope, r look.Row) core.Node {
	var content []core.Node
	if r.Mark != nil {
		content = append(content, core.View{Style: core.Style{Margin: core.Edges{Right: 6}}, Children: []core.Node{markIcon(cx, r.Mark)}})
	}
	content = append(content, titled(cx, r.Title, r.Detail, nil))
	if r.OnPress == nil {
		return core.View{TestID: r.TestID, Style: rowFrame, StyleFunc: func() core.Style { return rowStyle(cx, false) }, Children: content}
	}
	content = append(content, core.View{StyleFunc: func() core.Style { return core.Style{Color: cx.Palette().Text} },
		Children: []core.Node{icon(svg("pan-end"))}})
	return base.Button{TestID: r.TestID, LabelFunc: r.Title, Style: rowFrame,
		StyleFunc: func() core.Style { return rowStyle(cx, true) },
		OnPress:   func(core.PressEvent) { r.OnPress() }, Children: content}
}

// checkBox is GTK's check button: a rounded square inside a ring that
// fills with the accent under a check once done, and under a dash, its
// inconsistent state, while partly done. It follows the presses of the
// group named group.
func checkBox(cx *core.Scope, group string, done, partly func() bool) core.Node {
	glyph := func(child core.Node, shown func() bool) core.Node {
		return core.View{Style: core.Style{Position: core.Absolute, Top: core.Pt(0), Right: core.Pt(0), Bottom: core.Pt(0), Left: core.Pt(0),
			AlignItems: core.AlignCenter, JustifyContent: core.JustifyCenter, Transition: state},
			StyleFunc: func() core.Style {
				st := core.Style{Color: cx.Palette().AccentText, Opacity: core.Alpha(0), Transform: core.Transform{Scale: 0.6}}
				if shown() {
					st.Opacity, st.Transform = core.Alpha(1), core.Transform{Scale: 1}
				}
				return st
			},
			Children: []core.Node{child}}
	}
	dash := core.View{Style: core.Style{Width: core.Pt(8), Height: core.Pt(2), CornerRadius: 1},
		StyleFunc: func() core.Style { return core.Style{Background: cx.Palette().AccentText} }}
	return core.View{Style: core.Style{Width: core.Pt(20), Height: core.Pt(20), CornerRadius: 6, FlexShrink: core.NoShrink, Transition: state},
		StyleFunc: func() core.Style {
			if done() || partly() {
				return core.Style{Background: cx.Palette().Accent,
					GroupStyle: &core.GroupStyle{Name: group, Hover: &core.Style{Background: cx.Palette().AccentHover},
						Pressed: &core.Style{Background: cx.Palette().AccentPressed}}}
			}
			return core.Style{Shadows: []core.BoxShadow{{Spread: 2, Inset: true, Color: color(cx, "trough")}},
				GroupStyle: &core.GroupStyle{Name: group, Hover: &core.Style{Shadows: []core.BoxShadow{{Spread: 2, Inset: true, Color: color(cx, "switchHover")}}},
					Pressed: &core.Style{Background: color(cx, "switchActive"), Shadows: []core.BoxShadow{}}}}
		},
		Children: []core.Node{
			glyph(core.Icon{SVG: svg("object-select"), Style: core.Style{Width: core.Pt(14), Height: core.Pt(14)}}, done),
			glyph(dash, func() bool { return partly() && !done() }),
		}}
}

// flatButton is a flat image button: no fill until the pointer rests on
// it or presses it, naming its action in a tooltip.
func flatButton(cx *core.Scope, testID string, label func() string, s *core.SVG, press func()) core.Node {
	return base.Button{TestID: testID, LabelFunc: label, OnPress: func(core.PressEvent) { press() },
		Tooltip: tooltip(cx, label),
		Style: core.Style{Width: core.Pt(control), Height: core.Pt(control), AlignItems: core.AlignCenter, JustifyContent: core.JustifyCenter,
			CornerRadius: controlRadius, FlexShrink: core.NoShrink, Transition: state},
		StyleFunc: func() core.Style {
			return core.Style{Color: cx.Palette().Text, Hover: &core.Style{Background: color(cx, "flatHover")},
				Pressed: &core.Style{Background: color(cx, "flatActive")}, FocusVisible: focusRing(cx, -2)}
		},
		Children: []core.Node{icon(s)}}
}

// tooltip is GTK's tooltip of words: white on a dark translucent fill.
func tooltip(cx *core.Scope, words func() string) core.Node {
	return base.Tooltip{Placement: core.PlaceBottom, Offset: 6,
		PopupStyle: core.Style{Padding: core.Edges{Top: 6, Bottom: 6, Left: 10, Right: 10}, CornerRadius: controlRadius, BorderWidth: 1,
			BorderColor: core.RGBA(0xffffff, 0.1)},
		PopupStyleFunc: func() core.Style { return core.Style{Background: color(cx, "tooltip")} },
		StartingStyle:  core.Style{Opacity: core.Alpha(0), Transition: state},
		EndingStyle:    core.Style{Opacity: core.Alpha(0), Transition: leave},
		Children: []core.Node{core.Text{ContentFunc: func() string { return text(words) },
			Style: core.Style{FontSize: body, Color: core.RGB(0xffffff)}}}}
}

// CheckRow is an activatable AdwActionRow the user checks off, as GNOME's
// to-do apps list tasks: a check button, inconsistent while the habit is
// under way, the habit's symbol, its title, dimmed and struck through once
// complete, and a flat button that edits it.
func (Look) CheckRow(cx *core.Scope, r look.CheckRow) core.Node {
	done := func() bool { return r.Done != nil && r.Done() }
	partly := func() bool { return r.Progress != nil && r.Progress() > 0 }
	group := "check-" + r.TestID
	mark := func() look.Mark {
		if r.Mark == nil {
			return look.Mark{}
		}
		return r.Mark()
	}
	return core.View{Style: rowFrame.Merge(core.Style{Padding: core.Edges{Left: 12, Right: 8}}),
		StyleFunc: func() core.Style {
			st := rowStyle(cx, false)
			st.Hover = &core.Style{Background: cx.Palette().SurfaceHover}
			return st
		},
		Children: []core.Node{
			core.View{TestID: r.TestID, Role: core.RoleCheckbox, LabelFunc: r.Title, Checked: done,
				OnPress: func(core.PressEvent) { r.OnPress() },
				Style: core.Style{Group: group, FlexGrow: 1, FlexShrink: core.Shrink(1), AlignSelf: core.AlignStretch, Direction: core.Row,
					AlignItems: core.AlignCenter, Gap: 12, Padding: core.Edges{Left: 12}, Margin: core.Edges{Left: -12}, Transition: state},
				StyleFunc: func() core.Style {
					return core.Style{Pressed: &core.Style{Background: cx.Palette().SurfacePressed}, FocusVisible: focusRing(cx, -2)}
				},
				Children: []core.Node{checkBox(cx, group, done, partly), markIcon(cx, mark), titled(cx, r.Title, r.Detail, done)}},
			flatButton(cx, r.TestID+"-edit", r.EditLabel, svg("pencil"), func() { r.OnEdit() }),
		}}
}

// buttonStyle is a GTK button's colors: the suggested action's for a
// primary one, the destructive action's for a destructive one, else the
// standard fill; read it in a StyleFunc.
func buttonStyle(cx *core.Scope, kind look.ButtonKind) core.Style {
	switch kind {
	case look.ButtonPrimary:
		return core.Style{Background: cx.Palette().Accent, Color: cx.Palette().AccentText,
			Hover: &core.Style{Background: cx.Palette().AccentHover}, Pressed: &core.Style{Background: cx.Palette().AccentPressed}}
	case look.ButtonDestructive:
		return core.Style{Background: color(cx, "destructiveFill"), Color: cx.Palette().Danger,
			Hover: &core.Style{Background: color(cx, "destructiveFillHover")}, Pressed: &core.Style{Background: color(cx, "destructiveFillActive")}}
	}
	return core.Style{Background: color(cx, "fill"), Color: cx.Palette().Text,
		Hover: &core.Style{Background: color(cx, "fillHover")}, Pressed: &core.Style{Background: color(cx, "fillActive")}}
}

// Button is GTK's button in the form its place gives it: in a header bar,
// a flat image button naming its action in a tooltip, or a text button,
// the suggested action's for the primary one; in a boxed list,
// AdwButtonRow; and on a page, a pill. One that confirms asks with
// AdwAlertDialog.
func (Look) Button(cx *core.Scope, b look.Button) core.Node {
	disabled := func() bool { return b.Disabled != nil && b.Disabled() }
	asking := core.NewSignal(cx, false)
	press := func() {
		if b.Confirm != nil {
			asking.Set(true)
			return
		}
		if b.OnPress != nil {
			b.OnPress()
		}
	}
	at := placeKey.Use(cx)
	var button core.Node
	words := core.Text{ContentFunc: b.Text, MaxLines: 1, Style: core.Style{FontSize: body, FontWeight: core.FontWeightBold}}
	switch {
	case at == inHeader && iconOf(b.Icon) != nil:
		button = flatButton(cx, b.TestID, b.Text, iconOf(b.Icon), press)
	case at == inList:
		button = base.Button{TestID: b.TestID, LabelFunc: b.Text, Disabled: b.Disabled, OnPress: func(core.PressEvent) { press() },
			Style: rowFrame.Merge(core.Style{JustifyContent: core.JustifyCenter}),
			StyleFunc: func() core.Style {
				st := rowStyle(cx, true)
				switch b.Kind {
				case look.ButtonDestructive:
					st.Color = cx.Palette().Danger
				case look.ButtonPrimary:
					st.Color = color(cx, "accentColor")
				default:
					st.Color = cx.Palette().Text
				}
				st.Disabled = &core.Style{Opacity: core.Alpha(0.5)}
				return st
			},
			Children: []core.Node{words}}
	default:
		frame := core.Style{Direction: core.Row, AlignItems: core.AlignCenter, JustifyContent: core.JustifyCenter, Gap: 6,
			MinHeight: core.Pt(control), Padding: core.Edges{Left: 10, Right: 10}, CornerRadius: controlRadius, Transition: state}
		if at == onPage {
			frame.Padding, frame.CornerRadius, frame.MinHeight = core.Edges{Top: 10, Bottom: 10, Left: 32, Right: 32}, 9999, core.Pt(0)
		}
		button = base.Button{TestID: b.TestID, LabelFunc: b.Text, Disabled: b.Disabled, OnPress: func(core.PressEvent) { press() },
			Style: frame,
			StyleFunc: func() core.Style {
				st := buttonStyle(cx, b.Kind)
				if at == inHeader && b.Kind == look.ButtonDefault {
					st.Background = core.Transparent
					st.Hover, st.Pressed = &core.Style{Background: color(cx, "flatHover")}, &core.Style{Background: color(cx, "flatActive")}
				}
				st.FocusVisible = focusRing(cx, -2)
				if disabled() {
					st.Opacity = core.Alpha(0.5)
				}
				return st
			},
			Children: []core.Node{words}}
	}
	if b.Confirm == nil {
		return button
	}
	return core.View{Children: []core.Node{button, alert(cx, b, asking)}}
}

// alert is AdwAlertDialog asking b's question: its title in title 2 type
// over its detail, centered, and its answers side by side, the
// destructive one in the destructive color.
func alert(cx *core.Scope, b look.Button, asking *core.Signal[bool]) core.Node {
	c := b.Confirm
	response := func(id string, words func() string, kind look.ButtonKind, press func()) core.Node {
		return base.Button{TestID: id, LabelFunc: words, OnPress: func(core.PressEvent) { press() },
			Style: core.Style{FlexGrow: 1, FlexBasis: core.Pt(0), AlignItems: core.AlignCenter, Padding: core.Edges{Top: 10, Bottom: 10, Left: 20, Right: 20},
				CornerRadius: cardRadius, Transition: state},
			StyleFunc: func() core.Style {
				st := buttonStyle(cx, kind)
				st.FocusVisible = focusRing(cx, -2)
				return st
			},
			Children: []core.Node{core.Text{ContentFunc: words, MaxLines: 1, Style: core.Style{FontSize: body, FontWeight: core.FontWeightBold}}}}
	}
	return base.Dialog{TestID: b.TestID + "-confirm", Role: core.RoleAlertDialog, Open: asking.Get, LabelFunc: c.Title,
		OnOpenChange:      func(open bool, _ base.Reason) { asking.Set(open) },
		BackdropStyleFunc: func() core.Style { return core.Style{Background: color(cx, "dimming")} },
		PopupStyle:        core.Style{Width: core.Pt(372), MaxWidth: core.Pct(90), CornerRadius: 18, Overflow: core.Hidden},
		PopupStyleFunc: func() core.Style {
			return core.Style{Background: color(cx, "dialog"), Color: cx.Palette().Text, Shadows: dialogShadows()}
		},
		StartingStyle:         core.Style{Opacity: core.Alpha(faint), Transform: core.Transform{Scale: 0.8}, Transition: enter},
		EndingStyle:           core.Style{Opacity: core.Alpha(0), Transform: core.Transform{Scale: 0.8}, Transition: leave},
		BackdropStartingStyle: core.Style{Opacity: core.Alpha(faint), Transition: enter},
		BackdropEndingStyle:   core.Style{Opacity: core.Alpha(0), Transition: leave},
		Children: []core.Node{
			core.View{Style: core.Style{Gap: 10, Padding: core.Edges{Top: 32, Bottom: 9, Left: 24, Right: 24}}, Children: []core.Node{
				core.Text{ContentFunc: c.Title, Role: core.RoleHeader, Style: core.Style{TextAlign: core.TextAlignCenter},
					StyleFunc: textStyle(cx, title2, heavy, "text")},
				core.Text{ContentFunc: func() string { return text(c.Detail) }, Style: core.Style{TextAlign: core.TextAlignCenter},
					StyleFunc: textStyle(cx, body, core.FontWeightNormal, "text")},
			}},
			core.View{Style: core.Style{Direction: core.Row, Gap: 12, Padding: core.Edges{Top: 24, Bottom: 24, Left: 24, Right: 24}}, Children: []core.Node{
				response(b.TestID+"-cancel", c.Cancel, look.ButtonDefault, func() { asking.Set(false) }),
				response(b.TestID+"-confirmed", c.Confirm, look.ButtonDestructive, func() {
					asking.Set(false)
					if b.OnPress != nil {
						b.OnPress()
					}
				}),
			}},
		}}
}

// dialogShadows are a floating sheet's: a hairline and a soft shadow.
func dialogShadows() []core.BoxShadow {
	return []core.BoxShadow{
		{Spread: 1, Color: core.RGBA(0, 0.05)},
		{Blur: 5, Spread: 2, Color: core.RGBA(0x000006, 0.1)},
		{Blur: 14, Spread: 2, Color: core.RGBA(0x000006, 0.03)},
	}
}

// Actions are pill buttons side by side, centered under what they act
// on, as GNOME Clocks puts its timer's.
func (Look) Actions(cx *core.Scope, a look.Actions) core.Node {
	style := core.Style{Direction: core.Row, Wrap: core.Wrap, JustifyContent: core.JustifyCenter, AlignItems: core.AlignCenter, Gap: 12}
	if placeKey.Use(cx) == inList {
		style.Padding, style.Borders = core.Edges{Top: 12, Bottom: 12, Left: 12, Right: 12}, core.Edges{Top: 1}
		return core.View{StyleFunc: func() core.Style { return rowStyle(cx, false) }, Style: style,
			Children: []core.Node{placed(onPage, core.Style{Direction: core.Row, Wrap: core.Wrap, Gap: 12}, a.Children)}}
	}
	return placed(onPage, style, a.Children)
}

// Empty is AdwStatusPage: its title in title 1 type over its
// description, centered in the space left.
func (Look) Empty(cx *core.Scope, e look.Empty) core.Node {
	return core.View{TestID: e.TestID, Style: core.Style{AlignItems: core.AlignCenter, JustifyContent: core.JustifyCenter, Gap: 12,
		Padding: core.Edges{Top: 96, Bottom: 96, Left: 12, Right: 12}}, Children: []core.Node{
		core.Text{ContentFunc: e.Title, Role: core.RoleHeader, Style: core.Style{TextAlign: core.TextAlignCenter},
			StyleFunc: textStyle(cx, title1, heavy, "text")},
		core.Show{When: func() bool { return text(e.Detail) != "" }, Then: func(cx *core.Scope) core.Node {
			return core.Text{ContentFunc: e.Detail, Style: core.Style{TextAlign: core.TextAlignCenter}, StyleFunc: textStyle(cx, body, core.FontWeightNormal, "text")}
		}},
	}}
}

// Sheet is AdwDialog floating over the window: a header bar of its own,
// the way back at its start, its title, and the primary action, the
// suggested one, at its end; below, the form in groups, each symbol or
// color picker in its own and the other fields in boxed lists between.
// It comes in as AdwDialog does, growing a little as it fades in.
func (Look) Sheet(cx *core.Scope, s look.Sheet) core.Node {
	var start, end []core.Node
	for _, a := range s.Actions {
		if b, ok := a.(look.Button); ok && b.Kind == look.ButtonPrimary {
			end = append(end, a)
		} else {
			start = append(start, a)
		}
	}
	var groups, run []core.Node
	flush := func() {
		if len(run) > 0 {
			groups = append(groups, boxedList(cx, run))
			run = nil
		}
	}
	for _, c := range s.Children {
		if _, ok := c.(look.MarkChoice); ok {
			flush()
			groups = append(groups, c)
			continue
		}
		run = append(run, c)
	}
	flush()
	header := headerBarOf(cx,
		placed(inHeader, core.Style{Direction: core.Row, Gap: 6}, start),
		windowTitle(cx, s.Title, core.RoleHeader),
		placed(inHeader, core.Style{Direction: core.Row, Gap: 6}, end),
		func() bool { return false }, func() bool { return false })
	return base.Dialog{TestID: s.TestID, Open: s.Open, LabelFunc: s.Title,
		OnOpenChange: func(open bool, _ base.Reason) {
			if !open && s.OnClose != nil {
				s.OnClose()
			}
		},
		BackdropStyleFunc: func() core.Style { return core.Style{Background: color(cx, "dimming")} },
		PopupStyle:        core.Style{Width: core.Pt(480), MaxWidth: core.Pct(94), CornerRadius: dialogRadius, Overflow: core.Hidden},
		PopupStyleFunc: func() core.Style {
			return core.Style{Background: color(cx, "dialog"), Color: cx.Palette().Text, Shadows: dialogShadows(),
				MaxHeight: core.Pt(max(cx.Env().Window().Height-48, 280))}
		},
		StartingStyle:         core.Style{Opacity: core.Alpha(faint), Transform: core.Transform{Scale: 0.9}, Transition: enter},
		EndingStyle:           core.Style{Opacity: core.Alpha(0), Transform: core.Transform{Scale: 0.9}, Transition: leave},
		BackdropStartingStyle: core.Style{Opacity: core.Alpha(faint), Transition: enter},
		BackdropEndingStyle:   core.Style{Opacity: core.Alpha(0), Transition: leave},
		Children: []core.Node{
			header,
			core.Scroll{Style: core.Style{FlexShrink: core.Shrink(1)}, Children: []core.Node{
				core.View{Style: core.Style{Gap: 24, Padding: core.Edges{Top: 12, Bottom: 24, Left: 12, Right: 12}}, Children: groups},
			}},
		}}
}
