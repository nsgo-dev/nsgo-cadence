// Package look is the contract between Cadence's screens and its looks.
// Screens build these semantic components and never pass colors, sizes or
// fonts; the look a build links draws each one in its design language.
//
// Grow the contract only when a screen needs something no component can
// express, and add the method to every look in the same change.
package look

import "github.com/nsgo-dev/nsgo/core"

// Look is one design language's implementation of the contract. Each
// method draws the component it names, taking its data and actions from
// the screen.
type Look interface {
	Shell(cx *core.Scope, s Shell) core.Node
	Page(cx *core.Scope, p Page) core.Node
	Section(cx *core.Scope, s Section) core.Node
	Row(cx *core.Scope, r Row) core.Node
	CheckRow(cx *core.Scope, r CheckRow) core.Node
	Button(cx *core.Scope, b Button) core.Node
	Actions(cx *core.Scope, a Actions) core.Node
	Empty(cx *core.Scope, e Empty) core.Node
	Sheet(cx *core.Scope, s Sheet) core.Node
	Field(cx *core.Scope, f Field) core.Node
	Choice(cx *core.Scope, c Choice) core.Node
	Select(cx *core.Scope, s Select) core.Node
	MarkChoice(cx *core.Scope, m MarkChoice) core.Node
	Stepper(cx *core.Scope, s Stepper) core.Node
	Toggle(cx *core.Scope, t Toggle) core.Node
	TimeField(cx *core.Scope, t TimeField) core.Node
	Countdown(cx *core.Scope, c Countdown) core.Node
	HeatMap(cx *core.Scope, h HeatMap) core.Node
	Chart(cx *core.Scope, c Chart) core.Node
}

var current = core.NewKey[Look]("cadence/look", nil)

// Provide makes l the look of the components under cx.
func Provide(cx *core.Scope, l Look) { current.Provide(cx, l) }

func use(cx *core.Scope) Look {
	l := current.Use(cx)
	if l == nil {
		panic("look: no look provided above this component")
	}
	return l
}

// Text returns f's text, or "" without f, for looks reading a component's
// optional words.
func Text(f func() string) string {
	if f == nil {
		return ""
	}
	return f()
}
