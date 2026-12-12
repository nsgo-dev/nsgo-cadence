// Package fluent draws Cadence in Fluent 2 on Windows, as Windows 11's own
// apps and WinUI 3 draw it: Mica behind the window, a navigation pane on
// the left, and the rest drawn on base in Windows' theme resources, the
// Segoe UI Variable type ramp, its control shapes and motion, with Fluent
// System Icons.
package fluent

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

// Window is how the main window opens: on Mica, which only a window
// started with it shows on Windows, with the title bar the shell draws
// in Windows 11's height, at a size that shows the expanded pane.
func Window() []nsgo.Option {
	return []nsgo.Option{
		nsgo.WindowMaterial(core.WindowMaterialMica),
		nsgo.WindowTitleBar(core.TitleBarHidden, titleBar),
		nsgo.WindowSize(1120, 760),
	}
}

//go:embed fluent.yaml
var themeFile []byte

var theme = sync.OnceValue(func() *core.Theme {
	t, err := core.ParseTheme(themeFile)
	if err != nil {
		panic(err)
	}
	return t
})

// The fonts of Windows 11: Segoe UI Variable's text cut, and its display
// cut from the subtitle up, Segoe UI before Windows 11.
const (
	textFont    = "Segoe UI Variable Text, Segoe UI"
	displayFont = "Segoe UI Variable Display, Segoe UI"
)

// Windows 11's type ramp.
const (
	caption    core.Points = 12
	body       core.Points = 14
	bodyLarge  core.Points = 18
	subtitle   core.Points = 20
	title      core.Points = 28
	titleLarge core.Points = 40
	display    core.Points = 68
)

// WinUI's shapes: a control's corners, and an overlay's, such as a
// dialog's or a flyout's.
const (
	controlRadius core.Points = 4
	overlayRadius core.Points = 8
	// control is a button's or a text box's height.
	control core.Points = 32
)

// color is the theme's role named name, transparent for one it lacks;
// read it in a StyleFunc.
func color(cx *core.Scope, name string) core.Color {
	return cx.Palette().Colors[name]
}

// habitColor is look.HabitColors' name in Fluent 2's colors, the accent
// for a name it does not know; read it in a StyleFunc.
func habitColor(cx *core.Scope, name string) core.Color {
	if c, ok := cx.Palette().Colors["habit-"+name]; ok {
		return c
	}
	return cx.Palette().Accent
}

// textStyle is text size points in weight, in role's color, in the cut
// of Segoe UI Variable for its size.
func textStyle(cx *core.Scope, size core.Points, weight core.FontWeight, role string) func() core.Style {
	return func() core.Style {
		return core.Style{FontSize: size, FontWeight: weight, FontFamily: fontFor(size), Color: color(cx, role)}
	}
}

// fontFor is the cut of Segoe UI Variable Windows sets size in.
func fontFor(size core.Points) string {
	if size >= subtitle {
		return displayFont
	}
	return textFont
}

// iconFiles are Fluent System Icons, regular and filled, 20 points, from
// Microsoft's fluentui-system-icons under the MIT License.
//
//go:embed icons/*.svg
var iconFiles embed.FS

var iconCache sync.Map

// svg is the Fluent System Icon named name.
func svg(name string) *core.SVG {
	if s, ok := iconCache.Load(name); ok {
		return s.(*core.SVG)
	}
	data, err := iconFiles.ReadFile("icons/" + name + ".svg")
	if err != nil {
		panic("fluent: no icon " + name)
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
	"check": "checkmark", "book": "book", "run": "run", "water": "drop",
	"sleep": "weather_moon", "code": "code", "music": "music_note_2", "leaf": "leaf_one",
	"heart": "heart", "pen": "pen", "dumbbell": "dumbbell", "coffee": "drink_coffee",
}

// habitIcon is the icon of the habit icon named name, a checkmark for a
// name it does not know.
func habitIcon(name string) *core.SVG {
	if s, ok := habitIcons[name]; ok {
		return svg(s)
	}
	return svg("checkmark")
}

// icons are look's icons; a navigation item's selected one is filled.
var icons = map[look.Icon]string{
	look.IconToday:      "calendar_checkmark",
	look.IconFocus:      "timer",
	look.IconStatistics: "data_bar_vertical",
	look.IconSettings:   "settings",
	look.IconAdd:        "add",
}

// iconOf is the icon of i, filled with filled where it has a filled
// form, nil for none.
func iconOf(i look.Icon, filled bool) *core.SVG {
	name, ok := icons[i]
	if !ok {
		return nil
	}
	if filled && i != look.IconAdd {
		name += "_filled"
	}
	return svg(name)
}

// icon is s drawn size points wide.
func icon(s *core.SVG, size core.Points) core.Node {
	return core.Icon{SVG: s, Style: core.Style{Width: core.Pt(size), Height: core.Pt(size), FlexShrink: core.NoShrink}}
}

//go:embed icon.png
var appIcon []byte

// Fluent 2's motion: a control's quick fade between its states, the
// decelerating curve of what enters and the accelerating one of what
// leaves, and the point-to-point curve of what moves within the window.
var (
	fast         = core.Transition{Duration: 83 * time.Millisecond, Easing: core.Curve{X1: 0, Y1: 0, X2: 0, Y2: 1}}
	decelerate   = core.Curve{X1: 0, Y1: 0, X2: 0, Y2: 1}
	accelerate   = core.Curve{X1: 1, Y1: 0, X2: 1, Y2: 1}
	pointToPoint = core.Curve{X1: 0.55, Y1: 0.55, X2: 0, Y2: 1}
	// enter is how a page, a dialog or a flyout comes in.
	enter = core.Transition{Duration: 250 * time.Millisecond, Easing: decelerate}
	// leave is how one goes.
	leave = core.Transition{Duration: 167 * time.Millisecond, Easing: accelerate}
	// move is how a selection indicator or a switch's knob travels.
	move = core.Transition{Duration: 250 * time.Millisecond, Easing: pointToPoint}
)

// faint is the opacity an overlay that takes presses fades in from,
// rather than none: it keeps its starting style until the next frame,
// which never comes while a test's clock stands still, and Windows
// neither hits nor focuses a view with no opacity.
const faint = 0.01

// place is where a component is drawn, which decides its form.
type place uint8

const (
	// onPage is straight on the page.
	onPage place = iota
	// inCard is a section's settings card.
	inCard
	// inHeader is a page's header, beside its title.
	inHeader
	// inForm is a dialog's form.
	inForm
)

var placeKey = core.NewKey[place]("cadence/fluent/place", onPage)

// placed draws children where at says, for the components among them to
// take that place's form.
func placed(at place, style core.Style, children []core.Node) core.Node {
	return core.Dynamic(func(cx *core.Scope) core.Node {
		placeKey.Provide(cx, at)
		return core.View{Style: style, Children: children}
	})
}

// cardStyle colors a settings card, as Windows 11's Settings draws
// each setting: a raised fill inside a hairline.
func cardStyle(cx *core.Scope) core.Style {
	return core.Style{Background: color(cx, "card"), BorderColor: color(cx, "cardStroke")}
}

// cardShape is a settings card's shape and padding.
var cardShape = core.Style{MinHeight: core.Pt(68), Direction: core.Row, AlignItems: core.AlignCenter, Gap: 16,
	Padding: core.Edges{Top: 12, Bottom: 12, Left: 16, Right: 16}, BorderWidth: 1, CornerRadius: controlRadius}

// headed is a card's title over its description, which shows only when
// it says something.
func headed(cx *core.Scope, title, description func() string, done func() bool) core.Node {
	return core.View{Style: core.Style{FlexGrow: 1, FlexShrink: core.Shrink(1), Gap: 2}, Children: []core.Node{
		core.Text{ContentFunc: func() string { return text(title) }, StyleFunc: func() core.Style {
			st := core.Style{FontSize: body, FontFamily: textFont, Color: cx.Palette().Text, Transition: fast}
			if done != nil && done() {
				st.Color, st.TextDecoration = color(cx, "textTertiary"), core.TextDecorationLineThrough
			}
			return st
		}},
		core.Show{When: func() bool { return text(description) != "" }, Then: func(cx *core.Scope) core.Node {
			return core.Text{ContentFunc: description, StyleFunc: textStyle(cx, caption, core.FontWeightNormal, "textMuted")}
		}},
	}}
}

// header is a control's header above it in a form, in body type.
func header(cx *core.Scope, label func() string) core.Node {
	return core.Text{ContentFunc: func() string { return text(label) }, StyleFunc: textStyle(cx, body, core.FontWeightNormal, "text")}
}

// labelled is control as its place shows it: at the end of a settings
// card titled label, or under label as its header elsewhere.
func labelled(cx *core.Scope, label, description func() string, control core.Node) core.Node {
	if placeKey.Use(cx) == inCard {
		return core.View{Style: cardShape, StyleFunc: func() core.Style { return cardStyle(cx) },
			Children: []core.Node{headed(cx, label, description, nil), control}}
	}
	return core.View{Style: core.Style{Gap: 8, AlignItems: core.AlignStart}, Children: []core.Node{header(cx, label), control}}
}
