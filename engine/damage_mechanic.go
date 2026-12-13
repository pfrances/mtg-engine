package engine

import (
	"slices"

	"mtg-engine/internal/cardtext"
	"mtg-engine/model"
)

// Damage is dealt as the replacement and prevention effects make it, and has its results (120, 615). The mechanic keeps nothing.
// It asks the game for each thing that is another's, through the interfaces below.

// damagePlayers is what damage asks of the players it is dealt to, or that gain life from it (120.3).
type damagePlayers interface {
	HasLeft(p PlayerID) bool
	InGame(p PlayerID) bool
	GainLife(p PlayerID, n int)
	LoseLife(p PlayerID, n int)
	AddCommanderDamage(p PlayerID, commander CardID, n int) // 903.10a
}

// damageObjects is what damage asks of the objects, and marks on the permanents it is dealt to.
type damageObjects interface {
	IsCommander(id ObjectID) bool // 903.3
	Card(id ObjectID) CardID
	CountersOn(id ObjectID) model.Counters
	MarkDamage(id ObjectID, n int) // 120.3e
	MarkDeathtouched(id ObjectID)  // 702.2b
}

// damageCharacteristics is what damage asks of the characteristics of its sources and recipients (613).
type damageCharacteristics interface {
	Keywords(id ObjectID) model.KeywordSet
	Toxic(id ObjectID) int // the total toxic value (702.164b)
	Controller(id ObjectID) PlayerID
	Types(id ObjectID) TypeSet
	IsCreature(id ObjectID) bool // 302
}

// damageCounters is how damage puts and removes counters (120.3b-d).
type damageCounters interface {
	GiveCounters(putter, p PlayerID, c model.Counters)
	PutCountersOn(putter PlayerID, id ObjectID, c model.Counters)
	RemoveCounters(id ObjectID, kind CounterKind, n int)
}

// damageEvents is how damage records what happens, and what happens at once (603.2).
type damageEvents interface { //nolint:iface // each mechanic declares what it asks, for the package it moves to
	BeginSimultaneous()
	EndSimultaneous()
	Record(e model.Event)
}

// damageReplacing is how the damage that would be dealt is replaced and prevented (615, 616.1).
type damageReplacing interface {
	Replacements(d model.ProposedDamage) []replacementOf[model.ProposedDamage]
	// Preventing has a replacement process limit what a prevention effect prevents as given.
	Preventing(limit damageLimit) damagePrevention
	ReplaceAll(rs []replacementProcess[model.ProposedDamage]) // the choices for all of them in APNAP order (101.4)
}

// damageRuling is what damage asks of the rules in force (613.11).
type damageRuling interface {
	RulesEffectsInto(dst []rulesEffect) []rulesEffect
	CantBePreventedRules(effects []rulesEffect) []rule[model.DamageCantBePrevented]
}

// damageShieldChoices is how players choose which damage their shields prevent (615.7).
type damageShieldChoices interface {
	ChooseShielded(events []replacementProcess[model.ProposedDamage])
}

// damageShields is what damage asks of the shields it uses up (615.7).
type damageShields interface {
	ShieldLeft(from cardtext.EffectID) int // 0 for an effect that is no shield
	ReduceShield(from cardtext.EffectID, n int)
}

// damageDealing is what dealing damage asks, before and after each damage is dealt.
type damageDealing interface {
	damageResults
	damageReplacing
	damageRuling
	damageShieldChoices
}

// damageResults is what the results of one damage ask (120.3).
type damageResults interface {
	damagePlayers
	damageObjects
	damageCharacteristics
	damageCounters
	damageEvents
}

// damageLimit returns the damage as the prevention effect x has modified it, after, with only what the rules let the effect prevent taken off what it was, before (615.1).
type damageLimit = func(g damageShields, x *replacementOf[model.ProposedDamage], before, after model.ProposedDamage) model.ProposedDamage

// damage is the dealing of damage.
type damage struct{}

// dealDamage deals the damage all at once (120.2, 510.2): each damage is an event that would happen, one for each source and recipient,
// and the replacement and prevention effects of all of them are applied before any is dealt (120.4b, 616.1), the choices players make for them in APNAP order,
// after the choices of which damage a shield prevents (615.7); then each is dealt as they have made it ([damage.dealOne]). Damage of 0 or less (120.8), and damage to a player who has left the game (800.4e), is no event,
// and a batch with none, as that of most mana abilities, builds nothing.
func (dm damage) dealDamage(g damageDealing, dealt []model.ProposedDamage) {
	if !slices.ContainsFunc(dealt, func(d model.ProposedDamage) bool { return dm.isDamageEvent(g, d) }) {
		return
	}
	g.BeginSimultaneous()
	defer g.EndSimultaneous()
	events := make([]replacementProcess[model.ProposedDamage], 0, len(dealt))
	unpreventable := dm.cantBePrevented(g)
	for _, d := range dealt {
		if dm.isDamageEvent(g, d) {
			events = append(events, dm.replacingDamage(g, d, unpreventable))
		}
	}
	if !unpreventable {
		g.ChooseShielded(events)
	}
	g.ReplaceAll(events)
	for i := range events {
		dm.dealOne(g, events[i].e)
	}
}

// isDamageEvent reports whether the damage would be an event: dealt ([isDealt], 120.8), and not to a player who has left the game (800.4e).
func (damage) isDamageEvent(g damagePlayers, d model.ProposedDamage) bool {
	p, toPlayer := d.To.Player()
	return isDealt(d) && (!toPlayer || !g.HasLeft(p))
}

// dealOne deals the damage, as the replacement and prevention effects have made it, as part of [damage.dealDamage], and records it as an event; damage they have left at 0,
// as a prevention effect that prevents all of it does, isn't dealt (615.6, 120.8). Following 120.3:
// damage to a player makes them lose that much life (120.3a), or gives them poison counters from a source with infect (120.3b);
// damage to a planeswalker removes that many loyalty counters from it (120.3c), and nothing else: it isn't dealt to its controller;
// damage to another permanent is marked on it (120.3e), or puts -1/-1 counters on it from a source with infect (120.3d).
// Damage from a source with lifelink makes its controller gain that much life at the same time (120.3f).
// Damage from a source with deathtouch destroys the creature it's dealt to at the next state-based action check (702.2b, 704.5h).
// Combat damage a creature with toxic deals a player also gives them poison counters (120.3g), and combat damage a commander deals a player counts toward 21 (903.10a).
func (damage) dealOne(g damageResults, d model.ProposedDamage) {
	if !isDealt(d) {
		return
	}
	player, toPlayer := d.To.Player()
	permanent, _ := d.To.Object()
	g.Record(model.DamageDealt{Source: d.Source, Amount: d.Amount, To: d.To, Combat: d.Combat})
	if toPlayer && d.Combat && g.IsCommander(d.Source) {
		g.AddCommanderDamage(player, g.Card(d.Source), d.Amount) // 903.10a
	}
	keywords := g.Keywords(d.Source) // as the damage is dealt, whatever its results change
	infect := keywords.Has(KeywordInfect)
	if toPlayer && d.Combat {
		g.GiveCounters(g.Controller(d.Source), player, model.CountersOf(CounterKindPoison, g.Toxic(d.Source))) // 702.164c, 120.3g
	}
	if !toPlayer && keywords.Has(KeywordDeathtouch) {
		g.MarkDeathtouched(permanent) // 702.2b
	}
	if gainer := g.Controller(d.Source); keywords.Has(KeywordLifelink) && g.InGame(gainer) {
		g.GainLife(gainer, d.Amount) // 702.15b, 120.3f
	}
	if !toPlayer && g.Types(permanent).Has(CardTypePlaneswalker) {
		g.RemoveCounters(permanent, CounterKindLoyalty, min(d.Amount, g.CountersOn(permanent).Of(CounterKindLoyalty))) // 120.3c, on a creature planeswalker with 120.3d-e
		if !g.IsCreature(permanent) {
			return
		}
	}
	switch {
	case toPlayer && infect:
		g.GiveCounters(g.Controller(d.Source), player, model.CountersOf(CounterKindPoison, d.Amount)) // 120.3b, 702.90b
	case toPlayer:
		g.LoseLife(player, d.Amount) // 120.3a
	case infect:
		g.PutCountersOn(g.Controller(d.Source), permanent, model.CountersOf(CounterKindMinusOneMinusOne, d.Amount)) // 120.3d, 702.90c
	default:
		g.MarkDamage(permanent, d.Amount) // 120.3e
	}
}

// cantBePrevented reports whether a rule in force says damage can't be prevented ([model.DamageCantBePrevented], 615.12): all damage, as no such rule has a scope.
func (damage) cantBePrevented(g damageRuling) bool {
	// The list grows in the heap: a buffer of this method, passed through the interface, would be moved there whole, on a board with no rule in force too.
	return len(g.CantBePreventedRules(g.RulesEffectsInto(nil))) > 0
}

// replacingDamage starts the replacement of the damage by the replacement and prevention effects that may apply to it: the process stops once
// none of the damage is dealt ([isDealt]), and a prevention effect prevents none of damage that can't be prevented ([damage.preventsNothing]).
// Otherwise it prevents no more than what is left of its shield, if it is one ([damage.prevented]).
func (dm damage) replacingDamage(g damageReplacing, d model.ProposedDamage, unpreventable bool) replacementProcess[model.ProposedDamage] {
	r := newReplacementProcess(d, g.Replacements(d))
	r.happens = isDealt
	limit := dm.prevented
	if unpreventable {
		limit = dm.preventsNothing
	}
	r.prevent = g.Preventing(limit)
	return r
}

// prevented returns the damage as the prevention effect x has modified it, after, with no more taken off what it was, before, than what is left of its shield,
// if it is one, which the damage it prevents then reduces (615.7). It is the one place the rules limit what a prevention effect prevents of damage that can be prevented.
// It prevents that of the events as they are replaced, within what the player chose for each.
func (damage) prevented(g damageShields, x *replacementOf[model.ProposedDamage], before, after model.ProposedDamage) model.ProposedDamage {
	left := g.ShieldLeft(x.from)
	if left == 0 {
		return after
	}
	n := min(before.Amount-after.Amount, left)
	g.ReduceShield(x.from, n)
	after.Amount = before.Amount - n
	return after
}

// preventsNothing returns the damage as a prevention effect has modified it, after, with all of it as it was before, as the effect prevents none of damage that can't be prevented,
// having applied to it all the same (615.12, 615.12a). It is the one place the rules limit what a prevention effect prevents of such damage, whatever its Modify does.
func (damage) preventsNothing(_ damageShields, _ *replacementOf[model.ProposedDamage], before, after model.ProposedDamage) model.ProposedDamage {
	after.Amount = before.Amount
	return after
}
