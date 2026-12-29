package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestRiteOfAscensionCreatesAnAttackingWarriorForEachOpponentAttacked checks "Battlefront — Whenever you attack, for each opponent you attacked this turn,
// create a tapped and attacking 2/1 red Klingon Warrior creature token with haste.": its controller chooses which player each attacks (508.4).
func TestRiteOfAscensionCreatesAnAttackingWarriorForEachOpponentAttacked(t *testing.T) {
	t.Parallel()

	g := mustGameChoosingAt(t, attacks(1), engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players:     []engine.PlayerStart{{Life: 20}, {Life: 20}, {Life: 20}},
		Battlefield: []engine.Permanent{{Card: "Rite of Ascension"}, {Card: "Grizzly Bears"}, {Card: "Llanowar Elves"}},
	})
	bears, elves := g.Permanents(0)[1], g.Permanents(0)[2]

	mustPassTo(t, g, g.Turn(), model.StepDeclareAttackers)
	if err := g.DeclareAttackers(0, []engine.Attack{{Attacker: bears, Defender: 1}, {Attacker: elves, Defender: 2}}); err != nil {
		t.Fatalf("DeclareAttackers returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)

	if got, want := tappedOf(t, g, "Klingon Warrior Token"), []bool{true, true}; !slices.Equal(got, want) {
		t.Errorf("the Warriors are tapped %v, want %v", got, want)
	}
	mustPassTo(t, g, g.Turn(), model.StepPostcombatMain)
	if got, want := []int{mustPlayer(t, g, 1).Life, mustPlayer(t, g, 2).Life}, []int{14, 19}; !slices.Equal(got, want) {
		t.Errorf("life totals of the opponents = %v, want %v", got, want)
	}
}
