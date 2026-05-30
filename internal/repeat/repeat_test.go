package repeat

import (
	"testing"
	"time"

	"howett.net/plist"
)

func TestBuildUpdateWeeklySchedule(t *testing.T) {
	anchor := time.Date(2026, 1, 6, 15, 0, 0, 0, time.Local)
	spec := Spec{
		Mode:   ModeSchedule,
		Unit:   UnitWeek,
		Every:  2,
		Anchor: anchor,
	}
	update, err := BuildUpdate(spec)
	if err != nil {
		t.Fatalf("BuildUpdate failed: %v", err)
	}

	var decoded map[string]any
	if _, err := plist.Unmarshal(update.RecurrenceRule, &decoded); err != nil {
		t.Fatalf("unmarshal rule: %v", err)
	}
	assertInt(t, decoded["fa"], 2)
	assertInt(t, decoded["fu"], 256)
	assertInt(t, decoded["tp"], 0)
	assertInt(t, decoded["ts"], 0)

	offsets := decoded["of"].([]any)
	if len(offsets) != 1 {
		t.Fatalf("expected 1 offset, got %d", len(offsets))
	}
	offset := offsets[0].(map[string]any)
	assertInt(t, offset["wd"], int(anchor.Weekday()))

	expectedStart := thingsDateValue(anchor.AddDate(0, 0, 1))
	if update.InstanceCreationStartDate != expectedStart {
		t.Fatalf("start date mismatch: got %d want %d", update.InstanceCreationStartDate, expectedStart)
	}
	expectedNext := thingsDateValue(anchor.AddDate(0, 0, 14))
	if update.NextInstanceStartDate == nil || *update.NextInstanceStartDate != expectedNext {
		t.Fatalf("expected next instance for scheduled date")
	}
	if update.SetDeadline {
		t.Fatalf("unexpected deadline flag")
	}
}

func TestBuildUpdateDeadlineOffset(t *testing.T) {
	offset := 3
	spec := Spec{
		Mode:           ModeAfterCompletion,
		Unit:           UnitMonth,
		Every:          1,
		Anchor:         time.Date(2026, 1, 15, 9, 0, 0, 0, time.Local),
		DeadlineOffset: &offset,
	}
	update, err := BuildUpdate(spec)
	if err != nil {
		t.Fatalf("BuildUpdate failed: %v", err)
	}
	if !update.SetDeadline {
		t.Fatalf("expected deadline flag")
	}
	if update.Deadline == nil {
		t.Fatalf("expected deadline sentinel")
	}
	var decoded map[string]any
	if _, err := plist.Unmarshal(update.RecurrenceRule, &decoded); err != nil {
		t.Fatalf("unmarshal rule: %v", err)
	}
	assertInt(t, decoded["ts"], -3)
}

func TestBuildUpdateUntilDate(t *testing.T) {
	end := time.Date(2026, 2, 1, 0, 0, 0, 0, time.Local)
	spec := Spec{
		Mode:    ModeSchedule,
		Unit:    UnitDay,
		Every:   1,
		Anchor:  time.Date(2026, 1, 6, 0, 0, 0, 0, time.Local),
		EndDate: &end,
	}
	update, err := BuildUpdate(spec)
	if err != nil {
		t.Fatalf("BuildUpdate failed: %v", err)
	}
	var decoded map[string]any
	if _, err := plist.Unmarshal(update.RecurrenceRule, &decoded); err != nil {
		t.Fatalf("unmarshal rule: %v", err)
	}
	assertInt(t, decoded["ed"], int(end.Unix()))
}

func TestBuildUpdateWeeklyMultipleWeekdays(t *testing.T) {
	spec := Spec{
		Mode:     ModeAfterCompletion,
		Unit:     UnitWeek,
		Every:    1,
		Anchor:   time.Date(2026, 1, 6, 9, 0, 0, 0, time.Local), // Tuesday
		Weekdays: []time.Weekday{time.Monday, time.Wednesday, time.Friday},
	}
	update, err := BuildUpdate(spec)
	if err != nil {
		t.Fatalf("BuildUpdate failed: %v", err)
	}
	var decoded map[string]any
	if _, err := plist.Unmarshal(update.RecurrenceRule, &decoded); err != nil {
		t.Fatalf("unmarshal rule: %v", err)
	}
	offsets := decoded["of"].([]any)
	if len(offsets) != 3 {
		t.Fatalf("expected 3 offsets, got %d", len(offsets))
	}
	for i, w := range []int{int(time.Monday), int(time.Wednesday), int(time.Friday)} {
		offset := offsets[i].(map[string]any)
		assertInt(t, offset["wd"], w)
	}
}

func TestBuildUpdateWeeklyScheduleMultipleWeekdays(t *testing.T) {
	// Anchor Tue 2026-01-06; weekly every 1 on Mon/Wed/Fri.
	// startDate = anchor+1 = Wed 2026-01-07 (in the set) -> next = Wed 2026-01-07.
	spec := Spec{
		Mode:     ModeSchedule,
		Unit:     UnitWeek,
		Every:    1,
		Anchor:   time.Date(2026, 1, 6, 9, 0, 0, 0, time.Local),
		Weekdays: []time.Weekday{time.Monday, time.Wednesday, time.Friday},
	}
	update, err := BuildUpdate(spec)
	if err != nil {
		t.Fatalf("BuildUpdate failed: %v", err)
	}
	wantNext := thingsDateValue(time.Date(2026, 1, 7, 0, 0, 0, 0, time.Local))
	got := 0
	if update.NextInstanceStartDate != nil {
		got = *update.NextInstanceStartDate
	}
	if got != wantNext {
		t.Fatalf("next mismatch: got %d want %d", got, wantNext)
	}
}

func TestBuildUpdateWeeklyScheduleEveryTwoSkipsOffWeek(t *testing.T) {
	// Anchor Thu 2026-01-08; weekly every 2 on Mon/Wed.
	// startDate = anchor+1 = Fri 2026-01-09. The week of Jan 11 is the off
	// week (week 1), so the next active hit is Mon 2026-01-19 (week 2).
	spec := Spec{
		Mode:     ModeSchedule,
		Unit:     UnitWeek,
		Every:    2,
		Anchor:   time.Date(2026, 1, 8, 9, 0, 0, 0, time.Local),
		Weekdays: []time.Weekday{time.Monday, time.Wednesday},
	}
	update, err := BuildUpdate(spec)
	if err != nil {
		t.Fatalf("BuildUpdate failed: %v", err)
	}
	wantNext := thingsDateValue(time.Date(2026, 1, 19, 0, 0, 0, 0, time.Local))
	got := 0
	if update.NextInstanceStartDate != nil {
		got = *update.NextInstanceStartDate
	}
	if got != wantNext {
		t.Fatalf("next mismatch: got %d want %d", got, wantNext)
	}
}

func TestBuildUpdateWeeklyScheduleLargeEvery(t *testing.T) {
	// Regression for the search-window bound: every>=53 must still find the
	// next active-week match instead of silently falling back to start.
	// Anchor Mon 2026-01-05, every 53 on Monday -> next active Monday is
	// 2027-01-11 (week 53 from the anchor's week).
	spec := Spec{
		Mode:     ModeSchedule,
		Unit:     UnitWeek,
		Every:    53,
		Anchor:   time.Date(2026, 1, 5, 9, 0, 0, 0, time.Local),
		Weekdays: []time.Weekday{time.Monday},
	}
	update, err := BuildUpdate(spec)
	if err != nil {
		t.Fatalf("BuildUpdate failed: %v", err)
	}
	wantNext := thingsDateValue(time.Date(2027, 1, 11, 0, 0, 0, 0, time.Local))
	got := 0
	if update.NextInstanceStartDate != nil {
		got = *update.NextInstanceStartDate
	}
	if got != wantNext {
		t.Fatalf("next mismatch: got %d want %d", got, wantNext)
	}
}

func assertInt(t *testing.T, value any, expected int) {
	t.Helper()
	switch v := value.(type) {
	case int:
		if v != expected {
			t.Fatalf("expected %d got %d", expected, v)
		}
	case int64:
		if int(v) != expected {
			t.Fatalf("expected %d got %d", expected, v)
		}
	case uint64:
		if int(v) != expected {
			t.Fatalf("expected %d got %d", expected, v)
		}
	case float64:
		if int(v) != expected {
			t.Fatalf("expected %d got %d", expected, int(v))
		}
	default:
		t.Fatalf("unexpected int type %T", value)
	}
}
