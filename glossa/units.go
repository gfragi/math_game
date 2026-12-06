package glossa

// UnitStarts is the index in Steps where each textbook unit (2 to 6)
// starts. It must follow the comments in Steps.
var UnitStarts = []int{0, 10, 18, 25, 30}

// NumUnits is how many units Steps covers.
func NumUnits() int { return len(UnitStarts) }

// UnitRange returns the first and last step index of unit u (0-based, so
// u = 0 is the book's unit 2).
func UnitRange(u int) (first, last int) {
	first = UnitStarts[u]
	last = len(Steps) - 1
	if u+1 < len(UnitStarts) {
		last = UnitStarts[u+1] - 1
	}
	return first, last
}

// UnitOf returns the unit that step belongs to.
func UnitOf(step int) int {
	u := 0
	for i, s := range UnitStarts {
		if step >= s {
			u = i
		}
	}
	return u
}

// IsDigraph reports whether a step is two letters read as one sound.
func IsDigraph(step string) bool { return digraphs[step] }
