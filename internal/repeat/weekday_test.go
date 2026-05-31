package repeat

import (
	"strings"
	"testing"
	"time"
)

func TestParseWeekdaysAbbrev(t *testing.T) {
	got, err := ParseWeekdays([]string{"mon", "wed", "fri"})
	if err != nil {
		t.Fatalf("ParseWeekdays failed: %v", err)
	}
	assertWeekdays(t, got, []time.Weekday{time.Monday, time.Wednesday, time.Friday})
}

func TestParseWeekdaysAliases(t *testing.T) {
	weekdays, err := ParseWeekdays([]string{"weekdays"})
	if err != nil {
		t.Fatalf("weekdays alias failed: %v", err)
	}
	assertWeekdays(t, weekdays, []time.Weekday{time.Monday, time.Tuesday, time.Wednesday, time.Thursday, time.Friday})

	weekends, err := ParseWeekdays([]string{"weekends"})
	if err != nil {
		t.Fatalf("weekends alias failed: %v", err)
	}
	// Sunday=0 sorts before Saturday=6, so ascending order is [Sunday, Saturday].
	assertWeekdays(t, weekends, []time.Weekday{time.Sunday, time.Saturday})
}

func TestParseWeekdaysMixedDedupSorted(t *testing.T) {
	got, err := ParseWeekdays([]string{"weekdays", "sat", "mon", "monday"})
	if err != nil {
		t.Fatalf("mixed failed: %v", err)
	}
	assertWeekdays(t, got, []time.Weekday{time.Monday, time.Tuesday, time.Wednesday, time.Thursday, time.Friday, time.Saturday})
}

func TestParseWeekdaysInvalid(t *testing.T) {
	_, err := ParseWeekdays([]string{"funday"})
	if err == nil {
		t.Fatalf("expected error for invalid weekday")
	}
	if !strings.Contains(err.Error(), "funday") {
		t.Fatalf("expected error to mention the invalid token, got %q", err.Error())
	}
}

func TestParseWeekdaysEmpty(t *testing.T) {
	if _, err := ParseWeekdays([]string{"", "  "}); err == nil {
		t.Fatalf("expected error for empty weekdays")
	}
}

func assertWeekdays(t *testing.T, got, want []time.Weekday) {
	t.Helper()
	if len(got) != len(want) {
		t.Fatalf("length mismatch: got %v want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("at %d: got %v want %v (full got %v)", i, got[i], want[i], got)
		}
	}
}
