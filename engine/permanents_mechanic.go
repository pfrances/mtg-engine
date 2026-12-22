package engine

import (
	"iter"
	"slices"

	"mtg-engine/engine/internal/choosing"
	"mtg-engine/engine/internal/layers"
	"mtg-engine/engine/internal/objects"
	"mtg-engine/engine/internal/rules"
	"mtg-engine/internal/cardtext"
	"mtg-engine/model"
)

// Each permanent has a controller (110.2). Permanents are destroyed (701.8), sacrificed (701.21), tapped and untapped (701.26), the latter as their controller's untap step has them too (502.3), and are "summoning sick" (302.6).
// The mechanic keeps who controlled each permanent as the game last settled ([permanents.noteControlChanges]); what else it changes is the objects'.
// It asks the game for each thing that is another's, through the interfaces below.

// destructibility is what telling whether a permanent can be destroyed asks (702.12b).
type destructibility interface {
	IsPermanent(id ObjectID) bool // on the battlefield
	HasKeyword(id ObjectID, k Keyword) bool
}

// permanentDestroying is what destroying permanents asks (701.8a).
type permanentDestroying interface {
	destructibility
	MoveAll(ms []objects.ZoneMove) []model.LeftZone
}

// permanentSacrificing is what sacrificing permanents at once asks (701.21a).
type permanentSacrificing interface {
	MoveAll(ms []objects.ZoneMove) []model.LeftZone
}

// sacrificeChoosing is what having a player choose the permanents they sacrifice asks.
type sacrificeChoosing interface { //nolint:iface // each mechanic declares what it asks, for the package it moves to
	Choose(c Choice) []Option
}

// sacrificesAtOnce is what having players sacrifice permanents at once asks (101.4, 701.21a).
type sacrificesAtOnce interface {
	permanentSacrificing
	sacrificeChoosing
	controlReading
	Active() PlayerID
	APNAP(active PlayerID, among []PlayerID) []PlayerID
}

// tapping is what tapping or untapping a permanent asks (701.26).
type tapping interface {
	BeginSimultaneous()
	EndSimultaneous()
	LayersChanged()
	SetTapped(id ObjectID, tapped bool)
}

// untapKeeping is what telling which rules keep a permanent from untapping asks (502.3).
type untapKeeping interface {
	Controller(id ObjectID) PlayerID
	Lazy(id ObjectID) rules.LazyObject // the object, built when a rule asks
}

// untapping is what untapping a player's permanents asks (502.3).
type untapping interface {
	untapKeeping
	controlReading
	tapping
	DoesntUntapRules() []rules.Rule[model.DoesntUntap]
	UseUpFor(effect cardtext.EffectID, kept []ObjectID) // the effect of a resolution has done its work for those it kept from untapping
}

// sicknessReading is what telling whether a permanent is summoning sick asks (302.6).
type sicknessReading interface {
	Types(id ObjectID) TypeSet
	HasKeyword(id ObjectID, k Keyword) bool
	Controller(id ObjectID) PlayerID
	EnteredTurn(id ObjectID) int // the turn since which it has been under its controller's control
	ControlledSinceTurnBegan(p PlayerID, enteredTurn int) bool
}

// tappedReading is what reading whether a permanent is tapped asks (701.26).
type tappedReading interface {
	IsPermanent(id ObjectID) bool // on the battlefield
	Tapped(id ObjectID) bool
}

// controlReading is what telling which permanents a player controls asks (110.2).
type controlReading interface {
	IsPermanent(id ObjectID) bool // on the battlefield
	Battlefield() []ObjectID      // in the order the permanents entered it
	Controller(id ObjectID) PlayerID
}

// permanents is who controls the permanents, and their destroying, sacrificing, tapping and untapping.
type permanents struct {
	// controlledByEffects are the permanents that an effect of layer 2 gave, as the game last settled, to a player other than the one they entered the battlefield under,
	// with that player: what [permanents.noteControlChanges] compares the layers' next table with. A permanent that phased out keeps its entry while it is phased out (702.26d).
	controlledByEffects []objects.Controlled
}

// controls reports whether player p controls the object, a permanent (110.2); false for an object that isn't on the battlefield, a phased-out permanent included (702.26b).
func (*permanents) controls(g controlReading, p PlayerID, id ObjectID) bool {
	return g.IsPermanent(id) && g.Controller(id) == p
}

// controlledBy returns the permanents player p controls, in the order they entered the battlefield.
func (*permanents) controlledBy(g controlReading, p PlayerID) []ObjectID {
	var ids []ObjectID
	for _, id := range g.Battlefield() {
		if g.Controller(id) == p {
			ids = append(ids, id)
		}
	}
	return ids
}

// isTapped reports whether the permanent is tapped; ok is false for an object that isn't on the battlefield, a phased-out permanent included.
func (*permanents) isTapped(g tappedReading, id ObjectID) (tapped, ok bool) {
	if !g.IsPermanent(id) {
		return false, false
	}
	return g.Tapped(id), true
}

// isSummoningSick reports whether the permanent is a creature its controller hasn't controlled continuously since their most recent turn began,
// so that it can't attack nor pay a {T} cost (302.6), unless it has haste (702.10b).
func (*permanents) isSummoningSick(g sicknessReading, id ObjectID) bool {
	return g.Types(id).Has(CardTypeCreature) && !g.HasKeyword(id, KeywordHaste) && !g.ControlledSinceTurnBegan(g.Controller(id), g.EnteredTurn(id))
}

// setTapped taps or untaps the permanent (701.26a); every change to whether a permanent is tapped goes through it.
func (*permanents) setTapped(g tapping, id ObjectID, tapped bool) {
	g.BeginSimultaneous() // an effect's filter may read it: the layers are told, then the batch of the change closes ([layers.Layers.Changed])
	defer g.EndSimultaneous()
	defer g.LayersChanged()
	g.SetTapped(id, tapped)
}

// canBeDestroyed reports whether destroying the object does something: it is a permanent without indestructible (701.8a, 702.12b).
func (*permanents) canBeDestroyed(g destructibility, id ObjectID) bool {
	return g.IsPermanent(id) && !g.HasKeyword(id, KeywordIndestructible)
}

// destroying appends to ms the moves that destroy the permanents that can be (701.8a): an indestructible one can't (702.12b).
// State-based actions list them among the other moves of their one event (704.3, 704.5g-h).
func (pm *permanents) destroying(g destructibility, ms []objects.ZoneMove, ids ...ObjectID) []objects.ZoneMove {
	for _, id := range ids {
		if pm.canBeDestroyed(g, id) {
			ms = append(ms, objects.ZoneMove{ID: id, Enters: layers.ObjectState{Zone: zoneGraveyard}})
		}
	}
	return ms
}

// destroy destroys the permanents (701.8a), at once: each goes to its owner's graveyard (404.2) unless a replacement effect says otherwise.
// It reports where each went.
func (pm *permanents) destroy(g permanentDestroying, ids ...ObjectID) []model.LeftZone {
	return g.MoveAll(pm.destroying(g, nil, ids...))
}

// sacrifice has the permanents sacrificed at once, each moved by its controller from the battlefield to its owner's graveyard (701.21a), and returns what happened:
// a replacement may put one elsewhere (614.1a). They aren't destroyed.
func (*permanents) sacrifice(g permanentSacrificing, ids ...ObjectID) []model.LeftZone {
	ms := make([]objects.ZoneMove, len(ids))
	for i, id := range ids {
		ms[i] = objects.ZoneMove{ID: id, Enters: layers.ObjectState{Zone: zoneGraveyard}}
	}
	return g.MoveAll(ms)
}

// sacrificeEach has each of the players sacrifice n permanents they control that match for them (701.21a), as they choose:
// each one chooses in APNAP order (101.4), then all the permanents chosen are sacrificed at once.
// A player who controls fewer such permanents sacrifices each of them.
func (pm *permanents) sacrificeEach(g sacrificesAtOnce, players []PlayerID, matches func(PlayerID, ObjectID) bool, n int, resolving ObjectID) []model.LeftZone {
	var chosen []ObjectID
	for _, p := range g.APNAP(g.Active(), players) {
		var candidates []ObjectID
		for _, id := range pm.controlledBy(g, p) {
			if matches(p, id) {
				candidates = append(candidates, id)
			}
		}
		chosen = append(chosen, pm.chooseToSacrifice(g, p, candidates, n, resolving)...)
	}
	return pm.sacrifice(g, chosen...)
}

// chooseToSacrifice returns the n permanents among the candidates player p chooses to sacrifice as the spell or ability resolving directs, or every candidate if there are no more than n.
func (*permanents) chooseToSacrifice(g sacrificeChoosing, p PlayerID, candidates []ObjectID, n int, resolving ObjectID) []ObjectID {
	n = min(n, len(candidates))
	var chosen []ObjectID
	for _, o := range g.Choose(Choice{Player: p, Object: resolving, Purpose: model.Purpose{Action: model.ActionSacrifice}, Options: choosing.ObjectOptions(candidates), Least: n, Most: n}) {
		chosen = append(chosen, o.Object)
	}
	return chosen
}

// untap untaps the permanents player p controls, as their untap step has them (502.3): the game determines which will untap, then untaps them all simultaneously.
// The decision reads the board before any of them untaps, each of which starts a generation, so that one untapping changes none of the others'.
// The step then uses up the effects of resolutions that kept one of them from untapping.
func (pm *permanents) untap(g untapping, p PlayerID) {
	keeping := g.DoesntUntapRules()
	var untapped []ObjectID
	var used []effectUse // the effects of resolutions that kept one of p's permanents from untapping, each once, with those permanents
	for _, id := range pm.controlledBy(g, p) {
		untaps := true
		for r := range pm.keepingTapped(g, keeping, id, p) {
			untaps = false
			if r.Ref.Origin == rules.OriginEffect {
				used = usedOn(used, r.Ref.Effect, id)
			}
		}
		if untaps {
			untapped = append(untapped, id)
		}
	}
	g.BeginSimultaneous() // they untap at once, and the step uses what kept the others tapped
	defer g.EndSimultaneous()
	for _, id := range untapped {
		pm.setTapped(g, id, false)
	}
	// "Its controller's next untap step" is this one for a permanent p controls now, whoever controlled it as the effect began (Frost Titan's ruling of 2010-08-15), whether or not it is tapped.
	// An effect about permanents of several players, as Frost Breath's "Those creatures don't untap during their controller's next untap step", is used up here for p's alone,
	// and goes on for the others until their controllers' next untap steps. A skipped untap step doesn't call untap, so it uses nothing (614.10a).
	for _, u := range used {
		g.UseUpFor(u.effect, u.objects) // every effect that kept one from untapping is used up in this step, as those that keep an exerted permanent from untapping are (701.43b, by analogy)
	}
}

// effectUse is a resolution's effect that an untap step uses, with the permanents it uses it for.
type effectUse struct {
	effect  cardtext.EffectID
	objects []ObjectID
}

// usedOn returns the uses with the effect used for the permanent too.
func usedOn(used []effectUse, e cardtext.EffectID, id ObjectID) []effectUse {
	i := slices.IndexFunc(used, func(u effectUse) bool { return u.effect == e })
	if i < 0 {
		return append(used, effectUse{effect: e, objects: []ObjectID{id}})
	}
	if !slices.Contains(used[i].objects, id) {
		used[i].objects = append(used[i].objects, id)
	}
	return used
}

// keepingTapped returns the rules in force that keep the permanent from untapping during the untap step of player step (502.3): every one whose scope covers it, in their order,
// whether or not it is tapped, and none in a step that isn't its controller's. In an untap step that isn't its controller's, an effect that has it untap then isn't a rule of this kind (Seedborn Muse).
// The permanent untaps if none does, and the resolutions' effects among them are used by the step, all of them, as those of an exerted permanent are (701.43b, by analogy).
// It allocates nothing only while it and its closure are inlined into [permanents.untap] (go build -gcflags=-m=2 says), which keeps the closure off the heap, and it runs for each permanent in each untap step of each game.
// TODO(#194): Seedborn Muse's untapping in other players' untap steps, which is what step is for, and Winter Orb's choice among the permanents that untap (502.3).
func (*permanents) keepingTapped(g untapKeeping, keeping []rules.Rule[model.DoesntUntap], id ObjectID, step PlayerID) iter.Seq[*rules.Rule[model.DoesntUntap]] {
	return func(yield func(*rules.Rule[model.DoesntUntap]) bool) {
		if step != g.Controller(id) {
			return
		}
		obj := g.Lazy(id)
		for i := range keeping {
			if r := &keeping[i]; obj.CoveredBy(r.View, r.Scope) && !yield(r) {
				return
			}
		}
	}
}
