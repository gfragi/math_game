package game

import (
	"fmt"
	"math/rand"
	"time"
)

func init() {
	rand.Seed(time.Now().UnixNano())
}

// GenerateQuestion creates an educational question for 1st grade math
func GenerateQuestion(mode GameMode, roundIndex int, theme *Theme) Question {
	q := Question{
		Mode:            mode,
		DisabledNumbers: make(map[int]bool),
		Attempts:        0,
	}

	switch mode {
	case ModeCount:
		// Progressive counting: Round 0-1: 1-5, Round 2-4: 6-10
		var count int
		if roundIndex < 2 {
			count = rand.Intn(5) + 1 // 1..5
		} else {
			count = rand.Intn(5) + 6 // 6..10
		}
		q.CorrectAnswer = count
		q.Prompt = fmt.Sprintf("Μέτρησε πόσα %s βλέπεις!", theme.ItemNamePlural)
		q.SubPrompt = "Πάτησε πάνω τους για να μετρήσεις και διάλεξε τον σωστό αριθμό!"

		// Scattered items for tapping
		q.Items = generateScatteredItems(count, 380, 200, 520, 260)

	case ModeBondsSmall:
		// Number bonds for 2, 3, 4, 5 (including 0!)
		targets := []int{2, 3, 4, 5}
		var target int
		if roundIndex < len(targets) {
			target = targets[roundIndex]
		} else {
			target = targets[rand.Intn(len(targets))]
		}

		partA := rand.Intn(target + 1) // 0..target
		partB := target - partA

		q.TargetTotal = target
		q.PartA = partA
		q.PartB = partB
		q.CorrectAnswer = partB

		q.Prompt = fmt.Sprintf("Το %d χωρίζεται σε %d και ...;", target, partA)
		if partA == target {
			q.SubPrompt = fmt.Sprintf("Έχουμε ήδη και τα %d! Πόσα ακόμη χρειαζόμαστε;", target)
		} else if partA == 0 {
			q.SubPrompt = fmt.Sprintf("Έχουμε 0! Πόσα θέλουμε για να φτάσουμε το %d;", target)
		} else {
			q.SubPrompt = fmt.Sprintf("Βρες το μαγικό ζευγαράκι για να φτάσουμε το %d!", target)
		}

	case ModeBondsAll:
		// Number bonds for 6, 7, 8, 9, 10 (including 0!)
		targets := []int{6, 7, 8, 9, 10}
		var target int
		if roundIndex < len(targets) {
			target = targets[roundIndex]
		} else {
			target = targets[rand.Intn(len(targets))]
		}

		partA := rand.Intn(target + 1) // 0..target
		partB := target - partA

		q.TargetTotal = target
		q.PartA = partA
		q.PartB = partB
		q.CorrectAnswer = partB

		q.Prompt = fmt.Sprintf("Το %d χωρίζεται σε %d και ...;", target, partA)
		if partA == target {
			q.SubPrompt = fmt.Sprintf("Έχουμε ήδη και τα %d! Πόσα ακόμη χρειαζόμαστε;", target)
		} else if partA == 0 {
			q.SubPrompt = fmt.Sprintf("Έχουμε 0! Πόσα θέλουμε για να φτάσουμε το %d;", target)
		} else {
			q.SubPrompt = fmt.Sprintf("Βρες το μαγικό ζευγαράκι για να φτάσουμε το %d!", target)
		}

	case ModeFillTen:
		// Ten-frame missing addends: Target is 10
		target := 10
		filled := rand.Intn(10) + 1 // 1..10
		missing := target - filled

		q.TargetTotal = target
		q.PartA = filled
		q.PartB = missing
		q.CorrectAnswer = missing

		if missing == 0 {
			q.Prompt = "Το κουτί των 10 είναι ήδη γεμάτο! Πόσα λείπουν;"
			q.SubPrompt = "Σκέψου αν λείπει κάποιο ή αν είναι 0!"
		} else {
			q.Prompt = fmt.Sprintf("Έχουμε %d στο κουτί των 10. Πόσα λείπουν;", filled)
			q.SubPrompt = "Κοίταξε τις κενές θέσεις στο κουτί για να συμπληρώσεις το 10!"
		}

	case ModeCompare:
		a := rand.Intn(11) // 0..10
		b := rand.Intn(11) // 0..10
		for a == b {
			b = rand.Intn(11)
		}
		isMore := rand.Intn(2) == 0

		q.CompareA = a
		q.CompareB = b
		q.CompareIsMore = isMore

		if isMore {
			q.Prompt = fmt.Sprintf("Ποιος αριθμός είναι ΜΕΓΑΛΥΤΕΡΟΣ (%s);", theme.ItemNamePlural)
			q.SubPrompt = fmt.Sprintf("Σύγκρινε: %d ή %d;", a, b)
			if a > b {
				q.CorrectAnswer = a
			} else {
				q.CorrectAnswer = b
			}
		} else {
			q.Prompt = fmt.Sprintf("Ποιος αριθμός είναι ΜΙΚΡΟΤΕΡΟΣ (%s);", theme.ItemNamePlural)
			q.SubPrompt = fmt.Sprintf("Σύγκρινε: %d ή %d;", a, b)
			if a < b {
				q.CorrectAnswer = a
			} else {
				q.CorrectAnswer = b
			}
		}
	}

	return q
}

func generateScatteredItems(count int, startX, startY, width, height float64) []CountItem {
	items := make([]CountItem, count)
	radius := 30.0

	cols := 5
	rows := 2
	if count <= 5 {
		rows = 1
	}

	cellW := width / float64(cols)
	cellH := height / float64(rows)

	indices := rand.Perm(cols * rows)

	for i := 0; i < count; i++ {
		slot := indices[i]
		r := slot / cols
		c := slot % cols

		jitterX := (rand.Float64() - 0.5) * (cellW * 0.25)
		jitterY := (rand.Float64() - 0.5) * (cellH * 0.25)

		x := startX + float64(c)*cellW + cellW*0.5 + jitterX
		y := startY + float64(r)*cellH + cellH*0.5 + jitterY

		items[i] = CountItem{
			X:      x,
			Y:      y,
			Radius: radius,
			Scale:  1.0,
		}
	}
	return items
}
