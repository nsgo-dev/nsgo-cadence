package services

import (
	"fmt"
	"slices"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/widget"

	"github.com/oneo-dev/test-project-07/model"
	"github.com/oneo-dev/test-project-07/resources/locales"
	"github.com/oneo-dev/test-project-07/store"
)

// progressKind is the widget of today's progress, as nsgo.yaml lists it.
const progressKind = "progress"

// widgetRows is how many habits the medium widget lists.
const widgetRows = 4

// startWidget shows today's progress in the widget whenever the habits,
// their check-ins, the day or the language change. The widget shows the
// next day's from midnight on, so it does not wait for the app to run.
func startWidget(cx *core.Scope, s *store.Store) {
	if !widget.Available() {
		return
	}
	cx.Effect(func() {
		msgs := locales.For(cx)
		today := s.Today()
		midnight := time.Date(today.Year, today.Month, today.Day+1, 0, 0, 0, 0, cx.WallTime().Location())
		widget.Update(progressKind,
			progressEntry(msgs, s.Due(), time.Time{}),
			progressEntry(msgs, s.Data().Today(today.AddDays(1), s.WeekStart()), midnight))
	})
}

// progressEntry is what the widget shows from at of the habits due.
func progressEntry(msgs locales.Messages, due []model.Due, at time.Time) widget.Entry {
	if len(due) == 0 {
		return widget.Entry{Date: at, View: widget.Text{Content: msgs.NothingDue(),
			Style: widget.Style{TextStyle: widget.Subheadline, Color: widget.Secondary, TextAlign: core.TextAlignCenter}}}
	}
	done := 0
	for _, u := range due {
		if u.Complete() {
			done++
		}
	}
	summary := widget.Column{Style: widget.Style{AlignItems: widget.AlignStart, FillHeight: true}, Children: []widget.View{
		widget.Gauge{Value: float64(done) / float64(len(due)), Style: widget.Style{Width: 44, Height: 44, Color: widget.Accent, Accented: true}},
		widget.Spacer{},
		widget.Text{Content: fmt.Sprintf("%d/%d", done, len(due)),
			Style: widget.Style{TextStyle: widget.Title, FontWeight: core.FontWeightBold, FontVariant: core.FontTabularNums}},
		widget.Text{Content: msgs.Today(), Style: widget.Style{TextStyle: widget.Caption, Color: widget.Secondary}},
	}}
	small := summary
	small.Style.FillWidth = true

	// The habits still to do come first, each in the order of Today.
	listed := slices.Clone(due)
	slices.SortStableFunc(listed, func(a, b model.Due) int {
		switch {
		case a.Complete() == b.Complete():
			return 0
		case b.Complete():
			return -1
		}
		return 1
	})
	rows := []widget.View{}
	for _, u := range listed[:min(len(listed), widgetRows)] {
		rows = append(rows, habitRow(u))
	}
	if len(listed) > widgetRows {
		rows = append(rows, widget.Text{Content: fmt.Sprintf("+%d", len(listed)-widgetRows),
			Style: widget.Style{TextStyle: widget.Caption, Color: widget.Secondary}})
	}
	medium := widget.Row{Style: widget.Style{Gap: 16, FillWidth: true, FillHeight: true}, Children: []widget.View{
		summary,
		widget.Column{Style: widget.Style{Gap: 6, AlignItems: widget.AlignStart, FillWidth: true}, Children: rows},
	}}
	return widget.Entry{Date: at, View: small, Families: map[widget.Family]widget.View{widget.Medium: medium}}
}

// habitRow is a habit in the medium widget: a ring of its period's
// check-ins, filled with a check once complete, as the Today list shows
// it, its name and, past one, its count.
func habitRow(u model.Due) widget.View {
	var ring widget.View = widget.Gauge{Value: float64(u.Done) / float64(u.Habit.Target),
		Style: widget.Style{Width: 16, Height: 16, Color: widget.Accent, Accented: true}}
	name := widget.Text{Content: u.Habit.Name, Style: widget.Style{TextStyle: widget.Subheadline, MaxLines: 1}}
	if u.Complete() {
		ring = widget.Stack{Style: widget.Style{Width: 16, Height: 16}, Children: []widget.View{
			widget.Rectangle{Fill: widget.Accent, Style: widget.Style{CornerRadius: 8, Accented: true}},
			widget.Symbol{Name: "checkmark", Style: widget.Style{FontSize: 9, FontWeight: core.FontWeightBold, Color: widget.RGB(0xffffff)}},
		}}
		name.Style.Color = widget.Secondary
	}
	children := []widget.View{ring, name, widget.Spacer{}}
	if u.Habit.Target > 1 {
		children = append(children, widget.Text{Content: fmt.Sprintf("%d/%d", u.Done, u.Habit.Target),
			Style: widget.Style{TextStyle: widget.Caption, Color: widget.Secondary, FontVariant: core.FontTabularNums}})
	}
	return widget.Row{Style: widget.Style{Gap: 8, FillWidth: true}, Children: children}
}
