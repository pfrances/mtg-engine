// Package permanents keeps who controls the permanents (110.2), the permanents that entered or left the battlefield this turn (608.2h, 608.2i, 611.3c),
// and destroys, sacrifices, taps, untaps and exerts them and makes them monstrous (701.8, 701.21, 701.26, 502.3, 701.37, 701.43), with a stun counter removed instead of an untapping (122.1d).
// Each permanent has a controller, and is "summoning sick" until they have controlled it continuously since their most recent turn began (302.6).
// The package keeps who controlled each permanent as the game last settled ([Permanents.NoteControlChanges]), and those that entered or left this turn;
// what else it changes is the objects'.
// It reads and writes the state the mechanics share ([world.State]), and asks for what is another's through [Asks]: a function that takes none asks no other mechanic
// to act, though it may write the state, and one that records an event takes [eventbatch.Closing].
package permanents

import (
	"iter"
	"slices"

	"mtg-engine/engine/choices"
	"mtg-engine/engine/internal/choosing"
	"mtg-engine/engine/internal/eventbatch"
	"mtg-engine/engine/internal/layers"
	"mtg-engine/engine/internal/objects"
	"mtg-engine/engine/internal/rules"
	"mtg-engine/engine/internal/world"
	"mtg-engine/internal/cardtext"
	"mtg-engine/model"
)

// Asks is what the permanents ask of the others: of the mechanics, of those who make the players' choices and, as they record events, what closing a batch asks.
type Asks interface {
	eventbatch.Closing
	MoveAll(ms []objects.ZoneChange) []model.LeftZone // the zone changes' (701.8a, 701.21a)
	Choose(c choices.Choice) []choices.Option
	UseUpFor(effect cardtext.EffectID, kept []model.ObjectID)                                         // the effect of a resolution has done its work for those it kept from untapping
	CreateEffect(source model.ObjectID, you model.PlayerID, until model.Duration, c model.Continuous) // a resolution's continuous effect (611.2)
	RemoveCounters(id model.ObjectID, kind model.CounterKind, n int)                                  // the counters' (122.1d)
	PutCountersOn(putter model.PlayerID, id model.ObjectID, c model.Counters)                         // the counters' (701.37a)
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
func Controls(w *world.State, p model.PlayerID, id model.ObjectID) bool {
	return w.Objects.Permanent(id) != nil && w.Controller(id) == p
}

// ControlledBy returns the permanents player p controls, in the order they entered the battlefield.
func ControlledBy(w *world.State, p model.PlayerID) []model.ObjectID {
	var ids []model.ObjectID
	for _, id := range w.Battlefield() {
		if w.Controller(id) == p {
			ids = append(ids, id)
		}
	}
	return ids
}

// IsSummoningSick reports whether the permanent is a creature its controller hasn't controlled continuously since their most recent turn began,
// so that it can't attack nor pay a {T} cost (302.6), unless it has haste (702.10b).
func IsSummoningSick(w *world.State, id model.ObjectID) bool {
	return w.Characteristics(id).Types.Has(model.CardTypeCreature) && !w.HasKeyword(id, model.KeywordHaste) &&
		!w.Players.ControlledSinceTurnBegan(w.Controller(id), w.Objects.Object(id).ControlledSinceTurn())
}

// SetTapped taps or untaps the permanent (701.26a). It untaps only to reverse a tapping (734.1), which no replacement effect applies to and which takes back that the permanent
// became tapped: a rule or effect that untaps goes through [Permanents.BecomeUntapped].
func SetTapped(w *world.State, g eventbatch.Closing, id model.ObjectID, tapped bool) {
	if !tapped && w.Objects.Object(id).Tapped() {
		w.Objects.ForgetTapped(id)
	}
	changeTapped(w, g, id, tapped)
}

// changeTapped taps or untaps the permanent; every change to whether a permanent is tapped goes through it, what [SupposeTapped] supposes aside.
func changeTapped(w *world.State, g eventbatch.Closing, id model.ObjectID, tapped bool) {
	w.Batch.Begin() // an effect's filter may read it: the layers are told, then the batch of the change closes ([layers.Layers.Changed])
	defer w.End(g)
	defer w.Layers.Changed()
	changes := tapped != w.Objects.Object(id).Tapped()
	w.Objects.SetTapped(id, tapped)
	switch {
	case !changes: // 603.2e
	case tapped:
		w.Record(model.Tapped{Object: id, First: w.Objects.NoteTapped(id)}, g)
	default:
		w.Record(model.Untapped{Object: id, Step: w.Turn.Step(), Active: w.Turn.Active()}, g)
	}
}

// SupposeTapped calls read with the untapped permanents tapped, to tell how the game would be once they are, and leaves them untapped: none becomes tapped (701.26a),
// so unlike [SetTapped] it has nothing settle and nothing trigger.
func SupposeTapped(w *world.State, ids []model.ObjectID, read func()) {
	w.Layers.Suppose(func() {
		for _, id := range ids {
			w.Objects.SetTapped(id, true)
		}
		read()
		for _, id := range ids {
			w.Objects.SetTapped(id, false)
		}
	})
}

// CanBeDestroyed reports whether destroying the object does something: it is a permanent without indestructible (701.8a, 702.12b).
func CanBeDestroyed(w *world.State, id model.ObjectID) bool {
	return w.Objects.Permanent(id) != nil && !w.HasKeyword(id, model.KeywordIndestructible)
}

// Destroying appends to ms the moves that destroy the permanents that can be (701.8a): an indestructible one can't (702.12b).
// State-based actions list them among the other moves of their one event (704.3, 704.5g-h).
func Destroying(w *world.State, ms []objects.ZoneChange, ids ...model.ObjectID) []objects.ZoneChange {
	for _, id := range ids {
		if CanBeDestroyed(w, id) {
			ms = append(ms, objects.ZoneChange{ID: id, Enters: layers.ObjectState{Zone: model.ZoneGraveyard}})
		}
	}
	return ms
}

// Destroy destroys the permanents (701.8a), at once: each goes to its owner's graveyard (404.2) unless a replacement effect says otherwise.
// It reports where each went.
func (*Permanents) Destroy(w *world.State, g Asks, ids ...model.ObjectID) []model.LeftZone {
	return g.MoveAll(Destroying(w, nil, ids...))
}

// Sacrificing appends to ms the moves that sacrifice the permanents that can be (701.21a): each to its owner's graveyard, not destroyed.
// State-based actions list them among the other moves of their one event (704.3, 704.5s).
func Sacrificing(w *world.State, ms []objects.ZoneChange, ids ...model.ObjectID) []objects.ZoneChange {
	for _, id := range ids {
		if rules.CanBeSacrificed(w, id) { // 101.2
			ms = append(ms, objects.ZoneChange{ID: id, Enters: layers.ObjectState{Zone: model.ZoneGraveyard}, Sacrifice: true})
		}
	}
	return ms
}

// Sacrifice has the permanents sacrificed at once, each moved by its controller from the battlefield to its owner's graveyard (701.21a), and returns what happened:
// a replacement may put one elsewhere (614.1a). They aren't destroyed.
func (*Permanents) Sacrifice(w *world.State, g Asks, ids ...model.ObjectID) []model.LeftZone {
	return g.MoveAll(Sacrificing(w, make([]objects.ZoneChange, 0, len(ids)), ids...))
}

// Sacrificeable returns the permanents player p controls that match and can be sacrificed (701.21a): one that can't be can't be chosen to be (101.2).
func Sacrificeable(w *world.State, p model.PlayerID, matches func(model.ObjectID) bool) []model.ObjectID {
	var found []model.ObjectID
	for _, id := range ControlledBy(w, p) {
		if matches(id) && rules.CanBeSacrificed(w, id) {
			found = append(found, id)
		}
	}
	return found
}

// SacrificeEach has each of the players sacrifice n permanents they control that match for them (701.21a), as they choose:
// each one chooses in APNAP order (101.4), then all the permanents chosen are sacrificed at once.
// A player who controls fewer such permanents sacrifices each of them.
func (pm *Permanents) SacrificeEach(w *world.State, g Asks, players []model.PlayerID, matches func(model.PlayerID, model.ObjectID) bool, n int, resolving model.ObjectID) []model.LeftZone {
	var chosen []model.ObjectID
	for _, p := range w.Players.APNAP(w.Turn.Active(), players) {
		candidates := Sacrificeable(w, p, func(id model.ObjectID) bool { return matches(p, id) })
		chosen = append(chosen, pm.chooseToSacrifice(g, p, candidates, n, resolving)...)
	}
	return pm.Sacrifice(w, g, chosen...)
}

// chooseToSacrifice returns the n permanents among the candidates player p chooses to sacrifice as the spell or ability resolving directs, or every candidate if there are no more than n.
func (*Permanents) chooseToSacrifice(g Asks, p model.PlayerID, candidates []model.ObjectID, n int, resolving model.ObjectID) []model.ObjectID {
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
func (pm *Permanents) Untap(w *world.State, g Asks, p model.PlayerID) {
	keeping := rules.InForce[model.DoesntUntap](w)
	var untapped []model.ObjectID
	var used []effectUse // the effects of resolutions that kept one of p's permanents from untapping, each once, with those permanents
	for _, id := range ControlledBy(w, p) {
		untaps := true
		for r := range keepingTapped(w, keeping, id) {
			untaps = false
			if r.Ref.Origin == rules.OriginEffect {
				used = usedOn(used, r.Ref.Effect, id)
			}
		}
		if untaps {
			untapped = append(untapped, id)
		}
	}
	used, untapped = keptByTheStepOf(used, alsoUntapping(w, untapped, p), keeping, p)
	w.Batch.Begin() // they untap at once, and the step uses what kept the others tapped
	defer w.End(g)
	for _, id := range untapped {
		pm.BecomeUntapped(w, g, id)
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
func (*Permanents) BecomeUntapped(w *world.State, g Asks, id model.ObjectID) {
	switch o := w.Objects.Object(id); {
	case !o.Tapped():
	case o.Counters.Of(model.CounterKindStun) > 0:
		g.RemoveCounters(id, model.CounterKindStun, 1)
	default:
		changeTapped(w, g, id, false)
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
func keepingTapped(w *world.State, keeping []rules.Rule[model.DoesntUntap], id model.ObjectID) iter.Seq[*rules.Rule[model.DoesntUntap]] {
	return func(yield func(*rules.Rule[model.DoesntUntap]) bool) {
		obj := rules.Lazy(w, id)
		for i := range keeping {
			if r := &keeping[i]; !r.Mod.InYourUntapStep && obj.CoveredBy(r.View, r.Scope) && !yield(r) {
				return
			}
		}
	}
}
