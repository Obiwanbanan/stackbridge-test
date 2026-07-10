package date

import (
	"fmt"
	"strings"
	"time"
)

const monthYearLayout = "01-2006"

func ParseMonthYear(s string) (time.Time, error) {
	t, err := time.Parse(monthYearLayout, strings.TrimSpace(s))
	if err != nil {
		return time.Time{}, fmt.Errorf("invalid month-year %q, expected MM-YYYY", s)
	}
	return t, nil
}

func FormatMonthYear(t time.Time) string {
	return t.Format(monthYearLayout)
}
