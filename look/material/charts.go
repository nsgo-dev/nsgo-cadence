package material

import (
	"math"

	"github.com/nsgo-dev/nsgo/core"

	"github.com/oneo-dev/test-project-07/look"
)

// wavyArc strokes a circle's arc from start to end, in radians, as
// Material 3 Expressive's wavy progress indicator draws its active part.
func wavyArc(d *core.Drawing, x, y, r float32, start, end float64, waves, amplitude float32) {
	steps := max(int((end-start)*float64(r)/2), 2)
	d.BeginPath()
	for i := 0; i <= steps; i++ {
		a := start + (end-start)*float64(i)/float64(steps)
		rr := r + amplitude*float32(math.Sin(a*float64(waves)))
		px, py := x+rr*float32(math.Cos(a)), y+rr*float32(math.Sin(a))
		if i == 0 {
			d.MoveTo(px, py)
		} else {
			d.LineTo(px, py)
		}
	}
	d.Stroke()
}

// Countdown is a large wavy circular progress indicator of the time
// left, as Clock's timer draws one, in Material 3 Expressive's thick
// form: the time left in display type inside it, over the label.
func (Look) Countdown(cx *core.Scope, c look.Countdown) core.Node {
	draw := func(d *core.Drawing, s core.Size) {
		const line, gap = float32(10), 0.12
		dia := float32(min(s.Width, s.Height))
		x, y := float32(s.Width)/2, float32(s.Height)/2
		r := (dia-line)/2 - 4
		d.SetLineWidth(line).SetLineCap(core.CapRound)
		top := -math.Pi / 2
		left := 1 - min(max(c.Progress(), 0), 1)
		if left < 1 {
			from, to := top+left*2*math.Pi+gap, top+2*math.Pi-gap
			if left <= 0 {
				from, to = 0, 2*math.Pi
			}
			if to > from {
				d.BeginPath().Arc(x, y, r, float32(from), float32(to), false).SetStrokeColor(color(cx, "secondaryContainer")).Stroke()
			}
		}
		if left > 0 {
			d.SetStrokeColor(color(cx, "primary"))
			wavyArc(d, x, y, r, top, top+left*2*math.Pi, 14, 3)
		}
	}
	return core.View{TestID: c.TestID, Style: core.Style{AlignItems: core.AlignCenter, Padding: core.Edges{Top: 8, Bottom: 8}}, Children: []core.Node{
		core.View{Style: core.Style{Width: core.Pt(300), Height: core.Pt(300), MaxWidth: core.Pct(100), AspectRatio: 1}, Children: []core.Node{
			core.Canvas{Draw: draw, Style: core.Style{FlexGrow: 1}},
			core.View{Style: core.Style{Position: core.Absolute, Top: core.Pt(0), Right: core.Pt(0), Bottom: core.Pt(0), Left: core.Pt(0),
				AlignItems: core.AlignCenter, JustifyContent: core.JustifyCenter, Gap: 4}, Children: []core.Node{
				core.Text{ContentFunc: c.Text, StyleFunc: func() core.Style {
					return core.Style{FontSize: displayLarge + 7, FontVariant: core.FontTabularNums, Color: color(cx, "onSurface")}
				}},
				core.Text{ContentFunc: func() string { return text(c.Label) }, MaxLines: 1,
					Style:     core.Style{MaxWidth: core.Pct(70), TextAlign: core.TextAlignCenter},
					StyleFunc: textStyle(cx, titleMedium, core.FontWeightMedium, "onSurfaceVariant")},
			}},
		}},
	}}
}

// heatOpacity is how strongly each level fills its day.
var heatOpacity = [5]float32{0, 0.3, 0.55, 0.8, 1}

// HeatMap is a column of rounded squares for each week, the busier days
// in deeper primary.
func (Look) HeatMap(cx *core.Scope, h look.HeatMap) core.Node {
	return item(cx, core.Style{Padding: core.Edges{Top: 16, Bottom: 16, Left: 16, Right: 16}}, core.View{TestID: h.TestID, LabelFunc: h.Label, Children: []core.Node{core.Dynamic(func(cx *core.Scope) core.Node {
		days := h.Days()
		var weeks []core.Node
		for w := 0; w*7 < len(days); w++ {
			var cells []core.Node
			for _, d := range days[w*7 : min(w*7+7, len(days))] {
				cells = append(cells, core.View{Label: d.Label, Style: core.Style{Width: core.Pct(100), AspectRatio: 1, CornerRadius: 4},
					StyleFunc: func() core.Style {
						switch {
						case d.Future:
							return core.Style{}
						case d.Level == 0:
							return core.Style{Background: color(cx, "surfaceContainerHighest")}
						}
						return core.Style{Background: color(cx, "primary").Faded(heatOpacity[min(d.Level, 4)])}
					}})
			}
			weeks = append(weeks, core.View{Style: core.Style{FlexGrow: 1, FlexBasis: core.Pt(0), MaxWidth: core.Pt(20), Gap: 3}, Children: cells})
		}
		return core.View{Style: core.Style{Direction: core.Row, Gap: 3}, Children: weeks}
	})}})
}

// linear is Material 3 Expressive's thick linear progress indicator of
// value: the active part in tint, a gap, then the track in its container
// with a stop dot at its end.
func linear(cx *core.Scope, value float64, tint, track func() core.Color) core.Node {
	const height core.Points = 8
	value = min(max(value, 0), 1)
	var parts []core.Node
	if value > 0 {
		parts = append(parts, core.View{Style: core.Style{Width: core.Pct(float32(100 * value)), Height: core.Pt(height), CornerRadius: height / 2, FlexShrink: core.Shrink(1)},
			StyleFunc: func() core.Style { return core.Style{Background: tint()} }})
	}
	if value < 1 {
		parts = append(parts, core.View{Style: core.Style{FlexGrow: 1, Height: core.Pt(height), CornerRadius: height / 2, MinWidth: core.Pt(height),
			AlignItems: core.AlignEnd, JustifyContent: core.JustifyCenter, Padding: core.Edges{Right: 2}},
			StyleFunc: func() core.Style { return core.Style{Background: track()} },
			Children: []core.Node{core.View{Style: core.Style{Width: core.Pt(4), Height: core.Pt(4), CornerRadius: 2},
				StyleFunc: func() core.Style { return core.Style{Background: tint()} }}}})
	}
	return core.View{Style: core.Style{Direction: core.Row, Gap: 4}, Children: parts}
}

// Chart is bars as Material draws them: for things compared, a thick
// linear progress indicator in each one's color under its name and
// value; over time, rounded columns, today's in the primary color and
// the others in a quieter tone of it, with each one's value above it.
func (Look) Chart(cx *core.Scope, c look.Chart) core.Node {
	pad := core.Style{Padding: core.Edges{Top: 16, Bottom: 16, Left: 16, Right: 16}}
	if c.Kind == look.ChartByCategory {
		return item(cx, pad, core.View{TestID: c.TestID, LabelFunc: c.Label, Children: []core.Node{core.Dynamic(func(cx *core.Scope) core.Node {
			var rows []core.Node
			for _, b := range c.Bars() {
				name := ""
				if b.Mark != nil {
					name = b.Mark.Color
				}
				tint := func() core.Color { return habitColor(cx, name, false) }
				track := func() core.Color { return habitColor(cx, name, true) }
				rows = append(rows, core.View{Label: b.Label + " " + b.Text, Style: core.Style{Gap: 8}, Children: []core.Node{
					core.View{Style: core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 8}, Children: []core.Node{
						core.Text{Content: b.Label, MaxLines: 1, Style: core.Style{FlexGrow: 1, FlexShrink: core.Shrink(1)}, StyleFunc: textStyle(cx, bodyMedium, core.FontWeightNormal, "onSurface")},
						core.Text{Content: b.Text, StyleFunc: func() core.Style {
							return core.Style{FontSize: labelLarge, FontWeight: core.FontWeightMedium, FontVariant: core.FontTabularNums, Color: color(cx, "onSurfaceVariant")}
						}},
					}},
					linear(cx, b.Value, tint, track),
				}})
			}
			return core.View{Style: core.Style{Gap: 16}, Children: rows}
		})}})
	}
	return item(cx, pad, core.View{TestID: c.TestID, LabelFunc: c.Label, Children: []core.Node{core.Dynamic(func(cx *core.Scope) core.Node {
		bars := c.Bars()
		var columns []core.Node
		for i, b := range bars {
			last := i == len(bars)-1
			bar := []core.Node{core.View{Style: core.Style{Width: core.Pct(70), MaxWidth: core.Pt(32), Height: core.Pct(float32(78 * b.Value)), MinHeight: core.Pt(8), CornerRadius: 8},
				StyleFunc: func() core.Style {
					switch {
					case b.Value <= 0:
						return core.Style{Background: color(cx, "surfaceContainerHighest")}
					case last:
						return core.Style{Background: color(cx, "primary")}
					}
					return core.Style{Background: color(cx, "chartMuted")}
				}}}
			// An empty column's value is left to assistive technology.
			if b.Value > 0 {
				bar = append([]core.Node{core.Text{Content: b.Text, MaxLines: 1,
					// Wider than a narrow column, centered over it.
					Style: core.Style{MinWidth: core.Pt(64), FlexShrink: core.NoShrink, TextAlign: core.TextAlignCenter},
					StyleFunc: func() core.Style {
						return core.Style{FontSize: labelSmall, FontWeight: core.FontWeightMedium, FontVariant: core.FontTabularNums, Color: color(cx, "onSurfaceVariant")}
					}}}, bar...)
			}
			columns = append(columns, core.View{Label: b.Label + " " + b.Text, Style: core.Style{FlexGrow: 1, FlexBasis: core.Pt(0), AlignItems: core.AlignCenter, Gap: 8}, Children: []core.Node{
				core.View{Style: core.Style{Height: core.Pt(160), Width: core.Pct(100), AlignItems: core.AlignCenter, JustifyContent: core.JustifyEnd, Gap: 4}, Children: bar},
				core.Text{Content: b.Label, MaxLines: 1, StyleFunc: func() core.Style {
					st := core.Style{FontSize: labelMedium, FontWeight: core.FontWeightMedium, Color: color(cx, "onSurfaceVariant")}
					if last {
						st.Color = color(cx, "primary")
					}
					return st
				}},
			}})
		}
		return core.View{Style: core.Style{Direction: core.Row}, Children: columns}
	})}})
}
