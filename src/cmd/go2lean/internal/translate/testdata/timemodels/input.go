package timemodels

import "time"

const Timeout = 2 * time.Second

type Job struct {
	Started time.Time
	Wait    time.Duration
}

func Left(j Job, now time.Time) time.Duration {
	end := j.Started.Add(j.Wait)
	if end.Before(now) || end.Equal(now) {
		return 0
	}
	return end.Sub(now)
}

func Units(d time.Duration) (int64, float64, string) {
	return d.Milliseconds() + int64(d/time.Microsecond), d.Seconds() + d.Minutes() + d.Hours(), d.String()
}

func Since(j *Job) time.Duration {
	if j.Started.IsZero() {
		return Timeout
	}
	time.Sleep(time.Duration(3) * time.Millisecond)
	return time.Since(j.Started) + time.Until(time.Unix(j.Started.Unix(), 0))
}

func Mark(j *Job) int64 {
	j.Started = time.Now()
	return j.Started.UnixNano() + j.Started.UnixMilli() + j.Started.Add(Timeout).Unix()
}
