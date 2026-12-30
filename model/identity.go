package model

import (
	"regexp"
	"strings"
)

var (
	// reminderText is a text in parentheses (207.2a).
	reminderText = regexp.MustCompile(`\([^)]*\)`)
	// textSymbol is a symbol as the Oracle text writes it, "{2}", "{B/P}" (107).
	textSymbol = regexp.MustCompile(`\{[^}]*\}`)
)

// ColorIdentity returns the card's color identity (903.4): the colors of the mana symbols in its mana cost and rules text, those of its color indicator
// and those its characteristic-defining abilities define (604.3); those of its back face (903.4d) and of its alternative characteristics (903.4e) are included.
// It is the card's, read from what is printed on it, whatever happens to what represents it in a game (903.4a): no object or copy has one of its own.
// The rules text is its Oracle text, reminder text ignored (903.4c): a symbol of an ability whose text isn't written down isn't read.
// A basic land type adds no color (903.5d is its rule).
func (c *OracleCard) ColorIdentity() Colors {
	identity := c.faces[0].colorsInIdentity()
	for _, f := range c.forms { // its other faces and its alternative characteristics
		identity |= f.Values.colorsInIdentity()
	}
	return identity
}

// colorsInIdentity returns the colors one face, or one set of alternative characteristics, gives its card's color identity.
func (v *CopiableValues) colorsInIdentity() Colors {
	colors := v.Colors() | v.definedColors() // 105.2c: colorless mana has no color; a Phyrexian mana symbol has its color (107.4f), a hybrid one both of its colors (107.4e)
	symbols := strings.Join(textSymbol.FindAllString(reminderText.ReplaceAllString(v.Oracle, ""), -1), "")
	for color := ColorWhite; color <= ColorGreen; color++ {
		if strings.Contains(symbols, color.String()) { // the letter of the color is in each symbol of it (107.4)
			colors |= NewColors(color)
		}
	}
	return colors
}

// definedColors returns the colors the characteristic-defining abilities of the values define (604.3, 105.2), which are added to those of its symbols:
// one that made the object colorless would take no mana symbol out of the identity (903.4).
func (v *CopiableValues) definedColors() Colors {
	var colors Colors
	for _, a := range v.Abilities {
		if s, ok := a.(Static); ok && s.CharacteristicDefining {
			for _, m := range s.Effect.Mods {
				if set, ok := m.(SetColors); ok {
					colors |= set.Colors
				}
			}
		}
	}
	return colors
}
