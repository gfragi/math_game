package engine

import "testing"

func TestTestModeQuery(t *testing.T) {
	for q, want := range map[string]bool{"?test=1": true, "?a=b&test=1": true, "": false, "?test=0": false, "?test": false, "?latest=1": false} {
		if testInQuery(q) != want {
			t.Errorf("testInQuery(%q) != %v", q, want)
		}
	}
}
