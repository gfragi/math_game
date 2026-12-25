package xmasart

import "testing"

func TestTreeHasALampForEveryJob(t *testing.T) {
	n := 0
	for _, c := range lampRows {
		n += c
	}
	if n != Jobs {
		t.Errorf("%d lamps for %d jobs", n, Jobs)
	}
}
