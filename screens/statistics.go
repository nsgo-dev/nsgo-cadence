package screens

import (
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/i18n"

	"github.com/oneo-dev/test-project-07/look"
	"github.com/oneo-dev/test-project-07/model"
	"github.com/oneo-dev/test-project-07/resources/locales"
	"github.com/oneo-dev/test-project-07/store"
)

// The spans the statistics cover: weeks of the heat map, and days of the
// completion rates and of focus time.
const (
	heatWeeks      = 20
	completionDays = 30
	focusDays      = 7
)

// statistics shows streaks, check-ins, completion rates and focus time.
func statistics(cx *core.Scope) core.Node {
	s := store.Use(cx)
	open := openEditor.Use(cx)
	hasHabits := func() bool { return len(s.Data().Habits) > 0 }
	return look.Page{
		Title: func() string { return locales.Statistics(cx) },
		Children: []core.Node{core.Show{
			When: func() bool { d := s.Data(); return len(d.Habits) == 0 && len(d.Focus) == 0 },
			Then: func(cx *core.Scope) core.Node {
				return look.Empty{TestID: "no-statistics", Title: func() string { return locales.NoStatistics(cx) }}
			},
			Else: func(cx *core.Scope) core.Node {
				return core.View{Style: core.Style{Gap: 0}, Children: []core.Node{
					core.Show{When: hasHabits, Then: func(cx *core.Scope) core.Node {
						return look.Section{Title: func() string { return locales.Streaks(cx) }, Children: []core.Node{
							core.Each(func() []model.Habit { return s.Data().Habits }, func(h model.Habit) string { return h.ID },
								func(cx *core.Scope, h func() model.Habit, _ func() int) core.Node {
									id := h().ID
									return look.Row{TestID: "streak-" + id, Title: func() string { return h().Name },
										Mark: func() look.Mark { return markOf(h()) },
										Detail: func() string {
											st := s.Streak(id)
											if h().Period == model.Weekly {
												return locales.StreakWeeks(cx, st.Current, st.Longest)
											}
											return locales.StreakDays(cx, st.Current, st.Longest)
										},
										OnPress: func() { open(id) }}
								}),
						}}
					}},
					core.Show{When: hasHabits, Then: func(cx *core.Scope) core.Node {
						return look.Section{Title: func() string { return locales.CheckIns(cx) }, Children: []core.Node{
							look.HeatMap{TestID: "heat-map", Label: func() string { return locales.CheckIns(cx) }, Days: func() []look.HeatDay { return heatDays(cx, s) }},
						}}
					}},
					core.Show{When: hasHabits, Then: func(cx *core.Scope) core.Node {
						return look.Section{Title: func() string { return locales.Completion(cx) }, Children: []core.Node{
							look.Chart{TestID: "completion", Kind: look.ChartByCategory, Label: func() string { return locales.Completion(cx) },
								Bars: func() []look.Bar { return completionBars(cx, s) }},
						}}
					}},
					look.Section{Title: func() string { return locales.FocusTime(cx) }, Children: []core.Node{
						look.Chart{TestID: "focus-time", Kind: look.ChartOverTime, Label: func() string { return locales.FocusTime(cx) },
							Bars: func() []look.Bar { return focusBars(cx, s) }},
					}},
				}}
			},
		}},
	}
}

// heatDays are the check-ins of every habit on each day of the last
// heatWeeks weeks, the busiest day at the top level.
func heatDays(cx *core.Scope, s *store.Store) []look.HeatDay {
	today := s.Today()
	from := today.WeekOf(s.WeekStart()).AddDays(-7 * (heatWeeks - 1))
	counts := s.Data().CheckInsByDay("", from, today)
	busiest := 0
	for _, n := range counts {
		busiest = max(busiest, n)
	}
	lang := i18n.Language(cx)
	days := make([]look.HeatDay, 7*heatWeeks)
	for i := range days {
		day := from.AddDays(i)
		n := counts[day]
		d := look.HeatDay{Future: today.Before(day)}
		if n > 0 {
			d.Level = (4*n + busiest - 1) / busiest
		}
		if !d.Future {
			d.Label = locales.CheckInsOn(cx, i18n.FormatDate(lang, timeOf(day), i18n.DateOptions{Date: i18n.MediumStyle}), n)
		}
		days[i] = d
	}
	return days
}

// completionBars are each habit's completion rate over the last
// completionDays days.
func completionBars(cx *core.Scope, s *store.Store) []look.Bar {
	from := s.Today().AddDays(1 - completionDays)
	lang := i18n.Language(cx)
	var bars []look.Bar
	for _, h := range s.Data().Habits {
		f := s.Completion(h.ID, from).Fraction()
		m := markOf(h)
		bars = append(bars, look.Bar{Label: h.Name, Value: f, Text: i18n.FormatPercent(lang, f), Mark: &m})
	}
	return bars
}

// focusBars are the minutes focused on each of the last focusDays days,
// scaled to the longest.
func focusBars(cx *core.Scope, s *store.Store) []look.Bar {
	today := s.Today()
	from := today.AddDays(1 - focusDays)
	focused := s.Data().FocusByDay(from, today, cx.WallTime())
	longest := time.Minute
	for _, d := range focused {
		longest = max(longest, d)
	}
	names := i18n.WeekdayNames(i18n.Language(cx), i18n.AbbreviatedName, i18n.StandAloneContext)
	bars := make([]look.Bar, focusDays)
	for i := range bars {
		day := from.AddDays(i)
		d := focused[day]
		bars[i] = look.Bar{Label: names[day.Weekday()], Value: float64(d) / float64(longest), Text: locales.Minutes(cx, int(d/time.Minute))}
	}
	return bars
}

// timeOf is the start of day, for formatting it.
func timeOf(day model.Date) time.Time {
	return time.Date(day.Year, day.Month, day.Day, 12, 0, 0, 0, time.UTC)
}
