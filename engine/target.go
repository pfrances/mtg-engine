package engine

import (
	"errors"

	"mtg-engine/model"
)

// matches reports whether the object matches the filter, as the source and player of the view see it.
// A filter that is the source itself matches no other object, which it knows before it reads one.
func (v *view) matches(f *ObjectFilter, id ObjectID) bool {
	return (!f.This || id == v.source) && f.Matches(v, v.Object(id))
}

// ErrWrongNumberOfTargets is returned when a player casts a spell or activates an ability choosing more or fewer targets than an instance of the word "target" in its text allows,
// or targets for more or fewer instances than there are in the modes chosen (601.2c).
var ErrWrongNumberOfTargets = errors.New("wrong number of targets")

// ErrIllegalTarget is returned when a player casts a spell or activates an ability choosing a target that doesn't fit what it can target (115.1, 601.2c),
// or the same target twice for an instance of the word "target" (115.3).
var ErrIllegalTarget = errors.New("illegal target")

// ErrIllegalModes is returned when a player casts a spell or activates an ability choosing modes that can't be chosen: too few or too many (700.2), one that isn't a mode,
// one twice (700.2d), or any for a spell or ability that isn't modal.
var ErrIllegalModes = errors.New("illegal choice of modes")

// legalModes reports whether the modes are some that can be chosen together (700.2, 700.2d), in the order printed, as the source and controller see it.
func legalModes(a model.Announcement, modes []int, v model.View) bool {
	if least, most := a.Number(v); len(modes) < least || len(modes) > most {
		return false
	}
	for i, m := range modes {
		if m < 0 || m >= len(a.Modes) || (i > 0 && (m < modes[i-1] || (m == modes[i-1] && !a.MoreThanOnce))) {
			return false
		}
	}
	return true
}

// targetInstances returns the instances of the word "target" in the modes, a mode chosen several times being as if it appeared as many times (700.2d).
func targetInstances(a model.Announcement, modes []int) []model.TargetInstance {
	if len(modes) == 1 {
		return a.Modes[modes[0]].Targets
	}
	var instances []model.TargetInstance
	for _, m := range modes {
		instances = append(instances, a.Modes[m].Targets...)
	}
	return instances
}

// ModeOption is a mode that can be chosen for a spell or ability (700.2a-b), one with a legal choice of targets. What isn't modal has one.
type ModeOption struct {
	Mode    int    // its index, in the order printed
	Text    string // its text; empty for the only mode of what isn't modal
	Targets []TargetOptions
}

// TargetOptions is what can be chosen for an instance of the word "target" (601.2c): at least and at most how many of the candidates.
type TargetOptions struct {
	Least, Most int
	Candidates  []Target
}

// Options is what can be chosen as a spell or ability is put on the stack: at least and at most how many of the modes, each of them once unless it says otherwise (700.2d).
// [Game.CastOptions] and [Game.ActivationOptions] return them whatever the moment, whether or not the player can cast the spell or activate the ability now,
// so that a player can weigh what is out of reach, as [Game.Actions] lists it. [Game.BlockOptions] answers only during the player's declaration of blockers:
// blocks exist only against the attacks declared, so there is nothing to answer at another time.
type Options struct {
	Least, Most  int
	MoreThanOnce bool
	Modes        []ModeOption
	// Paid are what the player may name for the cost: the objects a spell's additional cost sacrifices or chooses (118.8), or the permanents an activated ability's taps or sacrifices (118.3, 701.21a).
	// Of the permanents to tap, it has those with which they could pay the whole cost now, with the value of X in their choices: the mana of the one tapped can't pay the rest,
	// and it has none when they can't pay the cost at all. What an activation costs doesn't depend on the modes and targets they have yet to choose (#222).
	Paid []ObjectID
}

// CastOptions returns what player p can choose if they cast the card with the choices they made before the modes and targets (601.2b):
// the way, which makes it the spell it would then be, in the form, and, for its bestow cost, the Aura it is, which targets a creature (702.103b, 702.103d);
// and the value of X. The modes and targets in choices are ignored, as are the zone of the way, the permission and the optional costs,
// which no card yet lets change the modes or targets. It returns its modes and their targets.
// It has fewer modes than it needs if there is no legal choice. It returns none for an ID no object has.
func (g *Game) CastOptions(p PlayerID, id ObjectID, choices CastChoices) Options {
	return g.targeting.castOptions((*targetingPort)(g), p, id, choices)
}

// ActivationOptions returns what player p can choose as they activate the ability of the index among the permanent's abilities, the index [Game.ActivateAbility] takes,
// with the value of X in choices, as [Game.CastOptions] does for a spell (602.2b, 601.2b-c): its modes with their targets, and what they can name for its cost,
// the permanents to tap or to sacrifice (118.3, 701.21a).
// It returns none for an ID that isn't a permanent's and for an index that isn't an activated ability's, a mana ability's included (605.3b).
func (g *Game) ActivationOptions(p PlayerID, id ObjectID, ability int, choices CastChoices) Options {
	return g.targeting.activationOptions((*targetingPort)(g), p, id, ability, choices)
}

// Targets returns the targets of the spell or ability on the stack (115.1), in the order of the instances of the word "target" in its text;
// nil for an object that isn't on the stack or has no target.
func (g *Game) Targets(id ObjectID) []Target {
	return g.targeting.targetsOf((*targetingPort)(g), id)
}

// Modes returns the modes chosen for the modal spell or ability on the stack (700.2), by index and in the order printed; nil for an object that isn't on the stack or isn't modal.
func (g *Game) Modes(id ObjectID) []int {
	return g.targeting.modesOf((*targetingPort)(g), id)
}
