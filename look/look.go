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
	Button(cx *core.Scope, b Button) core.Node
	Empty(cx *core.Scope, e Empty) core.Node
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
