package engine

import (
	"fmt"
	"image/color"
)

// ThemeID identifies a world.
type ThemeID int

const (
	ThemeForest ThemeID = iota
	ThemeSpace
	ThemeBakery
	ThemeDino
	ThemePirate
	ThemeUnicorn
)

type Theme struct {
	ID               ThemeID
	Name             string
	TitleLine1       string
	TitleLine2       string
	MascotName       string
	MascotDesc       string
	ItemNameSingular string
	ItemNamePlural   string
	BgColor          color.RGBA
	BannerColor      color.RGBA
	CardBg           color.RGBA
	CardBorder       color.RGBA
	PrimaryColor     color.RGBA
	AccentColor      color.RGBA
	ItemColor        color.RGBA
	ItemSecondary    color.RGBA
	TextColor        color.RGBA
	RequiredDiamonds int // diamonds needed to unlock (0 = opens in teaching order, see game/worlds.go)
}

var Themes = map[ThemeID]*Theme{
	ThemeForest: {
		ID:               ThemeForest,
		Name:             "Το Μαγικό Δάσος",
		TitleLine1:       "Το Μαγικό",
		TitleLine2:       "Δάσος",
		MascotName:       "Σκιουράκος Nutty",
		MascotDesc:       "Μαζεύουμε βελανίδια & μούρα για τη φωλιά!",
		ItemNameSingular: "βελανίδι",
		ItemNamePlural:   "βελανίδια",
		BgColor:          color.RGBA{240, 248, 240, 255},
		BannerColor:      color.RGBA{198, 233, 212, 255},
		CardBg:           color.RGBA{255, 255, 255, 255},
		CardBorder:       color.RGBA{46, 139, 87, 255},
		PrimaryColor:     color.RGBA{46, 139, 87, 255},
		AccentColor:      color.RGBA{243, 156, 18, 255},
		ItemColor:        color.RGBA{211, 84, 0, 255},
		ItemSecondary:    color.RGBA{142, 68, 173, 255},
		TextColor:        color.RGBA{28, 40, 30, 255},
		RequiredDiamonds: 0,
	},
	ThemeSpace: {
		ID:               ThemeSpace,
		Name:             "Διαστημική Αποστολή",
		TitleLine1:       "Διαστημική",
		TitleLine2:       "Αποστολή",
		MascotName:       "Ρομποτάκι Astro",
		MascotDesc:       "Φορτίζουμε τον πύραυλο με μαγικά αστέρια!",
		ItemNameSingular: "αστεράκι",
		ItemNamePlural:   "αστεράκια",
		BgColor:          color.RGBA{24, 28, 52, 255},
		BannerColor:      color.RGBA{42, 50, 92, 255},
		CardBg:           color.RGBA{35, 42, 75, 255},
		CardBorder:       color.RGBA{0, 210, 210, 255},
		PrimaryColor:     color.RGBA{0, 210, 210, 255},
		AccentColor:      color.RGBA{255, 215, 0, 255},
		ItemColor:        color.RGBA{255, 220, 40, 255},
		ItemSecondary:    color.RGBA{0, 230, 255, 255},
		TextColor:        color.RGBA{245, 248, 255, 255},
		RequiredDiamonds: 0,
	},
	ThemeBakery: {
		ID:               ThemeBakery,
		Name:             "Το Γλυκό Ζαχαροπλαστείο",
		TitleLine1:       "Το Γλυκό",
		TitleLine2:       "Ζαχαροπλαστείο",
		MascotName:       "Σεφ Κουλουράκης",
		MascotDesc:       "Φτιάχνουμε κουτιά με 10 λαχταριστά κεκάκια!",
		ItemNameSingular: "κεκάκι",
		ItemNamePlural:   "κεκάκια",
		BgColor:          color.RGBA{255, 245, 248, 255},
		BannerColor:      color.RGBA{255, 220, 230, 255},
		CardBg:           color.RGBA{255, 255, 255, 255},
		CardBorder:       color.RGBA{233, 60, 110, 255},
		PrimaryColor:     color.RGBA{233, 60, 110, 255},
		AccentColor:      color.RGBA{156, 85, 60, 255},
		ItemColor:        color.RGBA{255, 105, 180, 255},
		ItemSecondary:    color.RGBA{52, 190, 180, 255},
		TextColor:        color.RGBA{50, 30, 40, 255},
		RequiredDiamonds: 0,
	},
	ThemeDino: {
		ID:               ThemeDino,
		Name:             "Η Κοιλάδα των Δεινοσαύρων",
		TitleLine1:       "Η Κοιλάδα των",
		TitleLine2:       "Δεινοσαύρων",
		MascotName:       "Μικρός Ρεξ",
		MascotDesc:       "Μαζεύουμε πολύχρωμα αυγά δεινοσαύρων!",
		ItemNameSingular: "αυγό",
		ItemNamePlural:   "αυγά",
		BgColor:          color.RGBA{236, 246, 226, 255},
		BannerColor:      color.RGBA{196, 228, 170, 255},
		CardBg:           color.RGBA{255, 255, 255, 255},
		CardBorder:       color.RGBA{56, 128, 48, 255},
		PrimaryColor:     color.RGBA{56, 128, 48, 255},
		AccentColor:      color.RGBA{230, 110, 30, 255},
		ItemColor:        color.RGBA{250, 240, 210, 255},
		ItemSecondary:    color.RGBA{90, 170, 70, 255},
		TextColor:        color.RGBA{30, 45, 25, 255},
		RequiredDiamonds: 25,
	},
	ThemePirate: {
		ID:               ThemePirate,
		Name:             "Το Νησί των Πειρατών",
		TitleLine1:       "Το Νησί των",
		TitleLine2:       "Πειρατών",
		MascotName:       "Καπετάνισσα Πόλι",
		MascotDesc:       "Γεμίζουμε το σεντούκι με χρυσά νομίσματα!",
		ItemNameSingular: "νόμισμα",
		ItemNamePlural:   "νομίσματα",
		BgColor:          color.RGBA{252, 244, 222, 255},
		BannerColor:      color.RGBA{170, 220, 240, 255},
		CardBg:           color.RGBA{255, 255, 255, 255},
		CardBorder:       color.RGBA{20, 100, 160, 255},
		PrimaryColor:     color.RGBA{20, 100, 160, 255},
		AccentColor:      color.RGBA{200, 50, 40, 255},
		ItemColor:        color.RGBA{250, 200, 40, 255},
		ItemSecondary:    color.RGBA{190, 140, 20, 255},
		TextColor:        color.RGBA{30, 40, 60, 255},
		RequiredDiamonds: 45,
	},
	ThemeUnicorn: {
		ID:               ThemeUnicorn,
		Name:             "Η Χώρα των Μονόκερων",
		TitleLine1:       "Η Χώρα των",
		TitleLine2:       "Μονόκερων",
		MascotName:       "Μονόκερος Λάμψη",
		MascotDesc:       "Μαζεύουμε μαγικά λουλουδάκια στο λιβάδι!",
		ItemNameSingular: "λουλουδάκι",
		ItemNamePlural:   "λουλουδάκια",
		BgColor:          color.RGBA{248, 240, 255, 255},
		BannerColor:      color.RGBA{230, 210, 250, 255},
		CardBg:           color.RGBA{255, 255, 255, 255},
		CardBorder:       color.RGBA{140, 80, 200, 255},
		PrimaryColor:     color.RGBA{140, 80, 200, 255},
		AccentColor:      color.RGBA{240, 90, 170, 255},
		ItemColor:        color.RGBA{120, 200, 250, 255},
		ItemSecondary:    color.RGBA{240, 130, 200, 255},
		TextColor:        color.RGBA{50, 30, 70, 255},
		RequiredDiamonds: 70,
	},
}

// ThemeOrder is the order worlds appear on the world-select screen.
var ThemeOrder = []ThemeID{ThemeForest, ThemeSpace, ThemeBakery, ThemeDino, ThemePirate, ThemeUnicorn}

// ItemCount returns e.g. "1 νόμισμα" or "7 νομίσματα".
func (t *Theme) ItemCount(n int) string {
	if n == 1 {
		return "1 " + t.ItemNameSingular
	}
	return fmt.Sprintf("%d %s", n, t.ItemNamePlural)
}
