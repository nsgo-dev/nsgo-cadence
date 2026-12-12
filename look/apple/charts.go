package apple

import (
	"math"

	"github.com/nsgo-dev/nsgo/core"

	"github.com/oneo-dev/test-project-07/look"
)

// Countdown is the Clock app's timer: the time left in large, light,
// tabular figures inside a ring of the time left, which empties as the
// time passes, the label below the figures.
func (Look) Countdown(cx *core.Scope, c look.Countdown) core.Node {
	m := sizes(cx)
	size, figures, line := core.Points(300), core.Points(72), float32(10)
	switch {
	case m.mac:
		size, figures, line = 240, 56, 8
	case m.watch:
		size, figures, line = 150, 34, 8
	}
	draw := func(d *core.Drawing, s core.Size) {
		dia := float32(min(s.Width, s.Height))
		x, y, r := float32(s.Width)/2, float32(s.Height)/2, (dia-line)/2
		d.SetLineWidth(line).SetLineCap(core.CapRound)
		d.BeginPath().Arc(x, y, r, 0, 2*math.Pi, false).SetStrokeColor(color(cx, "fill")).Stroke()
		left := 1 - float32(min(max(c.Progress(), 0), 1))
		if left <= 0 {
			return
		}
		start := float32(-math.Pi / 2)
		d.BeginPath().Arc(x, y, r, start, start+left*2*math.Pi, false).SetStrokeColor(color(cx, "timer")).Stroke()
	}
	return core.View{TestID: c.TestID, Style: core.Style{AlignItems: core.AlignCenter, Padding: core.Edges{Top: 8, Bottom: 8}}, Children: []core.Node{
		core.View{Style: core.Style{Width: core.Pt(size), Height: core.Pt(size), MaxWidth: core.Pct(100), AspectRatio: 1}, Children: []core.Node{
			core.Canvas{Draw: draw, Style: core.Style{FlexGrow: 1}},
			core.View{Style: core.Style{Position: core.Absolute, Top: core.Pt(0), Right: core.Pt(0), Bottom: core.Pt(0), Left: core.Pt(0),
				AlignItems: core.AlignCenter, JustifyContent: core.JustifyCenter, Gap: 4}, Children: []core.Node{
				core.Text{ContentFunc: c.Text, StyleFunc: func() core.Style {
					return core.Style{FontSize: figures, FontWeight: core.FontWeightLight, FontVariant: core.FontTabularNums, Color: cx.Palette().Text}
				}},
				core.Text{ContentFunc: func() string { return text(c.Label) }, MaxLines: 1,
					Style:     core.Style{MaxWidth: core.Pct(70), TextAlign: core.TextAlignCenter},
					StyleFunc: textStyle(cx, m.body, core.FontWeightNormal, true)},
			}},
		}},
	}}
}

// heatOpacity is how strongly each level fills its day.
var heatOpacity = [5]float32{0, 0.35, 0.6, 0.8, 1}

// HeatMap is a column of rounded squares for each week, the busier days
// in deeper green, as Fitness draws a streak's days.
func (Look) HeatMap(cx *core.Scope, h look.HeatMap) core.Node {
	gap := core.Points(3)
	if sizes(cx).watch {
		gap = 2
	}
	return cell(cx, core.Style{}, core.View{TestID: h.TestID, LabelFunc: h.Label, Children: []core.Node{core.Dynamic(func(cx *core.Scope) core.Node {
		days := h.Days()
		var weeks []core.Node
		for w := 0; w*7 < len(days); w++ {
			var cells []core.Node
			for _, d := range days[w*7 : min(w*7+7, len(days))] {
				cells = append(cells, core.View{Label: d.Label, Style: core.Style{Width: core.Pct(100), AspectRatio: 1, CornerRadius: 2, BorderCurve: core.BorderCurveContinuous},
					StyleFunc: func() core.Style {
						switch {
						case d.Future:
							return core.Style{}
						case d.Level == 0:
							return core.Style{Background: color(cx, "fill")}
						}
						return core.Style{Background: color(cx, "heat").Faded(heatOpacity[min(d.Level, 4)])}
					}})
			}
			weeks = append(weeks, core.View{Style: core.Style{FlexGrow: 1, FlexBasis: core.Pt(0), MaxWidth: core.Pt(18), Gap: gap}, Children: cells})
		}
		return core.View{Style: core.Style{Direction: core.Row, Gap: gap}, Children: weeks}
	})}})
}

// Chart is a chart as Swift Charts draws one: rounded columns in the
// accent over a baseline for a period each, with each column's value
// above it, or, for things compared, a capsule bar in each one's color
// under its name and value, as Screen Time draws them. A watch, too
// narrow for columns with their values, lays the periods' bars down.
func (Look) Chart(cx *core.Scope, c look.Chart) core.Node {
	m := sizes(cx)
	if m.watch && c.Kind == look.ChartOverTime {
		return cell(cx, core.Style{}, core.View{TestID: c.TestID, LabelFunc: c.Label, Children: []core.Node{core.Dynamic(func(cx *core.Scope) core.Node {
			var rows []core.Node
			for _, b := range c.Bars() {
				rows = append(rows, core.View{Label: b.Label + " " + b.Text, Style: core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 6}, Children: []core.Node{
					core.Text{Content: b.Label, MaxLines: 1, Style: core.Style{Width: core.Pt(30), FlexShrink: core.NoShrink}, StyleFunc: textStyle(cx, m.caption, core.FontWeightNormal, true)},
					core.View{Style: core.Style{FlexGrow: 1, Height: core.Pt(6), CornerRadius: 3, Overflow: core.Hidden},
						StyleFunc: func() core.Style { return core.Style{Background: color(cx, "fill")} },
						Children: []core.Node{core.View{Style: core.Style{Height: core.Pt(6), CornerRadius: 3, Width: core.Pct(float32(100 * b.Value))},
							StyleFunc: func() core.Style { return core.Style{Background: cx.Palette().Accent} }}}},
					core.Text{Content: b.Text, MaxLines: 1, Style: core.Style{Width: core.Pt(48), FlexShrink: core.NoShrink, TextAlign: core.TextAlignEnd},
						StyleFunc: func() core.Style {
							return core.Style{FontSize: m.caption, FontVariant: core.FontTabularNums, Color: cx.Palette().TextMuted}
						}},
				}})
			}
			return core.View{Style: core.Style{Gap: 8, Padding: core.Edges{Top: 2, Bottom: 2}}, Children: rows}
		})}})
	}
	if c.Kind == look.ChartByCategory {
		return cell(cx, core.Style{}, core.View{TestID: c.TestID, LabelFunc: c.Label, Children: []core.Node{core.Dynamic(func(cx *core.Scope) core.Node {
			var rows []core.Node
			for _, b := range c.Bars() {
				tint := func() core.Color {
					if b.Mark == nil {
						return cx.Palette().Accent
					}
					return habitColor(cx, b.Mark.Color)
				}
				rows = append(rows, core.View{Label: b.Label + " " + b.Text, Style: core.Style{Gap: 6}, Children: []core.Node{
					core.View{Style: core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 8}, Children: []core.Node{
						core.Text{Content: b.Label, MaxLines: 1, Style: core.Style{FlexGrow: 1, FlexShrink: core.Shrink(1)}, StyleFunc: textStyle(cx, m.small, core.FontWeightNormal, false)},
						core.Text{Content: b.Text, StyleFunc: func() core.Style {
							return core.Style{FontSize: m.small, FontWeight: core.FontWeightSemibold, FontVariant: core.FontTabularNums, Color: tint()}
						}},
					}},
					core.View{Style: core.Style{Height: core.Pt(8), CornerRadius: 4, Overflow: core.Hidden},
						StyleFunc: func() core.Style { return core.Style{Background: color(cx, "fill")} },
						Children: []core.Node{core.View{Style: core.Style{Height: core.Pt(8), CornerRadius: 4, Width: core.Pct(float32(100 * b.Value))},
							StyleFunc: func() core.Style { return core.Style{Background: tint()} }}}},
				}})
			}
			return core.View{Style: core.Style{Gap: 14, Padding: core.Edges{Top: 4, Bottom: 4}}, Children: rows}
		})}})
	}
	plot := core.Points(160)
	if m.mac {
		plot = 140
	}
	return cell(cx, core.Style{}, core.View{TestID: c.TestID, LabelFunc: c.Label, Children: []core.Node{core.Dynamic(func(cx *core.Scope) core.Node {
		var columns []core.Node
		for _, b := range c.Bars() {
			bar := []core.Node{core.View{Style: core.Style{Width: core.Pct(64), MaxWidth: core.Pt(28), Height: core.Pct(float32(78 * b.Value)), MinHeight: core.Pt(3),
				CornerRadii: core.Corners{TopLeft: 5, TopRight: 5}, BorderCurve: core.BorderCurveContinuous},
				StyleFunc: func() core.Style {
					if b.Value <= 0 {
						return core.Style{Background: color(cx, "fill")}
					}
					return core.Style{Background: cx.Palette().Accent}
				}}}
			// An empty column's value is left to assistive technology.
			if b.Value > 0 {
				bar = append([]core.Node{core.Text{Content: b.Text, MaxLines: 1,
					// Wider than a narrow column, centered over it.
					Style: core.Style{MinWidth: core.Pt(64), FlexShrink: core.NoShrink, TextAlign: core.TextAlignCenter},
					StyleFunc: func() core.Style {
						return core.Style{FontSize: m.caption, FontVariant: core.FontTabularNums, Color: cx.Palette().TextMuted}
					}}}, bar...)
			}
			columns = append(columns, core.View{Label: b.Label + " " + b.Text, Style: core.Style{FlexGrow: 1, FlexBasis: core.Pt(0), AlignItems: core.AlignCenter, Gap: 6}, Children: []core.Node{
				core.View{Style: core.Style{Height: core.Pt(plot), Width: core.Pct(100), AlignItems: core.AlignCenter, JustifyContent: core.JustifyEnd, Gap: 4},
					StyleFunc: func() core.Style {
						return core.Style{Borders: core.Edges{Bottom: 0.5}, BorderColor: color(cx, "separator")}
					},
					Children: bar},
				core.Text{Content: b.Label, MaxLines: 1, StyleFunc: func() core.Style {
					return core.Style{FontSize: m.caption, Color: cx.Palette().TextMuted}
				}},
			}})
		}
		return core.View{Style: core.Style{Direction: core.Row, Padding: core.Edges{Top: 4}}, Children: columns}
	})}})
}
