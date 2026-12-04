package calendar

import (
	"fmt"
)

// Date represents the game's chronological state.
type Date struct {
	TotalWeeks uint32 `json:"total_weeks"`
	Year       int    `json:"year"`
	Month      int    `json:"month"`        // 1 - 12
	Week       int    `json:"week"`         // 1 - 5 (4-4-5 fiscal calendar)
	WeekOfYear int    `json:"week_of_year"` // 1 - 52
}

// New creates a new Date starting at the specified year and week.
func New(startYear int) Date {
	return Date{
		TotalWeeks: 0,
		Year:       startYear,
		Month:      1,
		Week:       1,
		WeekOfYear: 1,
	}
}

// Advance advances the date by 1 week and returns cadence flags.
func (d *Date) Advance() (isMonthEnd bool, isQuarterEnd bool, isYearEnd bool) {
	d.TotalWeeks++
	d.WeekOfYear++

	weeksInMonth := 4
	if d.Month%3 == 0 {
		weeksInMonth = 5
	}
	if d.Week >= weeksInMonth {
		d.Week = 1
		d.Month++
		isMonthEnd = true

		if (d.Month-1)%3 == 0 {
			isQuarterEnd = true
		}

		if d.Month > 12 {
			d.Month = 1
			d.Year++
			d.WeekOfYear = 1
			isYearEnd = true
			isQuarterEnd = true
		}
	} else {
		d.Week++
	}

	return isMonthEnd, isQuarterEnd, isYearEnd
}

// MonthName returns the three-letter Portuguese abbreviation of the month.
func (d Date) MonthName() string {
	months := []string{
		"JAN", "FEV", "MAR", "ABR", "MAI", "JUN",
		"JUL", "AGO", "SET", "OUT", "NOV", "DEZ",
	}
	if d.Month >= 1 && d.Month <= 12 {
		return months[d.Month-1]
	}
	return "DES"
}

// String returns formatted calendar date in Portuguese.
func (d Date) String() string {
	day := (d.Week-1)*7 + 1
	if day > 28 {
		day = 28
	}
	return fmt.Sprintf("%02d %s %d (Sem %d)", day, d.MonthName(), d.Year, d.WeekOfYear)
}

// ShortString returns a short date string.
func (d Date) ShortString() string {
	day := (d.Week-1)*7 + 1
	if day > 28 {
		day = 28
	}
	return fmt.Sprintf("%02d %s %d", day, d.MonthName(), d.Year)
}
