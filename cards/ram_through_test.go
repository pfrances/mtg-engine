package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestRamThroughDealsExcessDamageToTheController checks "Target creature you control deals damage equal to its power to target creature you don't control. If the
// creature you control has trample, excess damage is dealt to that creature's controller instead" (120.4a): what is lethal allows for the damage already marked (120.6).
func TestRamThroughDealsExcessDamageToTheController(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		yours  string
		marked int
		life   int
	}{
		{name: "with_trample", yours: "Colossal Dreadmaw", life: 16},
		{name: "with_trample_on_a_damaged_creature", yours: "Colossal Dreadmaw", marked: 1, life: 15},
		{name: "without_trample", yours: "Grave Titan", life: 20},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			s := mainPhase([]string{"Ram Through"}, append(with(forests(2), tc.yours), opponents("Grizzly Bears")...)...)
			s.Battlefield[len(s.Battlefield)-1].Damage = tc.marked
			g := mustGameAt(t, s)
			yours, theirs := g.Permanents(0)[0], g.Permanents(1)[0]
			targets := [][]model.Target{{model.TargetObject(yours)}, {model.TargetObject(theirs)}}

			if err := g.CastSpell(0, mustInHand(t, g, "Ram Through"), engine.CastChoices{Targets: targets}); err != nil {
				t.Fatalf("CastSpell(0, Ram Through) returned unexpected error: %v", err)
			}
			mustResolveStack(t, g)

			if got := len(g.Permanents(1)); got != 0 {
				t.Errorf("the opponent's permanents = %d, want none, the Grizzly Bears destroyed", got)
			}
			if got := mustPlayer(t, g, 1).Life; got != tc.life {
				t.Errorf("player 1's life = %d, want %d", got, tc.life)
			}
		})
	}
}

// TestRamThroughTargetsYourCreatureThenOneYouDontControl checks "target creature you control" and "target creature you don't control": neither may be the other's
// (601.2c, 115.1).
func TestRamThroughTargetsYourCreatureThenOneYouDontControl(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		// targets picks the two among your two creatures and the opponent's two.
		first, second int
	}{
		{name: "theirs_first", first: 2, second: 3},
		{name: "yours_second", first: 0, second: 1},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			battlefield := append(with(forests(2), "Colossal Dreadmaw", "Grave Titan"), opponents("Grizzly Bears", "Grizzly Bears")...)
			g := mustGameAt(t, mainPhase([]string{"Ram Through"}, battlefield...))
			creatures := slices.Concat(g.Permanents(0)[:2], g.Permanents(1))
			targets := [][]model.Target{{model.TargetObject(creatures[tc.first])}, {model.TargetObject(creatures[tc.second])}}

			if err := g.CastSpell(0, mustInHand(t, g, "Ram Through"), engine.CastChoices{Targets: targets}); err == nil {
				t.Errorf("CastSpell(0, Ram Through, %+v) returned no error, want one", targets)
			}
		})
	}
}
