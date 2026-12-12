package look

import "github.com/nsgo-dev/nsgo/core"

// Field is a line of text the user types.
type Field struct {
	Label       func() string
	Placeholder func() string
	Value       func() string
	OnChange    func(string)
	TestID      string
}

// Render implements core.Node.
func (f Field) Render(cx *core.Scope) core.Node { return use(cx).Field(cx, f) }

// Option is one choice of a Choice or a Select, whose test ID is the
// component's TestID, a dash and its ID.
type Option struct {
	ID   string
	Text func() string
}

// Choice picks one of a few options that all show at once.
type Choice struct {
	Label    func() string
	Options  []Option
	Selected func() string
	OnSelect func(id string)
	TestID   string
}

// Render implements core.Node.
func (c Choice) Render(cx *core.Scope) core.Node { return use(cx).Choice(cx, c) }

// Select picks one of options that may be many or change, shown on demand.
type Select struct {
	Label    func() string
	Options  func() []Option
	Selected func() string
	OnSelect func(id string)
	TestID   string
}

// Render implements core.Node.
func (s Select) Render(cx *core.Scope) core.Node { return use(cx).Select(cx, s) }

// MarkKind is which half of a Mark a MarkChoice picks.
type MarkKind int

const (
	// MarkIcons picks one of HabitIcons, drawn in the mark's color.
	MarkIcons MarkKind = iota
	// MarkColors picks one of HabitColors.
	MarkColors
)

// MarkChoice picks a habit's symbol or color, showing every one. Each
// option's test ID is TestID, a dash and its name.
type MarkChoice struct {
	Label    func() string
	Kind     MarkKind
	Value    func() Mark
	OnSelect func(name string)
	TestID   string
}

// Render implements core.Node.
func (m MarkChoice) Render(cx *core.Scope) core.Node { return use(cx).MarkChoice(cx, m) }

// Stepper sets a whole number from Min to Max a step at a time. Text says
// the value in words, where the look shows it. Its buttons' test IDs are
// TestID and -minus or -plus.
type Stepper struct {
	Label    func() string
	Text     func() string
	Value    func() int
	Min, Max int
	OnChange func(int)
	TestID   string
}

// Render implements core.Node.
func (s Stepper) Render(cx *core.Scope) core.Node { return use(cx).Stepper(cx, s) }

// Toggle turns a setting on or off.
type Toggle struct {
	Title    func() string
	On       func() bool
	OnChange func(bool)
	TestID   string
}

// Render implements core.Node.
func (t Toggle) Render(cx *core.Scope) core.Node { return use(cx).Toggle(cx, t) }

// TimeField picks a time of day.
type TimeField struct {
	Label    func() string
	Value    func() (hour, minute int)
	OnChange func(hour, minute int)
	TestID   string
}

// Render implements core.Node.
func (t TimeField) Render(cx *core.Scope) core.Node { return use(cx).TimeField(cx, t) }
