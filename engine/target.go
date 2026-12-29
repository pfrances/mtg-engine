package engine

import (
	"mtg-engine/engine/internal/activating"
	"mtg-engine/engine/internal/choosing"
	"mtg-engine/engine/internal/targeting"
	"mtg-engine/model"
)

// matches reports whether the object matches the filter, as the source and player of the view see it.
// A filter that is the source itself matches no other object, which it knows before it reads one.
func (v *view) matches(f *model.ObjectFilter, id model.ObjectID) bool {
	return (!f.This || id == v.source) && f.Matches(v, v.Object(id))
}

var (
	// ErrWrongNumberOfTargets is [targeting.ErrWrongNumberOfTargets].
	ErrWrongNumberOfTargets = targeting.ErrWrongNumberOfTargets
	// ErrIllegalTarget is [targeting.ErrIllegalTarget].
	ErrIllegalTarget = targeting.ErrIllegalTarget
	// ErrIllegalDivision is [targeting.ErrIllegalDivision].
	ErrIllegalDivision = targeting.ErrIllegalDivision
	// ErrIllegalModes is [targeting.ErrIllegalModes].
	ErrIllegalModes = targeting.ErrIllegalModes
)

// ModeOption is [choosing.ModeOption].
type ModeOption = choosing.ModeOption

// TargetOptions is [choosing.TargetOptions].
type TargetOptions = choosing.TargetOptions

// Options is [choosing.Options], which [Game.CastOptions] and [Game.ActivationOptions] return whatever the moment, whether or not the player can cast the spell or activate the ability now,
// so that a player can weigh what is out of reach, as [Game.Actions] lists it,
// but for the values of X ([choosing.Options].X): a spell has none while the player can't begin to cast it (601.3).
// An ability has none while they may not begin to activate it (602.2, 602.5).
// [Game.BlockOptions] answers only during the player's declaration of blockers:
// blocks exist only against the attacks declared, so there is nothing to answer at another time.
type Options = choosing.Options

// CastOptions returns what player p can choose if they cast the card with the choices they made before the modes and targets (601.2b):
// the way, which makes it the spell it would then be, in the form, and, for its bestow cost, the Aura it is, which targets a creature (702.103b, 702.103d);
// and the value of X. The modes and targets in choices are ignored; for the modes and targets, so are the zone of the way, the permission, the additional cost chosen and the optional costs,
// which no card yet lets change them. It returns its modes and their targets, and the values of X they can pay ([choosing.Options].X), whatever X is in choices,
// for the spell cast that way, with that additional cost and those optional costs and through that permission, or any if none is named; none if they can't begin to cast it now (601.3).
// It has fewer modes than it needs if there is no legal choice. It returns none for an ID no object has.
func (g *Game) CastOptions(p model.PlayerID, id model.ObjectID, choices CastChoices) Options {
	return g.casting.Options((*castingPort)(g), p, id, choices.Proposal, choices.Announced)
}

// ActivationOptions returns what player p can choose as they activate the ability of the index among the object's abilities, the index [Game.ActivateAbility] takes,
// with the value of X in choices, as [Game.CastOptions] does for a spell (602.2b, 601.2b-c): its modes with their targets, what they can name for its cost,
// the permanents to tap or to sacrifice, or the cards to discard (118.3, 701.9a, 701.21a), and the values of X they can pay ([choosing.Options].X), whatever X is in choices.
// It returns none for an ID no object has, for an index that isn't an activated ability's, a mana ability's included (605.3b),
// and for an ability that doesn't function in the zone the object is in (113.6).
func (g *Game) ActivationOptions(p model.PlayerID, id model.ObjectID, ability int, choices CastChoices) Options {
	return activating.Options((*activatingPort)(g), p, id, ability, choices.Announced)
}

// Targets returns the targets of the spell or ability on the stack (115.1), in the order of the instances of the word "target" in its text;
// nil for an object that isn't on the stack or has no target.
func (g *Game) Targets(id model.ObjectID) []model.Target {
	return targeting.Targets((*targetingPort)(g), id)
}

// Modes returns the modes chosen for the modal spell or ability on the stack (700.2), by index and in the order printed; nil for an object that isn't on the stack or isn't modal.
func (g *Game) Modes(id model.ObjectID) []int {
	if !g.objects.Known(id) {
		return nil
	}
	return targeting.Modes((*targetingPort)(g), id, g.characteristics(id))
}
