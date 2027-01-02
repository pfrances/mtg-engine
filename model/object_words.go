package model

// Object is an object (109.1) as a [View] sees it: as it is, or as it last was if it has ceased to exist (608.2h).
type Object struct {
	Characteristics

	// Colors are its colors (105.2): those of its mana cost and color indicator (202.2, 204.2), as layer 5 then makes them (105.3, 613.1e).
	Colors Colors
	ID     ObjectID
	Kind   ObjectKind
	// Token reports whether it is a token (111.1), which isn't a card (111.6).
	Token bool
	Zone  Zone // the zone it is in, or last was in
	// Owner is the player who owns it (108.3). An ability on the stack has none: it is its controller.
	Owner PlayerID
	// Controller is the player who controls it. A card that is neither a permanent nor a spell has none: it is its owner (108.4a).
	Controller PlayerID
	Counters   Counters
	Tapped     bool // it is a tapped permanent (110.5)
	// Monstrous reports whether it is a monstrous permanent, a designation monstrosity gives it until it leaves the battlefield (701.37b).
	Monstrous bool
	// Commander reports whether it is a commander (903.3), as its card is designated whatever zone it is in, and a permanent or spell that is its card (903.3d).
	Commander bool
	// CommandZoneCasts is how many times its owner has cast its card from the command zone this game (903.8).
	CommandZoneCasts int
	// Warped reports whether it is a card exiled by the delayed triggered ability of a warp ability (702.185b).
	Warped bool
	// DiscardedTurn is the number of the turn in which it was discarded, counted from 1 like [Casting].Turn, for the card the discard made (701.9a, 400.7);
	// 0 for any other object.
	DiscardedTurn int
	// AlternativeCost is the alternative cost paid to cast it (118.9a, 601.2b), for a spell or the permanent it became, which remembers it (400.7d);
	// 0 for one cast for its mana cost, one not cast, and a card it became in another zone (400.7).
	AlternativeCost AlternativeCostKind
	// OptionalPaid is the optional additional costs paid to cast it (601.2b), for a spell or the permanent it became, as AlternativeCost is.
	OptionalPaid OptionalPaid
	// CastBy is who cast it, for a spell or the permanent it became, as AlternativeCost is; nobody for one not cast, as a copy of a spell (707.10).
	CastBy Caster
	// ColorsSpent is the colors of the mana spent to cast the spell (601.2h); none for any other object: the permanent it became, which doesn't keep them yet,
	// and a copy of a spell, which isn't cast (707.10).
	ColorsSpent Colors
	X           int // the value announced for X as it was cast or activated, for a spell or ability on the stack (107.3a)
	// Form is, for a spell or a permanent, which of its card's sets of characteristics it has (601.3e): a half, its Adventure, prototyped, or the face of its
	// double-faced card that is up (712.6); [FormNormal] for the card's normal ones.
	Form Form
	// Transformed reports whether it is a nonmodal double-faced spell or permanent with its back face up (701.27h, 712.6b, 712.6d),
	// and FrontCost is then the mana cost of its front face, which its mana value is calculated from (202.3b).
	Transformed bool
	FrontCost   ManaCost
	// AttachedTo is, for a permanent, the object it is attached to (301.5a, 303.4b); 0 for none.
	AttachedTo ObjectID
	// AttachedPlayer is the player an Aura is attached to, the enchanted player (303.4b); the zero [Recipient] for none.
	AttachedPlayer Recipient
	// Chosen is what the permanent chose as it entered (607.2d).
	Chosen Chosen
}

// ObjectKind is what an object is (109.1), which its zone decides, but for an ability on the stack and an emblem: it is the same as long as the object exists (400.7).
// A token on the battlefield is a permanent, and so is a card there (110.1).
// Copies of cards (109.1) aren't in the list: each has the kind of the card it copies.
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
	// ObjectKindEmblem is an emblem, in the command zone (114.1).
	ObjectKindEmblem
)

// ManaValue returns the mana value of the object (202.3), X being 0 except on the stack (202.3e).
// A transformed one's is calculated as though it had the mana cost of its front face (202.3b).
func (o Object) ManaValue() int {
	cost := o.ManaCost
	if o.Transformed {
		cost = o.FrontCost
	}
	value := cost.ManaValue()
	if o.Zone == ZoneStack {
		value += o.X * cost.X
	}
	return value
}

// Caster is who cast a spell: a player, or nobody, which is the zero value.
type Caster int // player p is p+1

// CasterOf returns the player as the one who cast a spell, which "if you cast it" asks of the [Object]'s CastBy.
func CasterOf(p PlayerID) Caster { return Caster(p) + 1 }
