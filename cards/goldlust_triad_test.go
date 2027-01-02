package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/engine/choices"
	"mtg-engine/model"
)

// TestGoldlustTriadCreatesATreasureForEachPlayerItAndItsCopyDamage checks myriad with "Whenever this creature deals combat damage to a player, create a Treasure
// token": Goldlust Triad attacks player 1 of three, its copy attacks player 2, and each makes a Treasure.
func TestGoldlustTriadCreatesATreasureForEachPlayerItAndItsCopyDamage(t *testing.T) {
	t.Parallel()

	s := battlefrontStart("Goldlust Triad")
	s.Battlefield = s.Battlefield[:1]
	g := mustGameChoosingAt(t, copyingForEveryone{}, s)
	mustPassTo(t, g, 3, model.StepBeginningOfCombat)
	passRound(t, g)
	attacks := []model.Attack{{Attacker: g.Permanents(0)[0], Defender: 1}}
	if err := g.DeclareAttackers(0, attacks); err != nil {
		t.Fatalf("DeclareAttackers(0, %+v) returned unexpected error: %v", attacks, err)
	}
	mustPassTo(t, g, 3, model.StepPostcombatMain)

	if got, want := []int{mustPlayer(t, g, 1).Life, mustPlayer(t, g, 2).Life}, []int{16, 16}; !slices.Equal(got, want) {
		t.Errorf("life totals of players 1 and 2 = %v, want %v", got, want)
	}
	if got := countNamed(g, 0, "Treasure Token"); got != 2 {
		t.Errorf("Treasure tokens = %d, want 2", got)
	}
	if got := countNamed(g, 0, "Goldlust Triad"); got != 1 {
		t.Errorf("Goldlust Triads after combat = %d, want 1", got)
	}
}

// copyingForEveryone creates a token of myriad for every opponent offered.
type copyingForEveryone struct{ engine.DefaultChooser }

func (c copyingForEveryone) Choose(v engine.PlayerView, choice choices.Choice) ([]int, bool) {
	if choice.Purpose.Action != model.ActionCreateTokenFor {
		return c.DefaultChooser.Choose(v, choice)
	}
	all := make([]int, len(choice.Options))
	for i := range all {
		all[i] = i
	}
	return all, true
}
