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

// ManaCost is what a player must spend from their mana pool to cast a card (202.1a).
type ManaCost struct {
	Symbols Mana // the colored and colorless mana symbols, which only mana of that type pays (107.4a, 107.4c)
	// Phyrexian counts the Phyrexian mana symbols by color, {W/P} and the like: each is paid with one mana of its color or with 2 life (107.4f).
	Phyrexian Mana
	// Hybrid counts the hybrid mana symbols, {W/U} and the like: each is paid with one mana of either of its colors (107.4e).
	Hybrid  HybridMana
	Generic int // paid with any type of mana (107.4b)
	X       int // the number of {X} symbols, each generic mana of the value its caster announces (107.3a)
}

// Plus returns the cost with the other's mana symbols, generic mana and {X} added to it (601.2f).
func (c ManaCost) Plus(other ManaCost) ManaCost {
	c.Symbols.Add(other.Symbols)
	c.Phyrexian.Add(other.Phyrexian)
	c.Hybrid.Add(other.Hybrid)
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
	for _, n := range c.Hybrid {
		value += int(n) // 202.3f: the largest component of a symbol of two colors is 1
	}
	return value
}

// SpendAsThough is how an effect lets a player spend mana to pay a cost (609.4b): as though it were mana of any color, or of any type. It changes neither the cost
// nor what mana was spent, only which mana may pay which mana symbol. Its zero value is none: each symbol is paid with mana of its own type (107.4).
type SpendAsThough int

const (
	// SpendAsThoughAnyColor is "as though it were mana of any color": a colored mana symbol, a Phyrexian one included, may be paid with any mana, colorless mana too;
	// a colorless one, {C}, only with colorless mana, which colored mana spent as though it were of another color isn't (107.4c).
	SpendAsThoughAnyColor SpendAsThough = iota + 1
	// SpendAsThoughAnyType is "as though it were mana of any type", or "mana of any type can be spent": every mana symbol may be paid with any mana.
	// It allows all [SpendAsThoughAnyColor] does, and more.
	SpendAsThoughAnyType
)

// AnyManaPays reports whether any mana may pay a mana symbol of the color, spent so (609.4b); [ColorColorless] is {C}.
// What isn't a color nor a type of mana isn't changed: {S}, which mana from a snow source pays (107.4h), when the model has it, and a restriction on how mana
// may be spent, which still applies (Mycosynth Lattice's ruling of 2004-12-01). A hybrid symbol is paid with any mana if either of its halves is (107.4e).
func (s SpendAsThough) AnyManaPays(symbol Color) bool {
	switch s {
	case SpendAsThoughAnyColor:
		return symbol != ColorColorless
	case SpendAsThoughAnyType:
		return true
	}
	return false
}

// Or returns the broader of the two (609.4a): when two effects let a player spend mana as though, both apply, and any type allows all any color does.
func (s SpendAsThough) Or(t SpendAsThough) SpendAsThough {
	switch {
	case s == SpendAsThoughAnyType || t == SpendAsThoughAnyType:
		return SpendAsThoughAnyType
	case s == SpendAsThoughAnyColor || t == SpendAsThoughAnyColor:
		return SpendAsThoughAnyColor
	}
	return 0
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
	// ManaAbilityKindChosenColor adds one mana of the color its permanent chose as it entered, none if it chose none (607.2d, 607.5a).
	ManaAbilityKindChosenColor
	// ManaAbilityKindYourLandType adds one mana of any type, colorless included (106.1b), that a land its controller controls could produce, which they choose (106.7).
	ManaAbilityKindYourLandType
	// ManaAbilityKindAnyCombination adds one mana of any color, its controller choosing the color of each mana it adds (105.4): "Add two mana in any combination of colors"
	// is it with an Amount of two.
	ManaAbilityKindAnyCombination
)

// ManaAbility is a mana ability (605.1a): an activated ability without a target that adds mana as it resolves, and isn't a loyalty ability. Its zero value is no mana ability.
// It is an element of [CopiableValues].Abilities or a [GrantAbility].
type ManaAbility struct {
	// Cost is its cost: {T} is Cost.Tap, and "Sacrifice this permanent" Cost.SacrificeSelf (701.21a), one of which it has; it may ask mana, but no {X} or Phyrexian mana, and life besides.
	Cost   Cost
	Kind   ManaAbilityKind
	Mana   Mana // the mana a ManaAbilityKindFixed ability adds
	Damage int  // the damage it deals to its controller as it adds the mana
	// Amount returns how many times it adds what its kind says, as it resolves (608.2h): "for each charge counter on [this permanent]", or "X mana of any one color".
	// Nil is once, and 0 or less adds nothing (107.1b).
	Amount func(View) int
	// Terms are what the mana it adds carries besides its type, such as a restriction on spending it (106.6).
	Terms ManaTerms
	// Condition is what it takes to activate it, "Activate only if ..." (602.5b); nil for no condition.
	Condition func(View) bool
}

// TriggeredManaAbility is the triggered mana ability "Whenever you tap a permanent for [TapsFor], add an additional [Adds]" (605.1b): as its controller activates a mana ability
// that taps a permanent (106.12) and produces mana of the type (106.12a), they add its mana at once, without the stack (605.4a).
// It is an element of [CopiableValues].Abilities or a [GrantAbility].
type TriggeredManaAbility struct {
	TapsFor Color
	Adds    Mana
}

// AddsMana returns the mana ability "{T}: Add [mana]", which adds the same mana each time.
func AddsMana(mana Mana) ManaAbility {
	return ManaAbility{Cost: Cost{Tap: true}, Kind: ManaAbilityKindFixed, Mana: mana}
}
