package objects

import (
	"mtg-engine/engine/internal/layers"
	"mtg-engine/engine/internal/replacement"
	"mtg-engine/internal/cardtext"
	"mtg-engine/model"
)

// Spec is what a new object is made of, as it is added to the table ([Table.Add]): what a zone change creates (400.7).
type Spec struct {
	layers.ObjectState

	Cast CastRecord
	Card model.CardID // 0, no card, for an ability on the stack (405.1)
	// Was is the object that becomes this one as it leaves its zone (400.7); 0 for one that was no object before.
	Was model.ObjectID
	// Ability is what an ability on the stack is (113.1c), and Source the object that has it (113.7); nil and 0 for a card.
	Ability OnStack
	Source  model.ObjectID
	Tapped  bool // it enters the battlefield tapped (110.5b)
	Died    bool // it is put into a graveyard from the battlefield (700.4)
	// EnteredTurn is the turn it comes under its controller's control (302.6), also the one it enters its zone (400.7), and SourceTurnedOver the number of times the source of an ability had transformed then (701.27g),
	// which [Table.SetSourceTurnedOver] replaces for a delayed or reflexive triggered ability.
	EnteredTurn, SourceTurnedOver int
	Timestamp                     cardtext.Timestamp // 613.7d
}

// ZoneChange is a zone change to make (400.7): the object, the zone it is put into, on top, and what it is as it enters there.
// A new object a zone change creates is made as it enters, before the events of the move are recorded, so that what triggers on it entering,
// and looks back at it then, sees it as it is (603.6a, 603.10).
type ZoneChange struct {
	ID model.ObjectID
	// Enters is the state it enters in (400.7): the zone it is put into and, on the battlefield or the stack, who controls it (108.4, 110.2), the form it has
	// (a prototyped spell becomes a prototyped permanent, 719.3b; a land enters with the face played up, 712.9) and what its cast made it (702.103b), which the
	// permanent a spell becomes keeps (400.7a). In another zone, an object is its owner's and itself (108.4a, 400.3), whatever it says.
	Enters layers.ObjectState
	// Cast is the record of the spell's cast it enters with: the spell put on the stack has the choices made casting it (601.2b-h), and the permanent it becomes
	// who cast it and the costs paid (400.7d). It is dropped in another zone.
	Cast     CastRecord
	Tapped   bool           // it enters the battlefield tapped (110.5b), as the instruction says: "put it onto the battlefield tapped"
	Counters model.Counters // it enters the battlefield with them, as the instruction says (122.6)
	// SelfReplacement is the self-replacement effect of the spell or ability that moves it (614.15), which applies to this move before others (616.1a); nil for none.
	SelfReplacement *replacement.Of[model.ProposedZoneChange]
	AttachTo        model.Recipient // it enters the battlefield attached to that permanent or player, as an Aura spell resolving does (303.4b, 608.3c); nothing, unless AttachSaid, has the player of an Aura choose (303.4f)
	// AttachSaid reports that the instruction says what it enters attached to, AttachTo, which is nothing for an object that is undefined: nobody chooses it then (303.4i).
	AttachSaid bool
	// Position is where in its owner's library it is put (401.4, 401.7).
	Position model.LibraryPosition
	// OfPhasedOut reports that a rule that mentions phased-out permanents moves this one (800.4a, 702.26n); no other phased-out object moves (702.26b).
	OfPhasedOut bool
	// Discard is what has its owner discard it, as it moves from their hand (701.9a); 0 for a move that is no discard.
	Discard model.DiscardCause
	// Sacrifice reports that its controller sacrifices it, as it moves from the battlefield (701.21a).
	Sacrifice bool
}
