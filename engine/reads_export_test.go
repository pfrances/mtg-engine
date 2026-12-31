package engine

import (
	"mtg-engine/engine/choices"
	"mtg-engine/engine/internal/counters"
	"mtg-engine/engine/internal/targeting"
	"mtg-engine/model"
)

// The reads of one value of an object or a player, which the engine's tests make their claims through: a consumer of the engine reads them from [Game.Object] and [Game.Player] (#265).

// Name returns the name of the object (201.1); an object that has ceased to exist keeps the name it last had.
// It returns "" for an ID no object has had.
func (g *Game) Name(id model.ObjectID) string { return g.name(id) }

// Name is [Game.Name], "" for an object the player doesn't see too.
func (v PlayerView) Name(id model.ObjectID) string {
	o, _ := v.Object(id)
	return o.Name
}

// Referee returns the game the view is of, for a chooser of a test that clones it, acts on it or reads all of it as it is asked.
func Referee(v PlayerView) *Game { return v.g }

// Power returns the object's power (208.1), counters included (122.1a); an object that has ceased to exist keeps the power it last had.
// It returns 0 for an ID no object has had.
func (g *Game) Power(id model.ObjectID) int {
	if !g.world.Objects.Known(id) {
		return 0
	}
	return g.characteristics(id).Power
}

// Toughness returns the object's toughness (208.1), counters included (122.1a); an object that has ceased to exist keeps the toughness it last had.
// It returns 0 for an ID no object has had.
func (g *Game) Toughness(id model.ObjectID) int {
	if !g.world.Objects.Known(id) {
		return 0
	}
	return g.characteristics(id).Toughness
}

// Controller returns the player who controls the object (108.4); an object that has ceased to exist keeps the controller it last had.
// ok is false for an ID no object has had.
func (g *Game) Controller(id model.ObjectID) (p model.PlayerID, ok bool) {
	if !g.world.Objects.Known(id) {
		return 0, false
	}
	return g.controller(id), true
}

// Counters returns the number of counters of the kind on the object (122.1); an object that has ceased to exist keeps what it last had.
// It returns 0 for an ID no object has had.
func (g *Game) Counters(id model.ObjectID, kind model.CounterKind) int {
	if !g.world.Objects.Known(id) {
		return 0
	}
	return g.world.Objects.Object(id).Counters.Of(kind)
}

// Damage returns the damage marked on the object (120.3e); an object that has ceased to exist keeps what it last had.
// It returns 0 for an ID no object has had.
func (g *Game) Damage(id model.ObjectID) int {
	if !g.world.Objects.Known(id) {
		return 0
	}
	return g.world.Objects.Object(id).Damage()
}

// IsTapped reports whether the permanent is tapped; ok is false for an object that isn't on the battlefield, a phased-out permanent included,
// whose status [Game.Object] reads.
func (g *Game) IsTapped(id model.ObjectID) (tapped, ok bool) {
	o := g.world.Objects.Permanent(id)
	if o == nil {
		return false, false
	}
	return o.Tapped(), true
}

// IsPhasedOut reports whether the permanent is phased out (702.26b, 110.5); false for an object that isn't on the battlefield and for an ID no object has had,
// and for a phased-out permanent that has ceased to exist, as when its owner left the game (702.26k), which [Game.Object] reads as it last was, phased out.
func (g *Game) IsPhasedOut(id model.ObjectID) bool { return g.world.Objects.IsPhasedOut(id) }

// AttachedTo returns the object the permanent is attached to (303.4b): what an Aura enchants. It returns 0 for a permanent attached to nothing,
// and for an ID that isn't a permanent's, a phased-out permanent's or one that has ceased to exist included, whose host [Game.Object] reads.
func (g *Game) AttachedTo(id model.ObjectID) model.ObjectID {
	o := g.world.Objects.Permanent(id)
	if o == nil {
		return 0
	}
	return o.AttachedTo
}

// Source returns the source of the object (113.7): for an ability on the stack, the object whose ability it is, which may have ceased to exist since;
// for any other object, the object itself. It returns 0 for an ID no object has had.
func (g *Game) Source(id model.ObjectID) model.ObjectID {
	if !g.world.Objects.Known(id) {
		return 0
	}
	return g.source(id)
}

// Modes returns the modes chosen for the modal spell or ability on the stack (700.2), by index and in the order printed; nil for an object that isn't on the stack or isn't modal.
func (g *Game) Modes(id model.ObjectID) []int {
	if !g.world.Objects.Known(id) {
		return nil
	}
	return targeting.Modes((*targetingPort)(g), id, g.characteristics(id))
}

// Targets returns the targets of the spell or ability on the stack (115.1), in the order of the instances of the word "target" in its text;
// nil for an object that isn't on the stack or has no target.
func (g *Game) Targets(id model.ObjectID) []model.Target {
	return targeting.Targets((*targetingPort)(g), id)
}

// Causes returns the events that caused the triggered ability on the stack, of a card of a [Catalog], to trigger (603.2d); nil for a state trigger (603.8), which no event causes, or anything else.
func (g *Game) Causes(id model.ObjectID) []model.Event { return g.causes(id) }

// Life returns the player's life total; 0 for an ID no player has.
func (g *Game) Life(p model.PlayerID) int {
	if !g.world.Players.IsPlayer(p) {
		return 0
	}
	return g.world.Players.Life(p)
}

// HasLost reports whether the player has lost the game, so has left it (800.4); false for an ID no player has.
func (g *Game) HasLost(p model.PlayerID) bool { return g.world.Players.HasLeft(p) }

// PoisonCounters returns the number of poison counters the player has (122.1f); 0 for an ID no player has.
func (g *Game) PoisonCounters(p model.PlayerID) int { return counters.Poison((*countersPort)(g), p) }

// ManaInPool returns how much mana of the color is in the player's mana pool; 0 for an ID no player has.
func (g *Game) ManaInPool(p model.PlayerID, c model.Color) int {
	if !g.world.Players.IsPlayer(p) {
		return 0
	}
	return g.world.Players.Pool(p)[c]
}

// LibrarySize returns the number of cards in the player's library; 0 for an ID no player has.
func (g *Game) LibrarySize(p model.PlayerID) int { return len(g.Library(p)) }

// The reads of one kind of [Question], which the engine's tests make their claims through: a consumer of the engine reads [Game.Question].

// PriorityPlayer returns the player the game asks to act or pass (117.1); ok is false when it asks none.
func PriorityPlayer(g *Game) (p model.PlayerID, ok bool) {
	q, ok := g.Question()
	if !ok || q.Kind != QuestionKindPriority {
		return 0, false
	}
	return q.Player, true
}

// DeclaringPlayer returns the player the game asks to declare attackers (508.1) or blockers (509.1); ok is false when it asks none.
func DeclaringPlayer(g *Game) (p model.PlayerID, ok bool) {
	q, ok := g.Question()
	if !ok || (q.Kind != QuestionKindAttackers && q.Kind != QuestionKindBlockers) {
		return 0, false
	}
	return q.Player, true
}

// Waiting returns the choice the game asks a player to make (608.2d); ok is false when it asks none.
func Waiting(g *Game) (c choices.Choice, ok bool) {
	q, ok := g.Question()
	if !ok || q.Kind != QuestionKindChoice {
		return choices.Choice{}, false
	}
	return q.Choice, true
}
