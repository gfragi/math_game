package xmas

import (
	"testing"
	"time"
)

func TestSeason(t *testing.T) {
	for day, want := range map[string]bool{
		"2026-11-30": false, "2026-12-01": true, "2026-12-31": true,
		"2027-01-01": true, "2027-01-10": true, "2027-01-11": false, "2027-07-01": false,
	} {
		d, err := time.ParseInLocation("2006-01-02 15:04", day+" 23:59", time.Local)
		if err != nil {
			t.Fatal(err)
		}
		if InSeason(d) != want {
			t.Errorf("%s: in season %v, want %v", day, !want, want)
		}
	}
	if StoryTop+" "+StoryBottom != Story {
		t.Error("the two story lines do not match the spoken story")
	}
}
