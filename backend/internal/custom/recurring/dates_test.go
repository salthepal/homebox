package recurring

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func d(y int, m time.Month, dd int) time.Time { return time.Date(y, m, dd, 0, 0, 0, 0, time.UTC) }

func TestXRecurringAddMonthsClamps(t *testing.T) {
	assert.Equal(t, d(2027, 2, 28), addMonths(d(2027, 1, 31), 1, 31))
	assert.Equal(t, d(2028, 2, 29), addMonths(d(2028, 1, 31), 1, 31), "leap year")
	assert.Equal(t, d(2027, 4, 30), addMonths(d(2027, 3, 31), 1, 31))
	assert.Equal(t, d(2028, 1, 15), addMonths(d(2027, 11, 15), 2, 15), "year rollover")
	assert.Equal(t, d(2028, 2, 29), addMonths(d(2024, 2, 29), 48, 29))
	assert.Equal(t, d(2025, 2, 28), addMonths(d(2024, 2, 29), 12, 29))
}

func TestXRecurringFixedSeriesDoesNotDrift(t *testing.T) {
	s := Schedule{Anchor: AnchorFixed, IntervalN: 1, IntervalUnit: UnitMonth, AnchorDate: d(2027, 1, 31), NextDate: d(2027, 1, 31)}
	var got []time.Time
	for range 4 {
		s.NextDate = NextAfterCompletion(s, s.NextDate)
		got = append(got, s.NextDate)
	}
	assert.Equal(t, []time.Time{d(2027, 2, 28), d(2027, 3, 31), d(2027, 4, 30), d(2027, 5, 31)}, got)
}

func TestXRecurringNext(t *testing.T) {
	completion := Schedule{Anchor: AnchorCompletion, IntervalN: 3, IntervalUnit: UnitMonth, NextDate: d(2027, 3, 1), AnchorDate: d(2027, 3, 1)}
	assert.Equal(t, d(2027, 6, 10), NextAfterCompletion(completion, d(2027, 3, 10)), "from the completion date")
	assert.Equal(t, d(2027, 5, 25), NextAfterCompletion(completion, d(2027, 2, 25)), "early completion counts too")
	assert.Equal(t, d(2027, 6, 1), NextAfterSkip(completion))

	fixed := Schedule{Anchor: AnchorFixed, IntervalN: 1, IntervalUnit: UnitMonth, NextDate: d(2027, 3, 1), AnchorDate: d(2027, 1, 1)}
	assert.Equal(t, d(2027, 4, 1), NextAfterCompletion(fixed, d(2027, 3, 3)))
	assert.Equal(t, d(2027, 4, 1), NextAfterCompletion(fixed, d(2027, 2, 20)), "early: still the occurrence after the due date")
	assert.Equal(t, d(2027, 6, 1), NextAfterCompletion(fixed, d(2027, 5, 12)), "late: no already-overdue entry")
	assert.Equal(t, d(2027, 4, 1), NextAfterSkip(fixed))

	weekly := Schedule{Anchor: AnchorCompletion, IntervalN: 2, IntervalUnit: UnitWeek, NextDate: d(2027, 1, 1)}
	assert.Equal(t, d(2027, 1, 19), NextAfterCompletion(weekly, d(2027, 1, 5)))
	yearly := Schedule{Anchor: AnchorFixed, IntervalN: 1, IntervalUnit: UnitYear, NextDate: d(2028, 2, 29), AnchorDate: d(2028, 2, 29)}
	assert.Equal(t, d(2029, 2, 28), NextAfterSkip(yearly))
	daily := Schedule{Anchor: AnchorFixed, IntervalN: 10, IntervalUnit: UnitDay, NextDate: d(2027, 1, 1), AnchorDate: d(2027, 1, 1)}
	assert.Equal(t, d(2027, 1, 11), NextAfterCompletion(daily, d(2027, 1, 1)))
}
