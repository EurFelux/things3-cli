package cli

import (
	"testing"
	"time"

	"github.com/spf13/cobra"
)

func parseWeekdayFlags(t *testing.T, args []string) (RepeatSpec, error) {
	t.Helper()
	cmd := &cobra.Command{}
	var opts RepeatOptions
	addRepeatFlags(cmd, &opts, true)
	if err := cmd.ParseFlags(args); err != nil {
		t.Fatalf("ParseFlags failed: %v", err)
	}
	return parseRepeatSpec(cmd, opts)
}

func TestParseRepeatSpecWeekdays(t *testing.T) {
	spec, err := parseWeekdayFlags(t, []string{"--repeat=week", "--repeat-weekday=mon,wed,fri"})
	if err != nil {
		t.Fatalf("parseRepeatSpec failed: %v", err)
	}
	if !spec.Enabled {
		t.Fatalf("expected enabled spec")
	}
	want := []time.Weekday{time.Monday, time.Wednesday, time.Friday}
	if len(spec.Spec.Weekdays) != len(want) {
		t.Fatalf("got %v want %v", spec.Spec.Weekdays, want)
	}
	for i := range want {
		if spec.Spec.Weekdays[i] != want[i] {
			t.Fatalf("at %d got %v want %v", i, spec.Spec.Weekdays[i], want[i])
		}
	}
}

func TestParseRepeatSpecWeekdayAlias(t *testing.T) {
	spec, err := parseWeekdayFlags(t, []string{"--repeat=week", "--repeat-weekday=weekends"})
	if err != nil {
		t.Fatalf("parseRepeatSpec failed: %v", err)
	}
	want := []time.Weekday{time.Sunday, time.Saturday}
	if len(spec.Spec.Weekdays) != len(want) {
		t.Fatalf("got %v want %v", spec.Spec.Weekdays, want)
	}
	for i := range want {
		if spec.Spec.Weekdays[i] != want[i] {
			t.Fatalf("at %d got %v want %v", i, spec.Spec.Weekdays[i], want[i])
		}
	}
}

func TestParseRepeatSpecWeekdayInvalidToken(t *testing.T) {
	if _, err := parseWeekdayFlags(t, []string{"--repeat=week", "--repeat-weekday=funday"}); err == nil {
		t.Fatalf("expected error for invalid weekday token")
	}
}

func TestParseRepeatSpecWeekdayRequiresWeek(t *testing.T) {
	if _, err := parseWeekdayFlags(t, []string{"--repeat=day", "--repeat-weekday=mon"}); err == nil {
		t.Fatalf("expected error: weekday requires week")
	}
}

func TestParseRepeatSpecWeekdayClearConflict(t *testing.T) {
	if _, err := parseWeekdayFlags(t, []string{"--repeat-clear", "--repeat-weekday=mon"}); err == nil {
		t.Fatalf("expected error: weekday cannot combine with clear")
	}
}
