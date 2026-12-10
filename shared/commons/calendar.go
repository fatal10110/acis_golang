package commons

import "time"

// CalendarDate is time.Date for the residence calendars: the instant whose
// reading on loc's clock is year-month-day hour:min:sec.nsec, the values
// normalized as time.Date does (hour 25 is 01:00 the next day). A reading
// that falls where loc's clock changes offset resolves to the offset period
// that started last on the wall clock: a reading the clock skips forward
// over keeps the offset in force before the change (02:30 in a 02:00 to
// 03:00 jump is 03:30 after it), and one the clock repeats resolves to its
// second occurrence. time.Date leaves both cases unspecified.
func CalendarDate(year int, month time.Month, day, hour, min, sec, nsec int, loc *time.Location) time.Time {
	wall := time.Date(year, month, day, hour, min, sec, nsec, time.UTC)
	offsetOf := func(t time.Time) time.Duration {
		_, offset := t.Zone()
		return time.Duration(offset) * time.Second
	}
	period := wall.In(loc)
	for {
		start, end := period.ZoneBounds()
		if !end.IsZero() && !end.Add(offsetOf(end)).After(wall) {
			period = end
			continue
		}
		if !start.IsZero() && start.Add(offsetOf(period)).After(wall) {
			period = start.Add(-time.Nanosecond)
			continue
		}
		return wall.Add(-offsetOf(period)).In(loc)
	}
}
