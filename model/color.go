package model

import "math/bits"

// Colors is a set of the five colors (105.1): what an object is (105.2), or what a color indicator denotes (204.1). Its zero value is no color, colorless (105.2c).
type Colors uint8

// NewColors returns the set of the colors; colorless, not a color (105.2c), adds none.
func NewColors(colors ...Color) Colors {
	var s Colors
	for _, c := range colors {
		if c != ColorColorless {
			s |= 1 << c
		}
	}
	return s
}

// Count returns how many colors are in the set: "for each color among ..." (Chromatic Orrery).
func (s Colors) Count() int { return bits.OnesCount8(uint8(s)) }

// Has reports whether the color is in the set.
func (s Colors) Has(c Color) bool { return c != ColorColorless && s&(1<<c) != 0 }

// Colors returns the colors the values give: those of the mana symbols in the mana cost (202.2) and those the color indicator denotes (204.2, 202.2e).
// They are an object's colors before layer 5, which an effect may replace (105.3, 613.1e): [Object.Colors] is what it has now.
func (v *CopiableValues) Colors() Colors {
	return v.ColorIndicator | v.ManaCost.Colors()
}

// Colors returns the colors of the mana symbols in the cost (202.2), Phyrexian and hybrid ones included (107.4f, 202.2d); colorless and generic symbols have none (105.2c).
func (c ManaCost) Colors() Colors {
	var s Colors
	for color := range c.Symbols {
		if c.Symbols[color] > 0 || c.Phyrexian[color] > 0 {
			s |= NewColors(Color(color))
		}
	}
	for h, n := range c.Hybrid {
		if n > 0 {
			halves := HybridSymbol(h).Halves()
			s |= NewColors(halves[:]...) // 107.4e: all of its component colors
		}
	}
	return s
}
