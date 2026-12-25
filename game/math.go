package game

import (
	"fmt"
	"math"
	"math/rand"
	"time"

	"school_games/game/voice"
)

func init() {
	rand.Seed(time.Now().UnixNano())
}

// GenerateQuestion creates an educational question for 1st grade math
func GenerateQuestion(mode GameMode, roundIndex int, theme *Theme) Question {
	tv := themeVoiceKey(theme)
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
		q.PromptVoice = []string{voice.CountPrompt(tv)}
		q.SubVoice = []string{voice.CountSub}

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
		q.PromptVoice = []string{voice.BondThe, voice.N(target), voice.BondSplit, voice.N(partA), voice.BondAnd}
		if partA == target {
			q.SubPrompt = fmt.Sprintf("Έχουμε ήδη και τα %d! Πόσα ακόμη χρειαζόμαστε;", target)
			q.SubVoice = []string{voice.BondFullA, voice.N(target), voice.BondFullB}
		} else if partA == 0 {
			q.SubPrompt = fmt.Sprintf("Έχουμε 0! Πόσα θέλουμε για να φτάσουμε το %d;", target)
			q.SubVoice = []string{voice.BondZero, voice.N(target)}
		} else {
			q.SubPrompt = fmt.Sprintf("Βρες το μαγικό ζευγαράκι για να φτάσουμε το %d!", target)
			q.SubVoice = []string{voice.BondPair, voice.N(target)}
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
		q.PromptVoice = []string{voice.BondThe, voice.N(target), voice.BondSplit, voice.N(partA), voice.BondAnd}
		if partA == target {
			q.SubPrompt = fmt.Sprintf("Έχουμε ήδη και τα %d! Πόσα ακόμη χρειαζόμαστε;", target)
			q.SubVoice = []string{voice.BondFullA, voice.N(target), voice.BondFullB}
		} else if partA == 0 {
			q.SubPrompt = fmt.Sprintf("Έχουμε 0! Πόσα θέλουμε για να φτάσουμε το %d;", target)
			q.SubVoice = []string{voice.BondZero, voice.N(target)}
		} else {
			q.SubPrompt = fmt.Sprintf("Βρες το μαγικό ζευγαράκι για να φτάσουμε το %d!", target)
			q.SubVoice = []string{voice.BondPair, voice.N(target)}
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
			q.PromptVoice = []string{voice.FillFull}
			q.SubVoice = []string{voice.FillFullSub}
		} else {
			q.Prompt = fmt.Sprintf("Έχουμε %d στο κουτί των 10. Πόσα λείπουν;", filled)
			q.SubPrompt = "Κοίταξε τις κενές θέσεις στο κουτί για να συμπληρώσεις το 10!"
			q.PromptVoice = []string{voice.FillHave, voice.N(filled), voice.FillInBox}
			q.SubVoice = []string{voice.FillSub}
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
		q.SubVoice = []string{voice.CompareSub, voice.N(a), voice.Or, voice.N(b)}

		if isMore {
			q.Prompt = fmt.Sprintf("Ποιος αριθμός είναι ΜΕΓΑΛΥΤΕΡΟΣ (%s);", theme.ItemNamePlural)
			q.SubPrompt = fmt.Sprintf("Σύγκρινε: %d ή %d;", a, b)
			q.PromptVoice = []string{voice.CompareMore}
			if a > b {
				q.CorrectAnswer = a
			} else {
				q.CorrectAnswer = b
			}
		} else {
			q.Prompt = fmt.Sprintf("Ποιος αριθμός είναι ΜΙΚΡΟΤΕΡΟΣ (%s);", theme.ItemNamePlural)
			q.SubPrompt = fmt.Sprintf("Σύγκρινε: %d ή %d;", a, b)
			q.PromptVoice = []string{voice.CompareLess}
			if a < b {
				q.CorrectAnswer = a
			} else {
				q.CorrectAnswer = b
			}
		}

	// ---------- Unit 2: Operations up to 10 (+ and -) ----------
	case ModeAdd:
		maxTotal := 10
		if roundIndex < 2 {
			maxTotal = 5 // gentle start
		}
		setAddition(&q, rand.Intn(maxTotal-1)+2, true)
		q.Prompt = fmt.Sprintf("Πόσα είναι %d + %d;", q.PartA, q.PartB)
		q.SubPrompt = fmt.Sprintf("Ένωσε τις δύο ομάδες με τα %s και βρες πόσα είναι όλα μαζί!", theme.ItemNamePlural)
		q.PromptVoice = []string{voice.AddHowMany, voice.N(q.PartA), voice.Plus, voice.N(q.PartB)}
		q.SubVoice = []string{voice.AddSubA, voice.Item(tv, 2), voice.AddSubB}

	case ModeSub:
		maxTotal := 10
		if roundIndex < 2 {
			maxTotal = 5
		}
		total := rand.Intn(maxTotal-1) + 2 // 2..maxTotal
		setSubtraction(&q, total, rand.Intn(total)+1)
		gone := fmt.Sprintf("Έφυγαν τα %d.", q.PartB)
		if q.PartB == 1 {
			gone = "Έφυγε το 1."
		}
		q.Prompt = fmt.Sprintf("Είχαμε %d %s. %s Πόσα έμειναν;", q.PartA, theme.ItemNamePlural, gone)
		q.SubPrompt = fmt.Sprintf("Μέτρησε όσα δεν έχουν Χ:  %d - %d = ;", q.PartA, q.PartB)
		q.PromptVoice = []string{voice.SubHad, voice.N(q.PartA), voice.Item(tv, q.PartA)}
		if q.PartB == 1 {
			q.PromptVoice = append(q.PromptVoice, voice.SubGone1)
		} else {
			q.PromptVoice = append(q.PromptVoice, voice.SubGone, voice.N(q.PartB))
		}
		q.PromptVoice = append(q.PromptVoice, voice.SubLeft)
		q.SubVoice = []string{voice.SubSub}

	case ModeFamilies:
		// Fact families: if 4 + 3 = 7, then 7 - 3 = ?
		total := rand.Intn(8) + 3 // 3..10
		partA := rand.Intn(total-1) + 1
		q.PartA = partA
		q.PartB = total - partA
		q.TargetTotal = total
		q.CorrectAnswer = partA
		q.OpSymbol = "-"
		q.Prompt = fmt.Sprintf("Αν %d + %d = %d, τότε πόσο κάνει %d - %d;", q.PartA, q.PartB, total, total, q.PartB)
		q.SubPrompt = "Η αφαίρεση είναι το αντίστροφο της πρόσθεσης!"
		q.PromptVoice = []string{voice.FamIf, voice.N(q.PartA), voice.Plus, voice.N(q.PartB), voice.Equals, voice.N(total),
			voice.FamThen, voice.N(total), voice.Minus, voice.N(q.PartB)}
		q.SubVoice = []string{voice.FamSub}

	case ModeStory:
		// Short story told by the world's hero, in the first person so it fits every mascot
		total := rand.Intn(8) + 3 // 3..10
		if rand.Intn(2) == 0 {
			setAddition(&q, total, false)
			more := fmt.Sprintf("άλλα %d", q.PartB)
			if q.PartB == 1 {
				more = "άλλο 1"
			}
			q.Prompt = fmt.Sprintf("%s: «Είχα %s και βρήκα %s!»", theme.MascotName, theme.ItemCount(q.PartA), more)
			q.SubPrompt = fmt.Sprintf("Πόσα %s έχει τώρα;  (%d + %d = ;)", theme.ItemNamePlural, q.PartA, q.PartB)
			q.PromptVoice = []string{voice.Mascot(tv), voice.StoryHad, voice.N(q.PartA), voice.Item(tv, q.PartA)}
			if q.PartB == 1 {
				q.PromptVoice = append(q.PromptVoice, voice.StoryFound1)
			} else {
				q.PromptVoice = append(q.PromptVoice, voice.StoryFound, voice.N(q.PartB))
			}
			q.SubVoice = []string{voice.StoryHow, voice.Item(tv, 2), voice.StoryNow}
		} else {
			setSubtraction(&q, total, rand.Intn(total-1)+1)
			gave := fmt.Sprintf("τα %d", q.PartB)
			if q.PartB == 1 {
				gave = "το 1"
			}
			q.Prompt = fmt.Sprintf("%s: «Είχα %d %s και χάρισα %s!»", theme.MascotName, q.PartA, theme.ItemNamePlural, gave)
			q.SubPrompt = fmt.Sprintf("Πόσα %s έμειναν;  (%d - %d = ;)", theme.ItemNamePlural, q.PartA, q.PartB)
			q.PromptVoice = []string{voice.Mascot(tv), voice.StoryHad, voice.N(q.PartA), voice.Item(tv, q.PartA)}
			if q.PartB == 1 {
				q.PromptVoice = append(q.PromptVoice, voice.StoryGave1)
			} else {
				q.PromptVoice = append(q.PromptVoice, voice.StoryGave, voice.N(q.PartB))
			}
			q.SubVoice = []string{voice.StoryHow, voice.Item(tv, 2), voice.StoryLeft}
		}

	case ModeMixed:
		total := rand.Intn(9) + 2 // 2..10
		if rand.Intn(2) == 0 {
			setAddition(&q, total, true)
			q.Prompt = fmt.Sprintf("Γρήγορος υπολογισμός: %d + %d = ;", q.PartA, q.PartB)
			q.SubPrompt = "Πρόσεξε το σύμβολο: εδώ ενώνουμε!"
			q.PromptVoice = []string{voice.MixedQuick, voice.N(q.PartA), voice.Plus, voice.N(q.PartB), voice.HowMuch}
			q.SubVoice = []string{voice.MixedPlus}
		} else {
			setSubtraction(&q, total, rand.Intn(total+1))
			q.Prompt = fmt.Sprintf("Γρήγορος υπολογισμός: %d - %d = ;", q.PartA, q.PartB)
			q.SubPrompt = "Πρόσεξε το σύμβολο: εδώ βγάζουμε!"
			q.PromptVoice = []string{voice.MixedQuick, voice.N(q.PartA), voice.Minus, voice.N(q.PartB), voice.HowMuch}
			q.SubVoice = []string{voice.MixedMinus}
		}

	default:
		generatePracticeQuestion(&q, roundIndex, theme)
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

// setAddition fills an addition question partA + partB = total, with two item groups.
// allowZero lets one of the parts be 0.
func setAddition(q *Question, total int, allowZero bool) {
	partA := rand.Intn(total + 1) // 0..total
	if !allowZero {
		partA = rand.Intn(total-1) + 1 // 1..total-1
	}
	setAdditionParts(q, partA, total-partA)
}

// setAdditionParts fills partA + partB = ? with two item groups.
func setAdditionParts(q *Question, partA, partB int) {
	q.PartA = partA
	q.PartB = partB
	q.TargetTotal = partA + partB
	q.CorrectAnswer = partA + partB
	q.OpSymbol = "+"
	q.ItemsA = generateGroupItems(q.PartA, 310, 260, 260, 140)
	q.ItemsB = generateGroupItems(q.PartB, 710, 260, 260, 140)
}

// setSubtraction fills total - sub = ?, crossing out the last sub items.
func setSubtraction(q *Question, total, sub int) {
	q.PartA = total
	q.PartB = sub
	q.TargetTotal = total - sub
	q.CorrectAnswer = total - sub
	q.OpSymbol = "-"
	q.Items = generateGroupItems(total, 430, 260, 420, 150)
	for i := 0; i < sub; i++ {
		q.Items[total-1-i].Removed = true
	}
}

// generateGroupItems lays items out in a neat grid (up to 5 per row).
func generateGroupItems(count int, startX, startY, width, height float64) []CountItem {
	if count <= 0 {
		return nil
	}
	cols := 5
	if count <= 4 {
		cols = count
	}
	rows := (count + cols - 1) / cols
	cellW := width / float64(cols)
	cellH := height / float64(rows)
	// Shrink items to fit their cell so they never overlap (star tips reach the full radius)
	radius := math.Min(24, 0.45*math.Min(cellW, cellH))

	items := make([]CountItem, count)
	for i := range items {
		items[i] = CountItem{
			X:      startX + float64(i%cols)*cellW + cellW*0.5,
			Y:      startY + float64(i/cols)*cellH + cellH*0.5,
			Radius: radius,
			Scale:  1,
		}
	}
	return items
}

// themeVoiceKey maps a world to its key in game/voice.
func themeVoiceKey(t *Theme) string {
	switch t.ID {
	case ThemeSpace:
		return voice.ThemeSpace
	case ThemeBakery:
		return voice.ThemeBakery
	case ThemeDino:
		return voice.ThemeDino
	case ThemePirate:
		return voice.ThemePirate
	case ThemeUnicorn:
		return voice.ThemeUnicorn
	default:
		return voice.ThemeForest
	}
}
