package fluent

import (
	"math"

	"github.com/nsgo-dev/nsgo/core"

	"github.com/oneo-dev/test-project-07/look"
)

// panel is content on a settings card of its own, padded all round, or
// as it is elsewhere.
func panel(cx *core.Scope, child core.Node) core.Node {
	if placeKey.Use(cx) != inCard {
		return child
	}
	return core.View{Style: core.Style{BorderWidth: 1, CornerRadius: controlRadius, Padding: core.All(16)},
		StyleFunc: func() core.Style { return cardStyle(cx) }, Children: []core.Node{child}}
}

// Countdown is a large determinate progress ring of the time left, as
// Clock's timers draw one: the accent arc on its track, the time left in
// display type inside it, over the label.
func (Look) Countdown(cx *core.Scope, c look.Countdown) core.Node {
	draw := func(d *core.Drawing, s core.Size) {
		const line = float32(6)
		x, y := float32(s.Width)/2, float32(s.Height)/2
		r := (float32(min(s.Width, s.Height)) - line) / 2
		d.SetLineWidth(line).SetLineCap(core.CapRound)
		d.BeginPath().Arc(x, y, r, 0, 2*math.Pi, false).SetStrokeColor(color(cx, "controlAltFillQuarternary")).Stroke()
		left := 1 - min(max(c.Progress(), 0), 1)
		if left > 0 {
			top := float32(-math.Pi / 2)
			d.BeginPath().Arc(x, y, r, top, top+float32(left)*2*math.Pi, false).SetStrokeColor(cx.Palette().Accent).Stroke()
		}
	}
	return core.View{TestID: c.TestID, Style: core.Style{AlignItems: core.AlignCenter, Padding: core.Edges{Top: 4, Bottom: 4}}, Children: []core.Node{
		core.View{Style: core.Style{Width: core.Pt(288), Height: core.Pt(288), MaxWidth: core.Pct(100), AspectRatio: 1}, Children: []core.Node{
			core.Canvas{Draw: draw, Style: core.Style{FlexGrow: 1}},
			core.View{Style: core.Style{Position: core.Absolute, Top: core.Pt(0), Right: core.Pt(0), Bottom: core.Pt(0), Left: core.Pt(0),
				AlignItems: core.AlignCenter, JustifyContent: core.JustifyCenter, Gap: 2}, Children: []core.Node{
				core.Text{ContentFunc: c.Text, StyleFunc: func() core.Style {
					return core.Style{FontSize: display - 8, FontWeight: core.FontWeightSemibold, FontFamily: displayFont, FontVariant: core.FontTabularNums, Color: cx.Palette().Text}
				}},
				core.Text{ContentFunc: func() string { return text(c.Label) }, MaxLines: 1,
					Style:     core.Style{MaxWidth: core.Pct(70), TextAlign: core.TextAlignCenter},
					StyleFunc: textStyle(cx, bodyLarge, core.FontWeightNormal, "textMuted")},
			}},
		}},
	}}
}

// heatOpacity is how strongly each level fills its day with the accent.
var heatOpacity = [5]float32{0, 0.3, 0.55, 0.8, 1}

// HeatMap is a column of squares for each week, the busier days in a
// stronger accent, on a card.
func (Look) HeatMap(cx *core.Scope, h look.HeatMap) core.Node {
	return panel(cx, core.View{TestID: h.TestID, LabelFunc: h.Label, Children: []core.Node{core.Dynamic(func(cx *core.Scope) core.Node {
		days := h.Days()
		var weeks []core.Node
		for w := 0; w*7 < len(days); w++ {
			var cells []core.Node
			for _, d := range days[w*7 : min(w*7+7, len(days))] {
				cells = append(cells, core.View{Label: d.Label, Style: core.Style{Width: core.Pct(100), AspectRatio: 1, CornerRadius: 2},
					StyleFunc: func() core.Style {
						switch {
						case d.Future:
							return core.Style{}
						case d.Level == 0:
							return core.Style{Background: color(cx, "controlAltFillQuarternary")}
						}
						return core.Style{Background: cx.Palette().Accent.Faded(heatOpacity[min(d.Level, 4)])}
					}})
			}
			weeks = append(weeks, core.View{Style: core.Style{FlexGrow: 1, FlexBasis: core.Pt(0), MaxWidth: core.Pt(18), Gap: 3}, Children: cells})
		}
		return core.View{Style: core.Style{Direction: core.Row, Gap: 3}, Children: weeks}
	})}})
}

// progressBar is WinUI's determinate progress bar of value: a thin track
// under a thicker rounded indicator in tint.
func progressBar(cx *core.Scope, value float64, tint func() core.Color) core.Node {
	value = min(max(value, 0), 1)
	return core.View{Style: core.Style{Height: core.Pt(3), JustifyContent: core.JustifyCenter}, Children: []core.Node{
		core.View{Style: core.Style{Height: core.Pt(1)}, StyleFunc: func() core.Style { return core.Style{Background: color(cx, "controlStrongStroke")} }},
		core.View{Style: core.Style{Position: core.Absolute, Top: core.Pt(0), Left: core.Pt(0), Height: core.Pt(3), CornerRadius: 1.5, Width: core.Pct(float32(100 * value))},
			StyleFunc: func() core.Style { return core.Style{Background: tint()} }},
	}}
}

// Chart is bars as Windows draws them: for things compared, a progress
// bar in each one's color under its name and value; over time, columns in
// the accent, today's in full and the others lighter, each one's value
// above it.
func (Look) Chart(cx *core.Scope, c look.Chart) core.Node {
	if c.Kind == look.ChartByCategory {
		return panel(cx, core.View{TestID: c.TestID, LabelFunc: c.Label, Children: []core.Node{core.Dynamic(func(cx *core.Scope) core.Node {
			var rows []core.Node
			for _, b := range c.Bars() {
				name := ""
				if b.Mark != nil {
					name = b.Mark.Color
				}
				rows = append(rows, core.View{Label: b.Label + " " + b.Text, Style: core.Style{Gap: 8}, Children: []core.Node{
					core.View{Style: core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 8}, Children: []core.Node{
						core.Text{Content: b.Label, MaxLines: 1, Style: core.Style{FlexGrow: 1, FlexShrink: core.Shrink(1)}, StyleFunc: textStyle(cx, body, core.FontWeightNormal, "text")},
						core.Text{Content: b.Text, StyleFunc: func() core.Style {
							return core.Style{FontSize: body, FontVariant: core.FontTabularNums, Color: cx.Palette().TextMuted}
						}},
					}},
					progressBar(cx, b.Value, func() core.Color { return habitColor(cx, name) }),
				}})
			}
			return core.View{Style: core.Style{Gap: 16}, Children: rows}
		})}})
	}
	return panel(cx, core.View{TestID: c.TestID, LabelFunc: c.Label, Children: []core.Node{core.Dynamic(func(cx *core.Scope) core.Node {
		bars := c.Bars()
		var columns []core.Node
		for i, b := range bars {
			last := i == len(bars)-1
			bar := []core.Node{core.View{Style: core.Style{Width: core.Pct(60), MaxWidth: core.Pt(24), Height: core.Pct(float32(80 * b.Value)), MinHeight: core.Pt(2),
				CornerRadii: core.Corners{TopLeft: 2, TopRight: 2}},
				StyleFunc: func() core.Style {
					switch {
					case b.Value <= 0:
						return core.Style{Background: color(cx, "controlAltFillQuarternary")}
					case last:
						return core.Style{Background: cx.Palette().Accent}
					}
					return core.Style{Background: cx.Palette().Accent.Faded(0.45)}
				}}}
			// An empty column's value is left to assistive technology.
			if b.Value > 0 {
				bar = append([]core.Node{core.Text{Content: b.Text, MaxLines: 1,
					// Wider than a narrow column, centered over it.
					Style:     core.Style{MinWidth: core.Pt(64), FlexShrink: core.NoShrink, TextAlign: core.TextAlignCenter, FontVariant: core.FontTabularNums},
					StyleFunc: textStyle(cx, caption, core.FontWeightNormal, "textMuted")}}, bar...)
			}
			columns = append(columns, core.View{Label: b.Label + " " + b.Text, Style: core.Style{FlexGrow: 1, FlexBasis: core.Pt(0), AlignItems: core.AlignCenter, Gap: 8}, Children: []core.Node{
				core.View{Style: core.Style{Height: core.Pt(160), Width: core.Pct(100), AlignItems: core.AlignCenter, JustifyContent: core.JustifyEnd, Gap: 4}, Children: bar},
				core.Text{Content: b.Label, MaxLines: 1, StyleFunc: func() core.Style {
					st := core.Style{FontSize: caption, FontFamily: textFont, Color: cx.Palette().TextMuted}
					if last {
						st.Color, st.FontWeight = color(cx, "accentTextPrimary"), core.FontWeightSemibold
					}
					return st
				}},
			}})
		}
		return core.View{Style: core.Style{Direction: core.Row}, Children: columns}
	})}})
}
