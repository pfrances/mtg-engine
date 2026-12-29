package engine

import (
	"mtg-engine/engine/internal/layers"
	"mtg-engine/engine/internal/objects"
	"mtg-engine/engine/internal/triggering"
	"mtg-engine/model"
)

// Object is an object of the game (109.1) as a consumer of the engine reads it, through [Game.Object]: its characteristics as the layers make them (613.1),
// its status (110.5) and what is marked on it. Its values are the game's at the read, not followed afterwards. It is the referee's read, which sees a phased-out permanent
// where the rules and the cards treat it as though it doesn't exist (702.26b): no continuous effect applies to it, so it has its own characteristics, counters included,
// and the controller it phases in under, as phasing changes no control (702.26d).
// It reads an object in any zone, the hidden ones included (400.2).
//
// It leaves out the object's abilities; which of its card's sets of characteristics it has, its form (601.3e: a half of a split card, an Adventure, prototyped, a face);
// what casting it recorded (the value announced for X, its alternative cost; its targets and modes are [Game.Targets] and [Game.Modes]);
// and whether it is goaded ([Game.IsGoaded]).
type Object struct {
	ID   model.ObjectID
	Kind model.ObjectKind
	// Zone is the zone it is in, or last was in. A phased-out permanent is on the battlefield, with PhasedOut.
	Zone model.Zone
	// Owner is the player who owns it (108.3); an ability on the stack has none, and is its controller's.
	Owner model.PlayerID
	// Controller is the player who controls it (108.4), as the layers make it (613.1b); a card that is neither a permanent nor a spell is its owner's (108.4a),
	// and a phased-out permanent the player it phases in under's (702.26d): the one an effect still in force gives it to, or else the one it entered the battlefield under.
	Controller model.PlayerID
	// Token reports whether it is a token (111.1).
	Token bool
	// Commander reports whether it is a commander (903.3), whatever zone it is in.
	Commander bool

	Name       string
	ManaCost   model.ManaCost
	ManaValue  int // its mana value (202.3): X is 0 but on the stack, and a transformed permanent's is its front face's (202.3b)
	Colors     model.Colors
	Supertypes model.SupertypeSet
	Types      model.TypeSet
	Subtypes   model.List[string]
	Keywords   model.KeywordSet
	// Power and Toughness are its power and toughness (208.1), counters included (122.1a).
	Power, Toughness int
	// Transformed reports whether it is a nonmodal double-faced permanent or spell with its back face up (712.6b); a modal one with its back face up is so by its form, which Object leaves out.
	Transformed bool
	// FaceDown reports whether it is face down (110.5): its characteristics are not its card's (406.3a, 708.2).
	FaceDown bool

	Tapped bool
	// PhasedOut reports whether it is a phased-out permanent (702.26b), which the rules treat as though it doesn't exist.
	PhasedOut bool
	Counters  model.Counters
	// Damage is the damage marked on it (120.6).
	Damage int
	// AttachedTo is, for a permanent, the object it is attached to (303.4b); 0 for none.
	AttachedTo model.ObjectID
}

// Object returns the object of the ID as it is now; one that has ceased to exist as it last existed (608.2h). ok is false for an ID no object has had.
func (g *Game) Object(id model.ObjectID) (o Object, ok bool) {
	if !g.objects.Known(id) {
		return Object{}, false
	}
	seen := g.objectOf(id)
	obj := g.objects.Object(id)
	o = Object{
		ID: id, Kind: seen.Kind, Zone: seen.Zone, Owner: seen.Owner, Controller: seen.Controller, Token: seen.Token, Commander: seen.Commander,
		Name: seen.Name, ManaCost: seen.ManaCost, ManaValue: seen.ManaValue(), Colors: seen.Colors(), Supertypes: seen.Supertypes, Types: seen.Types, Subtypes: seen.Subtypes,
		Keywords: seen.Keywords, Power: seen.Power, Toughness: seen.Toughness, Transformed: seen.Transformed,
		Tapped: seen.Tapped, Counters: seen.Counters, Damage: obj.Damage(), AttachedTo: seen.AttachedTo,
		FaceDown: obj.Facing != layers.FaceUp,
	}
	if obj.Zone == objects.ZonePhasedOut { // a card sees it in no zone (702.26b); it is still a permanent on the battlefield (110.5), under the same control (702.26d)
		o.Kind, o.Zone, o.PhasedOut = model.ObjectKindPermanent, model.ZoneBattlefield, true
		if !obj.CeasedToExist { // one that has ceased to exist keeps the controller it last had (608.2h), which seen has
			o.Controller = g.layers.PhasedOutController((*layersPort)(g), id)
		}
	}
	return o, true
}

// Triggered returns the triggered abilities that wait to be put on the stack (603.3), in the order they triggered.
func (g *Game) Triggered() []TriggeredAbility { return g.triggers.Waiting() }

// TriggeredAbility is a triggered ability that has triggered and waits to be put on the stack (603.3). [triggering.Triggered] documents its fields.
type TriggeredAbility = triggering.Triggered
