package utils_test

import (
	"testing"
	"time"

	"school/pkg/utils"
)

func TestCycleInNowWeekday(t *testing.T) {
	args := []struct {
		Cycle   int64
		Weekday []time.Weekday
		Expect  []bool
	}{
		{
			Cycle:   10000000,
			Weekday: []time.Weekday{time.Sunday, time.Friday},
			Expect:  []bool{false, false},
		},
		{
			Cycle:   11111111,
			Weekday: []time.Weekday{time.Monday, time.Tuesday, time.Wednesday, time.Thursday, time.Friday, time.Saturday, time.Sunday},
			Expect:  []bool{true, true, true, true, true, true, true},
		},
		{
			Cycle:   10111011,
			Weekday: []time.Weekday{time.Monday, time.Tuesday, time.Wednesday, time.Thursday, time.Friday, time.Saturday, time.Sunday},
			Expect:  []bool{false, true, true, true, false, true, true},
		},
	}

	for _, arg := range args {
		b := time.Now()
		for i := range arg.Weekday {
			if ret := utils.CycleInNowWeekday(arg.Cycle, arg.Weekday[i]); ret != arg.Expect[i] {
				t.Fatalf("cycle:%d, weekday:%d expact %v, ret %v", arg.Cycle, arg.Weekday[i], arg.Expect[i], ret)
			}
			t.Logf("Eg: %d expact %v cost %v", i, arg.Expect[i], time.Since(b))
		}
	}
}
