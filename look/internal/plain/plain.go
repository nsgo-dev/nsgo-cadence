// Package plain draws the look contract with NSGo's unstyled base
// components and the theme's colors. Each look uses it as a placeholder
// until it draws a component in its own design language.
package plain

import (
	"fmt"
	"strconv"

	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/core"

	"github.com/oneo-dev/test-project-07/look"
)

var text = look.Text

// Look implements look.Look with the placeholders, for a look to embed
// until it draws every component its own way.
type Look struct{}

var _ look.Look = Look{}

func (Look) Shell(cx *core.Scope, s look.Shell) core.Node           { return Shell(cx, s) }
func (Look) Page(cx *core.Scope, p look.Page) core.Node             { return Page(cx, p) }
func (Look) Section(cx *core.Scope, s look.Section) core.Node       { return Section(cx, s) }
func (Look) Row(cx *core.Scope, r look.Row) core.Node               { return Row(cx, r) }
func (Look) CheckRow(cx *core.Scope, r look.CheckRow) core.Node     { return CheckRow(cx, r) }
func (Look) Button(cx *core.Scope, b look.Button) core.Node         { return Button(cx, b) }
func (Look) Actions(cx *core.Scope, a look.Actions) core.Node       { return Actions(cx, a) }
func (Look) Empty(cx *core.Scope, e look.Empty) core.Node           { return Empty(cx, e) }
func (Look) Sheet(cx *core.Scope, s look.Sheet) core.Node           { return Sheet(cx, s) }
func (Look) Field(cx *core.Scope, f look.Field) core.Node           { return Field(cx, f) }
func (Look) Choice(cx *core.Scope, c look.Choice) core.Node         { return Choice(cx, c) }
func (Look) Select(cx *core.Scope, s look.Select) core.Node         { return Select(cx, s) }
func (Look) MarkChoice(cx *core.Scope, m look.MarkChoice) core.Node { return MarkChoice(cx, m) }
func (Look) Stepper(cx *core.Scope, s look.Stepper) core.Node       { return Stepper(cx, s) }
func (Look) Toggle(cx *core.Scope, t look.Toggle) core.Node         { return Toggle(cx, t) }
func (Look) TimeField(cx *core.Scope, t look.TimeField) core.Node   { return TimeField(cx, t) }
func (Look) Countdown(cx *core.Scope, c look.Countdown) core.Node   { return Countdown(cx, c) }
func (Look) HeatMap(cx *core.Scope, h look.HeatMap) core.Node       { return HeatMap(cx, h) }
func (Look) Chart(cx *core.Scope, c look.Chart) core.Node           { return Chart(cx, c) }

// Shell shows the selected destination above a row of tabs.
func Shell(cx *core.Scope, s look.Shell) core.Node {
	selected := core.NewSignal(cx, 0)
	var pages, tabs []core.Node
	for i, d := range s.Destinations {
		pages = append(pages, core.Show{
			When: func() bool { return selected.Get() == i },
			Then: func(cx *core.Scope) core.Node {
				return core.View{TestID: d.ID, Style: core.Style{FlexGrow: 1}, Children: []core.Node{d.Content(cx)}}
			},
		})
		tabs = append(tabs, base.Tab{
			TestID:    "tab-" + d.ID,
			LabelFunc: d.Title,
			Selected:  func() bool { return selected.Get() == i },
			OnPress:   func(core.PressEvent) { selected.Set(i) },
			Class:     "flex-1 items-center py-2 text-text-muted selected:text-accent",
			Children:  []core.Node{core.Text{ContentFunc: d.Title}},
		})
	}
	return core.View{Class: "flex-1 bg-background text-text", Children: append([]core.Node{
		core.View{Style: core.Style{FlexGrow: 1}, Children: pages},
		base.Tabs{LabelFunc: s.Label, Class: "flex-row border-t border-border",
			Style: core.Style{PaddingEnv: core.EnvEdges{Bottom: core.EnvSafeArea, Left: core.EnvSafeArea, Right: core.EnvSafeArea}}, Children: tabs},
	}, s.Above...)}
}

// Page is a title and its actions above scrolling content.
func Page(cx *core.Scope, p look.Page) core.Node {
	return core.View{TestID: p.TestID, Style: core.Style{FlexGrow: 1, PaddingEnv: core.EnvEdges{Top: core.EnvSafeArea}}, Children: []core.Node{
		core.View{Class: "flex-row items-center gap-2 px-4 pt-4 pb-2", Children: append([]core.Node{
			core.Text{ContentFunc: p.Title, Role: core.RoleHeader, Class: "flex-1 text-2xl font-bold"},
		}, p.Actions...)},
		core.Scroll{Style: core.Style{FlexGrow: 1}, Children: []core.Node{
			core.View{Class: "gap-6 p-4", Style: core.Style{PaddingEnv: core.EnvEdges{Left: core.EnvSafeArea, Right: core.EnvSafeArea}}, Children: p.Children},
		}},
	}}
}

// Section is a header above its rows.
func Section(cx *core.Scope, s look.Section) core.Node {
	children := []core.Node{core.Show{
		When: func() bool { return text(s.Title) != "" },
		Then: func(*core.Scope) core.Node {
			return core.Text{ContentFunc: s.Title, Role: core.RoleHeader, Class: "pb-1 text-sm text-text-muted"}
		},
	}}
	return core.View{Class: "gap-2", Children: append(children, s.Children...)}
}

// markText is a mark's names, as the placeholder has no symbols.
func markText(m func() look.Mark) func() string {
	return func() string {
		if m == nil {
			return ""
		}
		return m().Icon
	}
}

// Row is a title and detail, pressable when it has an action.
func Row(cx *core.Scope, r look.Row) core.Node {
	content := []core.Node{
		core.Text{ContentFunc: markText(r.Mark), Class: "text-text-muted"},
		core.Text{ContentFunc: r.Title, Class: "flex-1"},
		core.Text{ContentFunc: func() string { return text(r.Detail) }, Class: "text-text-muted"},
	}
	const class = "flex-row items-center gap-3 border-b border-border py-3"
	if r.OnPress == nil {
		return core.View{TestID: r.TestID, Class: class, Children: content}
	}
	return base.Button{TestID: r.TestID, LabelFunc: r.Title, Class: class, OnPress: func(core.PressEvent) { r.OnPress() }, Children: content}
}

// CheckRow is a checkbox with its title, and an edit button.
func CheckRow(cx *core.Scope, r look.CheckRow) core.Node {
	done := func() bool { return r.Done != nil && r.Done() }
	return core.View{Class: "flex-row items-center gap-3 border-b border-border py-3", Children: []core.Node{
		core.View{TestID: r.TestID, Role: core.RoleCheckbox, LabelFunc: r.Title, Checked: done,
			OnPress: func(core.PressEvent) { r.OnPress() }, Class: "flex-1 flex-row items-center gap-3", Children: []core.Node{
				core.Text{ContentFunc: func() string {
					if done() {
						return "[x]"
					}
					return "[ ]"
				}},
				core.Text{ContentFunc: r.Title, Class: "flex-1"},
				core.Text{ContentFunc: func() string { return text(r.Detail) }, Class: "text-text-muted"},
			}},
		base.Button{TestID: r.TestID + "-edit", LabelFunc: r.EditLabel, Class: "px-2 py-1 text-accent",
			OnPress: func(core.PressEvent) { r.OnEdit() }, Children: []core.Node{core.Text{ContentFunc: r.EditLabel}}},
	}}
}

// Button is a filled button for a primary action and an outlined one
// otherwise. One that confirms asks with the system's alert.
func Button(cx *core.Scope, b look.Button) core.Node {
	class := "self-start rounded-md border border-border px-4 py-2 active:opacity-70 disabled:opacity-40"
	switch b.Kind {
	case look.ButtonPrimary:
		class = "self-start rounded-md bg-accent px-4 py-2 text-white active:opacity-70 disabled:opacity-40"
	case look.ButtonDestructive:
		class = "self-start rounded-md border border-danger px-4 py-2 text-danger active:opacity-70 disabled:opacity-40"
	}
	return base.Button{TestID: b.TestID, LabelFunc: b.Text, Class: class, Disabled: b.Disabled,
		OnPress:  func(core.PressEvent) { Confirmed(cx, b) },
		Children: []core.Node{core.Text{ContentFunc: b.Text}}}
}

// Confirmed runs b's action, after asking with the system's alert when it
// confirms.
func Confirmed(cx *core.Scope, b look.Button) {
	if b.OnPress == nil {
		return
	}
	if b.Confirm == nil {
		b.OnPress()
		return
	}
	c := b.Confirm
	cx.ShowAlert(core.AlertConfig{Title: text(c.Title), Message: text(c.Detail), Cancelable: true, Actions: []core.AlertAction{
		{Label: text(c.Cancel), Role: core.AlertCancel},
		{Label: text(c.Confirm), Role: core.AlertDestructive},
	}}, func(i int) {
		if i == 1 {
			b.OnPress()
		}
	})
}

// Actions is a row of buttons.
func Actions(cx *core.Scope, a look.Actions) core.Node {
	return core.View{Class: "flex-row flex-wrap gap-2", Children: a.Children}
}

// Empty centers its title and detail in the space left.
func Empty(cx *core.Scope, e look.Empty) core.Node {
	return core.View{TestID: e.TestID, Class: "flex-1 items-center justify-center gap-1 py-16", Children: []core.Node{
		core.Text{ContentFunc: e.Title, Class: "text-lg font-semibold"},
		core.Text{ContentFunc: func() string { return text(e.Detail) }, Class: "text-center text-text-muted"},
	}}
}

// Sheet covers the window while it is open.
func Sheet(cx *core.Scope, s look.Sheet) core.Node {
	return core.Show{When: s.Open, Then: func(cx *core.Scope) core.Node {
		return core.View{TestID: s.TestID, Role: core.RoleDialog, LabelFunc: s.Title,
			Class: "absolute inset-0 bg-background text-text", Style: core.Style{PaddingEnv: core.EnvEdges{Top: core.EnvSafeArea, Bottom: core.EnvSafeArea}},
			Children: []core.Node{
				core.Text{ContentFunc: s.Title, Role: core.RoleHeader, Class: "px-4 pt-4 pb-2 text-xl font-bold"},
				core.Scroll{Style: core.Style{FlexGrow: 1}, Children: []core.Node{core.View{Class: "gap-4 p-4", Children: s.Children}}},
				core.View{Class: "flex-row flex-wrap gap-2 p-4 border-t border-border", Children: s.Actions},
			}}
	}}
}

// label is a component's label above it.
func label(f func() string) core.Node {
	return core.Text{ContentFunc: func() string { return text(f) }, Class: "text-sm text-text-muted"}
}

// Field is a bordered text field.
func Field(cx *core.Scope, f look.Field) core.Node {
	return core.View{Class: "gap-1", Children: []core.Node{
		label(f.Label),
		core.Input{TestID: f.TestID, LabelFunc: f.Label, Value: f.Value, OnChange: f.OnChange, PlaceholderFunc: f.Placeholder,
			Class: "rounded-md border border-border px-3 py-2"},
	}}
}

// choices is a row of buttons, the selected one filled.
func choices(testID string, labelFunc func() string, options func() []look.Option, selected func() string, onSelect func(string)) core.Node {
	return core.View{Class: "gap-1", Children: []core.Node{
		label(labelFunc),
		core.View{TestID: testID, Role: core.RoleRadioGroup, LabelFunc: labelFunc, Class: "flex-row flex-wrap gap-2", Children: []core.Node{
			core.Each(options, func(o look.Option) string { return o.ID }, func(cx *core.Scope, o func() look.Option, _ func() int) core.Node {
				opt := o()
				return base.Button{TestID: testID + "-" + opt.ID, Role: core.RoleRadio, LabelFunc: opt.Text,
					Selected: func() bool { return selected() == opt.ID },
					OnPress:  func(core.PressEvent) { onSelect(opt.ID) },
					Class:    "rounded-md border border-border px-3 py-1 selected:bg-accent selected:text-white",
					Children: []core.Node{core.Text{ContentFunc: opt.Text}}}
			}),
		}},
	}}
}

// Choice is a row of buttons.
func Choice(cx *core.Scope, c look.Choice) core.Node {
	return choices(c.TestID, c.Label, func() []look.Option { return c.Options }, c.Selected, c.OnSelect)
}

// Select is a row of buttons too.
func Select(cx *core.Scope, s look.Select) core.Node {
	return choices(s.TestID, s.Label, s.Options, s.Selected, s.OnSelect)
}

// MarkChoice is a row of buttons named after the symbols or colors.
func MarkChoice(cx *core.Scope, m look.MarkChoice) core.Node {
	names, part := look.HabitIcons, func(v look.Mark) string { return v.Icon }
	if m.Kind == look.MarkColors {
		names, part = look.HabitColors, func(v look.Mark) string { return v.Color }
	}
	var options []look.Option
	for _, n := range names {
		options = append(options, look.Option{ID: n, Text: func() string { return n }})
	}
	return choices(m.TestID, m.Label, func() []look.Option { return options }, func() string { return part(m.Value()) }, m.OnSelect)
}

// stepButton is a stepper's minus or plus.
func stepButton(testID, sign string, disabled func() bool, press func()) core.Node {
	return base.Button{TestID: testID, Label: sign, Disabled: disabled, OnPress: func(core.PressEvent) { press() },
		Class: "rounded-md border border-border px-3 py-1 disabled:opacity-40", Children: []core.Node{core.Text{Content: sign}}}
}

// Stepper is its value between a minus and a plus.
func Stepper(cx *core.Scope, s look.Stepper) core.Node {
	return core.View{Class: "gap-1", Children: []core.Node{
		label(s.Label),
		core.View{Class: "flex-row items-center gap-3", Children: []core.Node{
			stepButton(s.TestID+"-minus", "−", func() bool { return s.Value() <= s.Min }, func() { s.OnChange(max(s.Value()-1, s.Min)) }),
			core.Text{TestID: s.TestID, ContentFunc: func() string { return strconv.Itoa(s.Value()) }},
			stepButton(s.TestID+"-plus", "+", func() bool { return s.Value() >= s.Max }, func() { s.OnChange(min(s.Value()+1, s.Max)) }),
			core.Text{ContentFunc: func() string { return text(s.Text) }, Class: "text-text-muted"},
		}},
	}}
}

// Toggle is a title beside a switch.
func Toggle(cx *core.Scope, t look.Toggle) core.Node {
	return core.View{Class: "flex-row items-center gap-3 py-2", Children: []core.Node{
		core.Text{ContentFunc: t.Title, Class: "flex-1"},
		base.Switch{TestID: t.TestID, LabelFunc: t.Title, Checked: t.On, OnChange: t.OnChange,
			Class: "h-6 w-10 rounded-full bg-border checked:bg-accent", ThumbClass: "m-0.5 h-5 w-5 rounded-full bg-white"},
	}}
}

// TimeField is the time between buttons that move it by a quarter hour.
func TimeField(cx *core.Scope, t look.TimeField) core.Node {
	move := func(by int) {
		h, m := t.Value()
		total := ((h*60+m+by)%(24*60) + 24*60) % (24 * 60)
		t.OnChange(total/60, total%60)
	}
	return core.View{Class: "gap-1", Children: []core.Node{
		label(t.Label),
		core.View{Class: "flex-row items-center gap-3", Children: []core.Node{
			stepButton(t.TestID+"-earlier", "−", nil, func() { move(-15) }),
			core.Text{TestID: t.TestID, ContentFunc: func() string { h, m := t.Value(); return fmt.Sprintf("%02d:%02d", h, m) }},
			stepButton(t.TestID+"-later", "+", nil, func() { move(15) }),
		}},
	}}
}

// Countdown is the time left in large type above its label.
func Countdown(cx *core.Scope, c look.Countdown) core.Node {
	return core.View{TestID: c.TestID, Class: "items-center gap-1 py-8", Children: []core.Node{
		core.Text{ContentFunc: c.Text, Class: "text-5xl font-bold"},
		core.Text{ContentFunc: func() string { return text(c.Label) }, Class: "text-text-muted"},
	}}
}

// HeatMap is a column of squares for each week.
func HeatMap(cx *core.Scope, h look.HeatMap) core.Node {
	return core.View{TestID: h.TestID, LabelFunc: h.Label, Class: "flex-row gap-1", Children: []core.Node{
		core.Dynamic(func(cx *core.Scope) core.Node {
			days := h.Days()
			var weeks []core.Node
			for w := 0; w*7 < len(days); w++ {
				var cells []core.Node
				for _, d := range days[w*7 : min(w*7+7, len(days))] {
					cells = append(cells, core.View{Label: d.Label, Class: "h-3 w-3 rounded-sm bg-accent",
						Style: core.Style{Opacity: core.Alpha(0.1 + 0.225*float32(d.Level))}})
				}
				weeks = append(weeks, core.View{Class: "gap-1", Children: cells})
			}
			return core.View{Class: "flex-row gap-1", Children: weeks}
		}),
	}}
}

// Chart is a line of text for each bar.
func Chart(cx *core.Scope, c look.Chart) core.Node {
	return core.View{TestID: c.TestID, LabelFunc: c.Label, Class: "gap-1", Children: []core.Node{
		core.Dynamic(func(cx *core.Scope) core.Node {
			var rows []core.Node
			for _, b := range c.Bars() {
				rows = append(rows, core.View{Class: "flex-row gap-2", Children: []core.Node{
					core.Text{Content: b.Label, Class: "flex-1"},
					core.Text{Content: b.Text, Class: "text-text-muted"},
				}})
			}
			return core.View{Class: "gap-1", Children: rows}
		}),
	}}
}
