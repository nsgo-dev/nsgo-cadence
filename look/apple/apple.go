// Package apple draws Cadence in Apple's Human Interface Guidelines, with
// Liquid Glass, on iOS, iPadOS, macOS and watchOS: UIKit's and AppKit's
// own tab bar and switch where NSGo has them, and the rest drawn on base in
// the system's colors, type sizes and spacing for the device.
package apple

import (
	_ "embed"
	"sync"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/icons/lucide"

	"github.com/oneo-dev/test-project-07/look"
)

// Look implements look.Look.
type Look struct{}

var _ look.Look = Look{}

var text = look.Text

var (
	//go:embed ios.yaml
	iosTheme []byte
	//go:embed macos.yaml
	macTheme []byte
	//go:embed watchos.yaml
	watchTheme []byte
)

func parse(data []byte) func() *core.Theme {
	return sync.OnceValue(func() *core.Theme {
		t, err := core.ParseTheme(data)
		if err != nil {
			panic(err)
		}
		return t
	})
}

var themes = struct{ ios, mac, watch func() *core.Theme }{parse(iosTheme), parse(macTheme), parse(watchTheme)}

// metrics are the type sizes and spacing of one kind of device.
type metrics struct {
	mac, watch bool
	// body is the text of a row, small of its secondary line, footnote
	// a section's header, caption a chart's.
	body, small, footnote, caption core.Points
	// largeTitle is a page's title; 0 puts it in the toolbar instead.
	largeTitle core.Points
	// rowHeight is a row's least height, inset its padding from the
	// section's edges and radius a section's corners.
	rowHeight, inset, radius core.Points
	// control is a button's height, check a CheckRow's circle.
	control, check core.Points
	// margin is the page's from the window's edges.
	margin core.Points
}

var (
	touch = metrics{body: 17, small: 15, footnote: 13, caption: 12, largeTitle: 34,
		rowHeight: 52, inset: 16, radius: 26, control: 50, check: 26, margin: 16}
	desktop = metrics{mac: true, body: 13, small: 11, footnote: 11, caption: 10,
		rowHeight: 36, inset: 12, radius: 12, control: 28, check: 18, margin: 24}
	// wrist is a watch's, whose rows and buttons are platters as wide as
	// the screen.
	wrist = metrics{watch: true, body: 16, small: 14, footnote: 13, caption: 11, largeTitle: 17,
		rowHeight: 48, inset: 12, radius: 16, control: 44, check: 22, margin: 2}
)

// isMac reports whether cx runs on a Mac, natively or as an iPad app.
func isMac(cx *core.Scope) bool {
	env := cx.Env()
	return env.OS() == core.OSMacOS || env.Idiom() == core.IdiomMac
}

// isWatch reports whether cx runs on an Apple Watch.
func isWatch(cx *core.Scope) bool { return cx.Env().Idiom() == core.IdiomWatch }

// sizes are the metrics of the device cx runs on.
func sizes(cx *core.Scope) metrics {
	switch {
	case isWatch(cx):
		return wrist
	case isMac(cx):
		return desktop
	}
	return touch
}

// color is the theme's role named name, transparent for one it lacks;
// read it in a StyleFunc.
func color(cx *core.Scope, name string) core.Color {
	return cx.Palette().Colors[name]
}

// habitColor is the system color of look.HabitColors' name, the accent
// for a name it does not know; read it in a StyleFunc.
func habitColor(cx *core.Scope, name string) core.Color {
	if c, ok := cx.Palette().Colors["habit-"+name]; ok {
		return c
	}
	return cx.Palette().Accent
}

// habitIcons are the symbols of look.HabitIcons, the closest to SF
// Symbols that NSGo carries.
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

// symbols are look's icons as SF Symbols, for the system tab bar, and as
// NSGo's closest drawn symbols elsewhere.
var symbols = map[look.Icon]struct {
	name string
	svg  func() *core.SVG
}{
	look.IconToday:      {"checklist", lucide.ListChecks},
	look.IconFocus:      {"timer", lucide.Timer},
	look.IconStatistics: {"chart.bar.xaxis", lucide.ChartColumn},
	look.IconSettings:   {"gearshape", lucide.Settings},
	look.IconAdd:        {"plus", lucide.Plus},
}

// icon is svg drawn size points wide.
func icon(svg *core.SVG, size core.Points) core.Node {
	return core.Icon{SVG: svg, Style: core.Style{Width: core.Pt(size), Height: core.Pt(size), FlexShrink: core.NoShrink}}
}

// place is where a component is drawn, which decides its form.
type place uint8

const (
	// onPage is straight on the page's background.
	onPage place = iota
	// inGroup is a row of a grouped section.
	inGroup
	// inToolbar is a page's toolbar or a sheet's.
	inToolbar
	// inList is a row of a watch's list, on a platter of its own.
	inList
)

var placeKey = core.NewKey[place]("cadence/apple/place", onPage)

// spring is the motion of a control that changes as the user acts, the
// system's default spring.
var spring = core.LayoutSpringPreset

// quick is the transition of a color or opacity that follows a press.
var quick = core.Transition{Duration: 200_000_000, Easing: core.EaseOut}

// separator is the hairline above each row of a group but its first,
// which the group hides, from lead points in.
func separator(cx *core.Scope, lead core.Points) core.Node {
	return core.View{PointerEvents: core.PointerEventsNone,
		Style:     core.Style{Position: core.Absolute, Top: core.Pt(0), Right: core.Pt(0), Left: core.Pt(lead), Height: core.Pt(0.5)},
		StyleFunc: func() core.Style { return core.Style{Background: color(cx, "separator")} }}
}

// cell is content laid out as a row of a group, a hairline above it, as
// a row of a watch's list, on its platter, or as it is elsewhere.
func cell(cx *core.Scope, style core.Style, children ...core.Node) core.Node {
	m := sizes(cx)
	switch placeKey.Use(cx) {
	case inList:
		style = core.Style{MinHeight: core.Pt(m.rowHeight), JustifyContent: core.JustifyCenter,
			Padding: core.Edges{Top: 8, Bottom: 8, Left: m.inset, Right: m.inset}}.Merge(style)
		return core.View{Style: style, StyleFunc: func() core.Style { return platter(cx, m) }, Children: children}
	case inGroup:
		// A row of a group, as below.
	default:
		return core.View{Style: style, Children: children}
	}
	style = core.Style{MinHeight: core.Pt(m.rowHeight), JustifyContent: core.JustifyCenter,
		Padding: core.Edges{Top: m.inset * 0.6, Bottom: m.inset * 0.6, Left: m.inset, Right: m.inset}}.Merge(style)
	return core.View{Style: style, Children: append([]core.Node{separator(cx, m.inset)}, children...)}
}

// textStyle is text size points in weight, in the label color or, with
// muted, the secondary one.
func textStyle(cx *core.Scope, size core.Points, weight core.FontWeight, muted bool) func() core.Style {
	return func() core.Style {
		c := cx.Palette().Text
		if muted {
			c = cx.Palette().TextMuted
		}
		return core.Style{FontSize: size, FontWeight: weight, Color: c}
	}
}
