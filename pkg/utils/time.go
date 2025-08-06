package utils

import (
	"math"
	"time"
)

// format
const (
	NormalFormat = "2006-01-02 15:04:05"
	locName      = "Asia/Chongqing"
)

var loc, _ = time.LoadLocation(locName)

// UnixTimeNormalFormat unix 2006-01-02 15:04:05 format
func UnixTimeNormalFormat(sec int64) string {
	return TimeNormalFormat(time.Unix(sec, 0))
}

// TimeNormalFormat time normal format
func TimeNormalFormat(t time.Time) string {
	return t.Format(NormalFormat)
}

// NormalParseInLocal date parse in local
func NormalParseInLocal(date string) (time.Time, error) {
	return time.ParseInLocation(NormalFormat, date, time.Local)
}

// CycleInNowWeekday cycle in now weekday
func CycleInNowWeekday(cycle int64, weekDay time.Weekday) bool {
	index := func() int64 {
		if weekDay == time.Sunday {
			return 1
		}
		return int64(math.Pow10(int(7 - weekDay)))
	}()
	return (cycle/index)%10 == 1
}
