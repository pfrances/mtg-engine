package engine

// What the comparisons of a mechanic that changes the game share (#277): calls on clones of a state, a fixture making the objects they are about, and the check that a call meant to act does.
// They go with the old code.

import (
	"slices"
	"strings"
	"testing"
)

// call is a call of a mechanic on a clone of the game.
type call struct {
	name string
	acts bool // it must change the game or ask a choice, or its equality would say nothing
	do   func(c *Game) any
}

// came returns what each call comes to, on a clone of the game of its own: its result, the game and its objects then.
func came(g *Game, calls []call) []any {
	var came []any
	for _, c := range calls {
		clone := g.Clone()
		came = append(came, c.name, c.do(clone), string(clone.fingerprint(nil)), (&side{game: clone}).objects())
	}
	return came
}

// mustSample returns one in thirty-two of the states of the corpus played and the states built that have the names, each of which must be there.
func mustSample(t *testing.T, named ...string) []state {
	t.Helper()

	states := mustCorpus(t)
	built := slices.IndexFunc(states, func(s state) bool { return strings.HasSuffix(s.name, " set up") })
	var sampled []state
	for i, s := range states {
		if i < built && i%32 == 0 || slices.ContainsFunc(named, func(n string) bool { return strings.HasSuffix(s.name, " "+n) }) {
			sampled = append(sampled, s)
		}
	}
	for _, n := range named {
		if !slices.ContainsFunc(sampled, func(s state) bool { return strings.HasSuffix(s.name, " "+n) }) {
			t.Fatalf("no state of the corpus is %q", n)
		}
	}
	return sampled
}

// mustAct fails the test for a call meant to act that leaves the game as it was and asks no choice, on the state as the calls find it.
func mustAct(t *testing.T, s state, calls func(g *Game) []call) {
	t.Helper()

	on := mustClone(t, s)
	g := on.game.Clone()
	for _, c := range calls(g) {
		if !c.acts {
			continue
		}
		clone := g.Clone()
		before, asked := string(clone.fingerprint(nil)), len(on.choices)
		c.do(clone)
		if string(clone.fingerprint(nil)) == before && len(on.choices) == asked {
			t.Errorf("%s: %s leaves the game as it was, so its comparison says nothing", s.name, c.name)
		}
	}
}

// inGamePlayers returns two players still in the game, the second the first again if only one is.
func inGamePlayers(g *Game) (p, q PlayerID) {
	p = g.players.NextInGame(g.turn.Active())
	if g.players.InGame(g.turn.Active()) {
		p = g.turn.Active()
	}
	return p, g.players.NextInGame(p)
}
