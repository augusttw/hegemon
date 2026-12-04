package calendar_test

import (
	"hegemon/internal/calendar"
	"testing"
)

func TestCalendar_Advance(t *testing.T) {
	cal := calendar.New(2030)
	if cal.Year != 2030 || cal.Month != 1 || cal.Week != 1 {
		t.Fatalf("unexpected start date: %v", cal)
	}

	// Advance 4 weeks -> completes month 1 and enters month 2
	cal.Advance()
	cal.Advance()
	cal.Advance()
	isMonth, isQuarter, isYear := cal.Advance()
	if !isMonth || cal.Month != 2 || cal.Week != 1 {
		t.Fatalf("expected month end: isMonth=%v month=%d week=%d", isMonth, cal.Month, cal.Week)
	}
	if isQuarter || isYear {
		t.Fatalf("unexpected quarter or year end at month 2")
	}

	// Advance until year end (52 weeks in a 4-4-5 fiscal calendar).
	var monthEnds, quarterEnds, yearEnds int
	for i := 0; i < 48; i++ {
		m, q, y := cal.Advance()
		if m {
			monthEnds++
		}
		if q {
			quarterEnds++
		}
		if y {
			yearEnds++
		}
	}

	if yearEnds != 1 {
		t.Fatalf("expected 1 year end, got %d", yearEnds)
	}
	if cal.Year != 2031 {
		t.Fatalf("expected year 2031, got %d", cal.Year)
	}
	if cal.TotalWeeks != 52 || cal.WeekOfYear != 1 {
		t.Fatalf("expected exact 52-week rollover, got total=%d weekOfYear=%d", cal.TotalWeeks, cal.WeekOfYear)
	}
	if monthEnds != 11 || quarterEnds != 4 {
		t.Fatalf("unexpected cadence after January: monthEnds=%d quarterEnds=%d", monthEnds, quarterEnds)
	}
}
