package datemodels

import "time"

func Fields(t time.Time) (int, time.Month, int, int, int, int, int, time.Weekday, int) {
	return t.Year(), t.Month(), t.Day(), t.Hour(), t.Minute(), t.Second(), t.Nanosecond(), t.Weekday(), t.YearDay()
}

func Parts(t time.Time) (int, time.Month, int, int, int, int) {
	y, m, d := t.Date()
	h, mi, s := t.Clock()
	return y, m, d, h, mi, s
}

func Make(y int, m time.Month, d int) time.Time {
	return time.Date(y, m, d, 12, 0, 0, 0, time.UTC)
}

func Local() time.Time {
	return time.Date(2024, time.February, 29, 0, 0, 0, 0, time.Local)
}

func Shift(t time.Time, d time.Duration) (time.Time, time.Time, time.Time) {
	return t.AddDate(1, 2, 3), t.Truncate(d), t.Round(d)
}

func Text(t time.Time, layout string) (string, string) {
	return t.Format(time.RFC3339), t.Format(layout)
}

func Zone(t time.Time, loc *time.Location) (time.Time, time.Time, time.Time, int) {
	return t.UTC(), t.Local(), t.In(loc), t.Compare(t)
}

func Names(t time.Time) (string, string) {
	return t.Month().String(), t.Weekday().String()
}

func Weekend(t time.Time) bool {
	switch t.Weekday() {
	case time.Saturday, time.Sunday:
		return true
	}
	return t.Month() == time.December
}

func Parse(s string) (time.Time, time.Duration, error) {
	t, err := time.Parse(time.DateOnly, s)
	d, err2 := time.ParseDuration(s)
	if err != nil {
		return t, d, err
	}
	return t, d.Round(time.Second), err2
}
