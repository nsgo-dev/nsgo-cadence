package weui

import (
	"github.com/nsgo-dev/nsgo/core"

	"github.com/oneo-dev/test-project-07/look"
)

// progress is WeUI's progress bar: a 3-point line of tint over a track.
func progress(cx *core.Scope, value func() float64, track string, tint func() core.Color) core.Node {
	return core.View{Style: core.Style{Height: core.Pt(3), Overflow: core.Hidden},
		StyleFunc: func() core.Style { return core.Style{Background: color(cx, track)} },
		Children: []core.Node{core.View{Style: core.Style{Height: core.Pct(100)},
			StyleFunc: func() core.Style {
				return core.Style{Width: core.Pct(float32(100 * min(max(value(), 0), 1))), Background: tint()}
			}}}}
}

// Countdown is the time left in large digits over its label and WeUI's
// progress bar of the time passed, centered on the page.
func (Look) Countdown(cx *core.Scope, c look.Countdown) core.Node {
	return core.View{TestID: c.TestID, Style: core.Style{AlignItems: core.AlignCenter, Gap: 8, Padding: core.Edges{Top: 32, Bottom: 16, Left: 48, Right: 48}},
		Children: []core.Node{
			core.Text{ContentFunc: c.Text, StyleFunc: func() core.Style {
				return core.Style{FontSize: display, FontWeight: core.FontWeightMedium, FontVariant: core.FontTabularNums, Color: color(cx, "fg0")}
			}},
			// The label keeps its line while empty, so the bar stays put.
			core.Text{ContentFunc: func() string { return text(c.Label) }, MaxLines: 1,
				Style:     core.Style{MinHeight: core.Pt(20), TextAlign: core.TextAlignCenter},
				StyleFunc: textStyle(cx, tips, core.FontWeightNormal, "fg1")},
			core.View{Style: core.Style{Width: core.Pct(100), MaxWidth: core.Pt(280), Margin: core.Edges{Top: 16}}, Children: []core.Node{
				progress(cx, c.Progress, "fg3", func() core.Color { return color(cx, "brand") }),
			}},
		}}
}

// heatOpacity is how strongly each level fills its day.
var heatOpacity = [5]float32{0, 0.3, 0.55, 0.8, 1}

// HeatMap is a cell of a column of squares for each week, the busier
// days in a deeper green.
func (Look) HeatMap(cx *core.Scope, h look.HeatMap) core.Node {
	return cell(cx, core.Style{Direction: core.Column, AlignItems: core.AlignStretch}, gap,
		core.View{TestID: h.TestID, LabelFunc: h.Label, Children: []core.Node{core.Dynamic(func(cx *core.Scope) core.Node {
			days := h.Days()
			var weeks []core.Node
			for w := 0; w*7 < len(days); w++ {
				var squares []core.Node
				for _, d := range days[w*7 : min(w*7+7, len(days))] {
					squares = append(squares, core.View{Label: d.Label, Style: core.Style{Width: core.Pct(100), AspectRatio: 1, CornerRadius: 2},
						StyleFunc: func() core.Style {
							switch {
							case d.Future:
								return core.Style{}
							case d.Level == 0:
								return core.Style{Background: color(cx, "fg5")}
							}
							return core.Style{Background: color(cx, "brand").Faded(heatOpacity[min(d.Level, 4)])}
						}})
				}
				weeks = append(weeks, core.View{Style: core.Style{FlexGrow: 1, FlexBasis: core.Pt(0), MaxWidth: core.Pt(20), Gap: 3}, Children: squares})
			}
			return core.View{Style: core.Style{Direction: core.Row, Gap: 3}, Children: weeks}
		})}})
}

// Chart is bars in a cell: for things compared, WeUI's progress bar in
// each one's color under its name and value; over time, columns, the
// latest in WeChat's green and the others in a tint of it, each one's
// value above it.
func (Look) Chart(cx *core.Scope, c look.Chart) core.Node {
	style := core.Style{Direction: core.Column, AlignItems: core.AlignStretch}
	if c.Kind == look.ChartByCategory {
		return cell(cx, style, gap, core.View{TestID: c.TestID, LabelFunc: c.Label, Children: []core.Node{core.Dynamic(func(cx *core.Scope) core.Node {
			var rows []core.Node
			for _, b := range c.Bars() {
				name := ""
				if b.Mark != nil {
					name = b.Mark.Color
				}
				rows = append(rows, core.View{Label: b.Label + " " + b.Text, Style: core.Style{Gap: 8}, Children: []core.Node{
					core.View{Style: core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 8}, Children: []core.Node{
						core.Text{Content: b.Label, MaxLines: 1, Style: core.Style{FlexGrow: 1, FlexShrink: core.Shrink(1)}, StyleFunc: textStyle(cx, tips, core.FontWeightNormal, "fg0")},
						core.Text{Content: b.Text, StyleFunc: func() core.Style {
							return core.Style{FontSize: tips, FontVariant: core.FontTabularNums, Color: color(cx, "fg1")}
						}},
					}},
					progress(cx, func() float64 { return b.Value }, "bg0", func() core.Color { return habitColor(cx, name) }),
				}})
			}
			return core.View{Style: core.Style{Gap: 16}, Children: rows}
		})}})
	}
	return cell(cx, style, gap, core.View{TestID: c.TestID, LabelFunc: c.Label, Children: []core.Node{core.Dynamic(func(cx *core.Scope) core.Node {
		bars := c.Bars()
		var columns []core.Node
		for i, b := range bars {
			last := i == len(bars)-1
			bar := []core.Node{core.View{Style: core.Style{Width: core.Pct(50), MaxWidth: core.Pt(20), Height: core.Pct(float32(78 * b.Value)), MinHeight: core.Pt(3), CornerRadius: 2},
				StyleFunc: func() core.Style {
					switch {
					case b.Value <= 0:
						return core.Style{Background: color(cx, "fg5")}
					case last:
						return core.Style{Background: color(cx, "brand")}
					}
					return core.Style{Background: color(cx, "brandTint")}
				}}}
			// An empty column's value is left to assistive technology.
			if b.Value > 0 {
				bar = append([]core.Node{core.Text{Content: b.Text, MaxLines: 1,
					// Wider than a narrow column, centered over it.
					Style: core.Style{MinWidth: core.Pt(64), FlexShrink: core.NoShrink, TextAlign: core.TextAlignCenter},
					StyleFunc: func() core.Style {
						return core.Style{FontSize: desc, FontVariant: core.FontTabularNums, Color: color(cx, "fg1")}
					}}}, bar...)
			}
			columns = append(columns, core.View{Label: b.Label + " " + b.Text, Style: core.Style{FlexGrow: 1, FlexBasis: core.Pt(0), AlignItems: core.AlignCenter, Gap: 8}, Children: []core.Node{
				core.View{Style: core.Style{Height: core.Pt(140), Width: core.Pct(100), AlignItems: core.AlignCenter, JustifyContent: core.JustifyEnd, Gap: 4}, Children: bar},
				core.Text{Content: b.Label, MaxLines: 1, StyleFunc: func() core.Style {
					st := core.Style{FontSize: desc, Color: color(cx, "fg1")}
					if last {
						st.Color = color(cx, "brand")
					}
					return st
				}},
			}})
		}
		return core.View{Style: core.Style{Direction: core.Row}, Children: columns}
	})}})
}
