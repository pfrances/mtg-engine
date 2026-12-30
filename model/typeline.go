package model

// CardType is a card type (300.1).
type CardType int

const (
	CardTypeArtifact CardType = iota + 1
	CardTypeBattle
	CardTypeCreature
	CardTypeEnchantment
	CardTypeInstant
	CardTypeKindred
	CardTypeLand
	CardTypePlaneswalker
	CardTypeSorcery
)

// cardTypeNames are the names of the card types, as a type line says them.
var cardTypeNames = [...]string{ //nolint:gochecknoglobals // a lookup table, read-only
	CardTypeArtifact: "artifact", CardTypeBattle: "battle", CardTypeCreature: "creature", CardTypeEnchantment: "enchantment", CardTypeInstant: "instant",
	CardTypeKindred: "kindred", CardTypeLand: "land", CardTypePlaneswalker: "planeswalker", CardTypeSorcery: "sorcery",
}

// String returns the name of the card type, "" for none.
func (t CardType) String() string { return cardTypeNames[t] }

// TypeSet is a set of card types: an object can have several, such as an artifact creature (205.2a). Its zero value is the empty set.
type TypeSet uint16

// NewTypeSet returns the set of the card types.
func NewTypeSet(types ...CardType) TypeSet {
	var s TypeSet
	for _, t := range types {
		s |= 1 << t
	}
	return s
}

// allTypes is the set of every card type.
const allTypes TypeSet = 1<<(CardTypeSorcery+1) - 1<<CardTypeArtifact

// Has reports whether the set holds the card type.
func (s TypeSet) Has(t CardType) bool { return s&(1<<t) != 0 }

// IsPermanent reports whether an object with these card types becomes a permanent when it resolves (110.4).
func (s TypeSet) IsPermanent() bool {
	return s&NewTypeSet(CardTypeArtifact, CardTypeBattle, CardTypeCreature, CardTypeEnchantment, CardTypeLand, CardTypePlaneswalker) != 0
}

// Supertype is a supertype (205.4a).
type Supertype int

const (
	SupertypeBasic Supertype = iota + 1
	SupertypeLegendary
	SupertypeSnow
	SupertypeWorld
)

// SupertypeSet is a set of supertypes; its zero value is the empty set.
type SupertypeSet uint8

// NewSupertypeSet returns the set of the supertypes.
func NewSupertypeSet(supertypes ...Supertype) SupertypeSet {
	var s SupertypeSet
	for _, t := range supertypes {
		s |= 1 << t
	}
	return s
}

// allSupertypes is the set of every supertype.
const allSupertypes SupertypeSet = 1<<(SupertypeWorld+1) - 1<<SupertypeBasic

// Has reports whether the set holds the supertype.
func (s SupertypeSet) Has(t Supertype) bool { return s&(1<<t) != 0 }

// TypeLine is the card types and subtypes an object becomes (205.1a).
type TypeLine struct {
	Types    TypeSet
	Subtypes List[string]
}
