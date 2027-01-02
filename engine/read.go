package engine

import (
	"mtg-engine/engine/internal/layers"
	"mtg-engine/engine/internal/objects"
	"mtg-engine/engine/internal/targeting"
	"mtg-engine/model"
)

// Object is an object of the game (109.1) as a consumer of the engine reads it, through [Game.Object]: its characteristics as the layers make them (613.1),
// its status (110.5), what is marked on it and, on the stack, what was chosen for it and what caused it. Its values are the game's at the read, not followed afterwards. It is the referee's read, which sees a phased-out permanent
// where the rules and the cards treat it as though it doesn't exist (702.26b): no continuous effect applies to it, so it has its own characteristics, counters included,
// and the controller it phases in under, as phasing changes no control (702.26d).
// It reads an object in any zone, the hidden ones included (400.2); [PlayerView] is a player's.
//
// It leaves out the object's abilities; which of its card's sets of characteristics it has, its form (601.3e: a half of a split card, an Adventure, prototyped, a face);
// what else casting it recorded (the value announced for X, its alternative cost);
// and whether it is goaded ([Game.IsGoaded]).
type Object struct {
	ID   model.ObjectID
	Kind model.ObjectKind
	// Zone is the zone it is in, or last was in. A phased-out permanent is on the battlefield, with PhasedOut.
	Zone model.Zone
	// CeasedToExist reports whether it no longer exists: it moved to another zone and became a new object (400.7), was a token in a zone other than the battlefield (111.7),
	// was an ability that has left the stack (608.2n), or left the game (800.4a, 702.26k). The other fields are then its last known information (608.2h),
	// but for Modes, Targets and Causes, which are nil, and the Name of an ability, which is its source's as it now is. Zone, Tapped, PhasedOut and AttachedTo say where and how it last was.
	CeasedToExist bool
	// Owner is the player who owns it (108.3); an ability on the stack has none, and is its controller's.
	Owner model.PlayerID
	// Controller is the player who controls it (108.4), as the layers make it (613.1b); a card that is neither a permanent nor a spell is its owner's (108.4a),
	// and a phased-out permanent the player it phases in under's (702.26d): the one an effect still in force gives it to, or else the one it entered the battlefield under.
	Controller model.PlayerID
	// Token reports whether it is a token (111.1).
	Token bool
	// Commander reports whether it is a commander (903.3), whatever zone it is in.
	Commander bool
	// Card is the card that represents it (108.2), the same for every object the card has been (400.7), which [Game.CardName] names; whose it is, is Owner.
	// It is 0 for what no card represents: an ability, a token, a copy of a card or of a spell, and an emblem.
	Card model.CardID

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
	// FaceDown reports whether it is face down (110.5): its characteristics are not its card's (406.3a, 708.2), but as [PlayerView] reads one its player may look at.
	FaceDown bool

	Tapped bool
	// PhasedOut reports whether it is a phased-out permanent (702.26b), which the rules treat as though it doesn't exist.
	PhasedOut bool
	Counters  model.Counters
	// Damage is the damage marked on it (120.6).
	Damage int
	// AttachedTo is, for a permanent, the object it is attached to (303.4b); 0 for none. The game treats a phased-out permanent as attached to nothing (702.26b),
	// as it does one that has ceased to exist: the field keeps what it was attached to.
	AttachedTo model.ObjectID
	// AttachedPlayer is the player an Aura is attached to (303.4b); the zero recipient for none.
	AttachedPlayer model.Recipient

	// Source is its source (113.7): for an ability on the stack, the object whose ability it is, which may have ceased to exist since; for any other object, itself.
	// It is 0 for an ability that has no source (726.2).
	Source model.ObjectID
	// Modes are the modes chosen for a modal spell or ability on the stack (700.2), by index and in the order printed; nil for an object that isn't on the stack,
	// one that has left it included, or isn't modal.
	Modes []int
	// Targets are the targets of a spell or ability on the stack (115.1), in the order of the instances of the word "target" in its text;
	// nil for an object that isn't on the stack, one that has left it included, or has no target.
	Targets []model.Target
	// Causes are the events that caused a triggered ability on the stack to trigger (603.2); nil for a state trigger (603.8), which no event causes, and for any other object,
	// an ability that has left the stack included.
	Causes []model.Event
}

// Object returns the object of the ID as it is now; one that has ceased to exist as it last existed (608.2h), with CeasedToExist, which says what its fields then hold. ok is false for an ID no object has had.
func (g *Game) Object(id model.ObjectID) (o Object, ok bool) {
	if !g.world.Objects.Known(id) {
		return Object{}, false
	}
	return g.objectRead(id, g.characteristics(id)), true
}

// CardName returns the name of the card, which is that of its front face, or both of a split card's (709.4a), whatever name an object of it has, as an Adventure's (716.3b);
// "" for an ID no card has.
func (g *Game) CardName(c model.CardID) string {
	if !g.world.Objects.IsCard(c) {
		return ""
	}
	return g.world.Objects.Card(c).Entry().Name
}

// objectRead returns the object of the ID, which one has had, as [Game.Object] reads it, with those characteristics.
func (g *Game) objectRead(id model.ObjectID, c layers.Characteristics) Object {
	seen := g.world.ObjectWith(id, c)
	obj := g.world.Objects.Object(id)
	o := Object{
		ID: id, Kind: seen.Kind, Zone: seen.Zone, Owner: seen.Owner, Controller: seen.Controller, Token: seen.Token, Commander: seen.Commander,
		Name: seen.Name, ManaCost: seen.ManaCost, ManaValue: seen.ManaValue(), Colors: seen.Colors, Supertypes: seen.Supertypes, Types: seen.Types, Subtypes: seen.Subtypes,
		Keywords: seen.Keywords, Power: seen.Power, Toughness: seen.Toughness, Transformed: seen.Transformed,
		CeasedToExist: obj.CeasedToExist, Tapped: seen.Tapped, Counters: seen.Counters, Damage: obj.Damage(), AttachedTo: seen.AttachedTo, AttachedPlayer: seen.AttachedPlayer,
		FaceDown: obj.Facing != layers.FaceUp,
		Source:   g.source(id), Modes: targeting.Modes(&g.world, (*asks)(g), id, c), Targets: targeting.Targets(&g.world, id), Causes: g.causes(id),
	}
	if card := obj.Card(); g.world.Objects.IsCard(card) {
		o.Card = card
	}
	if obj.Zone == objects.ZonePhasedOut { // a card sees it in no zone (702.26b); it is still a permanent on the battlefield (110.5), under the same control (702.26d)
		o.Kind, o.Zone, o.PhasedOut = model.ObjectKindPermanent, model.ZoneBattlefield, true
		o.Controller = g.controllerPhasedOutToo(id)
	}
	return o
}

// causes returns the events that caused the triggered ability on the stack to trigger (603.2); nil for a state trigger (603.8), which no event causes, and for anything else.
func (g *Game) causes(id model.ObjectID) []model.Event {
	if !g.world.Objects.InZone(id, model.ZoneStack, 0) || g.world.Objects.Object(id).Triggering() == nil {
		return nil
	}
	return g.world.Objects.Object(id).Triggering().Causes()
}

// Triggered returns the triggered abilities that wait to be put on the stack (603.3), in the order they triggered.
func (g *Game) Triggered() []TriggeredAbility {
	waiting := g.triggers.Waiting()
	triggered := make([]TriggeredAbility, len(waiting))
	for i, t := range waiting {
		triggered[i] = TriggeredAbility{Source: t.Source, Ability: t.Ability, ID: t.ID, Condition: t.Condition, Causes: t.Causes()}
	}
	return triggered
}

// TriggeredAbility is a triggered ability that has triggered and waits to be put on the stack (603.3).
// It is controlled by the player who controlled its source as it triggered (603.3a), or,
// for an ability with no source, by the player who was the monarch then (726.2).
type TriggeredAbility struct {
	Source  model.ObjectID // the object whose ability triggered (113.7), which may have ceased to exist since (603.10a); 0 for an ability with no source (726.2)
	Ability int            // the index of the ability among the source's abilities as it triggered, static ones included; -1 for one that is none of them: a reflexive (603.12) or delayed (603.7) one, or one with no source (726.2)
	// ID identifies this triggering in the game: an ability can trigger several times at once (603.2c), on different events.
	ID int
	// Condition is a short description of the trigger condition of an ability of a card of the [Catalog], for what chooses; empty if it has none.
	Condition string
	// Causes are the events that caused it to trigger (603.2d), which tell from each other the times an ability triggers at once; none for a state trigger (603.8) or an ability the engine itself puts on the stack.
	Causes []model.Event
}
