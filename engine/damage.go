package engine

import "mtg-engine/model"

// damage is an amount of damage a source deals to a player or a permanent (120.1).
type damage struct {
	source    ObjectID // the object dealing it (120.1)
	amount    int
	player    PlayerID // the player dealt it, if it isn't dealt to a permanent
	permanent ObjectID // the permanent dealt it; 0 for damage dealt to the player: no object has ID 0
	combat    bool     // it is combat damage (510.2)
}

// dealDamage deals the damage all at once (120.2, 510.2), the only way the engine deals damage. Following 120.3:
// damage to a player makes them lose that much life (120.3a), or gives them poison counters from a source with infect (120.3b);
// damage to a planeswalker removes that many loyalty counters from it (120.3c), and nothing else: it isn't dealt to its controller;
// damage to another permanent is marked on it (120.3e), or puts -1/-1 counters on it from a source with infect (120.3d).
// Damage from a source with lifelink makes its controller gain that much life at the same time (120.3f).
// Damage from a source with deathtouch destroys the creature it's dealt to at the next state-based action check (702.2b, 704.5h).
// Combat damage a creature with toxic deals a player also gives them poison counters (120.3g), and combat damage a commander deals a player counts toward 21 (903.10a).
func (g *Game) dealDamage(dealt []damage) {
	g.beginSimultaneous()
	for _, d := range dealt {
		g.dealOne(d)
	}
	g.endSimultaneous()
}

// dealOne deals the damage as part of [Game.dealDamage], and records it as an event.
func (g *Game) dealOne(d damage) {
	toPlayer := d.permanent == 0
	pl := &g.players[d.player]
	if d.amount <= 0 || (toPlayer && pl.left) {
		return // 120.8, 800.4e
	}
	to := model.RecipientObject(d.permanent)
	if toPlayer {
		to = model.RecipientPlayer(d.player)
	}
	g.record(model.DamageDealt{Source: d.source, Amount: d.amount, To: to, Combat: d.combat})
	if toPlayer && d.combat && g.isCommander(d.source) {
		pl.addCommanderDamage(g.objects[d.source].card, d.amount) // 903.10a
	}
	source := g.characteristics(d.source)
	keywords := source.keywords
	infect := keywords.Has(KeywordInfect)
	if toPlayer && d.combat {
		g.giveCounters(g.controller(d.source), d.player, model.CountersOf(CounterKindPoison, source.totalToxic())) // 702.164c, 120.3g
	}
	if !toPlayer && keywords.Has(KeywordDeathtouch) {
		g.objects[d.permanent].deathtouched = true // 702.2b
	}
	if gainer := g.controller(d.source); keywords.Has(KeywordLifelink) && g.inGame(gainer) {
		g.gainLife(gainer, d.amount) // 702.15b, 120.3f
	}
	if !toPlayer && g.characteristics(d.permanent).types.Has(CardTypePlaneswalker) {
		g.removeCounters(d.permanent, CounterKindLoyalty, min(d.amount, g.objects[d.permanent].counters.Of(CounterKindLoyalty))) // 120.3c, on a creature planeswalker with 120.3d-e
		if !g.isCreature(d.permanent) {
			return
		}
	}
	switch {
	case toPlayer && infect:
		g.giveCounters(g.controller(d.source), d.player, model.CountersOf(CounterKindPoison, d.amount)) // 120.3b, 702.90b
	case toPlayer:
		g.loseLife(d.player, d.amount) // 120.3a
	case infect:
		g.putCountersOn(g.controller(d.source), d.permanent, model.CountersOf(CounterKindMinusOneMinusOne, d.amount)) // 120.3d, 702.90c
	default:
		g.permanent(d.permanent).damage += d.amount // 120.3e
	}
}
