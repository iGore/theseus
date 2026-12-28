package diag

import (
	"testing"
	"time"
)

func TestElapsed(t *testing.T) {
	if Elapsed(time.Millisecond) != "1ms" || Elapsed(time.Second) != "1s" {
		t.Fatal("wrong elapsed")
	}
	if Elapsed(-1500*time.Millisecond) != "-1s" {
		t.Fatal("rounding")
	}
}
