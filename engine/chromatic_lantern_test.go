package engine_test

// Chromatic Lantern: "Lands you control have '{T}: Add one mana of any color.'" A static ability that adds an ability, in layer 6 (613.1f, 113.6).

import (
	"errors"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestRule613_1f_ChromaticLanternGivesLandsAManaAbility checks 613.1f, 605.1a: a Forest under Chromatic Lantern taps for one mana of any color through the ability the Lantern gives it,
// and keeps its own "{T}: Add {G}", which is its first ability.
func TestRule613_1f_ChromaticLanternGivesLandsAManaAbility(t *testing.T) {
	t.Parallel()

	for name, tc := range map[string]struct {
		choice engine.ManaChoice
		want   engine.Color
	}{
		"granted_ability_adds_any_color": {choice: engine.ManaChoice{Ability: 1, Color: engine.ColorBlack}, want: engine.ColorBlack},
		"own_ability_stays":              {choice: engine.ManaChoice{Ability: 0}, want: engine.ColorGreen},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			g := mustNewGameInMainPhase(t)
			engine.PutOntoBattlefield(g, 0, "Chromatic Lantern")
			forest := engine.PutOntoBattlefield(g, 0, "Forest")

			if err := g.TapForMana(0, forest, tc.choice); err != nil {
				t.Fatalf("TapForMana(0, Forest, %+v) returned unexpected error: %v", tc.choice, err)
			}
			if got := g.ManaInPool(0, tc.want); got != 1 {
				t.Errorf("ManaInPool(0, %v) = %d, want 1", tc.want, got)
			}
		})
	}
}

// TestRule118_3_ChromaticLanternMakesEachLandAnyColorSourceForPayment checks 118.3, 613.1f: Vampire Nighthawk ({1}{B}{B}) is payable with Chromatic Lantern and two Forests,
// as the Lantern gives each Forest an ability to add {B}, and isn't without it, as the Forests add {G} only.
func TestRule118_3_ChromaticLanternMakesEachLandAnyColorSourceForPayment(t *testing.T) {
	t.Parallel()

	for name, tc := range map[string]struct {
		lantern bool
		payable bool
	}{
		"with_the_lantern":    {lantern: true, payable: true},
		"without_the_lantern": {payable: false},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			g := mustNewGameInMainPhase(t)
			engine.PutInHand(g, 0, "Vampire Nighthawk")
			engine.PutOntoBattlefield(g, 0, "Forest")
			engine.PutOntoBattlefield(g, 0, "Forest")
			engine.PutOntoBattlefield(g, 0, map[bool]string{true: "Chromatic Lantern", false: "Forest"}[tc.lantern])

			wantOffers(t, g, "Vampire Nighthawk", castOffer{Way: engine.CastWay{From: model.ZoneHand}, Cost: manaCost(1, engine.ColorBlack, engine.ColorBlack), Payable: tc.payable})
		})
	}
}

// TestRule611_3_ChromaticLanternsGrantEndsWhenItLeavesTheBattlefield checks 613.1f, 611.3: once the Lantern is gone, the Forest has its own ability only.
func TestRule611_3_ChromaticLanternsGrantEndsWhenItLeavesTheBattlefield(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	lantern := engine.PutOntoBattlefield(g, 0, "Chromatic Lantern")
	forest := engine.PutOntoBattlefield(g, 0, "Forest")
	engine.ExilePermanent(g, lantern)

	err := g.TapForMana(0, forest, engine.ManaChoice{Ability: 1, Color: engine.ColorBlack})
	if !errors.Is(err, engine.ErrNoManaAbility) {
		t.Errorf("TapForMana(0, Forest, {Ability: 1}) error = %v, want %v", err, engine.ErrNoManaAbility)
	}
}

// TestRule613_7_ChromaticLanternsGrantFollowsTheTimestampOfDressDown checks 613.1f, 613.7: Dryad Arbor, a land creature, loses all its abilities to Dress Down,
// the granted one too if the Lantern is the older, and keeps the one the Lantern gives it if the Lantern is the newer.
func TestRule613_7_ChromaticLanternsGrantFollowsTheTimestampOfDressDown(t *testing.T) {
	t.Parallel()

	for name, tc := range map[string]struct {
		order       []string
		wantGranted bool
	}{
		"lantern_first":    {order: []string{"Chromatic Lantern", "Dress Down"}},
		"dress_down_first": {order: []string{"Dress Down", "Chromatic Lantern"}, wantGranted: true},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			g := mustNewGameInMainPhase(t)
			arbor := engine.PutOntoBattlefield(g, 0, "Dryad Arbor")
			for _, card := range tc.order {
				engine.PutOntoBattlefield(g, 0, card)
			}

			if err := g.TapForMana(0, arbor, engine.ManaChoice{Ability: 1}); !errors.Is(err, engine.ErrNoManaAbility) {
				t.Errorf("TapForMana(0, Dryad Arbor, {Ability: 1}) error = %v, want %v", err, engine.ErrNoManaAbility)
			}

			err := g.TapForMana(0, arbor, engine.ManaChoice{Ability: 0, Color: engine.ColorBlack})
			if got := err == nil; got != tc.wantGranted {
				t.Fatalf("TapForMana(0, Dryad Arbor, {Ability: 0}) error = %v, want an ability: %v", err, tc.wantGranted)
			}
			if tc.wantGranted && g.ManaInPool(0, engine.ColorBlack) != 1 {
				t.Errorf("ManaInPool(0, %v) = %d, want 1 from the ability the Lantern gives", engine.ColorBlack, g.ManaInPool(0, engine.ColorBlack))
			}
		})
	}
}
