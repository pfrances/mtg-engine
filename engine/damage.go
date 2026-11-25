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
// damage to a permanent is marked on it (120.3e), or puts -1/-1 counters on it from a source with infect (120.3d).
// Damage from a source with lifelink makes its controller gain that much life at the same time (120.3f).
// Damage from a source with deathtouch destroys the creature it's dealt to at the next state-based action check (702.2b, 704.5h).
// Combat damage a creature with toxic deals a player also gives them poison counters (120.3g), and combat damage a commander deals a player counts toward 21 (903.10a).
func (g *Game) dealDamage(dealt []damage) {
	sources := make([]characteristics, len(dealt)) // as they are before any of the damage is dealt
	for i, d := range dealt {
		sources[i] = g.characteristics(d.source)
	}
	g.beginSimultaneous()
	for i, d := range dealt {
		g.dealOne(d, &sources[i])
	}
	g.endSimultaneous()
}

// dealOne deals the damage, whose source has the characteristics, as part of [Game.dealDamage], and records it as an event.
func (g *Game) dealOne(d damage, source *characteristics) {
	toPlayer := d.permanent == 0
	pl := &g.players[d.player]
	if d.amount <= 0 || (toPlayer && pl.lost) {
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
	keywords := source.Abilities.Keywords()
	infect := keywords.Has(KeywordInfect)
	if toPlayer && d.combat {
		g.addPlayerCounters(d.player, CounterKindPoison, source.Abilities.ToxicValue()) // 702.164c, 120.3g
	}
	if !toPlayer && keywords.Has(KeywordDeathtouch) {
		g.objects[d.permanent].deathtouched = true // 702.2b
	}
	if gainer := g.controller(d.source); keywords.Has(KeywordLifelink) && !g.players[gainer].lost {
		g.gainLife(gainer, d.amount) // 702.15b, 120.3f
	}
	switch {
	case toPlayer && infect:
		g.addPlayerCounters(d.player, CounterKindPoison, d.amount) // 120.3b, 702.90b
	case toPlayer:
		g.loseLife(d.player, d.amount) // 120.3a
	case infect:
		g.addCounters(d.permanent, CounterKindMinusOneMinusOne, d.amount) // 120.3d, 702.90c
	default:
		g.permanent(d.permanent).damage += d.amount // 120.3e
	}
}
