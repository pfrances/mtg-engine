package engine

import (
	"mtg-engine/engine/choices"
	"mtg-engine/engine/internal/activating"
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

// CastOptions returns what player p can choose if they cast the card with the choices they made before the modes and targets (601.2b):
// the way, which makes it the spell it would then be, in the form, and, for its bestow cost, the Aura it is, which targets a creature (702.103b, 702.103d);
// and the value of X. The targets in chosen are ignored, and its modes count only for what they add to the total cost (702.120a). For the modes and targets listed, the zone of the way, the permission, the additional cost chosen and the optional costs are ignored too,
// as no card yet lets them change them, but for a gift: without its cost, the targets that need the gift are left out (702.174m). It returns its modes and their targets, what they can name for its total cost ([choices.Options].Paid, 601.2b), and the values of X they can pay ([choices.Options].X), whatever X is in chosen,
// for the spell cast that way, with that additional cost and those optional costs and through that permission, or any if none is named.
// It lists no value of X if they can't begin to cast it now (601.3).
// Each object listed to name is in some choice of them that can be paid, not in every one: one of two may have to make the mana. For a cost that taps nothing,
// it lists every object that may be named, whether or not the total cost can be paid. [Game.ActivationOptions] lists them alike.
// It has fewer modes than it needs if there is no legal choice. It returns none for an ID no object has.
func (g *Game) CastOptions(p model.PlayerID, id model.ObjectID, chosen CastChoices) choices.Options {
	return g.casting.Options(&g.world, (*asks)(g), p, id, chosen.Proposal, chosen.Announced)
}

// ActivationOptions returns what player p can choose as they activate the ability of the object, the one an [Action] names,
// with the value of X in chosen, as [Game.CastOptions] does for a spell (602.2b, 601.2b-c): its modes with their targets, what they can name for its cost,
// the permanents to tap, to sacrifice or to return, or the cards to discard (118.3, 400.3, 701.9a, 701.21a), and the values of X they can pay ([choices.Options].X), whatever X is in chosen.
// It returns none for an ID no object has, for an ability that isn't an activated ability the object has, a mana ability included (605.3b),
// and for an ability that doesn't function in the zone the object is in (113.6).
func (g *Game) ActivationOptions(p model.PlayerID, id model.ObjectID, ability model.AbilityID, chosen CastChoices) choices.Options {
	return activating.Options(&g.world, (*asks)(g), p, id, ability, chosen.Announced)
}
