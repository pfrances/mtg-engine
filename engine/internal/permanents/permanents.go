// Package permanents keeps who controls the permanents (110.2), the permanents that entered or left the battlefield this turn (608.2h, 608.2i, 611.3c),
// and destroys, sacrifices, taps, untaps and exerts them (701.8, 701.21, 701.26, 502.3, 701.43), with a stun counter removed instead of an untapping (122.1d).
// Each permanent has a controller, and is "summoning sick" until they have controlled it continuously since their most recent turn began (302.6).
// The package keeps who controlled each permanent as the game last settled ([Permanents.NoteControlChanges]), and those that entered or left this turn;
// what else it changes is the objects'.
// It asks the game for each thing that is another's, through the interfaces it declares.
package permanents

import (
	"iter"
	"slices"

	"mtg-engine/engine/choices"
	"mtg-engine/engine/internal/choosing"
	"mtg-engine/engine/internal/layers"
	"mtg-engine/engine/internal/objects"
	"mtg-engine/engine/internal/rules"
	"mtg-engine/internal/cardtext"
	"mtg-engine/model"
)

// destructibility is what telling whether a permanent can be destroyed asks (702.12b).
type destructibility interface {
	IsPermanent(id model.ObjectID) bool // on the battlefield
	HasKeyword(id model.ObjectID, k model.Keyword) bool
}

// destroying is what destroying permanents asks (701.8a).
type destroying interface {
	destructibility
	MoveAll(ms []objects.ZoneChange) []model.LeftZone
}

// sacrificing is what sacrificing permanents at once asks (701.21a).
type sacrificing interface {
	MoveAll(ms []objects.ZoneChange) []model.LeftZone
}

// sacrificeChoosing is what having a player choose the permanents they sacrifice asks.
type sacrificeChoosing interface {
	Choose(c choices.Choice) []choices.Option
}

// sacrificesAtOnce is what having players sacrifice permanents at once asks (101.4, 701.21a).
type sacrificesAtOnce interface {
	sacrificing
	sacrificeChoosing
	controlReading
	Active() model.PlayerID
	APNAP(active model.PlayerID, among []model.PlayerID) []model.PlayerID
}

// supposing is what reading the game as if permanents were tapped asks.
type supposing interface {
	Suppose(read func())
	SetTapped(id model.ObjectID, tapped bool)
}

// tapping is what tapping or untapping a permanent asks (701.26).
type tapping interface {
	BeginSimultaneous()
	EndSimultaneous()
	LayersChanged()
	SetTapped(id model.ObjectID, tapped bool)
	Tapped(id model.ObjectID) bool
	RecordTapped(id model.ObjectID)
	RecordUntapped(id model.ObjectID)
}

// becomingUntapped is what having a permanent become untapped asks (701.26b).
type becomingUntapped interface {
	tapping
	CountersOn(id model.ObjectID) model.Counters
	RemoveCounters(id model.ObjectID, kind model.CounterKind, n int)
}

// untapKeeping is what telling which rules keep a permanent from untapping asks (502.3).
type untapKeeping interface {
	Controller(id model.ObjectID) model.PlayerID
	Lazy(id model.ObjectID) rules.LazyObject // the object, built when a rule asks
}

// untapping is what untapping a player's permanents asks (502.3).
type untapping interface {
	untapKeeping
	controlReading
	becomingUntapped
	untappingOthers
	DoesntUntapRules() []rules.Rule[model.DoesntUntap]
	UseUpFor(effect cardtext.EffectID, kept []model.ObjectID) // the effect of a resolution has done its work for those it kept from untapping
}

// sicknessReading is what telling whether a permanent is summoning sick asks (302.6).
type sicknessReading interface {
	Types(id model.ObjectID) model.TypeSet
	HasKeyword(id model.ObjectID, k model.Keyword) bool
	Controller(id model.ObjectID) model.PlayerID
	ControlledSinceTurn(id model.ObjectID) int // the turn since which it has been under its controller's control
	ControlledSinceTurnBegan(p model.PlayerID, since int) bool
}

// controlReading is what telling which permanents a player controls asks (110.2).
type controlReading interface {
	IsPermanent(id model.ObjectID) bool // on the battlefield
	Battlefield() []model.ObjectID      // in the order the permanents entered it
	Controller(id model.ObjectID) model.PlayerID
}

// Permanents are who controls the permanents, those that entered or left the battlefield this turn, and their destroying, sacrificing, tapping and untapping.
type Permanents struct {
	// controlledByEffects are the permanents that an effect of layer 2 gave, as the game last settled, to a player other than the one they entered the battlefield under,
	// with that player: what [Permanents.NoteControlChanges] compares the layers' next table with. A permanent that phased out keeps its entry while it is phased out (702.26d).
	controlledByEffects []objects.Controlled
	entries             turnEntries
	departures          turnDepartures
}

// Controls reports whether player p controls the object, a permanent (110.2); false for an object that isn't on the battlefield, a phased-out permanent included (702.26b).
func (*Permanents) Controls(g controlReading, p model.PlayerID, id model.ObjectID) bool {
	return g.IsPermanent(id) && g.Controller(id) == p
}

// ControlledBy returns the permanents player p controls, in the order they entered the battlefield.
func (*Permanents) ControlledBy(g controlReading, p model.PlayerID) []model.ObjectID {
	var ids []model.ObjectID
	for _, id := range g.Battlefield() {
		if g.Controller(id) == p {
			ids = append(ids, id)
		}
	}
	return ids
}

// IsSummoningSick reports whether the permanent is a creature its controller hasn't controlled continuously since their most recent turn began,
// so that it can't attack nor pay a {T} cost (302.6), unless it has haste (702.10b).
func (*Permanents) IsSummoningSick(g sicknessReading, id model.ObjectID) bool {
	return g.Types(id).Has(model.CardTypeCreature) && !g.HasKeyword(id, model.KeywordHaste) && !g.ControlledSinceTurnBegan(g.Controller(id), g.ControlledSinceTurn(id))
}

// SetTapped taps or untaps the permanent (701.26a); every change to whether a permanent is tapped goes through it, what [Permanents.SupposeTapped] supposes aside.
// It untaps only to reverse a tapping (734.1), which no replacement effect applies to: a rule or effect that untaps goes through [Permanents.BecomeUntapped].
func (*Permanents) SetTapped(g tapping, id model.ObjectID, tapped bool) {
	g.BeginSimultaneous() // an effect's filter may read it: the layers are told, then the batch of the change closes ([layers.Layers.Changed])
	defer g.EndSimultaneous()
	defer g.LayersChanged()
	changes := tapped != g.Tapped(id)
	g.SetTapped(id, tapped)
	switch {
	case !changes: // 603.2e
	case tapped:
		g.RecordTapped(id)
	default:
		g.RecordUntapped(id)
	}
}

// SupposeTapped calls read with the untapped permanents tapped, to tell how the game would be once they are, and leaves them untapped: none becomes tapped (701.26a),
// so unlike [Permanents.SetTapped] it has nothing settle and nothing trigger.
func (*Permanents) SupposeTapped(g supposing, ids []model.ObjectID, read func()) {
	g.Suppose(func() {
		for _, id := range ids {
			g.SetTapped(id, true)
		}
		read()
		for _, id := range ids {
			g.SetTapped(id, false)
		}
	})
}

// CanBeDestroyed reports whether destroying the object does something: it is a permanent without indestructible (701.8a, 702.12b).
func (*Permanents) CanBeDestroyed(g destructibility, id model.ObjectID) bool {
	return g.IsPermanent(id) && !g.HasKeyword(id, model.KeywordIndestructible)
}

// Destroying appends to ms the moves that destroy the permanents that can be (701.8a): an indestructible one can't (702.12b).
// State-based actions list them among the other moves of their one event (704.3, 704.5g-h).
func (pm *Permanents) Destroying(g destructibility, ms []objects.ZoneChange, ids ...model.ObjectID) []objects.ZoneChange {
	for _, id := range ids {
		if pm.CanBeDestroyed(g, id) {
			ms = append(ms, objects.ZoneChange{ID: id, Enters: layers.ObjectState{Zone: model.ZoneGraveyard}})
		}
	}
	return ms
}

// Destroy destroys the permanents (701.8a), at once: each goes to its owner's graveyard (404.2) unless a replacement effect says otherwise.
// It reports where each went.
func (pm *Permanents) Destroy(g destroying, ids ...model.ObjectID) []model.LeftZone {
	return g.MoveAll(pm.Destroying(g, nil, ids...))
}

// Sacrificing appends to ms the moves that sacrifice the permanents (701.21a): each to its owner's graveyard, not destroyed.
// State-based actions list them among the other moves of their one event (704.3, 704.5s).
func (*Permanents) Sacrificing(ms []objects.ZoneChange, ids ...model.ObjectID) []objects.ZoneChange {
	for _, id := range ids {
		ms = append(ms, objects.ZoneChange{ID: id, Enters: layers.ObjectState{Zone: model.ZoneGraveyard}, Sacrifice: true})
	}
	return ms
}

// Sacrifice has the permanents sacrificed at once, each moved by its controller from the battlefield to its owner's graveyard (701.21a), and returns what happened:
// a replacement may put one elsewhere (614.1a). They aren't destroyed.
func (pm *Permanents) Sacrifice(g sacrificing, ids ...model.ObjectID) []model.LeftZone {
	return g.MoveAll(pm.Sacrificing(make([]objects.ZoneChange, 0, len(ids)), ids...))
}

// SacrificeEach has each of the players sacrifice n permanents they control that match for them (701.21a), as they choose:
// each one chooses in APNAP order (101.4), then all the permanents chosen are sacrificed at once.
// A player who controls fewer such permanents sacrifices each of them.
func (pm *Permanents) SacrificeEach(g sacrificesAtOnce, players []model.PlayerID, matches func(model.PlayerID, model.ObjectID) bool, n int, resolving model.ObjectID) []model.LeftZone {
	var chosen []model.ObjectID
	for _, p := range g.APNAP(g.Active(), players) {
		var candidates []model.ObjectID
		for _, id := range pm.ControlledBy(g, p) {
			if matches(p, id) {
				candidates = append(candidates, id)
			}
		}
		chosen = append(chosen, pm.chooseToSacrifice(g, p, candidates, n, resolving)...)
	}
	return pm.Sacrifice(g, chosen...)
}

// chooseToSacrifice returns the n permanents among the candidates player p chooses to sacrifice as the spell or ability resolving directs, or every candidate if there are no more than n.
func (*Permanents) chooseToSacrifice(g sacrificeChoosing, p model.PlayerID, candidates []model.ObjectID, n int, resolving model.ObjectID) []model.ObjectID {
	n = min(n, len(candidates))
	var chosen []model.ObjectID
	for _, o := range g.Choose(choices.Choice{Player: p, Object: resolving, Purpose: model.Purpose{Action: model.ActionSacrifice}, Options: choosing.ObjectOptions(candidates), Least: n, Most: n}) {
		chosen = append(chosen, o.Object)
	}
	return chosen
}

// Untap untaps the permanents player p controls, and those others' rules have it untap, as their untap step has them (502.3): the game determines which will untap, then untaps them all simultaneously.
// The decision reads the board before any of them untaps, each of which starts a generation, so that one untapping changes none of the others'.
// The step then uses up the effects of resolutions that kept one of them from untapping.
func (pm *Permanents) Untap(g untapping, p model.PlayerID) {
	keeping := g.DoesntUntapRules()
	var untapped []model.ObjectID
	var used []effectUse // the effects of resolutions that kept one of p's permanents from untapping, each once, with those permanents
	for _, id := range pm.ControlledBy(g, p) {
		untaps := true
		for r := range pm.keepingTapped(g, keeping, id) {
			untaps = false
			if r.Ref.Origin == rules.OriginEffect {
				used = usedOn(used, r.Ref.Effect, id)
			}
		}
		if untaps {
			untapped = append(untapped, id)
		}
	}
	used, untapped = keptByTheStepOf(used, pm.alsoUntapping(g, untapped, p), keeping, p)
	g.BeginSimultaneous() // they untap at once, and the step uses what kept the others tapped
	defer g.EndSimultaneous()
	for _, id := range untapped {
		pm.BecomeUntapped(g, id)
	}
	// "Its controller's next untap step" is this one for a permanent p controls now, whoever controlled it as the effect began (Frost Titan's ruling of 2010-08-15), whether or not it is tapped.
	// Such an effect about permanents of several players, as Frost Breath's "Those creatures don't untap during their controller's next untap step", is used up here for p's alone,
	// and goes on for the others until their controllers' next untap steps; one about p's own untap step is used up for all its permanents ([keptByTheStepOf]).
	// A skipped untap step doesn't call untap, so it uses nothing (614.10a).
	for _, u := range used {
		g.UseUpFor(u.effect, u.objects) // every effect that kept one from untapping is used up in this step, as those that keep an exerted permanent from untapping are (701.43b)
	}
}

// BecomeUntapped has the tapped permanent become untapped, as its controller's untap step or an effect untaps it (701.26b); one with a stun counter has one removed instead (122.1d).
// It does nothing to an untapped permanent, which would not become untapped.
func (pm *Permanents) BecomeUntapped(g becomingUntapped, id model.ObjectID) {
	switch {
	case !g.Tapped(id):
	case g.CountersOn(id).Of(model.CounterKindStun) > 0:
		g.RemoveCounters(id, model.CounterKindStun, 1)
	default:
		pm.SetTapped(g, id, false)
	}
}

// keptByTheStepOf applies the effects about player p's own untap step, whether or not p controls their permanents: the step untaps none of them, even by a rule that has one untap
// in other players' untap steps (701.43a), and uses the effects for all of them (701.43b). It returns the uses and the untapped permanents with that done.
func keptByTheStepOf(used []effectUse, untapped []model.ObjectID, keeping []rules.Rule[model.DoesntUntap], p model.PlayerID) ([]effectUse, []model.ObjectID) {
	for _, r := range keeping {
		if r.Mod.InYourUntapStep && r.View.You() == p {
			these := r.Scope.(model.TheseObjects) //nolint:errcheck // only a resolution's effect is about one untap step, and it names its permanents: any other scope is a bug in the card, to panic at
			for _, id := range these {
				used = usedOn(used, r.Ref.Effect, id)
			}
			untapped = slices.DeleteFunc(untapped, func(id model.ObjectID) bool { return slices.Contains(these, id) })
		}
	}
	return used, untapped
}

// effectUse is a resolution's effect that an untap step uses, with the permanents it uses it for.
type effectUse struct {
	effect  cardtext.EffectID
	objects []model.ObjectID
}

// usedOn returns the uses with the effect used for the permanent too.
func usedOn(used []effectUse, e cardtext.EffectID, id model.ObjectID) []effectUse {
	i := slices.IndexFunc(used, func(u effectUse) bool { return u.effect == e })
	if i < 0 {
		return append(used, effectUse{effect: e, objects: []model.ObjectID{id}})
	}
	if !slices.Contains(used[i].objects, id) {
		used[i].objects = append(used[i].objects, id)
	}
	return used
}

// keepingTapped returns the rules in force that keep the permanent from untapping during the untap step of its controller (502.3): every one whose scope covers it,
// in their order, whether or not it is tapped, but for those about the untap step of one player, their effect's "you" ([model.DoesntUntap].InYourUntapStep), which [keptByTheStepOf] applies.
// In an untap step that isn't its controller's, an effect that has it untap then isn't a rule of this kind (Seedborn Muse).
// The permanent untaps if none does, and the resolutions' effects among them are used by the step, all of them, as those that keep an exerted permanent from untapping are (701.43b).
// It allocates nothing only while it and its closure are inlined into [Permanents.Untap] (go build -gcflags=-m=2 says), which keeps the closure off the heap, and it runs for each permanent in each untap step of each game.
// TODO(#194): Winter Orb's choice among the permanents that untap (502.3).
func (*Permanents) keepingTapped(g untapKeeping, keeping []rules.Rule[model.DoesntUntap], id model.ObjectID) iter.Seq[*rules.Rule[model.DoesntUntap]] {
	return func(yield func(*rules.Rule[model.DoesntUntap]) bool) {
		obj := g.Lazy(id)
		for i := range keeping {
			if r := &keeping[i]; !r.Mod.InYourUntapStep && obj.CoveredBy(r.View, r.Scope) && !yield(r) {
				return
			}
		}
	}
}
