package engine

import (
	"fmt"
	"testing"

	"mtg-engine/model"
)

// TestCountersDoAsTheGameDid checks that each method of counters does what the code of the game it replaces does, on each state of the corpus (#277).
// It goes with the old code.
func TestCountersDoAsTheGameDid(t *testing.T) {
	t.Parallel()

	for _, s := range mustCorpus(t) {
		t.Run(s.name, func(t *testing.T) {
			t.Parallel()

			for _, call := range counterCalls() {
				if diff := mustCompare(t, s, call.oldCode, call.newCode); diff != "" {
					t.Errorf("%s: the old and the new code differ on %s (-old +new):\n%s", s.name, call.name, diff)
				}
			}
		})
	}
}

// counterKinds are the kinds compared: those a rule in force or a replacement effect of the corpus reads, keyword counters, and loyalty.
func counterKinds() []CounterKind {
	return []CounterKind{CounterKindPlusOnePlusOne, CounterKindMinusOneMinusOne, CounterKindPoison, CounterKindLoyalty, CounterKindFlying}
}

// counterCall is one thing counters do, as the old code and as the new one do it.
type counterCall struct {
	name             string
	oldCode, newCode func(g *Game) any
}

// counterCalls are the calls compared on a state, on every permanent and every player in the game.
func counterCalls() []counterCall {
	return []counterCall{
		{
			name: "what can be put",
			oldCode: func(g *Game) any {
				var read []model.Counters
				for _, p := range proposedOnAll(g) {
					read = append(read, g.puttable(p))
				}
				return counterStrings(read)
			},
			newCode: func(g *Game) any {
				var read []model.Counters
				for _, p := range proposedOnAll(g) {
					read = append(read, g.counters.puttable((*countersPort)(g), p))
				}
				return counterStrings(read)
			},
		},
		{
			name: "putting counters one at a time",
			oldCode: func(g *Game) any {
				for _, p := range proposedOnAll(g) {
					if p.Object != 0 {
						g.putCountersOn(p.Putter, p.Object, p.Counters)
					} else {
						g.giveCounters(p.Putter, p.Player, p.Counters)
					}
				}
				return nil
			},
			newCode: func(g *Game) any {
				for _, p := range proposedOnAll(g) {
					if p.Object != 0 {
						g.counters.putCountersOn((*countersPort)(g), p.Putter, p.Object, p.Counters)
					} else {
						g.counters.giveCounters((*countersPort)(g), p.Putter, p.Player, p.Counters)
					}
				}
				return nil
			},
		},
		{
			name:    "putting counters all at once",
			oldCode: func(g *Game) any { g.putCountersAll(proposedOnAll(g)); return nil },
			newCode: func(g *Game) any { g.counters.putCountersAll((*countersPort)(g), proposedOnAll(g)); return nil },
		},
		{
			name: "adding and removing counters",
			oldCode: func(g *Game) any {
				var read []string
				for _, id := range g.objects.battlefield {
					for _, kind := range counterKinds() {
						for n := -1; n <= 1; n++ {
							g.addCounters(id, kind, n)
						}
						g.addCounters(id, kind, 1)
						read = append(read, stampsOf(g, id))
						for g.Counters(id, kind) > 1 {
							g.removeCounters(id, kind, 1)
							read = append(read, stampsOf(g, id))
						}
						g.removeCounters(id, kind, g.Counters(id, kind))
						read = append(read, stampsOf(g, id))
					}
				}
				return read
			},
			newCode: func(g *Game) any {
				var read []string
				c, port := g.counters, (*countersPort)(g)
				for _, id := range g.objects.battlefield {
					for _, kind := range counterKinds() {
						for n := -1; n <= 1; n++ {
							c.addCounters(port, id, kind, n)
						}
						c.addCounters(port, id, kind, 1)
						read = append(read, stampsOf(g, id))
						for g.Counters(id, kind) > 1 {
							c.removeCounters(port, id, kind, 1)
							read = append(read, stampsOf(g, id))
						}
						c.removeCounters(port, id, kind, g.Counters(id, kind))
						read = append(read, stampsOf(g, id))
					}
				}
				return read
			},
		},
		{
			name: "each player proliferating",
			oldCode: func(g *Game) any {
				for p := range g.players.Count() {
					if g.players.InGame(p) {
						g.proliferate(p, 0)
						g.proliferateOnce(p, 0)
					}
				}
				return nil
			},
			newCode: func(g *Game) any {
				for p := range g.players.Count() {
					if g.players.InGame(p) {
						g.counters.proliferate((*countersPort)(g), p, 0)
						g.counters.proliferateOnce((*countersPort)(g), p, 0)
					}
				}
				return nil
			},
		},
	}
}

// proposedOnAll returns counters each player in the game would put on every permanent and every player in the game, of several kinds and of none.
func proposedOnAll(g *Game) []model.ProposedCounters {
	var counters model.Counters
	for _, kind := range counterKinds() {
		counters = counters.With(kind, 2)
	}
	var proposed []model.ProposedCounters
	for putter := range g.players.Count() {
		if !g.players.InGame(putter) {
			continue
		}
		for _, id := range g.objects.battlefield {
			proposed = append(proposed, model.ProposedCounters{Putter: putter, Object: id, Counters: counters})
		}
		for p := range g.players.Count() {
			if g.players.InGame(p) {
				proposed = append(proposed, model.ProposedCounters{Putter: putter, Player: p, Counters: model.CountersOf(CounterKindPoison, 1)})
			}
		}
		proposed = append(proposed, model.ProposedCounters{Putter: putter, Player: putter}) // no counter is no event
	}
	return proposed
}

// counterStrings returns the counters as text, which [cmp.Diff] reads.
func counterStrings(counters []model.Counters) []string {
	var s []string
	for _, c := range counters {
		s = append(s, fmt.Sprintf("%v", c))
	}
	return s
}

// stampsOf returns the counters on the object and the timestamps of its keyword counters.
func stampsOf(g *Game, id ObjectID) string {
	return fmt.Sprintf("%d: %v %v", id, g.objects.byID[id].counters, g.objects.byID[id].keywordStamps)
}
