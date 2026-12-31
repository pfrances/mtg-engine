package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/model"
)

const torch = "Human Torch"

// TestHumanTorchFlamesOnAtCombatAfterANoncreatureSpell checks "At the beginning of combat on your turn, if you've cast a noncreature spell this turn, Human Torch
// gains flying, double strike, and haste until end of turn.".
func TestHumanTorchFlamesOnAtCombatAfterANoncreatureSpell(t *testing.T) {
	t.Parallel()

	for _, opt := range []bool{true, false} {
		g := mustPassToCombatAfterOpt(t, nil, opt, permanentsNamed(torch)...)

		keywords := mustPermanentNamed(t, g, 0, torch).Keywords
		for _, k := range []model.Keyword{model.KeywordFlying, model.KeywordDoubleStrike, model.KeywordHaste} {
			if keywords.Has(k) != opt {
				t.Errorf("with Opt cast %t, Human Torch has %v %t", opt, k, keywords.Has(k))
			}
		}

		mustPassTo(t, g, 4, model.StepUpkeep)
		if mustPermanentNamed(t, g, 0, torch).Keywords.Has(model.KeywordFlying) {
			t.Error("Human Torch still flies on the next turn")
		}
	}
}

// TestHumanTorchPaidForBurnsTheOtherOpponents checks "Whenever Human Torch attacks, you may pay {R}{G}{W}{U}. If you do, until end of turn, whenever he deals
// combat damage to an opponent, he deals that much damage to each other opponent.".
func TestHumanTorchPaidForBurnsTheOtherOpponents(t *testing.T) {
	t.Parallel()

	for _, c := range []struct {
		lands []string
		want  []int
	}{
		{[]string{"Mountain", "Forest", "Plains", "Island"}, []int{20, 16, 16}},
		{[]string{"Mountain", "Forest", "Plains"}, []int{20, 16, 20}},
	} {
		permanents := permanentsNamed(append([]string{torch}, c.lands...)...)
		permanents[0].Counters = model.CountersOf(model.CounterKindPlusOnePlusOne, 1) // 4 damage, so "that much" is read
		g := mustGameAt(t, threePlayers(permanents...))

		mustAttackWith(t, g, []string{torch}, []model.PlayerID{1})
		mustPassTo(t, g, 3, model.StepPostcombatMain)

		if got := lifeOfEach(g); !slices.Equal(got, c.want) {
			t.Errorf("life with %q = %v, want %v", c.lands, got, c.want)
		}
	}
}

// TestHumanTorchPaidForBurnsEachTimeHeDealsDamageThisTurn checks "until end of turn, whenever he deals combat damage": with double strike, twice.
func TestHumanTorchPaidForBurnsEachTimeHeDealsDamageThisTurn(t *testing.T) {
	t.Parallel()

	s := threePlayers(permanentsNamed(torch, "Island", "Mountain", "Forest", "Plains", "Island")...)
	s.Players[0].Hand = []string{"Opt"}
	g := mustGameAt(t, s)
	mustCastFromHandAndResolve(t, g)
	mustPassTo(t, g, 3, model.StepBeginningOfCombat)
	mustResolveStack(t, g)

	mustAttackWith(t, g, []string{torch}, []model.PlayerID{1})

	if got, want := lifeOfEach(g), []int{20, 14, 14}; !slices.Equal(got, want) {
		t.Errorf("life = %v, want %v", got, want)
	}
}
