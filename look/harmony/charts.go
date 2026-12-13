package harmony

import (
	"math"

	"github.com/nsgo-dev/nsgo/core"

	"github.com/oneo-dev/test-project-07/look"
)

// Countdown is a ring of the time left, as HarmonyOS's Clock draws its
// timer: the time left in the brand color on a quiet track, the time in
// large digits inside it, over the label.
func (Look) Countdown(cx *core.Scope, c look.Countdown) core.Node {
	draw := func(d *core.Drawing, s core.Size) {
		const line = float32(6)
		x, y := float32(s.Width)/2, float32(s.Height)/2
		r := (float32(min(s.Width, s.Height)) - line) / 2
		d.SetLineWidth(line).SetLineCap(core.CapRound)
		d.BeginPath().Arc(x, y, r, 0, 2*math.Pi, false).SetStrokeColor(color(cx, "compBackgroundTertiary")).Stroke()
		if left := 1 - min(max(c.Progress(), 0), 1); left > 0 {
			top := float32(-math.Pi / 2)
			d.BeginPath().Arc(x, y, r, top, top+float32(left)*2*math.Pi, false).SetStrokeColor(color(cx, "brand")).Stroke()
		}
	}
	return core.View{TestID: c.TestID, Style: core.Style{AlignItems: core.AlignCenter, Padding: core.Edges{Top: 8, Bottom: 8}}, Children: []core.Node{
		core.View{Style: core.Style{Width: core.Pt(280), Height: core.Pt(280), MaxWidth: core.Pct(100), AspectRatio: 1}, Children: []core.Node{
			core.Canvas{Draw: draw, Style: core.Style{FlexGrow: 1}},
			core.View{Style: core.Style{Position: core.Absolute, Top: core.Pt(0), Right: core.Pt(0), Bottom: core.Pt(0), Left: core.Pt(0),
				AlignItems: core.AlignCenter, JustifyContent: core.JustifyCenter, Gap: 4}, Children: []core.Node{
				core.Text{ContentFunc: c.Text, StyleFunc: func() core.Style {
					return core.Style{FontSize: display, FontWeight: core.FontWeightMedium, FontVariant: core.FontTabularNums, Color: color(cx, "fontPrimary")}
				}},
				core.Text{ContentFunc: func() string { return text(c.Label) }, MaxLines: 1,
					Style:     core.Style{MaxWidth: core.Pct(70), TextAlign: core.TextAlignCenter},
					StyleFunc: textStyle(cx, bodyM, core.FontWeightNormal, "fontSecondary")},
			}},
		}},
	}}
}

// heatOpacity is how strongly each level fills its day.
var heatOpacity = [5]float32{0, 0.3, 0.55, 0.8, 1}

// HeatMap is a column of rounded squares for each week, the busier days
// in a deeper brand color.
func (Look) HeatMap(cx *core.Scope, h look.HeatMap) core.Node {
	return item(cx, core.Style{Padding: core.Edges{Top: 12, Bottom: 12, Left: itemPad, Right: itemPad}}, itemPad,
		core.View{TestID: h.TestID, LabelFunc: h.Label, Children: []core.Node{core.Dynamic(func(cx *core.Scope) core.Node {
			days := h.Days()
			var weeks []core.Node
			for w := 0; w*7 < len(days); w++ {
				var cells []core.Node
				for _, d := range days[w*7 : min(w*7+7, len(days))] {
					cells = append(cells, core.View{Label: d.Label, Style: core.Style{Width: core.Pct(100), AspectRatio: 1, CornerRadius: 3},
						StyleFunc: func() core.Style {
							switch {
							case d.Future:
								return core.Style{}
							case d.Level == 0:
								return core.Style{Background: color(cx, "compBackgroundTertiary")}
							}
							return core.Style{Background: color(cx, "brand").Faded(heatOpacity[min(d.Level, 4)])}
						}})
				}
				weeks = append(weeks, core.View{Style: core.Style{FlexGrow: 1, FlexBasis: core.Pt(0), MaxWidth: core.Pt(20), Gap: 3}, Children: cells})
			}
			return core.View{Style: core.Style{Direction: core.Row, Gap: 3}, Children: weeks}
		})}})
}

// linear is HarmonyOS's linear progress of value: a thin capsule in tint
// on a track of it.
func linear(cx *core.Scope, value float64, tint func() core.Color) core.Node {
	const height core.Points = 4
	value = min(max(value, 0), 1)
	return core.View{Style: core.Style{Height: core.Pt(height), CornerRadius: height / 2, Overflow: core.Hidden},
		StyleFunc: func() core.Style { return core.Style{Background: tint().Faded(0.15)} },
		Children: []core.Node{core.View{Style: core.Style{Width: core.Pct(float32(100 * value)), Height: core.Pct(100), CornerRadius: height / 2},
			StyleFunc: func() core.Style { return core.Style{Background: tint()} }}}}
}

// Chart is bars as HarmonyOS's Health draws them: for things compared, a
// linear progress in each one's color under its name and value; over
// time, rounded columns, the latest in the brand color and the others in
// a lighter tint of it, each one's value above it.
func (Look) Chart(cx *core.Scope, c look.Chart) core.Node {
	pad := core.Style{Padding: core.Edges{Top: 12, Bottom: 12, Left: itemPad, Right: itemPad}}
	if c.Kind == look.ChartByCategory {
		return item(cx, pad, itemPad, core.View{TestID: c.TestID, LabelFunc: c.Label, Children: []core.Node{core.Dynamic(func(cx *core.Scope) core.Node {
			var rows []core.Node
			for _, b := range c.Bars() {
				name := ""
				if b.Mark != nil {
					name = b.Mark.Color
				}
				rows = append(rows, core.View{Label: b.Label + " " + b.Text, Style: core.Style{Gap: 8}, Children: []core.Node{
					core.View{Style: core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 8}, Children: []core.Node{
						core.Text{Content: b.Label, MaxLines: 1, Style: core.Style{FlexGrow: 1, FlexShrink: core.Shrink(1)}, StyleFunc: textStyle(cx, bodyM, core.FontWeightMedium, "fontPrimary")},
						core.Text{Content: b.Text, StyleFunc: func() core.Style {
							return core.Style{FontSize: bodyM, FontVariant: core.FontTabularNums, Color: color(cx, "fontSecondary")}
						}},
					}},
					linear(cx, b.Value, func() core.Color { return habitColor(cx, name) }),
				}})
			}
			return core.View{Style: core.Style{Gap: 16}, Children: rows}
		})}})
	}
	return item(cx, pad, itemPad, core.View{TestID: c.TestID, LabelFunc: c.Label, Children: []core.Node{core.Dynamic(func(cx *core.Scope) core.Node {
		bars := c.Bars()
		var columns []core.Node
		for i, b := range bars {
			last := i == len(bars)-1
			bar := []core.Node{core.View{Style: core.Style{Width: core.Pct(60), MaxWidth: core.Pt(24), Height: core.Pct(float32(78 * b.Value)), MinHeight: core.Pt(4), CornerRadius: 4},
				StyleFunc: func() core.Style {
					switch {
					case b.Value <= 0:
						return core.Style{Background: color(cx, "compBackgroundTertiary")}
					case last:
						return core.Style{Background: color(cx, "brand")}
					}
					return core.Style{Background: color(cx, "brand").Faded(0.35)}
				}}}
			// An empty column's value is left to assistive technology.
			if b.Value > 0 {
				bar = append([]core.Node{core.Text{Content: b.Text, MaxLines: 1,
					// Wider than a narrow column, centered over it.
					Style: core.Style{MinWidth: core.Pt(64), FlexShrink: core.NoShrink, TextAlign: core.TextAlignCenter},
					StyleFunc: func() core.Style {
						return core.Style{FontSize: caption, FontVariant: core.FontTabularNums, Color: color(cx, "fontSecondary")}
					}}}, bar...)
			}
			columns = append(columns, core.View{Label: b.Label + " " + b.Text, Style: core.Style{FlexGrow: 1, FlexBasis: core.Pt(0), AlignItems: core.AlignCenter, Gap: 8}, Children: []core.Node{
				core.View{Style: core.Style{Height: core.Pt(160), Width: core.Pct(100), AlignItems: core.AlignCenter, JustifyContent: core.JustifyEnd, Gap: 4}, Children: bar},
				core.Text{Content: b.Label, MaxLines: 1, StyleFunc: func() core.Style {
					st := core.Style{FontSize: bodyS, Color: color(cx, "fontSecondary")}
					if last {
						st.Color, st.FontWeight = color(cx, "brand"), core.FontWeightMedium
					}
					return st
				}},
			}})
		}
		return core.View{Style: core.Style{Direction: core.Row}, Children: columns}
	})}})
}
