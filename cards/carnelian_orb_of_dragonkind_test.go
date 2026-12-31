package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestCarnelianOrbOfDragonkindGivesHasteToTheDragonCreatureSpellItsManaIsSpentOn checks "{T}: Add {R}. If that mana is spent on a Dragon creature spell, it gains haste until end
// of turn.": the permanent the spell becomes has it (400.7a) until the turn ends (514.2), and another creature spell gains nothing (106.6a).
func TestCarnelianOrbOfDragonkindGivesHasteToTheDragonCreatureSpellItsManaIsSpentOn(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name  string
		card  string
		lands []engine.Permanent
		haste bool
	}{
		{name: "a_dragon", card: "Thunderbreak Regent", lands: lands("Mountain", 3), haste: true},
		{name: "not_a_dragon", card: "Hill Giant", lands: lands("Mountain", 3), haste: false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			s := mainPhase([]string{tc.card}, append(permanentsNamed("Carnelian Orb of Dragonkind"), tc.lands...)...)
			s.Players[0].Library, s.Players[1].Library = engine.NewLibrary("Mountain"), engine.NewLibrary("Mountain")
			g := mustGameAt(t, s)

			mustCastAndResolve(t, g, tc.card)

			if got := mustPermanentNamed(t, g, 0, tc.card).Keywords.Has(model.KeywordHaste); got != tc.haste {
				t.Errorf("%s has haste = %t, want %t", tc.card, got, tc.haste)
			}
			mustPassTo(t, g, 4, model.StepUpkeep)
			if mustPermanentNamed(t, g, 0, tc.card).Keywords.Has(model.KeywordHaste) {
				t.Errorf("%s has haste on the next turn, want it until end of turn", tc.card)
			}
		})
	}
}

// TestCarnelianOrbOfDragonkindManaIsSpentOnADragonBeforeOtherMana checks that of a pool with more red mana than the Dragon creature spell takes, the Orb's is spent on it.
func TestCarnelianOrbOfDragonkindManaIsSpentOnADragonBeforeOtherMana(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mainPhase([]string{"Thunderbreak Regent"}, append(lands("Mountain", 4), permanentsNamed("Carnelian Orb of Dragonkind")...)...))
	for _, id := range g.Permanents(0) {
		if err := g.TapForMana(0, id, engine.ManaChoice{}); err != nil {
			t.Fatalf("TapForMana(0, %d) returned unexpected error: %v", id, err)
		}
	}

	mustCastAndResolve(t, g, "Thunderbreak Regent")

	if !mustPermanentNamed(t, g, 0, "Thunderbreak Regent").Keywords.Has(model.KeywordHaste) {
		t.Error("Thunderbreak Regent hasn't haste, want the Orb's mana spent on it")
	}
}
