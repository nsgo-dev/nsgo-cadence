package look

import "github.com/nsgo-dev/nsgo/core"

// Icon names what a symbol stands for; each look picks its platform's
// symbol for it.
type Icon int

const (
	IconNone Icon = iota
	IconToday
	IconFocus
	IconStatistics
	IconSettings
	// IconAdd adds something new.
	IconAdd
)

// Destination is one of the app's top-level sections.
type Destination struct {
	// ID is stable across languages, for tests and saved state.
	ID      string
	Title   func() string
	Icon    Icon
	Content func(cx *core.Scope) core.Node
}

// Shell is the app's navigation between its top-level sections. The look
// arranges them as its platform does and keeps which one shows.
type Shell struct {
	// Title names the app where the look shows its name.
	Title func() string
	// Label names the destinations as a whole for assistive technology.
	Label        func() string
	Destinations []Destination
	// Above shows over every destination, such as a Sheet.
	Above []core.Node
}

// Render implements core.Node.
func (s Shell) Render(cx *core.Scope) core.Node { return use(cx).Shell(cx, s) }
