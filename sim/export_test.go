package sim

import "mtg-engine/engine"

// ChooseTries is how many times the agent makes the choices of a spell before it gives it up (chooseTries).
const ChooseTries = chooseTries

// CastOnce has the agent of the seed, its turn begun, cast the spell of player 0's action once in the game, and returns what it did:
// what a played turn would repeat in each step it may cast in.
func CastOnce(g *engine.Game, seed uint64, cast engine.Action) Stats {
	var stats Stats
	a := newAgent(seed, &stats)
	a.beginTurn(g) // what the game refuses is noted for the turn
	a.cast(g, 0, cast)
	return stats
}
