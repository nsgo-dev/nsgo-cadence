package screens

import (
	"encoding/json"
	"fmt"
	"testing"
	"time"

	"github.com/oneo-dev/test-project-07/model"
)

// seed is months of a user's habits, check-ins and focus sessions up to
// t0, as storage holds them, with the habits named in lang.
func seed(t *testing.T, lang string) map[string]string {
	names := []string{"Read", "Drink water", "Run", "Meditate"}
	if lang != "en" {
		names = []string{"阅读", "喝水", "跑步", "冥想"}
	}
	today := model.DateOf(t0)
	start := today.AddDays(-140)
	d := model.Data{Habits: []model.Habit{
		{ID: "read", Name: names[0], Icon: "book", Color: "blue", Period: model.Daily, Target: 1, Reminder: &model.TimeOfDay{Hour: 21}, Created: start},
		{ID: "water", Name: names[1], Icon: "water", Color: "teal", Period: model.Daily, Target: 3, Created: start},
		{ID: "run", Name: names[2], Icon: "run", Color: "orange", Period: model.Weekly, Target: 3, Created: start},
		{ID: "meditate", Name: names[3], Icon: "leaf", Color: "green", Period: model.Daily, Target: 1, Created: start},
	}}
	at := func(day model.Date, hour int) time.Time {
		return time.Date(day.Year, day.Month, day.Day, hour, 0, 0, 0, time.UTC)
	}
	for i := 0; i < 140; i++ {
		day := start.AddDays(i)
		if i%7 != 3 && i%11 != 5 {
			d.CheckIns = append(d.CheckIns, model.CheckIn{HabitID: "read", Day: day, At: at(day, 21)})
		}
		for n := range 1 + (i*7)%3 {
			d.CheckIns = append(d.CheckIns, model.CheckIn{HabitID: "water", Day: day, At: at(day, 9+n)})
		}
		if i%7 == 1 || i%7 == 3 || (i%7 == 5 && i%3 != 0) {
			d.CheckIns = append(d.CheckIns, model.CheckIn{HabitID: "run", Day: day, At: at(day, 7)})
		}
		if i > 90 && i%5 != 0 {
			d.CheckIns = append(d.CheckIns, model.CheckIn{HabitID: "meditate", Day: day, At: at(day, 7)})
		}
	}
	d.CheckIns = append(d.CheckIns, model.CheckIn{HabitID: "water", Day: today, At: at(today, 7)})
	for i, minutes := range []int{50, 25, 75, 0, 100, 25} {
		day := today.AddDays(i - 6)
		if minutes > 0 {
			length := time.Duration(minutes) * time.Minute
			d.Focus = append(d.Focus, model.FocusSession{ID: fmt.Sprint(i), HabitID: "read", Start: at(day, 14), Length: length, Elapsed: length, Ended: at(day, 14).Add(length)})
		}
	}
	data, err := json.Marshal(map[string]any{"version": 1, "value": d})
	if err != nil {
		t.Fatal(err)
	}
	return map[string]string{"cadence": string(data)}
}

// focusing is stored with a focus session tied to the first habit under
// way: started five minutes before t0, for 25.
func focusing(t *testing.T, stored map[string]string) map[string]string {
	return changeStored(t, stored, func(d *model.Data) {
		start := t0.Add(-5 * time.Minute)
		d.Focus = append(d.Focus, model.FocusSession{ID: "now", HabitID: d.Habits[0].ID, Start: start, Length: 25 * time.Minute, Resumed: start})
	})
}

// changeStored is stored with its model as change changes it.
func changeStored(t *testing.T, stored map[string]string, change func(*model.Data)) map[string]string {
	var v struct {
		Version int        `json:"version"`
		Value   model.Data `json:"value"`
	}
	if err := json.Unmarshal([]byte(stored["cadence"]), &v); err != nil {
		t.Fatal(err)
	}
	change(&v.Value)
	data, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return map[string]string{"cadence": string(data)}
}
