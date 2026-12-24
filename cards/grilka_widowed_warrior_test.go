package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestGrilkaTakesACreatureThatMakesTreasures checks "When Grilka enters, gain control of target creature an opponent controls until end of turn. Untap it.
// Until end of turn, it gains trample, haste, and "Whenever this creature deals combat damage to a player, create that many tapped Treasure tokens."": the
// Treasures are as many as the damage dealt to the player (110.5b, 702.19b).
func TestGrilkaTakesACreatureThatMakesTreasures(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name          string
		blockers      int
		wantTreasures []bool // whether each is tapped
	}{
		{name: "unblocked", wantTreasures: []bool{true, true}},
		{name: "tramples_over_its_blocker", blockers: 1, wantTreasures: []bool{true}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			g := mustGameAt(t, engine.Start{
				Turn: 3, Step: model.StepPrecombatMain,
				Players: []engine.PlayerStart{{Life: 20, Hand: []string{"Grilka, Widowed Warrior"}}, {Life: 20}},
				Battlefield: append(slices.Repeat([]engine.Permanent{{Card: "Mountain"}}, 6),
					engine.Permanent{Card: "Grizzly Bears", Owner: 1, EnteredUnder: 1, Tapped: true}, engine.Permanent{Card: "Llanowar Elves", Owner: 1, EnteredUnder: 1}),
			})
			bears, elves := g.Permanents(1)[0], g.Permanents(1)[1]
			mustCastFromHandAndResolve(t, g)

			mustPassTo(t, g, g.Turn(), model.StepDeclareAttackers)
			if err := g.DeclareAttackers(0, []engine.Attack{{Attacker: bears, Defender: 1}}); err != nil {
				t.Fatalf("DeclareAttackers returned unexpected error: %v", err)
			}
			mustPassTo(t, g, g.Turn(), model.StepDeclareBlockers)
			mustDeclareBlockers(t, g, []engine.Block{{Blocker: elves, Attacker: bears}}[:tc.blockers]...)
			mustPassTo(t, g, g.Turn(), model.StepPostcombatMain)
			mustResolveStack(t, g)

			if got := tappedOf(t, g, "Treasure Token"); !slices.Equal(got, tc.wantTreasures) {
				t.Errorf("your Treasures are tapped %v, want %v", got, tc.wantTreasures)
			}
		})
	}
}
