# Weekly Repeat Weekday Selection — Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Let `--repeat=week` repeat on specific weekdays (e.g. `mon,wed,fri`, plus `weekdays`/`weekends` aliases) for `add` / `update` / `add-project` / `update-project`.

**Architecture:** Things stores a weekly recurrence as a plist whose `of` array holds one `{"wd":N}` entry per weekday. Today the code emits a single entry derived from the anchor's weekday. We add a `Weekdays []time.Weekday` field to `repeat.Spec`, emit one `of` entry per selected weekday, extend the `schedule`-mode next-date calc, and wire a new `--repeat-weekday` flag through `parseRepeatSpec`. Writes reuse the existing direct-DB path (`ApplyRepeatRule`); no URL-scheme change.

**Tech Stack:** Go, `howett.net/plist`, `spf13/cobra`, `modernc.org/sqlite`.

**Branch:** All work happens on `feat/issue-6-weekly-repeat-weekday` (already created). Spec: `docs/superpowers/specs/2026-05-31-weekly-repeat-weekday-design.md`.

**Weekday encoding:** Go `time.Weekday()` — `Sunday=0, Monday=1, …, Saturday=6`. `weekdays` alias = Mon–Fri; `weekends` alias = Sat,Sun. Parsed result is de-duplicated and sorted ascending by the numeric weekday (so `weekends` → `[Sunday, Saturday]`).

---

## File Structure

| File | Responsibility | Change |
|---|---|---|
| `internal/repeat/weekday.go` | Parse weekday tokens/aliases → `[]time.Weekday` | Create |
| `internal/repeat/weekday_test.go` | Unit tests for the parser | Create |
| `internal/repeat/repeat.go` | `Spec.Weekdays`; multi-weekday `of`; schedule-mode next date | Modify |
| `internal/repeat/repeat_test.go` | Tests for multi-weekday `of` + schedule next | Modify |
| `internal/cli/repeat_flags.go` | `--repeat-weekday` flag + parse/validate wiring | Modify |
| `internal/cli/repeat_flags_test.go` | Tests for flag parsing | Create |
| `internal/cli/helptext.go` | Document `--repeat-weekday` in 3 help blocks | Modify |
| `skills/things/SKILL.md` | Agent guidance mirror | Modify |

---

## Task 1: Weekday parser in the `repeat` package

**Files:**
- Create: `internal/repeat/weekday.go`
- Test: `internal/repeat/weekday_test.go`

- [ ] **Step 1: Write the failing tests**

Create `internal/repeat/weekday_test.go`:

```go
package repeat

import (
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
	if _, err := ParseWeekdays([]string{"funday"}); err == nil {
		t.Fatalf("expected error for invalid weekday")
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
```

- [ ] **Step 2: Run tests to verify they fail**

Run: `go test ./internal/repeat/ -run TestParseWeekdays`
Expected: FAIL — `undefined: ParseWeekdays`.

- [ ] **Step 3: Write minimal implementation**

Create `internal/repeat/weekday.go`:

```go
package repeat

import (
	"fmt"
	"sort"
	"strings"
	"time"
)

var weekdayTokens = map[string]time.Weekday{
	"sun": time.Sunday, "sunday": time.Sunday,
	"mon": time.Monday, "monday": time.Monday,
	"tue": time.Tuesday, "tuesday": time.Tuesday,
	"wed": time.Wednesday, "wednesday": time.Wednesday,
	"thu": time.Thursday, "thursday": time.Thursday,
	"fri": time.Friday, "friday": time.Friday,
	"sat": time.Saturday, "saturday": time.Saturday,
}

// ParseWeekdays parses weekday tokens — abbreviations (mon..sun), full names
// (monday..sunday), or the aliases "weekdays" (Mon–Fri) and "weekends"
// (Sat,Sun) — into a de-duplicated slice sorted ascending by time.Weekday.
func ParseWeekdays(tokens []string) ([]time.Weekday, error) {
	set := map[time.Weekday]bool{}
	for _, raw := range tokens {
		token := strings.ToLower(strings.TrimSpace(raw))
		if token == "" {
			continue
		}
		switch token {
		case "weekdays":
			for _, d := range []time.Weekday{time.Monday, time.Tuesday, time.Wednesday, time.Thursday, time.Friday} {
				set[d] = true
			}
		case "weekends":
			set[time.Saturday] = true
			set[time.Sunday] = true
		default:
			d, ok := weekdayTokens[token]
			if !ok {
				return nil, fmt.Errorf("invalid weekday %q (use mon..sun, weekdays, or weekends)", raw)
			}
			set[d] = true
		}
	}
	if len(set) == 0 {
		return nil, fmt.Errorf("no weekdays provided")
	}
	days := make([]time.Weekday, 0, len(set))
	for d := range set {
		days = append(days, d)
	}
	sort.Slice(days, func(i, j int) bool { return days[i] < days[j] })
	return days, nil
}
```

- [ ] **Step 4: Run tests to verify they pass**

Run: `go test ./internal/repeat/ -run TestParseWeekdays -v`
Expected: PASS (5 tests).

- [ ] **Step 5: Commit**

```bash
git add internal/repeat/weekday.go internal/repeat/weekday_test.go
git commit -m "feat: add weekday token parser for repeat rules" -m "Co-Authored-By: Claude Opus 4.8 (1M context) <noreply@anthropic.com>"
```

---

## Task 2: `Spec.Weekdays` + multi-weekday `of` array

**Files:**
- Modify: `internal/repeat/repeat.go` (`Spec` struct ~lines 30-38; `offsetsFor` ~lines 261-274; `BuildUpdate` call site ~line 81)
- Test: `internal/repeat/repeat_test.go`

- [ ] **Step 1: Write the failing test**

Append to `internal/repeat/repeat_test.go`:

```go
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
```

- [ ] **Step 2: Run test to verify it fails**

Run: `go test ./internal/repeat/ -run TestBuildUpdateWeeklyMultipleWeekdays`
Expected: FAIL — `unknown field 'Weekdays' in struct literal`.

- [ ] **Step 3: Write the implementation**

In `internal/repeat/repeat.go`, add the `Weekdays` field to `Spec`:

```go
// Spec defines the recurrence configuration for a repeating item.
type Spec struct {
	Mode           Mode
	Unit           Unit
	Every          int
	Anchor         time.Time
	EndDate        *time.Time
	DeadlineOffset *int
	Weekdays       []time.Weekday
}
```

Change the `offsetsFor` call in `BuildUpdate` (currently `offsets, err := offsetsFor(anchor, spec.Unit)`):

```go
	offsets, err := offsetsFor(anchor, spec.Unit, spec.Weekdays)
```

Replace `offsetsFor` with:

```go
func offsetsFor(anchor time.Time, unit Unit, weekdays []time.Weekday) ([]map[string]int, error) {
	switch unit {
	case UnitDay:
		return []map[string]int{{"dy": 0}}, nil
	case UnitWeek:
		if len(weekdays) > 0 {
			offsets := make([]map[string]int, 0, len(weekdays))
			for _, d := range weekdays {
				offsets = append(offsets, map[string]int{"wd": int(d)})
			}
			return offsets, nil
		}
		return []map[string]int{{"wd": int(anchor.Weekday())}}, nil
	case UnitMonth:
		return []map[string]int{{"dy": anchor.Day() - 1}}, nil
	case UnitYear:
		return []map[string]int{{"dy": anchor.Day() - 1, "mo": int(anchor.Month()) - 1}}, nil
	default:
		return nil, fmt.Errorf("unsupported repeat unit")
	}
}
```

- [ ] **Step 4: Run tests to verify they pass (incl. regression)**

Run: `go test ./internal/repeat/ -v`
Expected: PASS — the new test plus the existing `TestBuildUpdateWeeklySchedule` (which has no `Weekdays` and still asserts a single `wd == anchor.Weekday()`).

- [ ] **Step 5: Commit**

```bash
git add internal/repeat/repeat.go internal/repeat/repeat_test.go
git commit -m "feat: emit one of-entry per selected weekday for weekly repeats" -m "Co-Authored-By: Claude Opus 4.8 (1M context) <noreply@anthropic.com>"
```

---

## Task 3: `schedule`-mode next date for multiple weekdays

**Files:**
- Modify: `internal/repeat/repeat.go` (`nextScheduleDate` ~lines 153-186; `BuildUpdate` call site ~line 126; add `nextWeeklyWeekday` + `weekStart` helpers)
- Test: `internal/repeat/repeat_test.go`

- [ ] **Step 1: Write the failing test**

Append to `internal/repeat/repeat_test.go`:

```go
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
```

- [ ] **Step 2: Run test to verify it fails**

Run: `go test ./internal/repeat/ -run TestBuildUpdateWeeklyScheduleMultipleWeekdays`
Expected: FAIL — next date computed from the single anchor weekday (Tuesday), not Wednesday.

- [ ] **Step 3: Write the implementation**

In `BuildUpdate`, change the schedule-mode call (currently `nextScheduleDate(anchor, startDate, spec.Unit, spec.Every)`):

```go
		nextDate, err := nextScheduleDate(anchor, startDate, spec.Unit, spec.Every, spec.Weekdays)
```

Update the `nextScheduleDate` signature and its `UnitWeek` case:

```go
func nextScheduleDate(anchor, start time.Time, unit Unit, every int, weekdays []time.Weekday) (time.Time, error) {
	if every <= 0 {
		return time.Time{}, fmt.Errorf("repeat interval must be >= 1")
	}
	anchor = normalizeDate(anchor)
	start = normalizeDate(start)
	if start.Before(anchor) {
		start = anchor
	}
	switch unit {
	case UnitDay:
		diff := daysBetween(anchor, start)
		steps := diff / every
		if diff%every != 0 {
			steps++
		}
		return anchor.AddDate(0, 0, steps*every), nil
	case UnitWeek:
		if len(weekdays) > 0 {
			return nextWeeklyWeekday(anchor, start, every, weekdays), nil
		}
		daysUntil := (int(anchor.Weekday()) - int(start.Weekday()) + 7) % 7
		candidate := start.AddDate(0, 0, daysUntil)
		weeksBetween := daysBetween(anchor, candidate) / 7
		remainder := weeksBetween % every
		if remainder != 0 {
			candidate = candidate.AddDate(0, 0, (every-remainder)*7)
		}
		return candidate, nil
	case UnitMonth:
		return nextMonthly(anchor, start, every), nil
	case UnitYear:
		return nextYearly(anchor, start, every), nil
	default:
		return time.Time{}, fmt.Errorf("unsupported repeat unit")
	}
}

// nextWeeklyWeekday finds the first date on or after start that falls on one of
// the selected weekdays inside an active week (whole weeks from the anchor's
// week are a multiple of every).
func nextWeeklyWeekday(anchor, start time.Time, every int, weekdays []time.Weekday) time.Time {
	set := map[time.Weekday]bool{}
	for _, d := range weekdays {
		set[d] = true
	}
	anchorWeek := weekStart(anchor)
	for i := 0; i < 366; i++ {
		candidate := start.AddDate(0, 0, i)
		if !set[candidate.Weekday()] {
			continue
		}
		weeks := daysBetween(anchorWeek, weekStart(candidate)) / 7
		if weeks >= 0 && weeks%every == 0 {
			return candidate
		}
	}
	return start
}

// weekStart returns the Sunday of the week containing t (midnight).
func weekStart(t time.Time) time.Time {
	t = normalizeDate(t)
	return t.AddDate(0, 0, -int(t.Weekday()))
}
```

- [ ] **Step 4: Run tests to verify they pass**

Run: `go test ./internal/repeat/ -v`
Expected: PASS — new schedule test plus all existing repeat tests.

- [ ] **Step 5: Commit**

```bash
git add internal/repeat/repeat.go internal/repeat/repeat_test.go
git commit -m "feat: compute schedule-mode next date across multiple weekdays" -m "Co-Authored-By: Claude Opus 4.8 (1M context) <noreply@anthropic.com>"
```

---

## Task 4: CLI `--repeat-weekday` flag wiring

**Files:**
- Modify: `internal/cli/repeat_flags.go` (`RepeatOptions`, `addRepeatFlags`, `parseRepeatSpec`)
- Test: `internal/cli/repeat_flags_test.go` (create)

- [ ] **Step 1: Write the failing tests**

Create `internal/cli/repeat_flags_test.go`:

```go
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
```

- [ ] **Step 2: Run tests to verify they fail**

Run: `go test ./internal/cli/ -run TestParseRepeatSpecWeekday`
Expected: FAIL — `unknown flag: --repeat-weekday`.

- [ ] **Step 3: Write the implementation**

In `internal/cli/repeat_flags.go`, add the field to `RepeatOptions`:

```go
// RepeatOptions captures CLI repeat flags before parsing.
type RepeatOptions struct {
	Rule           string
	Mode           string
	Every          int
	Start          string
	Until          string
	DeadlineOffset int
	Weekdays       []string
	Clear          bool
}
```

Register the flag in `addRepeatFlags` (after the `--repeat-deadline` line):

```go
	flags.StringSliceVar(&opts.Weekdays, "repeat-weekday", nil, "Weekdays for weekly repeats: mon..sun, weekdays, weekends (comma-separated)")
```

In `parseRepeatSpec`, add `--repeat-weekday` to the clear-conflict check:

```go
	if opts.Clear {
		if opts.Rule != "" ||
			cmd.Flags().Changed("repeat-mode") ||
			cmd.Flags().Changed("repeat-every") ||
			cmd.Flags().Changed("repeat-start") ||
			cmd.Flags().Changed("repeat-until") ||
			cmd.Flags().Changed("repeat-deadline") ||
			cmd.Flags().Changed("repeat-weekday") {
			return RepeatSpec{}, fmt.Errorf("Error: --repeat-clear cannot be combined with other repeat flags")
		}
		return RepeatSpec{Enabled: true, Clear: true}, nil
	}
```

Add it to the `changed` check:

```go
	changed := opts.Rule != "" ||
		cmd.Flags().Changed("repeat-mode") ||
		cmd.Flags().Changed("repeat-every") ||
		cmd.Flags().Changed("repeat-start") ||
		cmd.Flags().Changed("repeat-until") ||
		cmd.Flags().Changed("repeat-deadline") ||
		cmd.Flags().Changed("repeat-weekday")
```

After `unit` is parsed (after the `unit, err := repeat.ParseUnit(opts.Rule)` block) and before building `spec`, parse and validate weekdays:

```go
	var weekdays []time.Weekday
	if cmd.Flags().Changed("repeat-weekday") {
		if unit != repeat.UnitWeek {
			return RepeatSpec{}, fmt.Errorf("Error: --repeat-weekday is only valid with --repeat=week")
		}
		parsed, err := repeat.ParseWeekdays(opts.Weekdays)
		if err != nil {
			return RepeatSpec{}, fmt.Errorf("Error: %v", err)
		}
		weekdays = parsed
	}
```

Add `Weekdays` to the returned spec:

```go
	spec := repeat.Spec{
		Mode:           mode,
		Unit:           unit,
		Every:          opts.Every,
		Anchor:         anchor,
		EndDate:        until,
		DeadlineOffset: deadlineOffset,
		Weekdays:       weekdays,
	}
```

- [ ] **Step 4: Run tests to verify they pass**

Run: `go test ./internal/cli/ -run TestParseRepeatSpecWeekday -v`
Expected: PASS (4 tests).

- [ ] **Step 5: Commit**

```bash
git add internal/cli/repeat_flags.go internal/cli/repeat_flags_test.go
git commit -m "feat: add --repeat-weekday flag for weekly repeats" -m "Co-Authored-By: Claude Opus 4.8 (1M context) <noreply@anthropic.com>"
```

---

## Task 5: Help text, docs sync, full test, live verification

**Files:**
- Modify: `internal/cli/helptext.go` (3 blocks: ~line 1692, ~line 1838, ~line 2173)
- Modify: `skills/things/SKILL.md`

- [ ] **Step 1: Update the three help blocks**

In `internal/cli/helptext.go`, insert the following block immediately after each `--repeat-deadline` entry. The three sites are disambiguated by the line that follows them (`--titles`, `--todo`, `--repeat-clear`).

Block to insert (same text at all three sites):

```
  --repeat-weekday=DAYS
    For weekly repeats, the weekdays to repeat on (comma-separated):
    mon,tue,wed,thu,fri,sat,sun, or the aliases weekdays / weekends.
    Only valid with --repeat=week.

```

Site 1 (add) — insert between these existing lines:
```
  --repeat-deadline=DAYS
    Add repeating deadlines; each copy appears in Today DAYS earlier.

  --titles=TITLE1[,TITLE2,TITLE3...]
```

Site 2 (add-project) — insert between:
```
  --repeat-deadline=DAYS
    Add repeating deadlines; each copy appears in Today DAYS earlier.

  --todo=TITLE
```

Site 3 (update) — insert between:
```
  --repeat-deadline=DAYS
    Add repeating deadlines; each copy appears in Today DAYS earlier.

  --repeat-clear
```

- [ ] **Step 2: Build and run the full test suite**

Run: `make build && make test`
Expected: binary builds; all tests pass. If a help golden/snapshot test fails, update its expected fixture to include the new `--repeat-weekday` lines, then re-run.

- [ ] **Step 3: Commit help + any fixture updates**

```bash
git add internal/cli/helptext.go
git commit -m "docs: document --repeat-weekday in command help" -m "Co-Authored-By: Claude Opus 4.8 (1M context) <noreply@anthropic.com>"
```

- [ ] **Step 4: Sync the in-repo skill mirror**

Open `skills/things/SKILL.md`, find the repeat section, and add a line documenting `--repeat-weekday` (weekly only; `mon,wed,fri` or `weekdays`/`weekends`). Also update `../agent-scripts/archived-skills/things/SKILL.md` if that path exists; if it does not, note this in the final report (per CLAUDE.md the two copies must stay in sync).

```bash
git add skills/things/SKILL.md
git commit -m "docs: mirror --repeat-weekday guidance into things skill" -m "Co-Authored-By: Claude Opus 4.8 (1M context) <noreply@anthropic.com>"
```

- [ ] **Step 5: Live verification against real Things (CLAUDE.md write-path requirement)**

Environment is confirmed available (Things 3 installed, DB writable). `THINGS_AUTH_TOKEN` is unset but not needed (repeat writes go through the direct-DB path; `add` uses the URL scheme which needs no token).

```bash
./bin/things add "things3-cli test weekday" --repeat=week --repeat-weekday=mon,wed,fri
```

Then verify and clean up:
1. In Things 3, open the template "things3-cli test weekday" and confirm its repeat shows **Mon / Wed / Fri** (or that the next generated instances land on those weekdays).
2. Delete the test item (in Things, move it to Trash; or use the CLI's trash/delete command). Confirm it is gone.
3. Record in the final report exactly what was created, what was observed, and that cleanup happened. If verification could not run, say so explicitly.

- [ ] **Step 6: Push and open the PR (confirm with the user first)**

This step is outward-facing — confirm before running.

```bash
git push -u origin feat/issue-6-weekly-repeat-weekday
gh pr create --base main --title "feat: weekday selection for weekly repeating tasks (#6)" --body "$(cat <<'EOF'
Implements #6: `--repeat=week` can now target specific weekdays.

## What
- New `--repeat-weekday` flag on add/update/add-project/update-project.
- Comma-separated `mon..sun` plus `weekdays` / `weekends` aliases; de-duped and sorted.
- Emits one `of` entry per weekday; schedule-mode next date spans multiple weekdays.
- Backward compatible: omitting the flag keeps the anchor-weekday behavior.

## Testing
- Unit tests for the parser, multi-weekday `of`, schedule next date, and flag wiring.
- Live-verified against Things 3 (see commit/PR notes).

🤖 Generated with [Claude Code](https://claude.com/claude-code)
EOF
)"
```

---

## Self-Review

**Spec coverage:**
- §3 interface (`--repeat-weekday`, aliases, week-only, backward compat) → Tasks 4 (flag/validation) + 2 (backward-compat regression).
- §4 components (repeat_flags, repeat.go, helptext, skill mirror) → Tasks 4, 2/3, 5, 5.
- §5 data flow (`of` array) → Task 2.
- §6 schedule-mode next date → Task 3.
- §7 error handling (non-week, invalid token, empty, alias mixing) → Task 1 (invalid/empty) + Task 4 (non-week/clear conflict); alias mixing covered by Task 1 `TestParseWeekdaysMixedDedupSorted`.
- §8 testing incl. live verification → every task's tests + Task 5 Step 5.
- §9 decisions (encoding, mixing, omit=unchanged, direct-DB) → encoded in Tasks 1-4.

**Placeholder scan:** No TBD/TODO; every code step shows full code; help text and PR body are literal.

**Type consistency:** `ParseWeekdays([]string) ([]time.Weekday, error)`, `Spec.Weekdays []time.Weekday`, `offsetsFor(anchor, unit, weekdays)`, `nextScheduleDate(anchor, start, unit, every, weekdays)`, `nextWeeklyWeekday(anchor, start, every, weekdays)`, `weekStart(t)` — names/signatures match across Tasks 1-4.
