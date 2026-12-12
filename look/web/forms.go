package web

import (
	"strconv"

	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/icons/lucide"
	"github.com/nsgo-dev/nsgo/ui"

	"github.com/oneo-dev/test-project-07/look"
)

// labelled is shadcn/ui's form item: a label above its control.
func labelled(label func() string, control core.Node) core.Node {
	return core.View{Class: "gap-2", Children: []core.Node{
		core.Text{ContentFunc: func() string { return text(label) }, Class: "text-sm font-medium"},
		control,
	}}
}

// Field is shadcn/ui's input under its label.
func (Look) Field(cx *core.Scope, f look.Field) core.Node {
	return labelled(f.Label, ui.Input{TestID: f.TestID, LabelFunc: f.Label, PlaceholderFunc: f.Placeholder, Value: f.Value, OnChange: f.OnChange,
		Style: core.Style{Height: core.Pt(36), FontSize: 14}})
}

// options are look's options as ui's, each with its test ID.
func options(testID string, opts []look.Option) []ui.Option[string] {
	out := make([]ui.Option[string], len(opts))
	for i, o := range opts {
		out[i] = ui.Option[string]{Value: o.ID, LabelFunc: o.Text, TestID: testID + "-" + o.ID}
	}
	return out
}

// Choice is shadcn/ui's tabs, a segmented control, under its label.
func (Look) Choice(cx *core.Scope, c look.Choice) core.Node {
	return labelled(c.Label, ui.Tabs[string]{TestID: c.TestID, LabelFunc: c.Label, Variant: ui.TabsSegmented, Equal: true,
		Options: options(c.TestID, c.Options), Value: c.Selected, OnChange: c.OnSelect, Style: core.Style{AlignSelf: core.AlignStart}})
}

// Select is shadcn/ui's select under its label.
func (Look) Select(cx *core.Scope, s look.Select) core.Node {
	return labelled(s.Label, ui.Select[string]{TestID: s.TestID, LabelFunc: s.Label,
		OptionsFunc: func() []ui.Option[string] { return options(s.TestID, s.Options()) },
		Value:       s.Selected, OnChange: s.OnSelect, Style: core.Style{Height: core.Pt(36), MaxWidth: core.Pt(320)}})
}

// MarkChoice is a row of the symbols, as tiles, or of the colors, as
// dots, the selected one ringed.
func (Look) MarkChoice(cx *core.Scope, m look.MarkChoice) core.Node {
	var items []core.Node
	if m.Kind == look.MarkColors {
		for _, name := range look.HabitColors {
			selected := func() bool { return m.Value().Color == name }
			items = append(items, base.Button{TestID: m.TestID + "-" + name, Role: core.RoleRadio, Label: name, Selected: selected,
				OnPress: func(core.PressEvent) { m.OnSelect(name) },
				Class:   "size-8 items-center justify-center rounded-full border-2",
				StyleFunc: func() core.Style {
					ring := core.Color(core.Transparent)
					if selected() {
						ring = cx.Palette().Text
					}
					return core.Style{BorderColor: ring}
				},
				Children: []core.Node{core.View{Class: "size-6 rounded-full", StyleFunc: func() core.Style {
					return core.Style{Background: habitColor(cx, name)}
				}}}})
		}
	} else {
		for _, name := range look.HabitIcons {
			selected := func() bool { return m.Value().Icon == name }
			items = append(items, base.Button{TestID: m.TestID + "-" + name, Role: core.RoleRadio, Label: name, Selected: selected,
				OnPress: func(core.PressEvent) { m.OnSelect(name) },
				Class:   "size-9 items-center justify-center rounded-md border",
				StyleFunc: func() core.Style {
					p := cx.Palette()
					if selected() {
						c := habitColor(cx, m.Value().Color)
						return core.Style{BorderColor: c, Background: ui.Alpha(c, 0.15), Color: c}
					}
					return core.Style{BorderColor: p.Border, Color: p.TextMuted}
				},
				Children: []core.Node{core.Icon{SVG: habitIcon(name), Class: "size-4"}}})
		}
	}
	return labelled(m.Label, core.View{TestID: m.TestID, Role: core.RoleRadioGroup, LabelFunc: m.Label, Class: "flex-row flex-wrap gap-2", Children: items})
}

// Stepper is shadcn/ui's button group: a minus, the value and a plus,
// with its words after them.
func (Look) Stepper(cx *core.Scope, s look.Stepper) core.Node {
	step := func(id string, svg func() *core.SVG, label string, disabled func() bool, by int) core.Node {
		return ui.IconButton{TestID: s.TestID + "-" + id, Icon: svg, Label: label, Size: 36, IconSize: 16, Disabled: disabled,
			OnPress: func() { s.OnChange(min(max(s.Value()+by, s.Min), s.Max)) }}
	}
	return labelled(s.Label, core.View{Class: "flex-row items-center gap-3", Children: []core.Node{
		core.View{Class: "h-9 flex-row items-center rounded-md border border-input shadow-xs", Children: []core.Node{
			step("minus", lucide.Minus, "−", func() bool { return s.Value() <= s.Min }, -1),
			core.Text{TestID: s.TestID, ContentFunc: func() string { return strconv.Itoa(s.Value()) },
				Class: "h-9 min-w-10 border-x border-input px-2 text-center text-sm font-medium leading-9"},
			step("plus", lucide.Plus, "+", func() bool { return s.Value() >= s.Max }, 1),
		}},
		core.Text{ContentFunc: func() string { return text(s.Text) }, Class: "text-sm text-muted-foreground"},
	}})
}

// Toggle is its title beside shadcn/ui's switch.
func (Look) Toggle(cx *core.Scope, t look.Toggle) core.Node {
	return core.View{Class: "min-h-9 flex-row items-center gap-3", Children: []core.Node{
		core.Text{ContentFunc: t.Title, Class: "flex-1 text-sm font-medium"},
		ui.Switch{TestID: t.TestID, LabelFunc: t.Title, Checked: t.On, OnChange: t.OnChange},
	}}
}

// TimeField is ui's time field under its label.
func (Look) TimeField(cx *core.Scope, t look.TimeField) core.Node {
	return labelled(t.Label, ui.TimeField{TestID: t.TestID, Label: text(t.Label),
		Value:    func() base.TimeOfDay { h, m := t.Value(); return base.TimeOfDay{Hour: h, Minute: m} },
		OnChange: func(v base.TimeOfDay) { t.OnChange(v.Hour, v.Minute) },
		Style:    core.Style{AlignSelf: core.AlignStart}})
}
