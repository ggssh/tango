package timereject

import "time"

//lean:ensures true
func Same(a, b time.Time) bool { return a == b }

//lean:ensures true
func Zone(t time.Time) string {
	name, _ := t.Zone()
	return name
}

//lean:ensures true
func Where(name string) bool {
	loc, err := time.LoadLocation(name)
	return err == nil && loc != nil
}

//lean:ensures true
func Text(t time.Time) string { return t.String() }

//lean:ensures true
func Tick() int {
	<-time.After(time.Second)
	return 0
}

//lean:ensures true
func Fixed() *time.Location { return time.FixedZone("x", 3600) }
