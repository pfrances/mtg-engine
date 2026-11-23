package engine

// basicLandMana returns the mana a basic land produces through its intrinsic mana ability (305.6); ok is false for any other card.
func basicLandMana(name string) (c Color, ok bool) {
	switch name {
	case "Plains":
		return ColorWhite, true
	case "Island":
		return ColorBlue, true
	case "Swamp":
		return ColorBlack, true
	case "Mountain":
		return ColorRed, true
	case "Forest":
		return ColorGreen, true
	default:
		return 0, false
	}
}

func isBasicLand(name string) bool {
	_, ok := basicLandMana(name)
	return ok
}
