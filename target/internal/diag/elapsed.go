package diag

import (
	"math"
	"strconv"
	"time"
)

// Elapsed implements the short formatter from ms 2.1.3.
func Elapsed(d time.Duration) string {
	ms := float64(d) / float64(time.Millisecond)
	abs := math.Abs(ms)
	for _, u := range []struct {
		value  float64
		suffix string
	}{{86400000, "d"}, {3600000, "h"}, {60000, "m"}, {1000, "s"}} {
		if abs >= u.value {
			return strconv.FormatFloat(math.Floor(ms/u.value+0.5), 'f', -1, 64) + u.suffix
		}
	}
	return strconv.FormatFloat(ms, 'f', -1, 64) + "ms"
}
