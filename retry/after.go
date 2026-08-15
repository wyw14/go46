package retry

import (
	"strconv"
	"strings"
	"time"
)

func Delay(v string, now time.Time) time.Duration {
	v = strings.TrimSpace(v)
	if n, e := strconv.Atoi(v); e == nil {
		return time.Duration(n) * time.Second
	}
	if at, e := httpDate(v); e == nil && at.After(now) {
		return at.Sub(now)
	}
	return 0
}
func httpDate(v string) (time.Time, error) { return time.Parse(time.RFC1123, v) }
