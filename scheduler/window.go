package scheduler

import (
	"fmt"
	"time"
)

// SessionWindow defines an active daily or weekly FIX session schedule.
type SessionWindow struct {
	StartTime string
	EndTime   string
	StartDay  *time.Weekday
	EndDay    *time.Weekday
	Location  *time.Location
	NonStop   bool
}

// IsActive reports whether now falls within the configured SessionWindow.
func (w SessionWindow) IsActive(now time.Time) (bool, error) {
	if w.NonStop {
		return true, nil
	}
	loc := w.Location
	if loc == nil {
		loc = time.UTC
	}
	t := now.In(loc)

	startTOD, err := parseTOD(w.StartTime)
	if err != nil {
		return false, fmt.Errorf("scheduler: invalid StartTime %q: %w", w.StartTime, err)
	}
	endTOD, err := parseTOD(w.EndTime)
	if err != nil {
		return false, fmt.Errorf("scheduler: invalid EndTime %q: %w", w.EndTime, err)
	}

	if w.StartDay != nil && w.EndDay != nil {
		cur := weekSeconds(t.Weekday(), t.Hour()*3600+t.Minute()*60+t.Second())
		start := weekSeconds(*w.StartDay, startTOD)
		end := weekSeconds(*w.EndDay, endTOD)
		if start <= end {
			return cur >= start && cur <= end, nil
		}
		return cur >= start || cur <= end, nil
	}

	curTOD := t.Hour()*3600 + t.Minute()*60 + t.Second()
	if startTOD <= endTOD {
		return curTOD >= startTOD && curTOD <= endTOD, nil
	}
	return curTOD >= startTOD || curTOD <= endTOD, nil
}

func parseTOD(s string) (int, error) {
	if s == "" {
		return 0, fmt.Errorf("empty time")
	}
	parsed, err := time.Parse("15:04:05", s)
	if err != nil {
		return 0, err
	}
	return parsed.Hour()*3600 + parsed.Minute()*60 + parsed.Second(), nil
}

func weekSeconds(day time.Weekday, tod int) int {
	return int(day)*86400 + tod
}
