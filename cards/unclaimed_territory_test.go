package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestUnclaimedTerritoryManaCastsCreatureSpellsOfTheChosenType checks "{T}: Add one mana of any color. Spend this mana only to cast a creature spell of the chosen type."
// (106.6, 607.2d): with "Bear" chosen it casts Grizzly Bears, and with "Elf" it does not.
func TestUnclaimedTerritoryManaCastsCreatureSpellsOfTheChosenType(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		chosen string
		cast   bool
	}{{chosen: "Bear", cast: true}, {chosen: "Elf"}} {
		t.Run(tc.chosen, func(t *testing.T) {
			t.Parallel()

			g := mustGameChoosingAt(t, naming(tc.chosen), mainPhase([]string{"Unclaimed Territory", "Grizzly Bears"}, permanentsNamed("Island")...))
			mustPlayLandAndResolve(t, g)

			if err := g.CastSpell(0, g.Hand(0)[0], engine.CastChoices{}); (err == nil) != tc.cast {
				t.Errorf("CastSpell(0, Grizzly Bears) returned error %v, want it cast = %t", err, tc.cast)
			}
		})
	}
}

// TestUnclaimedTerritoryManaKeepsItsTypeOnceTheLandIsGone checks that mana left floating is still spent on the type its land had chosen, as the land last was (608.2h).
func TestUnclaimedTerritoryManaKeepsItsTypeOnceTheLandIsGone(t *testing.T) {
	t.Parallel()

	g := mustGameChoosingAt(t, naming("Bear"), mainPhase([]string{"Unclaimed Territory", "Beast Within", "Grizzly Bears"}, permanentsNamed("Forest", "Forest", "Forest", "Island")...))
	mustPlayLandAndResolve(t, g)
	territory := mustPermanentNamed(t, g, 0, "Unclaimed Territory").ID
	mustTapForColor(t, g, territory, 2, model.ColorGreen)
	if err := g.CastSpell(0, g.Hand(0)[0], engine.CastChoices{Targets: [][]model.Target{{model.TargetObject(territory)}}}); err != nil {
		t.Fatalf("CastSpell(0, Beast Within) returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)

	if err := g.CastSpell(0, g.Hand(0)[0], engine.CastChoices{}); err != nil {
		t.Errorf("CastSpell(0, Grizzly Bears) returned unexpected error: %v", err)
	}
}

// TestUnclaimedTerritoryManaIsSpentFirst checks that of two green mana floating, the one only a Bear spell may spend pays for Grizzly Bears, which leaves the Forest's
// for Sol Ring (106.6).
func TestUnclaimedTerritoryManaIsSpentFirst(t *testing.T) {
	t.Parallel()

	g := mustGameChoosingAt(t, naming("Bear"), mainPhase([]string{"Unclaimed Territory", "Grizzly Bears", "Sol Ring"}, permanentsNamed("Forest", "Forest")...))
	forests := g.Permanents(0)
	mustPlayLandAndResolve(t, g)
	mustTapForColor(t, g, mustPermanentNamed(t, g, 0, "Unclaimed Territory").ID, 2, model.ColorGreen)
	for _, forest := range forests {
		if err := g.TapForMana(0, forest, engine.ManaChoice{}); err != nil {
			t.Fatalf("TapForMana(Forest) returned unexpected error: %v", err)
		}
	}

	for range 2 {
		if err := g.CastSpell(0, g.Hand(0)[0], engine.CastChoices{}); err != nil {
			t.Fatalf("CastSpell(0) returned unexpected error: %v", err)
		}
		mustResolveStack(t, g)
	}
}
