// Package xmas is the story both games share at Christmas: the lights of the
// village tree have gone out, and each question the child finishes lights one
// lamp. It has no drawing (see xmasart), so the voice tools can use it too.
package xmas

import "time"

// Jobs is how many questions a round has: one lamp each.
const Jobs = 10

const (
	Title = "Το έλατο του χωριού"
	Start = "Πάμε!"
	Story = "Είναι παραμονή Χριστουγέννων και τα φώτα στο έλατο του χωριού έσβησαν: βοήθησε το ξωτικό να τα ανάψει ξανά!"
	// StoryTop and StoryBottom are Story on two lines.
	StoryTop    = "Είναι παραμονή Χριστουγέννων και τα φώτα στο έλατο του χωριού έσβησαν:"
	StoryBottom = "βοήθησε το ξωτικό να τα ανάψει ξανά!"
	End         = "Όλα τα φώτα άναψαν! Χρόνια πολλά!"
)

// LampLines are said after a finished job.
var LampLines = [3]string{"Άναψε ένα λαμπάκι!", "Μπράβο, κι άλλο φως!", "Το έλατο λάμπει πιο πολύ!"}

// InSeason reports whether t is from 1 December to 10 January.
func InSeason(t time.Time) bool {
	return t.Month() == time.December || t.Month() == time.January && t.Day() <= 10
}
