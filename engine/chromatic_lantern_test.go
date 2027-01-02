package engine_test

// Chromatic Lantern: "Lands you control have '{T}: Add one mana of any color.'" A static ability that adds an ability, in layer 6 (613.1f, 113.6).

import (
	"errors"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/engine/spellcast"
	"mtg-engine/model"
)

// TestRule613_1f_ChromaticLanternGivesLandsAManaAbility checks 613.1f, 605.1a: a Forest under Chromatic Lantern taps for one mana of any color through the ability the Lantern gives it,
// and keeps its own "{T}: Add {G}", which is its first ability.
func TestRule613_1f_ChromaticLanternGivesLandsAManaAbility(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		choice engine.ManaChoice
		want   model.Color
	}{
		{name: "granted_ability_adds_any_color", choice: engine.ManaChoice{Ability: 1, Color: model.ColorBlack}, want: model.ColorBlack},
		{name: "own_ability_stays", choice: engine.ManaChoice{Ability: 0}, want: model.ColorGreen},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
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

	tests := []struct {
		name    string
		third   string
		payable bool
	}{
		{name: "with_the_lantern", third: "Chromatic Lantern", payable: true},
		{name: "without_the_lantern", third: "Forest"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			g := mustNewGameInMainPhase(t)
			engine.PutInHand(g, 0, "Vampire Nighthawk")
			engine.PutOntoBattlefield(g, 0, "Forest")
			engine.PutOntoBattlefield(g, 0, "Forest")
			engine.PutOntoBattlefield(g, 0, tc.third)

			wantOffers(t, g, "Vampire Nighthawk", castOffer{Way: spellcast.Way{From: model.ZoneHand}, Cost: manaCost(1, model.ColorBlack, model.ColorBlack), Payable: tc.payable})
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

	err := g.TapForMana(0, forest, engine.ManaChoice{Ability: 1, Color: model.ColorBlack})
	if !errors.Is(err, engine.ErrNoManaAbility) {
		t.Errorf("TapForMana(0, Forest, {Ability: 1}) error = %v, want %v", err, engine.ErrNoManaAbility)
	}
}

// TestRule613_7_ChromaticLanternsGrantIsLostWhenDressDownIsNewer checks 613.1f, 613.7: Dryad Arbor, a land creature, loses all its abilities to Dress Down,
// the one the Lantern gives it too if the Lantern is the older.
func TestRule613_7_ChromaticLanternsGrantIsLostWhenDressDownIsNewer(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	arbor := engine.PutOntoBattlefield(g, 0, "Dryad Arbor")
	engine.PutOntoBattlefield(g, 0, "Chromatic Lantern")
	engine.PutOntoBattlefield(g, 0, "Dress Down")

	for _, ability := range []int{0, 1} {
		if err := g.TapForMana(0, arbor, engine.ManaChoice{Ability: ability}); !errors.Is(err, engine.ErrNoManaAbility) {
			t.Errorf("TapForMana(0, Dryad Arbor, {Ability: %d}) error = %v, want %v", ability, err, engine.ErrNoManaAbility)
		}
	}
}

// TestRule613_7_ChromaticLanternsGrantIsKeptWhenItIsNewerThanDressDown checks 613.1f, 613.7: Dryad Arbor loses all its abilities to Dress Down,
// and keeps the one the Lantern gives it, as the Lantern is the newer; it is then its first and only ability.
func TestRule613_7_ChromaticLanternsGrantIsKeptWhenItIsNewerThanDressDown(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	arbor := engine.PutOntoBattlefield(g, 0, "Dryad Arbor")
	engine.PutOntoBattlefield(g, 0, "Dress Down")
	engine.PutOntoBattlefield(g, 0, "Chromatic Lantern")

	if err := g.TapForMana(0, arbor, engine.ManaChoice{Ability: 1}); !errors.Is(err, engine.ErrNoManaAbility) {
		t.Errorf("TapForMana(0, Dryad Arbor, {Ability: 1}) error = %v, want %v", err, engine.ErrNoManaAbility)
	}
	if err := g.TapForMana(0, arbor, engine.ManaChoice{Ability: 0, Color: model.ColorBlack}); err != nil {
		t.Fatalf("TapForMana(0, Dryad Arbor, {Ability: 0}) returned unexpected error: %v", err)
	}
	if got := g.ManaInPool(0, model.ColorBlack); got != 1 {
		t.Errorf("ManaInPool(0, %v) = %d, want 1 from the ability the Lantern gives", model.ColorBlack, got)
	}
}

// TestRule613_1f_ChromaticLanternGivesNothingToALandAnOpponentControls checks 613.1f: a Forest an opponent controls gets no ability from the Lantern, only its own.
func TestRule613_1f_ChromaticLanternGivesNothingToALandAnOpponentControls(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	engine.PutOntoBattlefield(g, 0, "Chromatic Lantern")
	forest := engine.PutOntoBattlefield(g, 1, "Forest")
	mustPass(t, g, 0) // the opponent receives priority, so it may tap for mana

	err := g.TapForMana(1, forest, engine.ManaChoice{Ability: 1, Color: model.ColorBlack})
	if !errors.Is(err, engine.ErrNoManaAbility) {
		t.Errorf("TapForMana(1, Forest, {Ability: 1}) error = %v, want %v", err, engine.ErrNoManaAbility)
	}
}

// TestRule613_1f_ChromaticLanternGivesNothingToANonlandPermanentItsControllerControls checks 613.1f: Sol Ring, an artifact, gets no ability from the Lantern, only its own.
func TestRule613_1f_ChromaticLanternGivesNothingToANonlandPermanentItsControllerControls(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	engine.PutOntoBattlefield(g, 0, "Chromatic Lantern")
	solRing := engine.PutOntoBattlefield(g, 0, "Sol Ring")

	err := g.TapForMana(0, solRing, engine.ManaChoice{Ability: 1, Color: model.ColorBlack})
	if !errors.Is(err, engine.ErrNoManaAbility) {
		t.Errorf("TapForMana(0, Sol Ring, {Ability: 1}) error = %v, want %v", err, engine.ErrNoManaAbility)
	}
}
