package sim

import "mtg-engine/engine"

// ChooseTries is how many times the agent makes the choices of a spell before it gives it up (chooseTries).
const ChooseTries = chooseTries

// PlayOrCastOrActivate has the agent of the seed, its turn begun, look for something for player 0 to do, and returns whether it did
// and whether it drew from its source of randomness to choose it.
func PlayOrCastOrActivate(g *engine.Game, seed uint64) (acted, drew bool) {
	var stats Stats
	a := newAgent(seed, &stats)
	a.beginTurn(g.Turn())
	before := a.src
	acted = a.playOrCastOrActivate(g, 0)
	return acted, a.src != before
}

// CastOnce has the agent of the seed, its turn begun, cast the spell of player 0's action once in the game, and returns what it did:
// what a played turn would repeat in each step it may cast in.
func CastOnce(g *engine.Game, seed uint64, cast engine.Action) Stats {
	var stats Stats
	a := newAgent(seed, &stats)
	a.beginTurn(g.Turn()) // what the game refuses is noted for the turn
	a.cast(g, 0, cast)
	return stats
}

// ActivateOnce is [CastOnce] for the activation of an ability.
func ActivateOnce(g *engine.Game, seed uint64, activation engine.Action) Stats {
	var stats Stats
	a := newAgent(seed, &stats)
	a.beginTurn(g.Turn())
	a.activate(g, 0, activation)
	return stats
}

// DeclareAttackersOnce has the agent of the seed declare attackers for player 0 in the game, and returns what it did.
func DeclareAttackersOnce(g *engine.Game, seed uint64) Stats {
	var stats Stats
	newAgent(seed, &stats).declareAttackers(g, 0)
	return stats
}

// DeclareBlockersOnce is [DeclareAttackersOnce] for blockers.
func DeclareBlockersOnce(g *engine.Game, seed uint64) Stats {
	var stats Stats
	newAgent(seed, &stats).declareBlockers(g, 0)
	return stats
}

// LookAgain has the agent of the seed, its turn begun, look for something for player 0 to do, then again in the same step, and returns what it did in both
// and whether it drew from its source of randomness the second time.
func LookAgain(g *engine.Game, seed uint64) (did Stats, drew bool) {
	a := newAgent(seed, &did)
	a.beginTurn(g.Turn())
	a.playOrCastOrActivate(g, 0)
	before := a.src
	a.playOrCastOrActivate(g, 0)
	return did, a.src != before
}
