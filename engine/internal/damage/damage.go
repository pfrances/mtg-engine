// Package damage deals damage as the replacement and prevention effects make it, with its results (120, 615). It keeps nothing.
// It asks the game for each thing that is another's, through the interfaces it declares.
package damage

import (
	"slices"

	"mtg-engine/engine/internal/layers"
	"mtg-engine/engine/internal/replacement"
	"mtg-engine/engine/internal/rules"
	"mtg-engine/model"
)

// departures is what tells that damage to a player is no event (800.4e).
type departures interface {
	HasLeft(p model.PlayerID) bool
}

// players is what damage asks of the players it is dealt to, or that gain life from it (120.3).
type players interface {
	InGame(p model.PlayerID) bool
	GainLife(p model.PlayerID, n int)
	LoseLife(p model.PlayerID, n int)
	AddCommanderDamage(p model.PlayerID, commander model.CardID, n int) // 903.10a
	APNAP(among []model.PlayerID) []model.PlayerID                      // 101.4
}

// objects is what damage asks of the objects, and marks on the permanents it is dealt to.
type objects interface {
	IsCommander(id model.ObjectID) bool // 903.3
	Card(id model.ObjectID) model.CardID
	CountersOn(id model.ObjectID) model.Counters
	MarkDamage(id model.ObjectID, n int) // 120.3e
	MarkDeathtouched(id model.ObjectID)  // 702.2b
}

// controllers is what damage asks of who controls its sources.
type controllers interface {
	Controller(id model.ObjectID) model.PlayerID
}

// characteristics is what damage asks of the characteristics of its sources and recipients (613).
type characteristics interface {
	Characteristics(id model.ObjectID) layers.Characteristics
	Types(id model.ObjectID) model.TypeSet
}

// counters is how damage puts and removes counters (120.3b-d).
type counters interface {
	GiveCounters(putter, p model.PlayerID, c model.Counters)
	PutCountersOn(putter model.PlayerID, id model.ObjectID, c model.Counters)
	RemoveCounters(id model.ObjectID, kind model.CounterKind, n int)
}

// recording is how damage records what happens, and what happens at once (603.2).
type recording interface {
	BeginSimultaneous()
	EndSimultaneous()
	Record(e model.Event)
	NoteCombatDamaged(p model.PlayerID, source model.ObjectID) // kept for the turn, unlike the events
}

// replacing is how the replacement of the damage that would be dealt starts (615, 616.1).
type replacing interface {
	Replacements(d model.ProposedDamage) []replacement.Of[model.ProposedDamage]
}

// replacingAll is how the damage dealt at once is replaced and prevented (616.1).
type replacingAll interface {
	ReplaceAll(rs []replacement.Process[model.ProposedDamage]) // the choices for all of them in APNAP order (101.4)
}

// ruling is what damage asks of the rules in force (613.11).
type ruling interface {
	CantBePreventedRules() []rules.Rule[model.DamageCantBePrevented]
}

// dealing is what dealing damage asks, before and after each damage is dealt.
type dealing interface {
	departures
	results
	replacing
	replacingAll
	ruling
	characteristics
}

// results is what the results of one damage ask (120.3).
type results interface {
	players
	objects
	controllers
	counters
	recording
}

// Deal deals the damage all at once (120.2, 510.2), the only way the engine deals damage: each damage is an event that would happen, one for each source and recipient,
// and the replacement and prevention effects of all of them are applied before any is dealt (120.4b, 616.1), the choices players make for them in APNAP order,
// those of which damage a shield prevents among them (615.7); then each is dealt as they have made it ([dealOne]), from sources of the characteristics and to recipients of the types they have before any of it is ([readAsDealt]),
// each player loses the life it takes from them at once ([loseFromDamage]), the controllers of its sources with lifelink gain life ([gainFromLifelink]),
// and planeswalkers lose their loyalty counters once all of it has had its other results ([removeLoyalty]). Damage of 0 or less (120.8), and damage to a player who has left the game (800.4e), is no event,
// and a batch with none, as that of most mana abilities, builds nothing.
func Deal(g dealing, dealt []model.ProposedDamage) {
	if !slices.ContainsFunc(dealt, func(d model.ProposedDamage) bool { return isDamageEvent(g, d) }) {
		return
	}
	g.BeginSimultaneous()
	defer g.EndSimultaneous()
	events := make([]replacement.Process[model.ProposedDamage], 0, len(dealt))
	unpreventable := cantBePrevented(g)
	for _, d := range dealt {
		if isDamageEvent(g, d) {
			events = append(events, replacingDamage(g, d, unpreventable))
		}
	}
	g.ReplaceAll(events)
	was := readAsDealt(g, events)
	for i := range events {
		dealOne(g, events[i].Event, was[i])
	}
	loseFromDamage(g, events, was)
	gainFromLifelink(g, events, was)
	for i := range events {
		removeLoyalty(g, events[i].Event, was[i].recipient)
	}
}

// asDealt is what the results of one damage follow from (120.3), of the characteristics of its source and recipient, that the results of another can change.
type asDealt struct {
	keywords  model.KeywordSet // of the source
	toxic     int              // the total toxic value of the source (702.164b)
	recipient model.TypeSet    // of the permanent it is dealt to, none for damage to a player
}

// readAsDealt returns, for each damage, what its source and recipient are before any of the damage is dealt: the results of each follow from what they are as it is dealt (120.3),
// all of it at once (510.2), and the results of one can change that, as a -1/-1 counter does to a planeswalker that is a creature only while it has none,
// or to a creature that has deathtouch only while one has such a counter.
func readAsDealt(g characteristics, events []replacement.Process[model.ProposedDamage]) []asDealt {
	was := make([]asDealt, len(events))
	for i := range events {
		d := events[i].Event
		source := g.Characteristics(d.Source)
		was[i] = asDealt{keywords: source.Keywords, toxic: source.TotalToxic()}
		if permanent, ok := d.To.Object(); ok {
			was[i].recipient = g.Types(permanent)
		}
	}
	return was
}

// isDamageEvent reports whether the damage would be an event: dealt ([isDealt], 120.8), and not to a player who has left the game (800.4e).
func isDamageEvent(g departures, d model.ProposedDamage) bool {
	p, toPlayer := d.To.Player()
	return isDealt(d) && (!toPlayer || !g.HasLeft(p))
}

// dealOne deals the damage, as the replacement and prevention effects have made it, as part of [Deal], and records it as an event; damage they have left at 0,
// as a prevention effect that prevents all of it does, isn't dealt (615.6, 120.8). Following 120.3, with the keywords of the source and the types of the permanent it is dealt to, if any, as they were ([asDealt]):
// damage to a player from a source with infect gives them poison counters (120.3b), and from another source makes them lose that much life (120.3a, [loseFromDamage]);
// damage to a planeswalker that isn't a creature has no other result than the loyalty counters it loses ([removeLoyalty]): it isn't dealt to its controller;
// damage to another permanent is marked on it (120.3e), or puts -1/-1 counters on it from a source with infect (120.3d).
// The life lost by a player and that gained from a source with lifelink are those of all the damage at once ([loseFromDamage], [gainFromLifelink]).
// Damage from a source with deathtouch destroys the creature it's dealt to at the next state-based action check (702.2b, 704.5h).
// Combat damage a creature with toxic deals a player also gives them poison counters (120.3g), and combat damage a commander deals a player counts toward 21 (903.10a).
func dealOne(g results, d model.ProposedDamage, was asDealt) {
	if !isDealt(d) {
		return
	}
	player, toPlayer := d.To.Player()
	permanent, _ := d.To.Object()
	g.Record(model.DamageDealt{Source: d.Source, Amount: d.Amount, To: d.To, Combat: d.Combat})
	if toPlayer && d.Combat {
		g.NoteCombatDamaged(player, d.Source) // what an ability reads for the rest of the turn (510.2)
	}
	if toPlayer && d.Combat && g.IsCommander(d.Source) {
		g.AddCommanderDamage(player, g.Card(d.Source), d.Amount) // 903.10a
	}
	infect := was.keywords.Has(model.KeywordInfect)
	if toPlayer && d.Combat {
		g.GiveCounters(g.Controller(d.Source), player, model.CountersOf(model.CounterKindPoison, was.toxic)) // 702.164c, 120.3g
	}
	if !toPlayer && was.keywords.Has(model.KeywordDeathtouch) {
		g.MarkDeathtouched(permanent) // 702.2b
	}
	if was.recipient.Has(model.CardTypePlaneswalker) && !was.recipient.Has(model.CardTypeCreature) {
		return
	}
	switch {
	case toPlayer && infect:
		g.GiveCounters(g.Controller(d.Source), player, model.CountersOf(model.CounterKindPoison, d.Amount)) // 120.3b, 702.90b
	case toPlayer: // [loseFromDamage]
	case infect:
		g.PutCountersOn(g.Controller(d.Source), permanent, model.CountersOf(model.CounterKindMinusOneMinusOne, d.Amount)) // 120.3d, 702.90c
	default:
		g.MarkDamage(permanent, d.Amount) // 120.3e
	}
}

// loseFromDamage has each player dealt damage at once by sources without infect lose that much life, as part of [Deal] (120.3a): one life loss for each player,
// however many sources dealt them damage, as their life total is adjusted once (120.4c). The losses are made in APNAP order, so that the choices players make for them are (101.4).
func loseFromDamage(g players, events []replacement.Process[model.ProposedDamage], was []asDealt) {
	var damaged []model.PlayerID
	for i := range events {
		if p, toPlayer := events[i].Event.To.Player(); toPlayer {
			damaged = append(damaged, p)
		}
	}
	for _, p := range g.APNAP(damaged) {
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
func gainFromLifelink(g results, events []replacement.Process[model.ProposedDamage], was []asDealt) {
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
		if gainer := g.Controller(source); g.InGame(gainer) {
			g.GainLife(gainer, total) // of none dealt, nothing is gained (119.9)
		}
	}
}

// removeLoyalty removes from the planeswalker the damage is dealt to that many loyalty counters (120.3c), as part of [Deal]. It comes after the other results of all the damage dealt at once,
// so that the replacement effects that modify those (120.4c), as one of the -1/-1 counters put on a creature does, find the recipient as it was, a creature while it has loyalty counters included.
func removeLoyalty(g results, d model.ProposedDamage, types model.TypeSet) {
	if !isDealt(d) || !types.Has(model.CardTypePlaneswalker) {
		return
	}
	permanent, _ := d.To.Object()
	g.RemoveCounters(permanent, model.CounterKindLoyalty, min(d.Amount, g.CountersOn(permanent).Of(model.CounterKindLoyalty)))
}

// cantBePrevented reports whether a rule in force says damage can't be prevented ([model.DamageCantBePrevented], 615.12): all damage, as no such rule has a scope.
func cantBePrevented(g ruling) bool {
	return len(g.CantBePreventedRules()) > 0
}

// replacingDamage starts the replacement of the damage by the replacement and prevention effects that may apply to it: the process stops once
// none of the damage is dealt ([isDealt]), and a prevention effect prevents none of damage that can't be prevented ([preventsNothing]).
// Otherwise it prevents no more than what is left of its shield, if it is one ([prevented]), of the damage its player chooses among ([sourceAndAmount]).
func replacingDamage(g replacing, d model.ProposedDamage, unpreventable bool) replacement.Process[model.ProposedDamage] {
	r := replacement.NewProcess(d, g.Replacements(d))
	r.Happens = isDealt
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
