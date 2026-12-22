package engine_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestRule704_8_WhatLeavesWithPlayersWhoLoseAtOnceIsKnownAsBeforeAnyOfThemLeft checks 704.8, 800.4a: players 1 and 2 lose at once, so player 2's Hill Giant is last known
// as the 2/2 player 1's Kudo, King Among Bears made it, although player 1 comes first.
func TestRule704_8_WhatLeavesWithPlayersWhoLoseAtOnceIsKnownAsBeforeAnyOfThemLeft(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	engine.PutOntoBattlefield(g, 1, "Kudo, King Among Bears")
	giant := engine.PutOntoBattlefield(g, 2, "Hill Giant")
	engine.SetLife(g, 1, 0)
	engine.SetLife(g, 2, 0)
	engine.PerformStateBasedActions(g)

	wantPT(t, g, giant, 2, 2)
}

// TestRule800_4a_WhatPlayersWhoLoseAtOnceOwnLeavesWithThemBeforeAnyIsExiled checks 704.3, 800.4a, 704.8: players 1 and 2 lose at once, and player 1 controls player 2's
// Grizzly Bears, through their own Control Magic or because the Bears entered under their control. The Bears leave the game with their owner, rather than be exiled first as
// what player 1 still controls, and are last known as player 1's.
func TestRule800_4a_WhatPlayersWhoLoseAtOnceOwnLeavesWithThemBeforeAnyIsExiled(t *testing.T) {
	t.Parallel()

	for name, taken := range map[string]func(t *testing.T, g *engine.Game) engine.ObjectID{
		"control_magic": func(t *testing.T, g *engine.Game) engine.ObjectID {
			t.Helper()

			bears := engine.PutOntoBattlefield(g, 2, "Grizzly Bears")
			mustAttach(t, g, engine.PutOntoBattlefield(g, 1, "Control Magic"), bears)
			return bears
		},
		"entered_under_their_control": func(t *testing.T, g *engine.Game) engine.ObjectID {
			t.Helper()

			return engine.PutOntoBattlefieldOwnedBy(g, 2, 1, "Grizzly Bears")
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			g := mustNewGameInMainPhase(t)
			engine.PutCardOntoBattlefield(g, 0, testCreature("Exile Watcher", model.WheneverThat(
				model.LeavesTheBattlefield(model.A(model.ObjectFilter{Another: true})),
				model.DoThat(func(ctx model.Ctx, left model.List[model.LeftZone]) {
					if l, ok := left.First(); ok && l.To == model.ZoneExile {
						ctx.GainLife(1, ctx.You())
					}
				}))))
			bears := taken(t, g)
			engine.SetLife(g, 1, 0)
			engine.SetLife(g, 2, 0)
			before := g.Life(0)
			g.PassPriority()
			mustResolveStack(t, g)

			if got := g.Life(0); got != before {
				t.Errorf("Life(0) = %d, want %d: the Bears left the game with player 2, and weren't exiled", got, before)
			}
			if got, _ := g.Controller(bears); got != 1 {
				t.Errorf("Controller(the Bears that left the game) = %d, want 1", got)
			}
		})
	}
}
