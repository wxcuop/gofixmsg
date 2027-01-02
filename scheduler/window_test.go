package scheduler_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/wxcuop/gofixmsg/scheduler"
)

func TestSessionWindow_DailyAndOvernight(t *testing.T) {
	daily := scheduler.SessionWindow{
		StartTime: "08:00:00",
		EndTime:   "17:00:00",
	}
	ok, err := daily.IsActive(time.Date(2027, 1, 4, 12, 0, 0, 0, time.UTC))
	require.NoError(t, err)
	require.True(t, ok)

	ok, err = daily.IsActive(time.Date(2027, 1, 4, 18, 0, 0, 0, time.UTC))
	require.NoError(t, err)
	require.False(t, ok)

	overnight := scheduler.SessionWindow{
		StartTime: "22:00:00",
		EndTime:   "06:00:00",
	}
	ok, err = overnight.IsActive(time.Date(2027, 1, 4, 23, 30, 0, 0, time.UTC))
	require.NoError(t, err)
	require.True(t, ok)

	ok, err = overnight.IsActive(time.Date(2027, 1, 4, 12, 0, 0, 0, time.UTC))
	require.NoError(t, err)
	require.False(t, ok)
}

func TestSessionWindow_WeeklyWithTimezone(t *testing.T) {
	ny, err := time.LoadLocation("America/New_York")
	require.NoError(t, err)

	sun := time.Sunday
	fri := time.Friday
	weekly := scheduler.SessionWindow{
		StartDay:  &sun,
		StartTime: "17:00:00",
		EndDay:    &fri,
		EndTime:   "17:00:00",
		Location:  ny,
	}

	// Sunday 18:00 NY -> active
	ok, err := weekly.IsActive(time.Date(2027, 1, 3, 18, 0, 0, 0, ny))
	require.NoError(t, err)
	require.True(t, ok)

	// Saturday 12:00 NY -> inactive
	ok, err = weekly.IsActive(time.Date(2027, 1, 2, 12, 0, 0, 0, ny))
	require.NoError(t, err)
	require.False(t, ok)
}
