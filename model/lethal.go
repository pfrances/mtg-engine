package model

// LethalDamage returns the damage lethal to a creature of the toughness with the damage marked on it (120.6): what the toughness leaves after it, none if it
// leaves nothing, and 1 at most from a source with deathtouch (702.2c).
func LethalDamage(toughness, marked int, deathtouch bool) int {
	lethal := max(toughness-marked, 0)
	if deathtouch {
		return min(lethal, 1)
	}
	return lethal
}
