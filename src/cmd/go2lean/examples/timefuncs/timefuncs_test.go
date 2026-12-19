package timefuncs

import (
	"testing"
	"time"
)

func TestFormats(t *testing.T) {
	if got := Stamp(0); got != "1970-01-01T00:00:00Z" {
		t.Errorf("Stamp(0) = %q", got)
	}
	tm := time.Date(2023, time.November, 14, 22, 13, 20, 123456789, time.UTC)
	l := Layouts(tm)
	if l[0] != "2023-11-14T22:13:20Z" || l[1] != "2023-11-14T22:13:20.123456789Z" || l[8] != "10:13PM" {
		t.Errorf("Layouts = %q", l)
	}
	if got := Custom(tm, "Mon Jan _2 2006"); got != "Tue Nov 14 2023" {
		t.Errorf("Custom = %q", got)
	}
}

func TestFields(t *testing.T) {
	tm := time.Date(2024, time.February, 29, 23, 59, 58, 7, time.UTC)
	y, m, d, h, mi, s, ns, wd := Fields(tm)
	if y != 2024 || m != 2 || d != 29 || h != 23 || mi != 59 || s != 58 || ns != 7 || wd != 4 {
		t.Errorf("Fields = %d %d %d %d %d %d %d %d", y, m, d, h, mi, s, ns, wd)
	}
	if !Ranges(tm) || !IsLeapDay(tm) || IsWeekend(tm) {
		t.Error("Ranges, IsLeapDay or IsWeekend")
	}
	if !IsWeekend(time.Date(2024, 3, 2, 0, 0, 0, 0, time.UTC)) {
		t.Error("IsWeekend on a Saturday")
	}
}

func TestDates(t *testing.T) {
	if got := MonthDate(2023, 14, 31); got.Format(time.DateOnly) != "2024-03-02" {
		t.Errorf("MonthDate = %v", got)
	}
	if got := NextMonth(time.Date(2023, 1, 31, 0, 0, 0, 0, time.UTC)).Format(time.DateOnly); got != "2023-03-03" {
		t.Errorf("NextMonth = %v", got)
	}
	if got := AddDays(time.Date(2023, 12, 31, 0, 0, 0, 0, time.UTC), 1).Format(time.DateOnly); got != "2024-01-01" {
		t.Errorf("AddDays = %v", got)
	}
	if EpochSeconds() != 0 {
		t.Error("EpochSeconds")
	}
	tm := time.Date(2023, 5, 6, 7, 30, 0, 0, time.UTC)
	if got := StartOfDay(tm); got.Hour() != 0 {
		t.Errorf("StartOfDay = %v", got)
	}
	if got := Nearest(tm, time.Hour); got.Hour() != 8 {
		t.Errorf("Nearest = %v", got)
	}
	if got := Quantize(90*time.Second, time.Minute); got != 2*time.Minute {
		t.Errorf("Quantize = %v", got)
	}
	if a, b := Names(tm); a != "May" || b != "Saturday" {
		t.Errorf("Names = %s %s", a, b)
	}
	if Order(tm, tm) != 0 || Order(tm, tm.Add(1)) != -1 {
		t.Error("Order")
	}
	u, l, i := Zones(tm, time.UTC)
	if !u.Equal(tm) || !l.Equal(tm) || !i.Equal(tm) {
		t.Error("Zones")
	}
}
