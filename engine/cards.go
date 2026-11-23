package engine

import "errors"

// cardType is a card type (300.1); the catalog holds only the ones its cards need.
type cardType int

const (
	cardTypeArtifact cardType = iota + 1
	cardTypeCreature
	cardTypeInstant
	cardTypeLand
	cardTypeSorcery
)

// isPermanent reports whether a card of this type becomes a permanent when it resolves (110.4).
func (t cardType) isPermanent() bool {
	switch t {
	case cardTypeArtifact, cardTypeCreature, cardTypeLand:
		return true
	case cardTypeInstant, cardTypeSorcery:
		return false
	default:
		return false
	}
}

// ErrUnknownCard is returned when a player casts or plays a card the engine's catalog doesn't hold, so whose characteristics it doesn't know (109.3).
var ErrUnknownCard = errors.New("card not in the catalog")

// card holds the characteristics of a card that the engine knows (109.3).
type card struct {
	cardType  cardType
	cost      manaCost
	tapsFor   manaAbility // its "{T}: Add ..." mana ability (605.1a); the zero value if it has none
	power     int         // a creature's power (208.1)
	toughness int         // a creature's toughness (208.1)
	infect    bool        // its damage is dealt as poison counters and -1/-1 counters (702.90)
}

// manaAbilityKind is what a "{T}: Add ..." mana ability adds (106.3, 605.1a).
type manaAbilityKind int

const (
	// manaAbilityFixed adds the same mana each time it resolves, such as a basic land's (305.6).
	manaAbilityFixed manaAbilityKind = iota + 1
	// manaAbilityCommanderIdentity adds one mana of any color in its controller's commander's color identity, which they choose (903.4).
	manaAbilityCommanderIdentity
)

// manaAbility is a card's "{T}: Add ..." mana ability (605.1a); its zero value is no mana ability.
type manaAbility struct {
	kind   manaAbilityKind
	mana   manaPool // the mana a manaAbilityFixed ability adds
	damage int      // the damage it deals to its controller as it adds the mana
}

// exists reports whether the card has the mana ability, that is whether it isn't the zero value.
func (a manaAbility) exists() bool { return a.kind != 0 }

// addsMana returns the mana ability "{T}: Add [mana]", which adds the same mana each time.
func addsMana(mana manaPool) manaAbility { return manaAbility{kind: manaAbilityFixed, mana: mana} }

// inColorIdentity reports whether the color is in the card's color identity: the colors of the mana symbols in its mana cost (903.4).
// TODO(#18): the mana symbols in its rules text, its characteristic-defining abilities and its color indicator count too.
func (c card) inColorIdentity(color Color) bool {
	return color != ColorColorless && c.cost.symbols[color] > 0 // 105.2c: colorless mana has no color
}

// cardNamed returns the characteristics printed on the named card; ok is false for a card the catalog doesn't hold.
func cardNamed(name string) (c card, ok bool) {
	switch name {
	// 305.6: a basic land has the intrinsic ability "{T}: Add [its mana symbol]".
	case "Plains":
		return card{cardType: cardTypeLand, tapsFor: addsMana(manaPool{ColorWhite: 1})}, true
	case "Island":
		return card{cardType: cardTypeLand, tapsFor: addsMana(manaPool{ColorBlue: 1})}, true
	case "Swamp":
		return card{cardType: cardTypeLand, tapsFor: addsMana(manaPool{ColorBlack: 1})}, true
	case "Mountain":
		return card{cardType: cardTypeLand, tapsFor: addsMana(manaPool{ColorRed: 1})}, true
	case "Forest":
		return card{cardType: cardTypeLand, tapsFor: addsMana(manaPool{ColorGreen: 1})}, true
	case "Ancient Tomb": // {T}: Add {C}{C}. Ancient Tomb deals 2 damage to you.
		return card{cardType: cardTypeLand, tapsFor: manaAbility{kind: manaAbilityFixed, mana: manaPool{ColorColorless: 2}, damage: 2}}, true
	case "Sol Ring":
		return card{cardType: cardTypeArtifact, cost: manaCost{generic: 1}, tapsFor: addsMana(manaPool{ColorColorless: 2})}, true
	case "Arcane Signet":
		return card{cardType: cardTypeArtifact, cost: manaCost{generic: 2}, tapsFor: manaAbility{kind: manaAbilityCommanderIdentity}}, true
	case "Glistener Elf":
		return card{cardType: cardTypeCreature, cost: manaCost{symbols: manaPool{ColorGreen: 1}}, power: 1, toughness: 1, infect: true}, true
	case "Llanowar Elves": // {T}: Add {G}.
		return card{cardType: cardTypeCreature, cost: manaCost{symbols: manaPool{ColorGreen: 1}}, tapsFor: addsMana(manaPool{ColorGreen: 1}), power: 1, toughness: 1}, true
	case "Grizzly Bears":
		return card{cardType: cardTypeCreature, cost: manaCost{symbols: manaPool{ColorGreen: 1}, generic: 1}, power: 2, toughness: 2}, true
	case "Hill Giant":
		return card{cardType: cardTypeCreature, cost: manaCost{symbols: manaPool{ColorRed: 1}, generic: 3}, power: 3, toughness: 3}, true
	case "Atraxa, Praetors' Voice": // TODO(#10): flying, vigilance, deathtouch, lifelink. TODO(#15): at the beginning of your end step, proliferate.
		return card{cardType: cardTypeCreature, cost: manaCost{symbols: manaPool{ColorWhite: 1, ColorBlue: 1, ColorBlack: 1, ColorGreen: 1}}, power: 4, toughness: 4}, true
	case "Tobias Andrion":
		return card{cardType: cardTypeCreature, cost: manaCost{symbols: manaPool{ColorWhite: 1, ColorBlue: 1}, generic: 3}, power: 4, toughness: 4}, true
	case "Opt": // TODO(#7): scry 1, then draw a card.
		return card{cardType: cardTypeInstant, cost: manaCost{symbols: manaPool{ColorBlue: 1}}}, true
	case "Mana Leak": // TODO(#7): counter target spell unless its controller pays {3}.
		return card{cardType: cardTypeInstant, cost: manaCost{symbols: manaPool{ColorBlue: 1}, generic: 1}}, true
	case "Ponder": // TODO(#7): look at the top three cards, then draw a card.
		return card{cardType: cardTypeSorcery, cost: manaCost{symbols: manaPool{ColorBlue: 1}}}, true
	default:
		return card{}, false
	}
}
