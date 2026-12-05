package recurring

import "time"

// Date math on calendar days (UTC midnight, like every date column in the fork).

func day(t time.Time) time.Time {
	t = t.UTC()
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC)
}

func daysIn(y int, m time.Month) int {
	return time.Date(y, m+1, 0, 0, 0, 0, 0, time.UTC).Day()
}

// addMonths moves d by n months, landing on dayOfMonth or the month's last day when the month
// is shorter (Jan 31 + 1 month = Feb 28/29), never spilling into the next month as AddDate does.
func addMonths(d time.Time, n, dayOfMonth int) time.Time {
	total := int(d.Month()) - 1 + n
	y := d.Year() + total/12
	m := time.Month(total%12 + 1)
	if total%12 < 0 { // n is never negative here, but stay correct
		y--
		m += 12
	}
	return time.Date(y, m, min(dayOfMonth, daysIn(y, m)), 0, 0, 0, 0, time.UTC)
}

// add moves d forward by k intervals of n units. Months and years keep dayOfMonth (clamped).
func add(d time.Time, k, n int, unit string, dayOfMonth int) time.Time {
	switch unit {
	case UnitDay:
		return d.AddDate(0, 0, k*n)
	case UnitWeek:
		return d.AddDate(0, 0, 7*k*n)
	case UnitMonth:
		return addMonths(d, k*n, dayOfMonth)
	case UnitYear:
		return addMonths(d, 12*k*n, dayOfMonth)
	}
	return d
}

// maxSteps bounds the search for the next fixed occurrence (daily for ~270 years).
const maxSteps = 100_000

// fixedAfter returns the first occurrence of the series starting at anchor that falls strictly
// after `after`. Counting from the anchor (not from the previous occurrence) keeps month-end
// series on the 31st/30th/28th instead of drifting to the 28th for good.
func fixedAfter(anchor time.Time, n int, unit string, after time.Time) time.Time {
	anchor, after = day(anchor), day(after)
	if anchor.After(after) {
		return anchor
	}
	for k := 1; k <= maxSteps; k++ {
		if c := add(anchor, k, n, unit, anchor.Day()); c.After(after) {
			return c
		}
	}
	return add(after, 1, n, unit, after.Day())
}

// NextAfterCompletion is the next due date once the open entry is completed on `done`.
//   - completion: one interval after the completion date.
//   - fixed: the next occurrence of the series after both the due date and the completion
//     date (work done late doesn't create an already-overdue entry).
func NextAfterCompletion(s Schedule, done time.Time) time.Time {
	done = day(done)
	if s.Anchor == AnchorFixed {
		after := day(s.NextDate)
		if done.After(after) {
			after = done
		}
		return fixedAfter(s.AnchorDate, s.IntervalN, s.IntervalUnit, after)
	}
	return add(done, 1, s.IntervalN, s.IntervalUnit, done.Day())
}

// NextAfterSkip is the next due date when the current one is skipped.
func NextAfterSkip(s Schedule) time.Time {
	if s.Anchor == AnchorFixed {
		return fixedAfter(s.AnchorDate, s.IntervalN, s.IntervalUnit, s.NextDate)
	}
	next := day(s.NextDate)
	return add(next, 1, s.IntervalN, s.IntervalUnit, next.Day())
}
