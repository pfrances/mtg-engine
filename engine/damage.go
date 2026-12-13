package engine

import (
	"slices"

	"mtg-engine/engine/internal/choosing"
	"mtg-engine/internal/cardtext"
	"mtg-engine/model"
)

// dealDamage deals the damage all at once (120.2, 510.2), the only way the engine deals damage: each damage is an event that would happen, one for each source and recipient,
// and the replacement and prevention effects of all of them are applied before any is dealt (120.4b, 616.1), the choices players make for them in APNAP order ([replaceAll]),
// after the choices of which damage a shield prevents ([Game.chooseShielded], 615.7); then each is dealt as they have made it ([Game.dealOne]). Damage of 0 or less (120.8), and damage to a player who has left the game (800.4e), is no event,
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
	if !unpreventable {
		g.chooseShielded(events)
	}
	replaceAll(g, events)
	for i := range events {
		g.dealOne(events[i].e)
	}
}

// isDamageEvent reports whether the damage would be an event: dealt ([isDealt], 120.8), and not to a player who has left the game (800.4e).
func (g *Game) isDamageEvent(d model.ProposedDamage) bool {
	p, toPlayer := d.To.Player()
	return isDealt(d) && (!toPlayer || !g.players.HasLeft(p))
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
	if toPlayer && d.Combat && g.objects.isCommander(d.Source) {
		g.players.AddCommanderDamage(player, g.objects.byID[d.Source].card, d.Amount) // 903.10a
	}
	source := g.characteristics(d.Source)
	keywords := source.Keywords
	infect := keywords.Has(KeywordInfect)
	if toPlayer && d.Combat {
		g.giveCounters(g.controller(d.Source), player, model.CountersOf(CounterKindPoison, source.TotalToxic())) // 702.164c, 120.3g
	}
	if !toPlayer && keywords.Has(KeywordDeathtouch) {
		g.objects.byID[permanent].deathtouched = true // 702.2b
	}
	if gainer := g.controller(d.Source); keywords.Has(KeywordLifelink) && g.players.InGame(gainer) {
		g.players.GainLife((*playersPort)(g), gainer, d.Amount) // 702.15b, 120.3f
	}
	if !toPlayer && g.characteristics(permanent).Types.Has(CardTypePlaneswalker) {
		g.removeCounters(permanent, CounterKindLoyalty, min(d.Amount, g.objects.byID[permanent].Counters.Of(CounterKindLoyalty))) // 120.3c, on a creature planeswalker with 120.3d-e
		if !g.isCreature(permanent) {
			return
		}
	}
	switch {
	case toPlayer && infect:
		g.giveCounters(g.controller(d.Source), player, model.CountersOf(CounterKindPoison, d.Amount)) // 120.3b, 702.90b
	case toPlayer:
		g.players.LoseLife((*playersPort)(g), player, d.Amount) // 120.3a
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
// It prevents that of the events as [replaceAll] replaces them, within what the player chose for each ([Game.chooseShielded]).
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

// damagePrevention is [replacementProcess].prevent of damage.
type damagePrevention = func(g *Game, x *replacementOf[model.ProposedDamage], before, after model.ProposedDamage) model.ProposedDamage

// shieldLimit is the most of one damage the shield of the effect prevents, as the player it is around chose (615.7).
type shieldLimit struct {
	from cardtext.EffectID
	most int
}

// shieldedDamage is the damage events of a batch a shield applies to, those of [Game.dealDamage] by index, with the player who chooses which of it the shield prevents.
type shieldedDamage struct {
	k       int // the shield, by index of [Game].effects
	events  []int
	chooser PlayerID
}

// chooseShielded has the player a prevention shield is around, or its permanent's controller, choose which damage the shield prevents (615.7), for each shield that applies
// to damage from two or more sources, dealt at once, and more than what is left of it: the options are the damage, each one its source with its amount, and as many are chosen
// as the shield has left, each option no more times than its amount. The choices are made in APNAP order of the players (101.4), those of one player in the order of the shields.
// Each event then prevents no more with the shield than what was chosen for it ([prevented]).
// Damage that can't be prevented asks nothing (615.12), as the shield prevents none of it ([preventsNothing]), which its caller sees to.
// TODO(#297, 615.7): the choice is made from the amounts the events propose as the batch starts, so that damage a doubling applied before the shield makes bigger is limited to the amount chosen.
func (g *Game) chooseShielded(events []replacementProcess[model.ProposedDamage]) {
	var shielded []shieldedDamage
	for k := range g.effects {
		if s, ok := g.shieldedDamage(k, events); ok {
			shielded = append(shielded, s)
		}
	}
	slices.SortStableFunc(shielded, func(a, b shieldedDamage) int {
		return g.players.APNAPRank(g.turn.Active(), a.chooser) - g.players.APNAPRank(g.turn.Active(), b.chooser)
	})
	limits := make([][]shieldLimit, len(events))
	for _, s := range shielded {
		options := make([]Option, len(s.events))
		for j, i := range s.events {
			options[j] = Option{Kind: OptionKindObject, Object: events[i].e.Source, Number: events[i].e.Amount}
		}
		affected, _ := events[s.events[0]].e.Affected()
		left := g.effects[s.k].shield
		chosen := g.chosen(Choice{Player: s.chooser, Object: affected, Purpose: model.Purpose{Action: model.ActionPreventDamage}, Options: options, Least: left, Most: left, MoreThanOnce: true})
		for j, i := range s.events {
			limits[i] = append(limits[i], shieldLimit{from: g.effects[s.k].ID, most: choosing.TimesChosen(chosen, j)})
		}
	}
	for i := range events {
		if len(limits[i]) > 0 {
			events[i].prevent = limitedBy(limits[i], events[i].prevent)
		}
	}
}

// shieldedDamage returns the events the shield of the effect, by index, applies to, if it is one that prevents damage from two or more of them, more than what is left of it.
func (g *Game) shieldedDamage(k int, events []replacementProcess[model.ProposedDamage]) (shieldedDamage, bool) {
	e := &g.effects[k]
	s := shieldedDamage{k: k}
	total := 0
	if e.shield == 0 {
		return s, false
	}
	for i := range events {
		j := slices.IndexFunc(events[i].rs, func(x replacementOf[model.ProposedDamage]) bool { return x.from == e.ID })
		if j < 0 || !events[i].rs[j].r.Applies(g.view(events[i].rs[j].source, events[i].rs[j].you), events[i].e) {
			continue
		}
		s.events, total = append(s.events, i), total+events[i].e.Amount
		if affected, player := events[i].e.Affected(); affected != 0 {
			s.chooser = g.controller(affected)
		} else {
			s.chooser = player
		}
	}
	return s, len(s.events) >= 2 && total > e.shield
}

// limitedBy returns the prevention of damage by [prevented], limited for each shield of the limits to the most chosen for it.
func limitedBy(limits []shieldLimit, prevent damagePrevention) damagePrevention {
	return func(g *Game, x *replacementOf[model.ProposedDamage], before, after model.ProposedDamage) model.ProposedDamage {
		if i := slices.IndexFunc(limits, func(l shieldLimit) bool { return l.from == x.from }); i >= 0 {
			after.Amount = before.Amount - min(before.Amount-after.Amount, limits[i].most)
		}
		return prevent(g, x, before, after)
	}
}

// reduceShield reduces the shield of the effect, by index, by the damage it has prevented (615.7): once nothing is left of it, it is used up, and ends ([Game.endAt], 615.3).
func (g *Game) reduceShield(k, n int) {
	if g.effects[k].shield -= n; g.effects[k].shield == 0 {
		g.endAt(usedUp(g.effects[k].ID))
	}
}

// preventsNothing returns the damage as a prevention effect has modified it, after, with all of it as it was before, as the effect prevents none of damage that can't be prevented,
// having applied to it all the same (615.12, 615.12a). It is the one place the rules limit what a prevention effect prevents of such damage, whatever its Modify does.
func preventsNothing(_ *Game, _ *replacementOf[model.ProposedDamage], before, after model.ProposedDamage) model.ProposedDamage {
	after.Amount = before.Amount
	return after
}
