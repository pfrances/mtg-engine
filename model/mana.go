package model

import "fmt"

// Color is one of the five colors of mana (106.1a), or colorless (106.1b).
type Color int

const (
	ColorWhite Color = iota + 1
	ColorBlue
	ColorBlack
	ColorRed
	ColorGreen
	ColorColorless
)

func (c Color) String() string {
	switch c {
	case ColorWhite:
		return "W"
	case ColorBlue:
		return "U"
	case ColorBlack:
		return "B"
	case ColorRed:
		return "R"
	case ColorGreen:
		return "G"
	case ColorColorless:
		return "C"
	default:
		return fmt.Sprintf("Color(%d)", int(c))
	}
}

// Mana counts mana by type, indexed by color: a player's unspent mana (106.4), the mana symbols of a cost (107.4), or the mana an ability adds (106.3).
type Mana [ColorColorless + 1]int

func (mp *Mana) Add(mana Mana) {
	for c, n := range mana {
		mp[c] += n
	}
}

// CanPay reports whether the pool holds the mana to pay the cost in full (118.3).
func (mp *Mana) CanPay(c ManaCost) bool {
	left := 0
	for color, n := range c.Symbols {
		if mp[color] < n {
			return false
		}
		left += mp[color] - n
	}
	return left >= c.Generic
}

// ManaCost is what a player must spend from their mana pool to cast a card (202.1a).
type ManaCost struct {
	Symbols Mana // the colored and colorless mana symbols, which only mana of that type pays (107.4a, 107.4c)
	Generic int  // paid with any type of mana (107.4b)
	X       int  // the number of {X} symbols, each generic mana of the value its caster announces (107.3a)
}

// Plus returns the cost with the other's mana symbols, generic mana and {X} added to it (601.2f).
func (c ManaCost) Plus(other ManaCost) ManaCost {
	c.Symbols.Add(other.Symbols)
	c.Generic += other.Generic
	c.X += other.X
	return c
}

// WithX returns the cost with the value x announced for X: each {X} is generic mana of that value (107.3a).
func (c ManaCost) WithX(x int) ManaCost {
	c.Generic += x * c.X
	c.X = 0
	return c
}

// ManaValue returns the total amount of mana in the cost (202.3), with X being 0 (202.3e).
func (c ManaCost) ManaValue() int {
	value := c.Generic
	for _, n := range c.Symbols {
		value += n
	}
	return value
}
