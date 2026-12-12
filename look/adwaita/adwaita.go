// Package adwaita draws Cadence in GNOME's HIG on Linux, as libadwaita
// draws it: the app's own header bars, with a view switcher between the
// sections and a split view on wide windows, boxed lists of rows, and the
// rest drawn on base in libadwaita's named colors, type scale, shapes and
// motion, with GNOME's symbolic icons.
package adwaita

import (
	"embed"
	"sync"
	"time"

	"github.com/nsgo-dev/nsgo"
	"github.com/nsgo-dev/nsgo/core"

	"github.com/oneo-dev/test-project-07/look"
)

// Look implements look.Look.
type Look struct{}

var _ look.Look = Look{}

var text = look.Text

// Window is how the main window opens: without the system's title bar,
// as libadwaita's windows have none, so each pane draws its own header
// bar, in which NSGo places GNOME's window buttons where the desktop's
// button layout puts them.
func Window() []nsgo.Option {
	return []nsgo.Option{
		nsgo.WindowTitleBar(core.TitleBarHidden, headerBar),
		nsgo.WindowSize(880, 680),
	}
}

//go:embed adwaita.yaml
var themeFile []byte

var theme = sync.OnceValue(func() *core.Theme {
	t, err := core.ParseTheme(themeFile)
	if err != nil {
		panic(err)
	}
	return t
})

// libadwaita's type scale, from GNOME's 11 point interface font in the
// desktop's family, which a text without one of its own takes.
const (
	body     core.Points = 11.0 * 4 / 3
	caption  core.Points = body * 0.82
	subtitle core.Points = body / 1.2
	title4   core.Points = body * 1.18
	title2   core.Points = body * 1.36
	title1   core.Points = body * 1.81
)

// heavy is the weight of libadwaita's title 1 and title 2.
const heavy core.FontWeight = 800

// libadwaita's shapes: a control's corners, a card's and a dialog's, and
// a control's height.
const (
	controlRadius core.Points = 9
	cardRadius    core.Points = 12
	dialogRadius  core.Points = 15
	control       core.Points = 34
	// headerBar is a header bar's height.
	headerBar core.Points = 47
)

// color is the theme's role named name, transparent for one it lacks;
// read it in a StyleFunc.
func color(cx *core.Scope, name string) core.Color {
	return cx.Palette().Colors[name]
}

// habitColor is look.HabitColors' name in GNOME's accent colors, as text
// and symbols on the window draw it, or with fill as a fill; the accent
// for a name it does not know. Read it in a StyleFunc.
func habitColor(cx *core.Scope, name string, fill bool) core.Color {
	role := "habit-" + name
	if fill {
		role += "-bg"
	}
	if c, ok := cx.Palette().Colors[role]; ok {
		return c
	}
	if fill {
		return cx.Palette().Accent
	}
	return color(cx, "accentColor")
}

// textStyle is text size points in weight, in role's color; read it in
// a StyleFunc.
func textStyle(cx *core.Scope, size core.Points, weight core.FontWeight, role string) func() core.Style {
	return func() core.Style {
		st := core.Style{FontSize: size, FontWeight: weight, Color: cx.Palette().Text}
		if role != "text" {
			st.Color = textColor(cx, role)
		}
		return st
	}
}

// textColor is the color of text in role: "dim" is libadwaita's dimmed
// text, the others the theme's roles.
func textColor(cx *core.Scope, role string) core.Color {
	switch role {
	case "text":
		return cx.Palette().Text
	case "dim":
		return cx.Palette().TextMuted
	}
	return color(cx, role)
}

// iconFiles are GNOME's symbolic icons, from the GNOME Design Team's Icon
// Development Kit under CC0 1.0, as Icon Library offers them, with the
// running figure, the dumbbell and the arrows drawn in their style.
//
//go:embed icons/*.svg
var iconFiles embed.FS

var iconCache sync.Map

// svg is the symbolic icon named name.
func svg(name string) *core.SVG {
	if s, ok := iconCache.Load(name); ok {
		return s.(*core.SVG)
	}
	data, err := iconFiles.ReadFile("icons/" + name + ".svg")
	if err != nil {
		panic("adwaita: no icon " + name)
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
	"check": "object-select", "book": "book", "run": "run", "water": "raindrop",
	"sleep": "moon", "code": "code", "music": "music-note", "leaf": "leaf",
	"heart": "heart", "pen": "pencil", "dumbbell": "dumbbell", "coffee": "coffee-mug",
}

// habitIcon is the icon of the habit icon named name, a check for a name
// it does not know.
func habitIcon(name string) *core.SVG {
	if s, ok := habitIcons[name]; ok {
		return svg(s)
	}
	return svg("object-select")
}

// icons are look's icons.
var icons = map[look.Icon]string{
	look.IconToday:      "calendar",
	look.IconFocus:      "stopwatch",
	look.IconStatistics: "graph",
	look.IconSettings:   "cogged-wheel",
	look.IconAdd:        "plus",
}

// iconOf is the icon of i, nil for none.
func iconOf(i look.Icon) *core.SVG {
	if name, ok := icons[i]; ok {
		return svg(name)
	}
	return nil
}

// icon is s drawn at GNOME's symbolic size, 16 points.
func icon(s *core.SVG) core.Node {
	return core.Icon{SVG: s, Style: core.Style{Width: core.Pt(16), Height: core.Pt(16), FlexShrink: core.NoShrink}}
}

// libadwaita's motion: the ease-out quad of a control changing state,
// the ease-out cubic of what comes in and the ease-in of what leaves.
var (
	easeOutQuad  = core.Curve{X1: 0.25, Y1: 0.46, X2: 0.45, Y2: 0.94}
	easeOutCubic = core.Curve{X1: 0.33, Y1: 1, X2: 0.68, Y2: 1}
	easeIn       = core.Curve{X1: 0.42, Y1: 0, X2: 1, Y2: 1}
	// state is how a control's colors change.
	state = core.Transition{Duration: 200 * time.Millisecond, Easing: easeOutQuad}
	// enter is how a dialog or a popover comes in.
	enter = core.Transition{Duration: 300 * time.Millisecond, Easing: easeOutCubic}
	// leave is how one goes.
	leave = core.Transition{Duration: 200 * time.Millisecond, Easing: easeIn}
)

// faint is the opacity an overlay that takes presses fades in from,
// rather than none: it keeps its starting style until the next frame,
// which never comes while a test's clock stands still.
const faint = 0.01

// focusRing is libadwaita's focus ring: half the accent, two points
// wide, offset from the edge by offset.
func focusRing(cx *core.Scope, offset core.Points) *core.Style {
	return &core.Style{OutlineWidth: 2, OutlineOffset: offset, OutlineColor: color(cx, "focus")}
}

// place is where a component is drawn, which decides its form.
type place uint8

const (
	// onPage is straight on the page.
	onPage place = iota
	// inList is a row of a boxed list.
	inList
	// inHeader is a header bar, beside its title.
	inHeader
)

var placeKey = core.NewKey[place]("cadence/adwaita/place", onPage)

// placed draws children where at says, for the components among them to
// take that place's form.
func placed(at place, style core.Style, children []core.Node) core.Node {
	return core.Dynamic(func(cx *core.Scope) core.Node {
		placeKey.Provide(cx, at)
		return core.View{Style: style, Children: children}
	})
}
