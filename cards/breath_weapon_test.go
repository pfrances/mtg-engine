package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
)

// TestBreathWeaponDealsTwoDamageToEachNonDragonCreature checks "Breath Weapon deals 2 damage to each non-Dragon creature.".
func TestBreathWeaponDealsTwoDamageToEachNonDragonCreature(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, spellStart("Breath Weapon", []string{"Mountain", "Mountain", "Mountain"},
		append(opponents("Serra Angel", "Shimmer Dragon"), engine.Permanent{Card: "Craw Giant"})...))

	mustCastAndResolve(t, g, "Breath Weapon")

	got := []int{
		mustPermanentNamed(t, g, 0, "Craw Giant").Damage,
		mustPermanentNamed(t, g, 1, "Serra Angel").Damage,
		mustPermanentNamed(t, g, 1, "Shimmer Dragon").Damage,
	}
	if want := []int{2, 2, 0}; !slices.Equal(got, want) {
		t.Errorf("damage on Craw Giant, Serra Angel and Shimmer Dragon = %v, want %v", got, want)
	}
}
