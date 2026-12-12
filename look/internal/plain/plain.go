// Package plain draws the look contract with NSGo's unstyled base
// components and the theme's colors. Each look uses it as a placeholder
// until it draws a component in its own design language.
package plain

import (
	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/core"

	"github.com/oneo-dev/test-project-07/look"
)

// text returns f's text, or "" without f.
func text(f func() string) string {
	if f == nil {
		return ""
	}
	return f()
}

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
	return core.View{Class: "flex-1 bg-background text-text", Children: []core.Node{
		core.View{Style: core.Style{FlexGrow: 1}, Children: pages},
		base.Tabs{LabelFunc: s.Label, Class: "flex-row border-t border-border",
			Style: core.Style{PaddingEnv: core.EnvEdges{Bottom: core.EnvSafeArea, Left: core.EnvSafeArea, Right: core.EnvSafeArea}}, Children: tabs},
	}}
}

// Page is a title above scrolling content.
func Page(cx *core.Scope, p look.Page) core.Node {
	return core.View{TestID: p.TestID, Style: core.Style{FlexGrow: 1, PaddingEnv: core.EnvEdges{Top: core.EnvSafeArea}}, Children: []core.Node{
		core.Text{ContentFunc: p.Title, Role: core.RoleHeader, Class: "px-4 pt-4 pb-2 text-2xl font-bold"},
		core.Scroll{Style: core.Style{FlexGrow: 1}, Children: []core.Node{
			core.View{Class: "gap-4 p-4", Style: core.Style{PaddingEnv: core.EnvEdges{Left: core.EnvSafeArea, Right: core.EnvSafeArea}}, Children: p.Children},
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
	return core.View{Children: append(children, s.Children...)}
}

// Row is a title and detail, pressable when it has an action.
func Row(cx *core.Scope, r look.Row) core.Node {
	content := []core.Node{
		core.Text{ContentFunc: r.Title, Class: "flex-1"},
		core.Text{ContentFunc: func() string { return text(r.Detail) }, Class: "text-text-muted"},
	}
	const class = "flex-row items-center gap-3 border-b border-border py-3"
	if r.OnPress == nil {
		return core.View{TestID: r.TestID, Class: class, Children: content}
	}
	return base.Button{TestID: r.TestID, LabelFunc: r.Title, Class: class, OnPress: func(core.PressEvent) { r.OnPress() }, Children: content}
}

// Button is a filled button for a primary action and an outlined one
// otherwise.
func Button(cx *core.Scope, b look.Button) core.Node {
	class := "self-start rounded-md border border-border px-4 py-2 active:opacity-70"
	switch b.Kind {
	case look.ButtonPrimary:
		class = "self-start rounded-md bg-accent px-4 py-2 text-white active:opacity-70"
	case look.ButtonDestructive:
		class = "self-start rounded-md border border-danger px-4 py-2 text-danger active:opacity-70"
	}
	press := func(core.PressEvent) {}
	if b.OnPress != nil {
		press = func(core.PressEvent) { b.OnPress() }
	}
	return base.Button{TestID: b.TestID, LabelFunc: b.Text, Class: class, OnPress: press,
		Children: []core.Node{core.Text{ContentFunc: b.Text}}}
}

// Empty centers its title and detail in the space left.
func Empty(cx *core.Scope, e look.Empty) core.Node {
	return core.View{TestID: e.TestID, Class: "flex-1 items-center justify-center gap-1 py-16", Children: []core.Node{
		core.Text{ContentFunc: e.Title, Class: "text-lg font-semibold"},
		core.Text{ContentFunc: func() string { return text(e.Detail) }, Class: "text-center text-text-muted"},
	}}
}
