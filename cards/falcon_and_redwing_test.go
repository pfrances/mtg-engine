package cards_test

import (
	"testing"

	"mtg-engine/model"
)

// TestFalconAndRedwingCreateThatManyBirds checks "Flying" and "Whenever Falcon and Redwing deal combat damage to a player, create that many 1/1 white Bird creature
// tokens with flying, then put a +1/+1 counter on Falcon and Redwing.".
func TestFalconAndRedwingCreateThatManyBirds(t *testing.T) {
	t.Parallel()

	const falcon = "Falcon and Redwing"
	perms := permanentsNamed(falcon)
	perms[0].Counters = model.Counters{}.With(model.CounterKindPlusOnePlusOne, 1)
	g := mustGameAt(t, mainPhase(nil, perms...))

	mustAttackWith(t, g, []string{falcon}, []model.PlayerID{1})

	if got := countNamed(g, 0, "Bird Token"); got != 2 {
		t.Errorf("Birds = %d, want 2", got)
	}
	bird := mustPermanentNamed(t, g, 0, "Bird Token")
	if bird.Power != 1 || bird.Toughness != 1 || !bird.Keywords.Has(model.KeywordFlying) || !bird.Colors.Has(model.ColorWhite) {
		t.Errorf("Bird = %d/%d %v, want a 1/1 white flier", bird.Power, bird.Toughness, bird.Keywords)
	}
	got := mustPermanentNamed(t, g, 0, falcon)
	if got.Power != 3 || !got.Keywords.Has(model.KeywordFlying) {
		t.Errorf("Falcon = power %d, keywords %v, want 3 and flying", got.Power, got.Keywords)
	}
}
