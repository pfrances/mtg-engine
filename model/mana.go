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
	// Phyrexian counts the Phyrexian mana symbols by color, {W/P} and the like: each is paid with one mana of its color or with 2 life (107.4f).
	Phyrexian Mana
	Generic   int // paid with any type of mana (107.4b)
	X         int // the number of {X} symbols, each generic mana of the value its caster announces (107.3a)
}

// Plus returns the cost with the other's mana symbols, generic mana and {X} added to it (601.2f).
func (c ManaCost) Plus(other ManaCost) ManaCost {
	c.Symbols.Add(other.Symbols)
	c.Phyrexian.Add(other.Phyrexian)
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
	for color := range c.Symbols {
		value += c.Symbols[color] + c.Phyrexian[color] // 107.4f: a Phyrexian mana symbol is one symbol of its color
	}
	return value
}

// ManaAbilityKind is what a "{T}: Add ..." mana ability adds (106.3, 605.1a).
type ManaAbilityKind int

const (
	// ManaAbilityKindFixed adds the same mana each time it resolves, such as a basic land's (305.6).
	ManaAbilityKindFixed ManaAbilityKind = iota + 1
	// ManaAbilityKindCommanderIdentity adds one mana of any color in its controller's commander's color identity, which they choose (903.4).
	ManaAbilityKindCommanderIdentity
	// ManaAbilityKindAnyColor adds one mana of any color, which its controller chooses (106.1a).
	ManaAbilityKindAnyColor
	// ManaAbilityKindOpponentLandColor adds one mana of any color that a land an opponent of its controller controls could produce, which its controller chooses (106.7).
	ManaAbilityKindOpponentLandColor
)

// ManaAbility is a mana ability (605.1a): an activated ability without a target that adds mana as it resolves, and isn't a loyalty ability. Its zero value is no mana ability.
// As [CopiableValues].ManaAbility or in [AddManaAbility], it is "{T}: Add ...", its cost {T} and, with SacrificeSelf, sacrificing its permanent; in [CopiableValues].Abilities
// or a [GrantAbility], its cost is Cost.
// TODO(#108): Cost becomes its only cost once the cards are written with Abilities.
type ManaAbility struct {
	// Cost is its cost, in Abilities or a GrantAbility: {T} is Cost.Tap. The engine pays only {T} and sacrificing its permanent yet.
	Cost   Cost
	Kind   ManaAbilityKind
	Mana   Mana // the mana a ManaAbilityKindFixed ability adds
	Damage int  // the damage it deals to its controller as it adds the mana
	// SacrificeSelf is "{T}, Sacrifice this permanent: Add ..." (605.1a, 701.21a): its controller sacrifices the permanent as they pay, once it is tapped.
	SacrificeSelf bool
}

// AddsMana returns the mana ability "{T}: Add [mana]", which adds the same mana each time.
func AddsMana(mana Mana) ManaAbility { return ManaAbility{Kind: ManaAbilityKindFixed, Mana: mana} }

// Exists reports whether it is a mana ability, that is whether it isn't the zero value.
func (a ManaAbility) Exists() bool { return a.Kind != 0 }
