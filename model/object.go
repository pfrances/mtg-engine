package model

// Object is an object (109.1) as a [View] sees it: as it is, or as it last was if it has ceased to exist (608.2h).
//
// Its characteristics (109.3) and its controller, which continuous effects can change, are read through methods: while characteristics are being computed, the engine
// so knows what an ability reads, hence which effects its own depends on (613.8a), whoever reads it, a filter's data or a card's function.
type Object struct {
	ID   ObjectID
	Kind ObjectKind
	// Token reports whether it is a token (111.1), which isn't a card (111.6).
	Token bool
	Zone  Zone // the zone it is in, or last was in
	// Owner is the player who owns it (108.3). An ability on the stack has none: it is its controller.
	Owner    PlayerID
	Counters Counters
	X        int // the value announced for X as it was cast or activated, for a spell or ability on the stack (107.3a)

	c          Characteristics
	controller PlayerID
	read       *LayerSet // what is read of it is noted there; nil if nobody watches
}

// As returns the object with the characteristics and the controller. The layers that can change those of them that are read are added to read, unless it is nil.
func (o Object) As(c Characteristics, controller PlayerID, read *LayerSet) Object {
	o.c, o.controller, o.read = c, controller, read
	return o
}

// The layers that can change what each method returns. Copy and text-changing effects can change any characteristic (707.2, 612.6).
const (
	readsAny       LayerSet = 1<<LayerCopy | 1<<LayerText
	readsControl   LayerSet = 1 << LayerControl
	readsTypes     LayerSet = readsAny | 1<<LayerType
	readsAbilities LayerSet = readsAny | 1<<LayerType | 1<<LayerAbility // a land type that is set removes abilities (305.7)
	readsPT        LayerSet = readsAny | 1<<LayerPTDefining | 1<<LayerPTSetting | 1<<LayerPTModify | 1<<LayerPTSwitch
)

// note adds the layers to those read, unless nobody watches.
func note(read *LayerSet, layers LayerSet) {
	if read != nil {
		*read |= layers
	}
}

// Name returns the name (201.1).
func (o Object) Name() string {
	note(o.read, readsAny)
	return o.c.Name
}

// ManaCost returns the mana cost (202.1).
func (o Object) ManaCost() ManaCost {
	note(o.read, readsAny)
	return o.c.ManaCost
}

// Supertypes returns the supertypes (205.4).
func (o Object) Supertypes() SupertypeSet {
	note(o.read, readsTypes)
	return o.c.Supertypes
}

// Types returns the card types (205.2).
func (o Object) Types() TypeSet {
	note(o.read, readsTypes)
	return o.c.Types
}

// Subtypes returns the subtypes (205.3).
func (o Object) Subtypes() List[string] {
	note(o.read, readsTypes)
	return o.c.Subtypes
}

// Abilities returns the abilities (113.1), keyword abilities among them.
func (o Object) Abilities() Abilities {
	note(o.read, readsAbilities)
	return o.c.Abilities
}

// Power returns the power (208.1).
func (o Object) Power() int {
	note(o.read, readsPT)
	return o.c.Power
}

// Toughness returns the toughness (208.1).
func (o Object) Toughness() int {
	note(o.read, readsPT)
	return o.c.Toughness
}

// Controller returns the player who controls it. A card that is neither a permanent nor a spell has none: it is its owner (108.4a).
func (o Object) Controller() PlayerID {
	note(o.read, readsControl)
	return o.controller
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
	cost := o.ManaCost()
	value := cost.ManaValue()
	if o.Zone == ZoneStack {
		value += o.X * cost.X
	}
	return value
}
