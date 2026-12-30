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

// ColorIdentity returns the card's color identity (903.4): the colors of the mana symbols in its mana cost and rules text, and of its color indicator,
// those of its back face (903.4d) and of its alternative characteristics (903.4e) included.
// It is the card's, read from what is printed on it, whatever happens to what represents it in a game (903.4a): no object or copy has one of its own.
// The rules text is its Oracle text, reminder text ignored (903.4c): a symbol of an ability whose text isn't written down isn't read.
// A basic land type adds no color (903.5d is its rule), and no characteristic-defining ability that defines colors (604.3) is read, as no card here has one that adds any.
func (c *OracleCard) ColorIdentity() Colors {
	identity := c.faces[0].colorsInIdentity()
	for _, f := range c.forms { // its other faces and its alternative characteristics
		identity |= f.Values.colorsInIdentity()
	}
	return identity
}

// colorsInIdentity returns the colors one face, or one set of alternative characteristics, gives its card's color identity.
func (v *CopiableValues) colorsInIdentity() Colors {
	colors := v.ColorIndicator | v.ManaCost.Colors() // 105.2c: colorless mana has no color; a Phyrexian mana symbol has its color (107.4f), a hybrid one both of its colors (107.4e)
	symbols := strings.Join(textSymbol.FindAllString(reminderText.ReplaceAllString(v.Oracle, ""), -1), "")
	for color := ColorWhite; color <= ColorGreen; color++ {
		if strings.Contains(symbols, color.String()) { // the letter of the color is in each symbol of it (107.4)
			colors |= NewColors(color)
		}
	}
	return colors
}
