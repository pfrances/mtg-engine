package engine

import (
	"slices"

	"mtg-engine/model"
)

// dealDamage deals the damage all at once (120.2, 510.2), the only way the engine deals damage: each damage is an event that would happen, one for each source and recipient,
// and the replacement and prevention effects of all of them are applied before any is dealt (120.4b, 616.1), the choices players make for them in APNAP order ([replaceAll]);
// then each is dealt as they have made it ([Game.dealOne]). Damage of 0 or less (120.8), and damage to a player who has left the game (800.4e), is no event,
// and a batch with none, as that of most mana abilities, builds nothing.
func (g *Game) dealDamage(dealt []model.ProposedDamage) {
	if !slices.ContainsFunc(dealt, g.isDamageEvent) {
		return
	}
	g.beginSimultaneous()
	defer g.endSimultaneous()
	events := make([]replacementProcess[model.ProposedDamage], 0, len(dealt))
	unpreventable := g.cantBePrevented()
	for _, d := range dealt {
		if g.isDamageEvent(d) {
			events = append(events, g.replacingDamage(d, unpreventable))
		}
	}
	replaceAll(g, events)
	for i := range events {
		g.dealOne(events[i].e)
	}
}

// isDamageEvent reports whether the damage would be an event: dealt ([isDealt], 120.8), and not to a player who has left the game (800.4e).
func (g *Game) isDamageEvent(d model.ProposedDamage) bool {
	p, toPlayer := d.To.Player()
	return isDealt(d) && (!toPlayer || !g.players[p].left)
}

// dealOne deals the damage, as the replacement and prevention effects have made it, as part of [Game.dealDamage], and records it as an event; damage they have left at 0,
// as a prevention effect that prevents all of it does, isn't dealt (615.6, 120.8). Following 120.3:
// damage to a player makes them lose that much life (120.3a), or gives them poison counters from a source with infect (120.3b);
// damage to a planeswalker removes that many loyalty counters from it (120.3c), and nothing else: it isn't dealt to its controller;
// damage to another permanent is marked on it (120.3e), or puts -1/-1 counters on it from a source with infect (120.3d).
// Damage from a source with lifelink makes its controller gain that much life at the same time (120.3f).
// Damage from a source with deathtouch destroys the creature it's dealt to at the next state-based action check (702.2b, 704.5h).
// Combat damage a creature with toxic deals a player also gives them poison counters (120.3g), and combat damage a commander deals a player counts toward 21 (903.10a).
func (g *Game) dealOne(d model.ProposedDamage) {
	if !isDealt(d) {
		return
	}
	player, toPlayer := d.To.Player()
	permanent, _ := d.To.Object()
	g.record(model.DamageDealt{Source: d.Source, Amount: d.Amount, To: d.To, Combat: d.Combat})
	pl := &g.players[player]
	if toPlayer && d.Combat && g.objects.isCommander(d.Source) {
		pl.addCommanderDamage(g.objects.byID[d.Source].card, d.Amount) // 903.10a
	}
	source := g.characteristics(d.Source)
	keywords := source.keywords
	infect := keywords.Has(KeywordInfect)
	if toPlayer && d.Combat {
		g.giveCounters(g.controller(d.Source), player, model.CountersOf(CounterKindPoison, source.totalToxic())) // 702.164c, 120.3g
	}
	if !toPlayer && keywords.Has(KeywordDeathtouch) {
		g.objects.byID[permanent].deathtouched = true // 702.2b
	}
	if gainer := g.controller(d.Source); keywords.Has(KeywordLifelink) && g.inGame(gainer) {
		g.gainLife(gainer, d.Amount) // 702.15b, 120.3f
	}
	if !toPlayer && g.characteristics(permanent).types.Has(CardTypePlaneswalker) {
		g.removeCounters(permanent, CounterKindLoyalty, min(d.Amount, g.objects.byID[permanent].counters.Of(CounterKindLoyalty))) // 120.3c, on a creature planeswalker with 120.3d-e
		if !g.isCreature(permanent) {
			return
		}
	}
	switch {
	case toPlayer && infect:
		g.giveCounters(g.controller(d.Source), player, model.CountersOf(CounterKindPoison, d.Amount)) // 120.3b, 702.90b
	case toPlayer:
		g.loseLife(player, d.Amount) // 120.3a
	case infect:
		g.putCountersOn(g.controller(d.Source), permanent, model.CountersOf(CounterKindMinusOneMinusOne, d.Amount)) // 120.3d, 702.90c
	default:
		g.objects.permanent(permanent).damage += d.Amount // 120.3e
	}
}

// cantBePrevented reports whether a rule in force says damage can't be prevented ([model.DamageCantBePrevented], 615.12): all damage, as no such rule has a scope.
func (g *Game) cantBePrevented() bool {
	var buf [32]rulesEffect
	return len(rulesOf[model.DamageCantBePrevented](g, g.rulesEffectsInto(buf[:0]))) > 0
}

// replacingDamage starts the replacement of the damage by the replacement and prevention effects that may apply to it ([replacementsOf]): the process stops once
// none of the damage is dealt ([isDealt]), and a prevention effect prevents none of damage that can't be prevented ([preventsNothing]).
// Otherwise it prevents no more than what is left of its shield, if it is one ([prevented]).
func (g *Game) replacingDamage(d model.ProposedDamage, unpreventable bool) replacementProcess[model.ProposedDamage] {
	r := newReplacementProcess(d, replacementsOf(g, d))
	r.happens = isDealt
	r.prevent = prevented
	if unpreventable {
		r.prevent = preventsNothing
	}
	return r
}

// isDealt reports whether the damage is dealt, as the effects applied so far have made it: damage of 0 or less isn't (120.8), as damage all of which is prevented isn't (615.6).
func isDealt(d model.ProposedDamage) bool { return d.Amount > 0 }

// prevented returns the damage as the prevention effect x has modified it, after, with no more taken off what it was, before, than what is left of its shield,
// if it is one, which the damage it prevents then reduces (615.7). It is the one place the rules limit what a prevention effect prevents of damage that can be prevented.
// TODO(#251): 615.7, with damage from two or more sources dealt to the shielded player or permanent at once, its controller would choose which damage the shield prevents.
// It prevents that of the events as [replaceAll] replaces them: those that apply it with no choice first, in the order of the events, then those whose player is asked
// to order it with other effects, as they choose it.
func prevented(g *Game, x *replacementOf[model.ProposedDamage], before, after model.ProposedDamage) model.ProposedDamage {
	k, ok := g.effectIndex(x.from)
	if !ok || g.effects[k].shield == 0 {
		return after
	}
	n := min(before.Amount-after.Amount, g.effects[k].shield)
	g.reduceShield(k, n)
	after.Amount = before.Amount - n
	return after
}

// reduceShield reduces the shield of the effect, by index, by the damage it has prevented (615.7): once nothing is left of it, it is used up, and ends ([Game.endAt], 615.3).
func (g *Game) reduceShield(k, n int) {
	if g.effects[k].shield -= n; g.effects[k].shield == 0 {
		g.endAt(usedUp(g.effects[k].id))
	}
}

// preventsNothing returns the damage as a prevention effect has modified it, after, with all of it as it was before, as the effect prevents none of damage that can't be prevented,
// having applied to it all the same (615.12, 615.12a). It is the one place the rules limit what a prevention effect prevents of such damage, whatever its Modify does.
func preventsNothing(_ *Game, _ *replacementOf[model.ProposedDamage], before, after model.ProposedDamage) model.ProposedDamage {
	after.Amount = before.Amount
	return after
}
