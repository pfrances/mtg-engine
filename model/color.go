package model

// Colors returns the colors the values give: those of the mana symbols in the mana cost (202.2) and those the color indicator denotes (204.2, 202.2e).
// They are an object's colors before layer 5, which an effect may replace (105.3, 613.1e): [Object.Colors] is what it has now.
func (v *CopiableValues) Colors() Colors {
	return v.ColorIndicator | v.ManaCost.Colors()
}
