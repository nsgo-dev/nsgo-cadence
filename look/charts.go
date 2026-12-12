package look

import "github.com/nsgo-dev/nsgo/core"

// Countdown is a running timer: the time left as Text, how much of it has
// passed as Progress from 0 to 1, and what it is for as Label.
type Countdown struct {
	Text     func() string
	Progress func() float64
	Label    func() string
	TestID   string
}

// Render implements core.Node.
func (c Countdown) Render(cx *core.Scope) core.Node { return use(cx).Countdown(cx, c) }

// HeatDay is one day of a HeatMap: Level from 0, nothing, to 4, the most,
// and Label what it says to assistive technology. Future days have not
// come yet.
type HeatDay struct {
	Level  int
	Label  string
	Future bool
}

// HeatMap shows a level for each day, Days starting on the first day of
// a week and running a week at a time.
type HeatMap struct {
	Label  func() string
	Days   func() []HeatDay
	TestID string
}

// Render implements core.Node.
func (h HeatMap) Render(cx *core.Scope) core.Node { return use(cx).HeatMap(cx, h) }

// ChartKind is what a chart's bars stand for.
type ChartKind int

const (
	// ChartOverTime has a bar for each period, oldest first.
	ChartOverTime ChartKind = iota
	// ChartByCategory has a bar for each thing compared, such as a habit.
	ChartByCategory
)

// Bar is one value of a Chart: Value from 0 to 1 of the chart's scale,
// Text saying it, and Label naming what it is for.
type Bar struct {
	Label string
	Text  string
	Value float64
	Mark  *Mark
}

// Chart compares values as bars.
type Chart struct {
	Label  func() string
	Kind   ChartKind
	Bars   func() []Bar
	TestID string
}

// Render implements core.Node.
func (c Chart) Render(cx *core.Scope) core.Node { return use(cx).Chart(cx, c) }
