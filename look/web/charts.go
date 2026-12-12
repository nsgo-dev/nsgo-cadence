package web

import (
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/ui"

	"github.com/oneo-dev/test-project-07/look"
)

// Countdown is the time left in large figures inside a ring of the time
// passed, its label below.
func (Look) Countdown(cx *core.Scope, c look.Countdown) core.Node {
	const size = 240
	return core.View{TestID: c.TestID, Class: "items-center py-4", Children: []core.Node{
		core.View{Class: "size-60 items-center justify-center", Children: []core.Node{
			ui.ProgressRing{Size: size, LineWidth: 8, Value: func() float32 { return 100 * float32(c.Progress()) },
				Tint: func() core.Color { return cx.Palette().Accent }},
			core.View{Class: "absolute inset-0 items-center justify-center gap-1", Children: []core.Node{
				core.Text{ContentFunc: c.Text, Class: "text-5xl font-semibold tabular-nums tracking-tight"},
				core.Text{ContentFunc: func() string { return text(c.Label) }, Class: "max-w-44 text-center text-sm text-muted-foreground", MaxLines: 1},
			}},
		}},
	}}
}

// heatOpacity is how strongly each level fills its day.
var heatOpacity = [5]float32{0, 0.3, 0.55, 0.8, 1}

// HeatMap is a column of rounded squares for each week, in the chart's
// second color by level, as a contribution graph.
func (Look) HeatMap(cx *core.Scope, h look.HeatMap) core.Node {
	return core.View{TestID: h.TestID, LabelFunc: h.Label, Children: []core.Node{core.Dynamic(func(cx *core.Scope) core.Node {
		days := h.Days()
		var weeks []core.Node
		for w := 0; w*7 < len(days); w++ {
			var cells []core.Node
			for _, d := range days[w*7 : min(w*7+7, len(days))] {
				cells = append(cells, core.View{Label: d.Label, Class: "aspect-square w-full rounded-sm", StyleFunc: func() core.Style {
					p := cx.Palette()
					switch {
					case d.Future:
						return core.Style{}
					case d.Level == 0:
						return core.Style{Background: p.Colors["muted"]}
					}
					return core.Style{Background: ui.Alpha(p.Colors["chart-2"], heatOpacity[min(d.Level, 4)])}
				}})
			}
			weeks = append(weeks, core.View{Class: "flex-1 gap-1", Style: core.Style{MaxWidth: core.Pt(16)}, Children: cells})
		}
		return core.View{Class: "flex-row gap-1", Children: weeks}
	})}}
}

// Chart is a bar chart: columns in the chart's first color over time,
// and for categories a track for each under its name, in its mark's
// color.
func (Look) Chart(cx *core.Scope, c look.Chart) core.Node {
	if c.Kind == look.ChartByCategory {
		return core.View{TestID: c.TestID, LabelFunc: c.Label, Children: []core.Node{core.Dynamic(func(cx *core.Scope) core.Node {
			var rows []core.Node
			for _, b := range c.Bars() {
				color := func() core.Color {
					if b.Mark == nil {
						return cx.Palette().Colors["chart-1"]
					}
					return habitColor(cx, b.Mark.Color)
				}
				rows = append(rows, core.View{Class: "gap-1.5", Label: b.Label + " " + b.Text, Children: []core.Node{
					core.View{Class: "flex-row items-center gap-2", Children: []core.Node{
						core.Text{Content: b.Label, Class: "flex-1 text-sm", MaxLines: 1},
						core.Text{Content: b.Text, Class: "text-sm text-muted-foreground tabular-nums"},
					}},
					core.View{Class: "h-2 rounded-full bg-muted overflow-hidden", Children: []core.Node{
						core.View{Class: "h-2 rounded-full", Style: core.Style{Width: core.Pct(float32(100 * b.Value))},
							StyleFunc: func() core.Style { return core.Style{Background: color()} }},
					}},
				}})
			}
			return core.View{Class: "gap-4", Children: rows}
		})}}
	}
	return core.View{TestID: c.TestID, LabelFunc: c.Label, Children: []core.Node{core.Dynamic(func(cx *core.Scope) core.Node {
		var columns []core.Node
		for _, b := range c.Bars() {
			bar := []core.Node{core.View{Class: "w-full max-w-10 rounded-t-md", Style: core.Style{Height: core.Pct(float32(80 * b.Value)), MinHeight: core.Pt(2)},
				StyleFunc: func() core.Style { return core.Style{Background: cx.Palette().Colors["chart-1"]} }}}
			// An empty bar's value is left to assistive technology.
			if b.Value > 0 {
				bar = append([]core.Node{core.Text{Content: b.Text, Class: "w-16 text-center text-xs text-muted-foreground tabular-nums", MaxLines: 1}}, bar...)
			}
			columns = append(columns, core.View{Class: "flex-1 items-center gap-2", Label: b.Label + " " + b.Text, Children: []core.Node{
				core.View{Class: "h-40 w-full items-center justify-end gap-1", Children: bar},
				core.Text{Content: b.Label, Class: "text-xs text-muted-foreground"},
			}})
		}
		return core.View{Class: "flex-row gap-2", Children: columns}
	})}}
}
