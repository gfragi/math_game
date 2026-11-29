package game

import "image/color"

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
	RequiredStars    int // 0 = open by default, 10 = unlockable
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
		RequiredStars:    0,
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
		RequiredStars:    0,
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
		RequiredStars:    10, // Requires 10 stars to unlock!
	},
}
