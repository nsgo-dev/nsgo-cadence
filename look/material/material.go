// Package material draws Cadence in Material 3 Expressive on Android:
// the system's navigation bar and switch where NSGo has them, and the rest
// drawn on base in the device's dynamic colors, or Material's baseline
// ones, and its type scale, shapes and spring motion, with Material
// Symbols.
package material

import (
	"embed"
	"sync"
	"time"

	"github.com/nsgo-dev/nsgo/core"

	"github.com/oneo-dev/test-project-07/look"
)

// Look implements look.Look.
type Look struct{}

var _ look.Look = Look{}

var text = look.Text

//go:embed material.yaml
var themeFile []byte

var theme = sync.OnceValue(func() *core.Theme {
	t, err := core.ParseTheme(themeFile)
	if err != nil {
		panic(err)
	}
	return t
})

// The type scale's sizes, in points as Android's sp at the default font
// scale.
const (
	displayLarge  core.Points = 57
	displaySmall  core.Points = 36
	headlineSmall core.Points = 24
	titleLarge    core.Points = 22
	titleMedium   core.Points = 16
	titleSmall    core.Points = 14
	bodyLarge     core.Points = 16
	bodyMedium    core.Points = 14
	labelLarge    core.Points = 14
	labelMedium   core.Points = 12
	labelSmall    core.Points = 11
)

// margin is a compact window's from its edges, and wide a window's on
// which Material's layouts take the medium window class's.
const (
	margin core.Points = 16
	wide   core.Points = 600
)

// Material's shape scale: corner radii from extra small to extra large.
const (
	shapeXS core.Points = 4
	shapeM  core.Points = 12
	shapeL  core.Points = 16
	shapeXL core.Points = 28
)

// color is the theme's role named name, transparent for one it lacks;
// read it in a StyleFunc.
func color(cx *core.Scope, name string) core.Color {
	return cx.Palette().Colors[name]
}

// habitColor is look.HabitColors' name as a custom color's tone, or with
// container its container's, the primary for a name it does not know;
// read it in a StyleFunc.
func habitColor(cx *core.Scope, name string, container bool) core.Color {
	key := "habit-" + name
	if container {
		key += "-container"
	}
	if c, ok := cx.Palette().Colors[key]; ok {
		return c
	}
	if container {
		return color(cx, "primaryContainer")
	}
	return color(cx, "primary")
}

// symbolFiles are Material Symbols, Rounded, from Google's
// material-design-icons under the Apache License 2.0.
//
//go:embed symbols/*.svg
var symbolFiles embed.FS

var symbolCache sync.Map

// symbol is the Material Symbol, Rounded, named name.
func symbol(name string) *core.SVG {
	if s, ok := symbolCache.Load(name); ok {
		return s.(*core.SVG)
	}
	data, err := symbolFiles.ReadFile("symbols/" + name + ".svg")
	if err != nil {
		panic("material: no symbol " + name)
	}
	s, err := core.ParseSVG(data)
	if err != nil {
		panic(err)
	}
	symbolCache.Store(name, s)
	return s
}

// habitSymbols are the symbols of look.HabitIcons.
var habitSymbols = map[string]string{
	"check": "check", "book": "menu_book", "run": "directions_run", "water": "water_drop",
	"sleep": "bedtime", "code": "code", "music": "music_note", "leaf": "eco",
	"heart": "favorite", "pen": "edit", "dumbbell": "fitness_center", "coffee": "coffee",
}

// habitSymbol is the symbol of the habit icon named name, a check for a
// name it does not know.
func habitSymbol(name string) *core.SVG {
	if s, ok := habitSymbols[name]; ok {
		return symbol(s)
	}
	return symbol("check")
}

// symbols are look's icons.
var symbols = map[look.Icon]string{
	look.IconToday:      "task_alt",
	look.IconFocus:      "timer",
	look.IconStatistics: "bar_chart",
	look.IconSettings:   "settings",
	look.IconAdd:        "add",
}

// iconOf is the symbol of i, nil for none.
func iconOf(i look.Icon) *core.SVG {
	if name, ok := symbols[i]; ok {
		return symbol(name)
	}
	return nil
}

// icon is svg drawn size points wide.
func icon(svg *core.SVG, size core.Points) core.Node {
	return core.Icon{SVG: svg, Style: core.Style{Width: core.Pt(size), Height: core.Pt(size), FlexShrink: core.NoShrink}}
}

// textStyle is text size points in weight, in role's color.
func textStyle(cx *core.Scope, size core.Points, weight core.FontWeight, role string) func() core.Style {
	return func() core.Style {
		return core.Style{FontSize: size, FontWeight: weight, Color: color(cx, role)}
	}
}

// Material 3 Expressive's motion: curves that overshoot as its spatial
// springs do for what moves and changes shape, and quick eased fades for
// colors.
var (
	// effects is the fast effects transition of colors and opacity.
	effects = core.Transition{Duration: 150 * time.Millisecond, Easing: core.Curve{X1: 0.2, Y1: 0, X2: 0, Y2: 1}}
	// shape is a press's change of a control's corners, the fast spatial
	// spring as a curve that overshoots.
	shape = core.Transition{Duration: 250 * time.Millisecond, Easing: core.Curve{X1: 0.27, Y1: 1.6, X2: 0.5, Y2: 1}}
	// emphasized is Material's emphasized decelerate, for what enters.
	emphasized = core.Transition{Duration: 400 * time.Millisecond, Easing: core.Curve{X1: 0.05, Y1: 0.7, X2: 0.1, Y2: 1}}
	// fadeThrough is how a destination comes in as the user switches
	// to it.
	fadeThrough = core.LayoutAnimation{Create: &core.LayoutTransition{Curve: core.LayoutEaseOut, Duration: 210 * time.Millisecond, Property: core.LayoutOpacity}}
)

// place is where a component is drawn, which decides its form.
type place uint8

const (
	// onPage is straight on the page's background.
	onPage place = iota
	// inList is an item of a section's list.
	inList
	// inBar is a top app bar.
	inBar
	// inForm is a dialog's form.
	inForm
	// asFAB is a page's floating action button.
	asFAB
)

var placeKey = core.NewKey[place]("cadence/material/place", onPage)

// placed draws children where at says, for the components among them to
// take that place's form.
func placed(at place, style core.Style, children []core.Node) core.Node {
	return core.Dynamic(func(cx *core.Scope) core.Node {
		placeKey.Provide(cx, at)
		return core.View{Style: style, Children: children}
	})
}

// isWide reports whether cx's window has Material's medium width or more.
func isWide(cx *core.Scope) bool { return cx.Env().Window().Width >= wide }
