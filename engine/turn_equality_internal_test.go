package engine

import (
	"fmt"
	"testing"
)

// TestTurnDoesAsTheGameDid checks that each method of the turn does what the code of the game it replaces does, on each state of the corpus (#277).
// It goes with the old code.
func TestTurnDoesAsTheGameDid(t *testing.T) {
	t.Parallel()

	for _, s := range mustCorpus(t) {
		t.Run(s.name, func(t *testing.T) {
			t.Parallel()

			for _, call := range turnCalls(s.game) {
				if diff := mustCompare(t, s, call.oldCode, call.newCode); diff != "" {
					t.Errorf("%s: the old and the new code differ on %s (-old +new):\n%s", s.name, call.name, diff)
				}
			}
		})
	}
}

// turnCall is one thing the turn does, as the old code and as the new one do it.
type turnCall struct {
	name             string
	oldCode, newCode func(g *Game) any
}

// turnCalls are all the calls compared on a state: what the turn tells of every ID a player has and of the two next to them, what it does for each player, and each step it can begin.
func turnCalls(g *Game) []turnCall {
	calls := []turnCall{
		{
			name: "what the turn tells",
			oldCode: func(g *Game) any {
				p, ok := g.PriorityPlayer()
				read := []any{p, ok}
				for p := PlayerID(-1); p <= g.players.Count(); p++ {
					read = append(read, g.hasPriority(p), g.canActAtSorcerySpeed(p))
				}
				return read
			},
			newCode: func(g *Game) any {
				p, ok := g.turnState.priorityPlayer((*turnPort)(g))
				read := []any{p, ok}
				for p := PlayerID(-1); p <= g.players.Count(); p++ {
					read = append(read, g.turnState.hasPriority((*turnPort)(g), p), g.turnState.canActAtSorcerySpeed((*turnPort)(g), p))
				}
				return read
			},
		},
		{
			name: "a choice waited for",
			oldCode: func(g *Game) any {
				g.waiting = &Choice{}
				defer func() { g.waiting = nil }()
				g.passPriority()
				return g.hasPriority(g.priority)
			},
			newCode: func(g *Game) any {
				g.waiting = &Choice{}
				defer func() { g.waiting = nil }()
				g.turnState.passPriority((*turnPort)(g))
				return g.turnState.hasPriority((*turnPort)(g), g.priority)
			},
		},
		{
			name:    "retaining priority",
			oldCode: func(g *Game) any { g.retainPriority(); return nil },
			newCode: func(g *Game) any { g.turnState.retainPriority((*turnPort)(g)); return nil },
		},
		{
			name:    "a spell or ability having resolved",
			oldCode: func(g *Game) any { g.passes = 0; g.givePriority(g.active); return nil }, // as resolveTop ends
			newCode: func(g *Game) any { g.turnState.afterResolving((*turnPort)(g)); return nil },
		},
		{
			name:    "a pass",
			oldCode: func(g *Game) any { g.passPriority(); return nil },
			newCode: func(g *Game) any { g.turnState.passPriority((*turnPort)(g)); return nil },
		},
		{
			name: "every player passing",
			oldCode: func(g *Game) any {
				for range g.players.InGameCount() {
					g.passPriority()
				}
				return nil
			},
			newCode: func(g *Game) any {
				for range g.players.InGameCount() {
					g.turnState.passPriority((*turnPort)(g))
				}
				return nil
			},
		},
	}
	for p := range g.players.Count() {
		calls = append(calls, turnCall{
			name:    fmt.Sprintf("giving player %d priority", p),
			oldCode: func(g *Game) any { g.givePriority(p); return nil },
			newCode: func(g *Game) any { g.turnState.givePriority((*turnPort)(g), p); return nil },
		})
	}
	if g.combat.awaitsDeclaration() {
		return calls // the game begins no step, nor is it set up, while it waits on a declaration
	}
	calls = append(calls,
		turnCall{
			name:    "a start stating its turn",
			oldCode: func(g *Game) any { g.turn, g.active, g.step = 7, 1, StepUpkeep; return nil }, // as newGameAt does
			newCode: func(g *Game) any { g.turnState.startAt(7, 1, StepUpkeep); return nil },
		},
		turnCall{
			name:    "a start whose turn doesn't begin",
			oldCode: func(g *Game) any { g.turn--; return nil }, // as beginNextTurn does
			newCode: func(g *Game) any { g.turnState.stepBack(); return nil },
		},
	)
	for s := StepUntap; s <= StepCleanup+1; s++ { // one past the cleanup step begins the next turn
		calls = append(calls, turnCall{
			name:    fmt.Sprintf("beginning step %d", s),
			oldCode: func(g *Game) any { g.beginStep(s); return nil },
			newCode: func(g *Game) any { g.turnState.beginStep((*turnPort)(g), s); return nil },
		})
	}
	return calls
}
