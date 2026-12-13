// Package harmony draws Cadence in HarmonyOS Design on HarmonyOS: the
// system's tab bar, drawn by ArkUI, and the rest drawn on base in
// HarmonyOS's colors, type scale, rounded cards, capsule controls and
// friction curves, with ArkUI's own text, fields and scrolling.
package harmony

import (
	_ "embed"
	"sync"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/icons/lucide"

	"github.com/oneo-dev/test-project-07/look"
)

// Look implements look.Look.
type Look struct{}

var _ look.Look = Look{}

var text = look.Text

//go:embed harmony.yaml
var themeFile []byte

var theme = sync.OnceValue(func() *core.Theme {
	t, err := core.ParseTheme(themeFile)
	if err != nil {
		panic(err)
	}
	return t
})

// HarmonyOS's type scale, in points as its fp at the default font scale.
const (
	// largeTitle is a title bar's in its full mode, titleBar its own once
	// the content scrolls under it.
	largeTitle core.Points = 30
	titleBar   core.Points = 20
	// display is a timer's digits.
	display core.Points = 56
	bodyL   core.Points = 16
	bodyM   core.Points = 14
	bodyS   core.Points = 12
	caption core.Points = 10
)

// HarmonyOS's spacing and shapes.
const (
	// margin is a page's from the window's edges, and inset a card's
	// content's from the card's.
	margin core.Points = 16
	inset  core.Points = 12
	// cardRadius is a card's and a list's corners, sheetRadius a sheet's
	// and a menu's.
	cardRadius  core.Points = 20
	sheetRadius core.Points = 32
	// control is a capsule button's and a text field's height.
	control core.Points = 40
	// maxWidth is the content's on a wide window, such as a tablet's or an
	// unfolded phone's.
	maxWidth core.Points = 840
)

// color is the theme's role named name, transparent for one it lacks;
// read it in a StyleFunc.
func color(cx *core.Scope, name string) core.Color {
	return cx.Palette().Colors[name]
}

// habitColor is the HarmonyOS palette's color of look.HabitColors' name,
// the brand color for a name it does not know; read it in a StyleFunc.
func habitColor(cx *core.Scope, name string) core.Color {
	if c, ok := cx.Palette().Colors["habit-"+name]; ok {
		return c
	}
	return cx.Palette().Accent
}

// habitIcons are the symbols of look.HabitIcons, the closest to HarmonyOS
// Symbols that NSGo carries: rounded strokes, as theirs are.
var habitIcons = map[string]func() *core.SVG{
	"check": lucide.Check, "book": lucide.BookOpen, "run": lucide.Footprints, "water": lucide.Droplet,
	"sleep": lucide.Moon, "code": lucide.Code, "music": lucide.Music, "leaf": lucide.Leaf,
	"heart": lucide.Heart, "pen": lucide.Pen, "dumbbell": lucide.Dumbbell, "coffee": lucide.Coffee,
}

// habitIcon is the symbol of the habit icon named name, a check for a
// name it does not know.
func habitIcon(name string) *core.SVG {
	if f, ok := habitIcons[name]; ok {
		return f()
	}
	return lucide.Check()
}

// symbols are look's icons.
var symbols = map[look.Icon]func() *core.SVG{
	look.IconToday:      lucide.ListChecks,
	look.IconFocus:      lucide.Timer,
	look.IconStatistics: lucide.ChartColumn,
	look.IconSettings:   lucide.Settings,
	look.IconAdd:        lucide.Plus,
}

// iconOf is the symbol of i, nil for none.
func iconOf(i look.Icon) *core.SVG {
	if f, ok := symbols[i]; ok {
		return f()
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

// pressed is HarmonyOS's pressed state: an overlay of the interactive
// pressed color over what is pressed.
func pressed(cx *core.Scope) *core.Style {
	return &core.Style{Background: color(cx, "pressed")}
}

// HarmonyOS's motion: the friction curve, which most of its components
// move along, and the sharp curve for colors and opacity.
var (
	// friction moves what changes place or size.
	friction = core.Transition{Duration: 250 * time.Millisecond, Easing: core.Curve{X1: 0.2, Y1: 0, X2: 0.2, Y2: 1}}
	// sharp is the transition of colors and opacity.
	sharp = core.Transition{Duration: 150 * time.Millisecond, Easing: core.Curve{X1: 0.33, Y1: 0, X2: 0.67, Y2: 1}}
	// sheetIn is how a sheet rises, as ArkUI's sheet springs up without
	// overshooting; it leaves faster.
	sheetIn  = core.Transition{Duration: 350 * time.Millisecond, Easing: core.Curve{X1: 0.2, Y1: 0, X2: 0.2, Y2: 1}}
	sheetOut = core.Transition{Duration: 200 * time.Millisecond, Easing: core.Curve{X1: 0.33, Y1: 0, X2: 0.67, Y2: 1}}
	// switchTo is how a section comes in as the user switches to it.
	switchTo = core.LayoutAnimation{Create: &core.LayoutTransition{Curve: core.LayoutEaseOut, Duration: 150 * time.Millisecond, Property: core.LayoutOpacity}}
)

// place is where a component is drawn, which decides its form.
type place uint8

const (
	// onPage is straight on the page's background.
	onPage place = iota
	// inCard is an item of a card's list.
	inCard
	// inBar is a title bar.
	inBar
	// inActions is a row of bottom buttons.
	inActions
)

var placeKey = core.NewKey[place]("cadence/harmony/place", onPage)

// placed draws children where at says, for the components among them to
// take that place's form.
func placed(at place, style core.Style, children []core.Node) core.Node {
	return core.Dynamic(func(cx *core.Scope) core.Node {
		placeKey.Provide(cx, at)
		return core.View{Style: style, Children: children}
	})
}

// raisedKey says the components below are on a sheet, whose cards take
// their own color.
var raisedKey = core.NewKey[bool]("cadence/harmony/raised", false)

// cardColor is a card's background, on a page or on a sheet.
func cardColor(cx *core.Scope) core.Color {
	if raisedKey.Use(cx) {
		return color(cx, "sheetCard")
	}
	return color(cx, "card")
}
