package engine

import (
	"errors"
	"slices"
)

// Target is an object or a player a spell or ability targets (115.1).
type Target struct {
	// Object is the targeted object; 0 for a targeted player: no object has ID 0.
	Object ObjectID
	// Player is the targeted player, if no object is targeted.
	Player PlayerID
}

// TargetObject returns the target that is the object.
func TargetObject(id ObjectID) Target { return Target{Object: id} }

// TargetPlayer returns the target that is the player.
func TargetPlayer(p PlayerID) Target { return Target{Player: p} }

// TargetKind is what a target is (115.1): a permanent, a spell or a player.
type TargetKind int

const (
	// TargetKindPermanent is "target [permanent]": a permanent on the battlefield matching the spec's filter.
	TargetKindPermanent TargetKind = iota + 1
	// TargetKindSpell is "target [spell]": a spell on the stack matching the spec's filter, which isn't an ability (113.1c).
	TargetKindSpell
	// TargetKindPlayer is "target player", a player still in the game (800.4a); its filter's controller restricts who, such as "target opponent".
	TargetKindPlayer
)

// TargetSpec describes what one instance of the word "target" in a spell or ability's text can target (115.1).
type TargetSpec struct {
	Kind TargetKind
	// Filter is what the target must be, such as a creature: "target creature".
	Filter ObjectFilter
}

// ObjectFilter describes the objects matching some characteristics; its zero value matches every object.
type ObjectFilter struct {
	// Types holds the card types an object must have at least one of; the empty set allows any.
	Types TypeSet
	// ExcludedTypes holds the card types an object must have none of, such as land: "nonland permanent".
	ExcludedTypes TypeSet
	// Supertypes holds the supertypes an object must have every one of, such as basic: "basic land card".
	Supertypes SupertypeSet
	// Subtypes holds the subtypes an object must have at least one of, such as "a Forest or Island card"; nil allows any.
	Subtypes []string
	// Controller is whom an object must be controlled by, relative to the controller of the spell or ability; the zero value allows anyone.
	Controller ControllerFilter
}

// ControllerFilter restricts the player controlling an object, relative to the player the spell or ability's text calls "you" (109.5).
type ControllerFilter int

const (
	// ControllerAny allows any controller; it is the zero value, so a filter allows any controller unless it says otherwise.
	ControllerAny ControllerFilter = iota
	// ControllerYou is "you control".
	ControllerYou
	// ControllerOpponent is "an opponent controls", the same as "you don't control" in a game where every other player is an opponent (102.3).
	ControllerOpponent
)

// isZero reports whether the filter is the zero value, which matches every object.
func (f ObjectFilter) isZero() bool {
	return f.Types == 0 && f.ExcludedTypes == 0 && f.Supertypes == 0 && len(f.Subtypes) == 0 && f.Controller == ControllerAny
}

// matches reports whether the object matches the filter, for a spell or ability player you controls.
func (g *Game) matches(f ObjectFilter, id ObjectID, you PlayerID) bool {
	c := g.characteristics(id)
	return (f.Types == 0 || c.types&f.Types != 0) && c.types&f.ExcludedTypes == 0 && c.supertypes&f.Supertypes == f.Supertypes &&
		(len(f.Subtypes) == 0 || slices.ContainsFunc(f.Subtypes, func(s string) bool { return slices.Contains(c.subtypes, s) })) &&
		f.Controller.allows(g.controller(id), you)
}

// allows reports whether the filter allows player p, for a spell or ability player you controls.
func (f ControllerFilter) allows(p, you PlayerID) bool {
	switch f {
	case ControllerAny:
		return true
	case ControllerYou:
		return p == you
	case ControllerOpponent:
		return p != you
	default:
		return false
	}
}

// ErrWrongNumberOfTargets is returned when a player casts a spell or activates an ability choosing more or fewer targets than its text has instances of the word "target" (601.2c).
var ErrWrongNumberOfTargets = errors.New("wrong number of targets")

// ErrIllegalTarget is returned when a player casts a spell or activates an ability choosing a target that doesn't fit what it can target (115.1, 601.2c).
var ErrIllegalTarget = errors.New("illegal target")

// checkTargets returns why the targets chosen for a spell or ability with the specs, which player you controls, aren't legal (601.2c), if they aren't:
// there must be one target for each spec, which it fits.
func (g *Game) checkTargets(specs []TargetSpec, targets []Target, you PlayerID) error {
	if len(targets) != len(specs) {
		return ErrWrongNumberOfTargets
	}
	for i, spec := range specs {
		if !g.isLegalTarget(spec, targets[i], you) {
			return ErrIllegalTarget
		}
	}
	return nil
}

// isLegalTarget reports whether the target fits the spec of a spell or ability player you controls (115.1),
// and isn't a permanent that can't be its target: one with shroud (702.18a), or with hexproof that an opponent of you controls (702.11b).
func (g *Game) isLegalTarget(spec TargetSpec, t Target, you PlayerID) bool {
	switch spec.Kind {
	case TargetKindPermanent:
		return g.permanent(t.Object) != nil && g.matches(spec.Filter, t.Object, you) && g.canBeTargetedBy(t.Object, you)
	case TargetKindPlayer:
		return t.Object == 0 && g.isPlayer(t.Player) && !g.players[t.Player].lost && spec.Filter.Controller.allows(t.Player, you)
	case TargetKindSpell:
		return g.inZone(t.Object, zoneStack, 0) && !g.isAbility(t.Object) && g.matches(spec.Filter, t.Object, you)
	default:
		return false
	}
}

// canBeTargetedBy reports whether the permanent can be the target of a spell or ability player you controls:
// not if it has shroud (702.18a), nor if it has hexproof and an opponent of you controls it (702.11b).
func (g *Game) canBeTargetedBy(id ObjectID, you PlayerID) bool {
	if g.hasKeyword(id, KeywordShroud) {
		return false
	}
	return !g.hasKeyword(id, KeywordHexproof) || g.controller(id) == you
}

// targetCandidates returns, for each spec of a spell or ability the controller controls, the legal targets for it (115.1): players in turn order,
// permanents in the order they entered the battlefield, and spells from the bottom of the stack up.
func (g *Game) targetCandidates(specs []TargetSpec, controller PlayerID) [][]Target {
	candidates := make([][]Target, len(specs))
	for i, spec := range specs {
		var all []Target
		switch spec.Kind {
		case TargetKindPlayer:
			for p := range g.playerCount() {
				all = append(all, TargetPlayer(p))
			}
		case TargetKindPermanent:
			for _, id := range g.battlefield {
				all = append(all, TargetObject(id))
			}
		case TargetKindSpell:
			for _, id := range g.stack {
				all = append(all, TargetObject(id))
			}
		}
		for _, t := range all {
			if g.isLegalTarget(spec, t, controller) {
				candidates[i] = append(candidates[i], t)
			}
		}
	}
	return candidates
}

// Targets returns the targets of the spell or ability on the stack (115.1), in the order of the instances of the word "target" in its text;
// nil for an object that isn't on the stack or has no target.
func (g *Game) Targets(id ObjectID) []Target {
	if !g.inZone(id, zoneStack, 0) {
		return nil
	}
	return slices.Clone(g.objects[id].targets)
}
