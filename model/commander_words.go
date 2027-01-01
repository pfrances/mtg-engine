package model

// DesignationRule is the rule that says each deck has a legendary card designated as its commander: 903.3, or 903.12c in a Brawl game.
func DesignationRule(brawl bool) string {
	if brawl {
		return "903.12c"
	}
	return "903.3"
}
