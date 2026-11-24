package model

// Object is an object (109.1) as an ability sees it: as it is, or as it last was if it has ceased to exist (608.2h).
type Object struct {
	Characteristics

	ID   ObjectID
	Kind ObjectKind
	// Token reports whether it is a token (111.1), which isn't a card (111.6).
	Token bool
	Zone  Zone // the zone it is in, or last was in
	// Owner is the player who owns it (108.3). An ability on the stack has none: it is its controller.
	Owner PlayerID
	// Controller is the player who controls it. A card that is neither a permanent nor a spell has none: it is its owner (108.4a).
	Controller PlayerID
	Counters   Counters
	X          int // the value announced for X as it was cast or activated, for a spell or ability on the stack (107.3a)
}

// ObjectKind is what an object is (109.1), which its zone decides: it is the same as long as the object exists (400.7).
// A token on the battlefield is a permanent, and so is a card there (110.1).
// Copies of cards and emblems (109.1) aren't in the list, as the engine has none.
type ObjectKind int

const (
	// ObjectKindCard is a card in a zone other than the battlefield and the stack.
	ObjectKindCard ObjectKind = iota + 1
	// ObjectKindSpell is a spell: a card on the stack (112.1).
	ObjectKindSpell
	// ObjectKindAbility is an activated or triggered ability on the stack (113.1c).
	ObjectKindAbility
	// ObjectKindPermanent is a permanent: a card or token on the battlefield (110.1).
	ObjectKindPermanent
)

// ManaValue returns the mana value of the object (202.3), X being 0 except on the stack (202.3e).
func (o Object) ManaValue() int {
	value := o.ManaCost.ManaValue()
	if o.Zone == ZoneStack {
		value += o.X * o.ManaCost.X
	}
	return value
}

// Characteristics are the characteristics of an object other than its abilities (109.3).
type Characteristics struct {
	Name         string
	ManaCost     ManaCost
	Supertypes   SupertypeSet
	Types        TypeSet
	Subtypes     List[string]
	Keywords     KeywordSet
	Toxic        int // the total toxic value (702.164b)
	Restrictions RestrictionSet
	Power        int
	Toughness    int
}
