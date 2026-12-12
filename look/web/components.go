package web

import (
	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/icons/lucide"
	"github.com/nsgo-dev/nsgo/ui"

	"github.com/oneo-dev/test-project-07/look"
)

var text = look.Text

// habitIcons are the symbols of look.HabitIcons.
var habitIcons = map[string]func() *core.SVG{
	"check": lucide.Check, "book": lucide.BookOpen, "run": lucide.Footprints, "water": lucide.Droplet,
	"sleep": lucide.Moon, "code": lucide.Code, "music": lucide.Music, "leaf": lucide.Leaf,
	"heart": lucide.Heart, "pen": lucide.Pen, "dumbbell": lucide.Dumbbell, "coffee": lucide.Coffee,
}

// habitIcon is the symbol named name, a check for a name it does not know.
func habitIcon(name string) *core.SVG {
	if f, ok := habitIcons[name]; ok {
		return f()
	}
	return lucide.Check()
}

// habitColor is the theme's color named name, the text's for a name it
// does not know; read it in a StyleFunc.
func habitColor(cx *core.Scope, name string) core.Color {
	p := cx.Palette()
	if c, ok := p.Colors["habit-"+name]; ok {
		return c
	}
	return p.Text
}

// markTile is a habit's symbol in its color on a tint of it.
func markTile(cx *core.Scope, m func() look.Mark, class string, iconSize core.Points) core.Node {
	return core.View{Class: "items-center justify-center rounded-md " + class, StyleFunc: func() core.Style {
		c := habitColor(cx, m().Color)
		return core.Style{Background: ui.Alpha(c, 0.15), Color: c}
	}, Children: []core.Node{
		core.Icon{SVGFunc: func() *core.SVG { return habitIcon(m().Icon) }, Style: core.Style{Width: core.Pt(iconSize), Height: core.Pt(iconSize)}},
	}}
}

// Section is a card, under its title when it has one.
func (Look) Section(cx *core.Scope, s look.Section) core.Node {
	return core.View{Class: "gap-4 rounded-xl border border-border bg-card px-4 py-4 text-card-foreground shadow-xs md:px-6", Children: append([]core.Node{
		core.Show{When: func() bool { return text(s.Title) != "" }, Then: func(*core.Scope) core.Node {
			return core.Text{ContentFunc: s.Title, Role: core.RoleHeader, Class: "font-semibold"}
		}},
	}, s.Children...)}
}

// rowClass is a row of a card's list.
const rowClass = "min-h-12 flex-row items-center gap-3 py-2"

// Row is a line of a card's list, its mark before the title and its
// detail after it.
func (Look) Row(cx *core.Scope, r look.Row) core.Node {
	content := []core.Node{}
	if r.Mark != nil {
		content = append(content, markTile(cx, r.Mark, "size-8", 16))
	}
	content = append(content,
		core.Text{ContentFunc: r.Title, Class: "flex-1 text-sm font-medium"},
		core.Text{ContentFunc: func() string { return text(r.Detail) }, Class: "text-sm text-muted-foreground"},
	)
	if r.OnPress == nil {
		return core.View{TestID: r.TestID, Class: rowClass, Children: content}
	}
	content = append(content, icon(lucide.ChevronRight, "size-4 text-muted-foreground"))
	return base.Button{TestID: r.TestID, LabelFunc: r.Title, Class: rowClass, OnPress: func(core.PressEvent) { r.OnPress() }, Children: content}
}

// CheckRow is a round check in the habit's color, filled once done and
// ringed by the progress until then, before the title, with an edit
// button at the end.
func (Look) CheckRow(cx *core.Scope, r look.CheckRow) core.Node {
	done := func() bool { return r.Done != nil && r.Done() }
	progress := func() float32 {
		if r.Progress == nil {
			return 0
		}
		return 100 * float32(r.Progress())
	}
	color := func() core.Color {
		if r.Mark == nil {
			return cx.Palette().Accent
		}
		return habitColor(cx, r.Mark().Color)
	}
	check := core.View{Class: "size-8 items-center justify-center", Children: []core.Node{
		ui.ProgressRing{Value: progress, Size: 32, LineWidth: 2.5, Tint: color},
		core.View{Class: "absolute size-8 items-center justify-center rounded-full", StyleFunc: func() core.Style {
			if done() {
				return core.Style{Background: color(), Color: core.RGB(0xffffff)}
			}
			return core.Style{Color: core.Transparent}
		}, Children: []core.Node{icon(lucide.Check, "size-4")}},
	}}
	var title []core.Node
	if r.Mark != nil {
		title = append(title, core.View{StyleFunc: func() core.Style { return core.Style{Color: color()} }, Children: []core.Node{
			core.Icon{SVGFunc: func() *core.SVG { return habitIcon(r.Mark().Icon) }, Class: "size-4"},
		}})
	}
	title = append(title, core.Text{ContentFunc: r.Title, Class: "shrink text-sm font-medium",
		StyleFunc: func() core.Style {
			if done() {
				return core.Style{Color: cx.Palette().TextMuted}
			}
			return core.Style{}
		}})
	return core.View{Class: rowClass, Children: []core.Node{
		core.View{TestID: r.TestID, Role: core.RoleCheckbox, LabelFunc: r.Title, Checked: done,
			OnPress: func(core.PressEvent) { r.OnPress() }, Class: "flex-1 flex-row items-center gap-3", Children: []core.Node{
				check,
				core.View{Class: "flex-1 gap-0.5", Children: []core.Node{
					core.View{Class: "flex-row items-center gap-2", Children: title},
					core.Show{When: func() bool { return text(r.Detail) != "" }, Then: func(*core.Scope) core.Node {
						return core.Text{ContentFunc: r.Detail, Class: "text-xs text-muted-foreground"}
					}},
				}},
			}},
		ui.IconButton{TestID: r.TestID + "-edit", Icon: lucide.Pencil, LabelFunc: r.EditLabel, Size: 32, IconSize: 16,
			Tint: func() core.Color { return cx.Palette().TextMuted }, OnPress: r.OnEdit},
	}}
}

// Button is shadcn/ui's: the primary filled, the destructive filled in
// red and the others outlined, 36 points tall. One that confirms asks in
// an alert dialog.
func (Look) Button(cx *core.Scope, b look.Button) core.Node {
	asking := core.NewSignal(cx, false)
	press := b.OnPress
	if b.Confirm != nil && press != nil {
		press = func() { asking.Set(true) }
	}
	button := ui.Button{TestID: b.TestID, TextFunc: b.Text, Disabled: b.Disabled, OnPress: press, Variant: ui.ButtonOutline,
		Size: ui.SizeLarge, Style: core.Style{Height: core.Pt(36), AlignSelf: core.AlignStart}, TextStyle: core.Style{FontWeight: ui.Medium}}
	if svg, ok := icons[b.Icon]; ok {
		button.Icon, button.IconSize = svg, 16
	}
	switch b.Kind {
	case look.ButtonPrimary:
		button.Variant = ui.ButtonPrimary
	case look.ButtonDestructive:
		button.Color = func() core.Color { return cx.Palette().Danger }
	}
	if b.Confirm == nil {
		return button
	}
	c := b.Confirm
	return core.View{Children: []core.Node{
		button,
		ui.AlertDialog{TestID: b.TestID + "-confirm", Open: asking.Get, OnClose: func() { asking.Set(false) },
			TitleFunc: c.Title, DescriptionFunc: c.Detail,
			Actions: []ui.AlertAction{
				{TestID: b.TestID + "-cancel", TextFunc: c.Cancel, Variant: ui.ButtonOutline, Role: core.AlertCancel, OnPress: func() { asking.Set(false) }},
				{TestID: b.TestID + "-confirmed", TextFunc: c.Confirm, Role: core.AlertDestructive,
					Color: func() core.Color { return cx.Palette().Danger }, OnPress: func() { asking.Set(false); b.OnPress() }},
			}},
	}}
}

// Actions is a row of buttons that wraps.
func (Look) Actions(cx *core.Scope, a look.Actions) core.Node {
	return core.View{Class: "flex-row flex-wrap items-center gap-2", Children: a.Children}
}

// Empty centers its words in a dashed box.
func (Look) Empty(cx *core.Scope, e look.Empty) core.Node {
	return core.View{TestID: e.TestID, Class: "items-center justify-center gap-1 rounded-xl border border-dashed border-border px-6 py-16", Children: []core.Node{
		core.Text{ContentFunc: e.Title, Class: "text-lg font-medium"},
		core.Show{When: func() bool { return text(e.Detail) != "" }, Then: func(*core.Scope) core.Node {
			return core.Text{ContentFunc: e.Detail, Class: "text-center text-sm text-muted-foreground"}
		}},
	}}
}

// Sheet is a dialog, its actions at the end of its footer; on a narrow
// window ui opens it as a sheet from the bottom, its actions stacked.
func (Look) Sheet(cx *core.Scope, s look.Sheet) core.Node {
	return ui.Dialog{TestID: s.TestID, Open: s.Open, TitleFunc: s.Title, LabelFunc: s.Title,
		OnOpenChange: func(open bool, _ base.Reason) {
			if !open && s.OnClose != nil {
				s.OnClose()
			}
		},
		// The fields scroll where the window has no room for them all, leaving
		// room for the title and the actions.
		Children: []core.Node{core.Scroll{Class: "shrink", StyleFunc: func() core.Style {
			return core.Style{MaxHeight: core.Pt(max(cx.Env().Window().Height-200, 160))}
		}, Children: []core.Node{core.View{Class: "gap-5 py-1", Children: s.Children}}}},
		Footer: s.Actions,
	}
}
