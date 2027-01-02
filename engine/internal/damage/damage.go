// Package damage deals damage as the replacement and prevention effects make it, with its results (120, 615). It keeps nothing.
// It reads and writes the state the mechanics share ([world.State]), and asks for what is another's through [Asks]: a function that takes none asks no other mechanic to act.
package damage

import (
	"slices"

	"mtg-engine/engine/internal/eventbatch"
	"mtg-engine/engine/internal/layers"
	"mtg-engine/engine/internal/replacement"
	"mtg-engine/engine/internal/rules"
	"mtg-engine/engine/internal/world"
	"mtg-engine/model"
)

// Asks is what damage asks of the others: the batch it closes, what replacing and preventing the damage asks, the counters it puts and removes (120.3b-d),
// the life it takes and gives (120.3a, 120.3f), and the note combat keeps of who was dealt combat damage.
type Asks interface {
	eventbatch.Closing
	replacement.Asks
	GiveCounters(putter, p model.PlayerID, c model.Counters)
	PutCountersOnEach(putter model.PlayerID, kind model.CounterKind, n int, ids []model.ObjectID) // on those of the objects that are permanents, all at once
	PutCountersOn(putter model.PlayerID, id model.ObjectID, c model.Counters)
	RemoveCounters(id model.ObjectID, kind model.CounterKind, n int)
	GainLife(p model.PlayerID, n int)
	LoseLife(p model.PlayerID, n int)
	NoteCombatDamaged(p model.PlayerID, source model.ObjectID) // kept for the turn, unlike the events
}

// Deal deals the damage all at once (120.2, 510.2), the only way the engine deals damage: each damage is an event that would happen, one for each source and recipient,
// and the replacement and prevention effects of all of them are applied before any is dealt (120.4b, 616.1), the choices players make for them in APNAP order,
// those of which damage a shield prevents among them (615.7); then each is dealt as they have made it ([dealOne]), from sources of the characteristics and to recipients of the types they have before any of it is ([readAsDealt]),
// each player loses the life it takes from them at once ([loseFromDamage]), the controllers of its sources with lifelink gain life ([gainFromLifelink]),
// and planeswalkers lose their loyalty counters once all of it has had its other results ([removeLoyalty]). Damage of 0 or less (120.8), and damage to a player who has left the game (800.4e), is no event,
// and a batch with none, as that of most mana abilities, builds nothing.
func Deal(w *world.State, g Asks, dealt []model.ProposedDamage) {
	if !slices.ContainsFunc(dealt, func(d model.ProposedDamage) bool { return isDamageEvent(w, d) }) {
		return
	}
	var additional []additionalEffect
	defer func() { takePlace(g, additional) }() // deferred first, so that it runs once the batch has closed: immediately after the damage (615.5)
	w.Batch.Begin()
	defer w.End(g)
	events := make([]replacement.Process[model.ProposedDamage], 0, len(dealt))
	unpreventable := cantBePrevented(w)
	for _, d := range dealt {
		if isDamageEvent(w, d) {
			events = append(events, replacingDamage(w, d, unpreventable))
		}
	}
	replacement.ReplaceAll(w, g, events) // the choices for all of them in APNAP order (616.1, 101.4)
	additional = additionalEffects(events)
	was := readAsDealt(w, events)
	for i := range events {
		dealOne(w, g, events[i].Event, was[i])
	}
	loseFromDamage(w, g, events, was)
	gainFromLifelink(w, g, events, was)
	for i := range events {
		removeLoyalty(w, g, events[i].Event, was[i].recipient)
	}
}

// asDealt is what the results of one damage follow from (120.3), of the characteristics of its source and recipient, that the results of another can change.
type asDealt struct {
	keywords  model.KeywordSet // of the source
	toxic     int              // the total toxic value of the source (702.164b)
	recipient model.TypeSet    // of the permanent it is dealt to, none for damage to a player
	first     bool             // no damage has been dealt this turn to the player or permanent it is dealt to
}

// readAsDealt returns, for each damage, what its source and recipient are, and whether the recipient has been dealt damage this turn, before any of the damage is dealt: the results of each follow from what they are as it is dealt (120.3),
// all of it at once (510.2), and the results of one can change that, as a -1/-1 counter does to a planeswalker that is a creature only while it has none,
// or to a creature that has deathtouch only while one has such a counter.
func readAsDealt(w *world.State, events []replacement.Process[model.ProposedDamage]) []asDealt {
	was := make([]asDealt, len(events))
	for i := range events {
		d := events[i].Event
		source := w.Characteristics(d.Source)
		was[i] = asDealt{keywords: source.Keywords, toxic: source.TotalToxic()}
		if permanent, ok := d.To.Object(); ok {
			was[i].recipient = w.Characteristics(permanent).Types
			was[i].first = !w.Objects.WasDamaged(permanent)
		} else {
			player, _ := d.To.Player()
			was[i].first = w.Players.DamageDealtTo(player) == 0
		}
	}
	return was
}

// isDamageEvent reports whether the damage would be an event: dealt ([isDealt], 120.8), and not to a player who has left the game (800.4e).
func isDamageEvent(w *world.State, d model.ProposedDamage) bool {
	p, toPlayer := d.To.Player()
	return isDealt(d) && (!toPlayer || !w.Players.HasLeft(p))
}

// dealOne deals the damage, as the replacement and prevention effects have made it, as part of [Deal], and records it as an event; damage they have left at 0,
// as a prevention effect that prevents all of it does, isn't dealt (615.6, 120.8). Following 120.3, with the keywords of the source and the types of the permanent it is dealt to, if any, as they were ([asDealt]):
// damage to a player from a source with infect gives them poison counters (120.3b), and from another source makes them lose that much life (120.3a, [loseFromDamage]);
// damage to a planeswalker that isn't a creature has no other result than the loyalty counters it loses ([removeLoyalty]): it isn't dealt to its controller;
// damage to another permanent is marked on it (120.3e), or puts -1/-1 counters on it from a source with infect (120.3d).
// The life lost by a player and that gained from a source with lifelink are those of all the damage at once ([loseFromDamage], [gainFromLifelink]).
// Damage from a source with deathtouch destroys the creature it's dealt to at the next state-based action check (702.2b, 704.5h).
// Combat damage a creature with toxic deals a player also gives them poison counters (120.3g), and combat damage a commander deals a player counts toward 21 (903.10a).
func dealOne(w *world.State, g Asks, d model.ProposedDamage, was asDealt) {
	if !isDealt(d) {
		return
	}
	player, toPlayer := d.To.Player()
	permanent, _ := d.To.Object()
	w.Record(model.DamageDealt{Source: d.Source, Amount: d.Amount, To: d.To, Combat: d.Combat, First: was.first}, g)
	if !toPlayer {
		w.Objects.NoteDamaged(permanent, d.Source) // what an ability reads for the rest of the turn (608.2i)
	}
	if toPlayer {
		w.Players.NoteDamageDealtTo(player, d.Amount)
		w.Layers.ChangedIfRead(layers.DamageToPlayers)
	}
	if toPlayer && d.Combat {
		g.NoteCombatDamaged(player, d.Source) // what an ability reads for the rest of the turn (510.2)
	}
	if toPlayer && d.Combat && w.Objects.IsCommander(d.Source) {
		w.Players.AddCommanderDamage(player, w.Objects.Object(d.Source).Card(), d.Amount) // 903.10a
	}
	infect := was.keywords.Has(model.KeywordInfect)
	if toPlayer && d.Combat {
		g.GiveCounters(w.Controller(d.Source), player, model.CountersOf(model.CounterKindPoison, was.toxic)) // 702.164c, 120.3g
	}
	if !toPlayer && was.keywords.Has(model.KeywordDeathtouch) {
		w.Objects.MarkDeathtouched(permanent) // 702.2b
	}
	if was.recipient.Has(model.CardTypePlaneswalker) && !was.recipient.Has(model.CardTypeCreature) {
		return
	}
	switch {
	case toPlayer && infect:
		g.GiveCounters(w.Controller(d.Source), player, model.CountersOf(model.CounterKindPoison, d.Amount)) // 120.3b, 702.90b
	case toPlayer: // [loseFromDamage]
	case infect:
		g.PutCountersOn(w.Controller(d.Source), permanent, model.CountersOf(model.CounterKindMinusOneMinusOne, d.Amount)) // 120.3d, 702.90c
	default:
		w.Objects.MarkDamage(permanent, d.Amount) // 120.3e
	}
}

// loseFromDamage has each player dealt damage at once by sources without infect lose that much life, as part of [Deal] (120.3a): one life loss for each player,
// however many sources dealt them damage, as their life total is adjusted once (120.4c). The losses are made in APNAP order, so that the choices players make for them are (101.4).
func loseFromDamage(w *world.State, g Asks, events []replacement.Process[model.ProposedDamage], was []asDealt) {
	var damaged []model.PlayerID
	for i := range events {
		if p, toPlayer := events[i].Event.To.Player(); toPlayer {
			damaged = append(damaged, p)
		}
	}
	for _, p := range w.Players.APNAP(w.Turn.Active(), damaged) {
		total := 0
		for i, e := range events {
			if e.Event.To.Is(p) && isDealt(e.Event) && !was[i].keywords.Has(model.KeywordInfect) {
				total += e.Event.Amount
			}
		}
		g.LoseLife(p, total)
	}
}

// gainFromLifelink has the controller of each source with lifelink gain as much life as the damage it dealt at once, as part of [Deal] (120.3f, 702.15b):
// one life gain event for each source, however many it dealt damage to (119.9), and separate ones for separate sources (702.15e).
func gainFromLifelink(w *world.State, g Asks, events []replacement.Process[model.ProposedDamage], was []asDealt) {
	for i := range events {
		source := events[i].Event.Source
		fromSource := func(e replacement.Process[model.ProposedDamage]) bool { return e.Event.Source == source }
		if !was[i].keywords.Has(model.KeywordLifelink) || slices.ContainsFunc(events[:i], fromSource) {
			continue
		}
		total := 0
		for _, e := range events[i:] {
			if fromSource(e) && isDealt(e.Event) {
				total += e.Event.Amount
			}
		}
		if gainer := w.Controller(source); w.InGame(gainer) {
			g.GainLife(gainer, total) // of none dealt, nothing is gained (119.9)
		}
	}
}

// removeLoyalty removes from the planeswalker the damage is dealt to that many loyalty counters (120.3c), as part of [Deal]. It comes after the other results of all the damage dealt at once,
// so that the replacement effects that modify those (120.4c), as one of the -1/-1 counters put on a creature does, find the recipient as it was, a creature while it has loyalty counters included.
func removeLoyalty(w *world.State, g Asks, d model.ProposedDamage, types model.TypeSet) {
	if !isDealt(d) || !types.Has(model.CardTypePlaneswalker) {
		return
	}
	permanent, _ := d.To.Object()
	g.RemoveCounters(permanent, model.CounterKindLoyalty, min(d.Amount, w.Objects.Object(permanent).Counters.Of(model.CounterKindLoyalty)))
}

// cantBePrevented reports whether a rule in force says damage can't be prevented ([model.DamageCantBePrevented], 615.12): all damage, as no such rule has a scope.
func cantBePrevented(w *world.State) bool {
	return len(rules.InForce[model.DamageCantBePrevented](w)) > 0
}

// replacingDamage starts the replacement of the damage by the replacement and prevention effects that may apply to it: the process stops once
// none of the damage is dealt ([isDealt]), and a prevention effect prevents none of damage that can't be prevented ([preventsNothing]).
// Otherwise it prevents no more than what is left of its shield, if it is one ([prevented]), of the damage its player chooses among ([sourceAndAmount]).
func replacingDamage(w *world.State, d model.ProposedDamage, unpreventable bool) replacement.Process[model.ProposedDamage] {
	r := replacement.NewProcess(d, replacement.For(w, d))
	r.Happens = isDealt
	r.Redirectable(w)
	if unpreventable {
		r.Prevent = preventsNothing
	} else {
		r.Prevent, r.Damage = prevented, sourceAndAmount
	}
	return r
}

// sourceAndAmount returns the source and the amount of the damage, which the choice of which damage a shield prevents is made among (615.7).
func sourceAndAmount(d model.ProposedDamage) (model.ObjectID, int) { return d.Source, d.Amount }

// prevented returns the damage as the prevention effect x has modified it, after, with no more taken off what it was, before, than what is left of its shield,
// if it is one, which the damage it prevents then reduces (615.7). It is the one place the rules limit what a prevention effect prevents of damage that can be prevented.
// It prevents no more than most either, what the player chose of this damage.
func prevented(w replacement.ShieldReading, g replacement.ShieldReducing, x *replacement.Of[model.ProposedDamage], before, after model.ProposedDamage, most int) model.ProposedDamage {
	left := w.ShieldLeft(x.From)
	if left == 0 {
		return after
	}
	n := min(before.Amount-after.Amount, left, most)
	g.ReduceShield(x.From, n)
	after.Amount = before.Amount - n
	return after
}

// preventsNothing returns the damage as a prevention effect has modified it, after, with all of it as it was before, as the effect prevents none of damage that can't be prevented,
// having applied to it all the same (615.12, 615.12a). It is the one place the rules limit what a prevention effect prevents of such damage, whatever its Modify does.
func preventsNothing(_ replacement.ShieldReading, _ replacement.ShieldReducing, _ *replacement.Of[model.ProposedDamage], before, after model.ProposedDamage, _ int) model.ProposedDamage {
	after.Amount = before.Amount
	return after
}

// isDealt reports whether the damage is dealt, as the effects applied so far have made it: damage of 0 or less isn't (120.8), as damage all of which is prevented isn't (615.6).
func isDealt(d model.ProposedDamage) bool { return d.Amount > 0 }
