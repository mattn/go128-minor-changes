package subtest

import (
	"testing"
	"testing/synctest"
	"time"
)

func TestSleep(t *testing.T) {
	for _, d := range []time.Duration{time.Hour, 24 * time.Hour, 365 * 24 * time.Hour} {
		synctest.Subtest(t, d.String(), func(t *testing.T) {
			start := time.Now()
			time.Sleep(d)
			t.Logf("%v 寝た (時計は %v)", time.Since(start), time.Now().Format(time.DateTime))
		})
	}
}
