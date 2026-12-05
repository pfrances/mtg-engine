package model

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

// Has reports whether the color is in the set.
func (s Colors) Has(c Color) bool { return c != ColorColorless && s&(1<<c) != 0 }

// Colors returns the object's colors: those of the mana symbols in its mana cost (202.2) and those its color indicator denotes (204.2).
// TODO: effects that change an object's color (105.3, 613.1e).
func (o Object) Colors() Colors {
	s := o.ColorIndicator
	for c, n := range o.ManaCost.Symbols {
		if n > 0 {
			s |= NewColors(Color(c))
		}
	}
	return s
}
