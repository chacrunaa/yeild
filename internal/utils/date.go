package utils

import (
	"fmt"
	"log"
	"strconv"
	"strings"
	"time"

	"cloud.google.com/go/civil"
)

// Common supported date formats
var supportedLayouts = []string{
	"2006-01-02",
	"2006/01/02",
	"02.01.2006",
	"02/01/2006",
	"02-01-2006",
	time.RFC3339,
	time.RFC3339Nano,
	"2006-01-02T15:04:05Z07:00",
	"2006-01-02T15:04:05.000Z07:00",
}

// StartOfDay returns the beginning of the calendar day in the time zone of the source time.
func StartOfDay(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, t.Location())
}

// MonthRange returns the first and last day of the specified month.
// Used to obtain the month range for reports, filters, and calculations.
// Returns an error for an invalid month number.
func MonthRange(year int, monthNumber int) (civil.Date, civil.Date, error) {
	if monthNumber < 1 || monthNumber > 12 {
		return civil.Date{}, civil.Date{}, fmt.Errorf("invalid month")
	}

	month := time.Month(monthNumber)

	from := civil.Date{
		Year:  year,
		Month: month,
		Day:   1,
	}

	to := EndOfMonth(from)

	return from, to, nil
}

// EndOfMonth returns the last day of the month for the specified date.
// The logic is based on computing the first day of the next month minus one day.
func EndOfMonth(date civil.Date) civil.Date {
	firstDayOfNextMonth := civil.Date{
		Year:  date.Year,
		Month: date.Month + 1,
		Day:   1,
	}

	// Adjustment for the rollover through December
	if date.Month == time.December {
		firstDayOfNextMonth = civil.Date{
			Year:  date.Year + 1,
			Month: time.January,
			Day:   1,
		}
	}

	lastDayTime := firstDayOfNextMonth.In(time.UTC).Add(-24 * time.Hour)

	return civil.DateOf(lastDayTime)
}

// SameMonth checks whether two dates belong to the same calendar month.
// Used when grouping and comparing periods.
func SameMonth(d1, d2 civil.Date) bool {
	return d1.Year == d2.Year && d1.Month == d2.Month
}

// WeekdaysBetween counts the number of working days (Monday–Friday)
// between two dates inclusive. The order of the dates does not matter.
// Used when calculating vacations, days off, and working periods.
func WeekdaysBetween(from, to civil.Date) int {
	if from.After(to) {
		from, to = to, from
	}

	workingDaysCount := 0
	currentDate := from

	for !currentDate.After(to) {
		weekday := currentDate.In(time.UTC).Weekday()

		if weekday != time.Saturday && weekday != time.Sunday {
			workingDaysCount++
		}

		currentDate = currentDate.AddDays(1)
	}

	return workingDaysCount
}

// ParseDateRange parses a date range from two string values.
// The function uses ParseOrToday, verifies the validity of both dates,
// and also guarantees that the end date is not earlier than the start date.
// On any error it returns two empty civil.Date{}.
func ParseDateRange(fromStr, toStr string) (civil.Date, civil.Date) {
	fromDate := ParseOrToday(fromStr)
	if fromDate.IsZero() {
		log.Printf("ParseDateRange: invalid start date '%s'", fromStr)
		return civil.Date{}, civil.Date{}
	}

	toDate := ParseOrToday(toStr)
	if toDate.IsZero() {
		log.Printf("ParseDateRange: invalid end date '%s'", toStr)
		return civil.Date{}, civil.Date{}
	}

	if toDate.Before(fromDate) {
		log.Printf(
			"ParseDateRange: end date (%s) is earlier than start date (%s)",
			toStr, fromStr,
		)
		return civil.Date{}, civil.Date{}
	}

	return fromDate, toDate
}

// ParseOrToday returns the date parsed from the string,
// or the current date if the string is empty or has an invalid format.
// Used where a date must be guaranteed to be set.
func ParseOrToday(rawDateString string) civil.Date {
	parsedDate, isValid := ParseDateSafe(rawDateString)
	if isValid {
		return parsedDate
	}
	return civil.DateOf(time.Now())
}

// ParseOrZero returns the date parsed from the string,
// or an empty civil.Date{} if the string is invalid.
// Used where the absence of a date is acceptable.
func ParseOrZero(rawDateString string) civil.Date {
	parsedDate, isValid := ParseDateSafe(rawDateString)
	if isValid {
		return parsedDate
	}
	return civil.Date{}
}

// SafeDateString formats a date into the string "DD.MM.YYYY".
// If the value is nil or equals an empty civil.Date{}, an empty string is returned.
// Used when displaying optional or missing dates.
func SafeDateString(dateValue *civil.Date) string {
	if dateValue == nil || dateValue.IsZero() {
		return ""
	}

	return fmt.Sprintf("%02d.%02d.%04d", dateValue.Day, dateValue.Month, dateValue.Year)
}

// ParseDateSafe attempts to convert a string into a civil.Date,
// supporting standard formats, Unix timestamps, and common
// textual date representations. Returns ok=false if parsing is impossible.
func ParseDateSafe(raw string) (civil.Date, bool) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return civil.Date{}, false
	}
	return TryParseDate(trimmed)
}

// CheckDateSafe attempts to convert a string into a civil.Date,
// supporting standard formats, Unix timestamps, and common
// textual date representations. Returns ok=false if parsing is impossible.
func CheckDateSafe(raw string) bool {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return true
	}

	_, ok := TryParseDate(trimmed)
	return ok
}

// ParseAsCivil attempts to recognize a string as a civil.Date (YYYY-MM-DD).
// Used as the most direct and fastest path of date conversion.
// Suitable for strictly formalized input formats.
// Returns the date and a success flag.
func ParseAsCivil(s string) (civil.Date, bool) {
	d, err := civil.ParseDate(s)
	if err != nil {
		return civil.Date{}, false
	}
	return d, true
}

// ParseAsUnix interprets a string as a Unix timestamp.
// Supports seconds and milliseconds (auto-detected by length).
// Convenient for technical data and ApiV1 that use timestamps.
// Returns the converted date and a success flag.
func ParseAsUnix(s string) (civil.Date, bool) {
	ts, err := strconv.ParseInt(s, 10, 64)
	if err != nil {
		return civil.Date{}, false
	}

	if len(s) == 13 { // milliseconds
		ts /= 1000
	}

	t := time.Unix(ts, 0)
	return civil.DateOf(t), true
}

// ParseAsLayouts iterates over the set of supported date/time formats.
// Allows recognizing various common textual representations.
// Used as a flexible alternative to strict parsing.
// Returns the date on the first successful match.
func ParseAsLayouts(s string) (civil.Date, bool) {
	for _, layout := range supportedLayouts {
		t, err := time.Parse(layout, s)
		if err == nil {
			return civil.DateOf(t), true
		}
	}
	return civil.Date{}, false
}

// TryParseDate combines all parsing methods in one place.
// Sequentially attempts to recognize the string in three ways.
// It is the base mechanism for ParseDateSafe and CheckDateSafe.
// Returns the first successfully recognized date.
func TryParseDate(s string) (civil.Date, bool) {
	if d, ok := ParseAsCivil(s); ok {
		return d, true
	}
	if d, ok := ParseAsUnix(s); ok {
		return d, true
	}
	if d, ok := ParseAsLayouts(s); ok {
		return d, true
	}

	return civil.Date{}, false
}

func CheckDateByLayouts(value string) bool {
	value = strings.TrimSpace(value)
	if value == "" {
		return true
	}

	for _, layout := range supportedLayouts {
		if _, err := time.Parse(layout, value); err == nil {
			return true
		}
	}

	return false
}
