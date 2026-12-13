// Package weui draws Cadence in WeUI, the design language of WeChat's own
// mini programs: WeChat's navigation bar over the page, and under it
// WeUI's tab bar, full-width cells on the grey page, its buttons, switch,
// action sheet and half-screen dialog, its colors in light and dark and
// its 300 ms ease. WeChat draws only the navigation bar, so the rest is
// drawn on base.
package weui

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

//go:embed weui.yaml
var themeFile []byte

var theme = sync.OnceValue(func() *core.Theme {
	t, err := core.ParseTheme(themeFile)
	if err != nil {
		panic(err)
	}
	return t
})

// WeUI's type scale, in points as its CSS pixels.
const (
	// title is a form's title, which heads each page.
	title core.Points = 22
	// display is a timer's digits.
	display core.Points = 56
	// body is a cell's and a button's text.
	body core.Points = 17
	// dialogTitle is a half-screen dialog's title.
	dialogTitle core.Points = 15
	// tips is a group's title and a cell's secondary text.
	tips core.Points = 14
	// desc is the smallest text beside a value.
	desc core.Points = 12
	// tabLabel is a tab bar item's label.
	tabLabel core.Points = 10
)

// WeUI's spacing and shapes.
const (
	// gap is a cell's padding and the page's margin.
	gap core.Points = 16
	// cellHeight is a one-line cell's.
	cellHeight core.Points = 56
	// buttonHeight and buttonWidth are a button's; buttonRadius its
	// corners.
	buttonHeight core.Points = 48
	buttonWidth  core.Points = 184
	buttonRadius core.Points = 8
	// dialogRadius is a half-screen dialog's and an action sheet's top
	// corners.
	dialogRadius core.Points = 12
	// avatar is the side of a cell's leading square, avatarRadius its
	// corners.
	avatar       core.Points = 40
	avatarRadius core.Points = 6
	// hairline is a separator's width.
	hairline core.Points = 0.5
	// maxWidth is the content's on a wide window, such as a tablet's.
	maxWidth core.Points = 640
)

// color is the theme's role named name, transparent for one it lacks;
// read it in a StyleFunc.
func color(cx *core.Scope, name string) core.Color {
	return cx.Palette().Colors[name]
}

// habitColor is the WeUI palette's color of look.HabitColors' name, the
// brand color for a name it does not know; read it in a StyleFunc.
func habitColor(cx *core.Scope, name string) core.Color {
	if c, ok := cx.Palette().Colors["habit-"+name]; ok {
		return c
	}
	return cx.Palette().Accent
}

// iconFiles are WeUI's own glyphs (the arrow, the cross and the check,
// under WeUI's MIT License) and Lucide's icons under the ISC License,
// redrawn at WeChat's thinner stroke for the symbols WeUI lacks.
//
//go:embed icons/*.svg
var iconFiles embed.FS

var iconCache sync.Map

// svg is the icon named name.
func svg(name string) *core.SVG {
	if s, ok := iconCache.Load(name); ok {
		return s.(*core.SVG)
	}
	data, err := iconFiles.ReadFile("icons/" + name + ".svg")
	if err != nil {
		panic("weui: no icon " + name)
	}
	s, err := core.ParseSVG(data)
	if err != nil {
		panic(err)
	}
	iconCache.Store(name, s)
	return s
}

// habitIcons are the icons of look.HabitIcons.
var habitIcons = map[string]string{
	"check": "check", "book": "book-open", "run": "footprints", "water": "droplet",
	"sleep": "moon", "code": "code", "music": "music", "leaf": "leaf",
	"heart": "heart", "pen": "pen", "dumbbell": "dumbbell", "coffee": "coffee",
}

// habitIcon is the icon of the habit icon named name, a check for a name
// it does not know.
func habitIcon(name string) *core.SVG {
	if n, ok := habitIcons[name]; ok {
		return svg(n)
	}
	return svg("check")
}

// symbols are look's icons.
var symbols = map[look.Icon]string{
	look.IconToday:      "calendar-check",
	look.IconFocus:      "timer",
	look.IconStatistics: "chart-column",
	look.IconSettings:   "settings",
	look.IconAdd:        "circle-plus",
}

// iconOf is the icon of i, nil for none.
func iconOf(i look.Icon) *core.SVG {
	if n, ok := symbols[i]; ok {
		return svg(n)
	}
	return nil
}

// icon is s drawn width by height points.
func icon(s *core.SVG, width, height core.Points) core.Node {
	return core.Icon{SVG: s, Style: core.Style{Width: core.Pt(width), Height: core.Pt(height), FlexShrink: core.NoShrink}}
}

// textStyle is text size points in weight, in role's color.
func textStyle(cx *core.Scope, size core.Points, weight core.FontWeight, role string) func() core.Style {
	return func() core.Style {
		return core.Style{FontSize: size, FontWeight: weight, Color: color(cx, role)}
	}
}

// WeUI's motion: what moves in eases over 300 ms, as its slide-up and
// fade-in animations do, and its switch's thumb overshoots a little.
var (
	ease = core.Curve{X1: 0.25, Y1: 0.1, X2: 0.25, Y2: 1}
	// slide moves a dialog or an action sheet in and out.
	slide = core.Transition{Duration: 300 * time.Millisecond, Easing: ease}
	// fade is the transition of colors and opacity.
	fade = core.Transition{Duration: 300 * time.Millisecond, Easing: ease}
	// thumb is a switch's thumb, and track its color.
	thumb = core.Transition{Duration: 350 * time.Millisecond, Easing: core.Curve{X1: 0.4, Y1: 0.4, X2: 0.25, Y2: 1.35}}
	track = core.Transition{Duration: 100 * time.Millisecond, Easing: ease}
)

// place is where a component is drawn, which decides its form.
type place uint8

const (
	// onPage is straight on the page's background.
	onPage place = iota
	// inCells is a cell of a group of cells.
	inCells
	// inHeader is the page's header, beside its title.
	inHeader
	// inButtons is a button area.
	inButtons
)

var placeKey = core.NewKey[place]("cadence/weui/place", onPage)

// placed draws children where at says, for the components among them to
// take that place's form.
func placed(at place, style core.Style, children []core.Node) core.Node {
	return core.Dynamic(func(cx *core.Scope) core.Node {
		placeKey.Provide(cx, at)
		return core.View{Style: style, Children: children}
	})
}
