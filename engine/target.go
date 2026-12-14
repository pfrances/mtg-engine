package engine

import (
	"errors"
	"slices"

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

// announce returns the choices the player makes for the spell they cast or the ability they activate, as it keeps them, or why they aren't legal (601.2b-c).
// Nothing changes them, as the act they are of holds them too.
// The source is the card cast, or the source of the ability, and the ability is [noAbility] for a spell whose card has no spell ability.
func (g *Game) announce(source ObjectID, ability onStack, choices CastChoices, p PlayerID) (CastChoices, error) {
	v := g.view(source, p)
	v.x = choices.X
	announcement := ability.Announcement(nil)
	if !announcement.Modal && len(choices.Modes) == 0 {
		choices.Modes = []int{0}
	} else if !announcement.Modal || !legalModes(announcement, choices.Modes, v) {
		return CastChoices{}, ErrIllegalModes
	}
	if err := g.checkTargets(targetInstances(announcement, choices.Modes), choices.Targets, v, 0); err != nil {
		return CastChoices{}, err
	}
	return choices, nil
}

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

// checkTargets returns why the targets chosen for the instances of the word "target" aren't legal (601.2c), if they aren't, as the source and controller see them.
// The spell or ability is the one on the stack, or 0 if it isn't there yet.
func (g *Game) checkTargets(instances []model.TargetInstance, targets [][]Target, v *view, spell ObjectID) error {
	if len(targets) != len(instances) {
		return ErrWrongNumberOfTargets
	}
	for i, instance := range instances {
		if least, most := instance.Number(v); len(targets[i]) < least || len(targets[i]) > most {
			return ErrWrongNumberOfTargets
		}
		for j, t := range targets[i] {
			if !g.isLegalTarget(instance, t, v, spell) || slices.Contains(targets[i][:j], t) { // 115.3
				return ErrIllegalTarget
			}
		}
	}
	return nil
}

// isLegalTarget reports whether the target fits the instance of the word "target" of a spell or ability (115.1), as its source and controller see it,
// and isn't that spell or ability itself (115.5).
func (g *Game) isLegalTarget(instance model.TargetInstance, t Target, v *view, spell ObjectID) bool {
	if t.Object != 0 && t.Object == spell {
		return false
	}
	return slices.ContainsFunc(instance.AnyOf, func(spec TargetSpec) bool { return g.fits(&spec, t, v) })
}

// fits reports whether the target fits the spec of a spell or ability (115.1), as its source and controller see it,
// and isn't a permanent or a player that can't be its target: one with shroud (702.18a), or with hexproof, a permanent when an opponent of its controller controls the spell or ability (702.11b),
// or a player when an opponent of theirs does (702.11c).
func (g *Game) fits(spec *TargetSpec, t Target, v *view) bool {
	switch spec.Kind {
	case TargetKindPermanent:
		return g.objects.permanent(t.Object) != nil && v.matches(&spec.Filter, t.Object) && g.canBeTargetedBy(t.Object, v.source, v.you)
	case TargetKindPlayer:
		return t.Object == 0 && g.players.InGame(t.Player) && spec.Player.Matches(v, t.Player) && g.playerCanBeTargetedBy(t.Player, v.you)
	case TargetKindSpell:
		return g.objects.inZone(t.Object, zoneStack, 0) && !g.objects.isAbility(t.Object) && v.matches(&spec.Filter, t.Object)
	case model.TargetKindAbility:
		return g.objects.inZone(t.Object, zoneStack, 0) && g.objects.isAbility(t.Object) && v.matches(&spec.Filter, t.Object)
	case model.TargetKindCard:
		return g.objects.exists(t.Object) && g.objects.byID[t.Object].Zone == spec.Zone && v.matches(&spec.Filter, t.Object)
	default:
		return false
	}
}

// canBeTargetedBy reports whether the permanent can be the target of the spell, or the ability of the source, that player you controls:
// not if it has shroud (702.18a), nor if an opponent of you controls it and it has hexproof (702.11b), or hexproof from a color the spell or source is (702.11d).
func (g *Game) canBeTargetedBy(id, source ObjectID, you PlayerID) bool {
	c := g.characteristics(id)
	switch {
	case c.Keywords.Has(KeywordShroud):
		return false
	case g.controller(id) == you:
		return true
	}
	return !c.Keywords.Has(KeywordHexproof) && !c.HexproofFrom(g.colorsOf(source))
}

// playerCanBeTargetedBy reports whether the player can be the target of a spell or ability that player you controls: not if they have shroud (702.18a),
// nor if they have hexproof and you is an opponent of theirs (702.11c). Their keyword abilities are those the rules in force give them ([continuousEffects.playerKeywords]).
func (g *Game) playerCanBeTargetedBy(p, you PlayerID) bool {
	k := g.effects.playerKeywords((*effectsPort)(g), p)
	return !k.Has(KeywordShroud) && (p == you || !k.Has(KeywordHexproof))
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
	// Paid are what the player may name for the cost: for a spell's additional cost, the objects it sacrifices or chooses (118.8), which the engine lists from the card's filter alone;
	// for an activated ability's, the permanents it taps or sacrifices that the player controls and could pay it with (118.3, 701.21a).
	Paid []ObjectID
}

// CastOptions returns what player p can choose if they cast the card with the choices they made before the modes and targets (601.2b):
// the way, which makes it the spell it would then be, in the form, and, for its bestow cost, the Aura it is, which targets a creature (702.103b, 702.103d);
// and the value of X. The modes and targets in choices are ignored, as are the zone of the way, the permission and the optional costs,
// which no card yet lets change the modes or targets. It returns its modes and their targets.
// It has fewer modes than it needs if there is no legal choice. It returns none for an ID no object has.
func (g *Game) CastOptions(p PlayerID, id ObjectID, choices CastChoices) Options {
	if !g.objects.exists(id) || g.objects.isAbility(id) {
		return Options{}
	}
	ability := targetingIn(g.castAs(newCastCtx(p, id), choices.Way))
	v := g.view(id, p)
	v.x = choices.X
	o := g.options(ability.Announcement(nil), v, 0)
	o.Paid = g.paidCandidates(p, id, choices.Way.Form)
	return o
}

// ActivationOptions returns what player p can choose as they activate the ability of the index among the permanent's abilities, the index [Game.ActivateAbility] takes,
// with the value of X in choices, as [Game.CastOptions] does for a spell (602.2b, 601.2b-c): its modes with their targets, and what they can name for its cost,
// the permanents to tap or to sacrifice (118.3, 701.21a).
// It returns none for an ID that isn't a permanent's and for an index that isn't an activated ability's, a mana ability's included (605.3b).
func (g *Game) ActivationOptions(p PlayerID, id ObjectID, ability int, choices CastChoices) Options {
	if g.objects.permanent(id) == nil {
		return Options{}
	}
	a := activatedAt(g.characteristics(id), ability)
	if a == nil {
		return Options{}
	}
	v := g.view(id, p)
	v.x = choices.X
	o := g.options(a.Announcement(nil), v, 0)
	o.Paid = slices.Concat(g.tapCandidates(p, id, a.Cost), g.sacrificeCandidates(p, id, a.Cost))
	return o
}

// options returns what can be chosen for a spell or ability, as its source and controller see it: the modes that can be, with the legal targets for each.
// The spell or ability is the one on the stack, or 0 if it isn't there yet.
func (g *Game) options(a model.Announcement, v *view, spell ObjectID) Options {
	least, most := a.Number(v)
	o := Options{Least: least, Most: most, MoreThanOnce: a.MoreThanOnce}
modes:
	for i, m := range a.Modes {
		option := ModeOption{Mode: i, Text: m.Text}
		for _, instance := range m.Targets {
			candidates := g.candidates(instance, v, spell)
			least, most := instance.Number(v)
			if len(candidates) < least {
				continue modes // 700.2a-b
			}
			option.Targets = append(option.Targets, TargetOptions{least, most, candidates})
		}
		o.Modes = append(o.Modes, option)
	}
	return o
}

// candidates returns the legal targets for the instance of the word "target" of a spell or ability (115.1), as its source and controller see it: players in turn order,
// permanents in the order they entered the battlefield, spells and abilities from the bottom of the stack up, then cards.
func (g *Game) candidates(instance model.TargetInstance, v *view, spell ObjectID) []Target {
	var all []Target
	add := func(ids []ObjectID) {
		for _, id := range ids {
			all = append(all, TargetObject(id))
		}
	}
	has := func(kinds ...TargetKind) bool {
		return slices.ContainsFunc(instance.AnyOf, func(s TargetSpec) bool { return slices.Contains(kinds, s.Kind) })
	}
	if has(TargetKindPlayer) {
		for p := range g.players.Count() {
			all = append(all, TargetPlayer(p))
		}
	}
	if has(TargetKindPermanent) {
		add(g.objects.battlefield)
	}
	if has(TargetKindSpell, model.TargetKindAbility) {
		add(g.objects.stack)
	}
	if has(model.TargetKindCard) {
		for p := range g.players.Count() {
			add(g.objects.byOwner[p].graveyard)
		}
		add(g.objects.exile)
	}
	return slices.DeleteFunc(all, func(t Target) bool { return !g.isLegalTarget(instance, t, v, spell) })
}

// Targets returns the targets of the spell or ability on the stack (115.1), in the order of the instances of the word "target" in its text;
// nil for an object that isn't on the stack or has no target.
func (g *Game) Targets(id ObjectID) []Target {
	if !g.objects.inZone(id, zoneStack, 0) {
		return nil
	}
	return slices.Concat(g.objects.byID[id].targets...)
}

// Modes returns the modes chosen for the modal spell or ability on the stack (700.2), by index and in the order printed; nil for an object that isn't on the stack or isn't modal.
func (g *Game) Modes(id ObjectID) []int {
	if !g.objects.inZone(id, zoneStack, 0) {
		return nil
	}
	ability := g.objects.byID[id].ability
	if ability == nil {
		ability = targetingIn(g.characteristics(id))
	}
	if !ability.Announcement(g.objects.byID[id].triggering).Modal {
		return nil
	}
	return slices.Clone(g.objects.byID[id].modes)
}
