package engine

// cardType is a card type (300.1); the catalog holds only the ones its cards need.
type cardType int

const (
	cardTypeArtifact cardType = iota + 1
	cardTypeInstant
	cardTypeLand
	cardTypeSorcery
)

// isPermanent reports whether a card of this type becomes a permanent when it resolves (110.4).
func (t cardType) isPermanent() bool {
	switch t {
	case cardTypeArtifact, cardTypeLand:
		return true
	case cardTypeInstant, cardTypeSorcery:
		return false
	default: // a card the catalog doesn't hold
		return false
	}
}

// card holds the characteristics of a card that the engine knows (109.3).
type card struct {
	cardType cardType
	cost     manaCost
}

// cardNamed returns the characteristics printed on the named card; a card the catalog doesn't hold has none.
func cardNamed(name string) card {
	switch name {
	case "Plains", "Island", "Swamp", "Mountain", "Forest":
		return card{cardType: cardTypeLand}
	case "Sol Ring":
		return card{cardType: cardTypeArtifact, cost: manaCost{generic: 1}}
	case "Opt": // TODO(#7): scry 1, then draw a card.
		return card{cardType: cardTypeInstant, cost: manaCost{symbols: manaPool{ColorBlue: 1}}}
	case "Mana Leak": // TODO(#7): counter target spell unless its controller pays {3}.
		return card{cardType: cardTypeInstant, cost: manaCost{symbols: manaPool{ColorBlue: 1}, generic: 1}}
	case "Ponder": // TODO(#7): look at the top three cards, then draw a card.
		return card{cardType: cardTypeSorcery, cost: manaCost{symbols: manaPool{ColorBlue: 1}}}
	default:
		return card{}
	}
}

// basicLandMana returns the mana a basic land produces through its intrinsic mana ability (305.6); ok is false for any other card.
func basicLandMana(name string) (c Color, ok bool) {
	switch name {
	case "Plains":
		return ColorWhite, true
	case "Island":
		return ColorBlue, true
	case "Swamp":
		return ColorBlack, true
	case "Mountain":
		return ColorRed, true
	case "Forest":
		return ColorGreen, true
	default:
		return 0, false
	}
}

func isBasicLand(name string) bool {
	_, ok := basicLandMana(name)
	return ok
}
