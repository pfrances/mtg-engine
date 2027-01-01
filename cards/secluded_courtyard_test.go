package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestSecludedCourtyardManaActivatesAbilitiesOfCreatureSourcesOfTheChosenType checks "or activate an ability of a creature source of the chosen type" (106.6, 607.2d):
// its colored mana helps activate Nakia's ability with "Human" chosen, and not with "Elf".
func TestSecludedCourtyardManaActivatesAbilitiesOfCreatureSourcesOfTheChosenType(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		chosen      string
		activatable bool
	}{{chosen: "Human", activatable: true}, {chosen: "Elf"}} {
		t.Run(tc.chosen, func(t *testing.T) {
			t.Parallel()

			g := mustGameChoosingAt(t, naming(tc.chosen), mainPhase([]string{"Secluded Courtyard"}, permanentsNamed("Island", "Nakia, Wakandan Operative")...))
			mustPlayLandAndResolve(t, g)
			mustTapForColor(t, g, mustPermanentNamed(t, g, 0, "Secluded Courtyard").ID, 2, model.ColorRed) // or its {C}, which pays for anything, would be tapped to pay
			nakia := mustPermanentNamed(t, g, 0, "Nakia, Wakandan Operative").ID

			err := g.ActivateAbility(0, nakia, 1, engine.CastChoices{Targets: [][]model.Target{{model.TargetObject(nakia)}}})
			if (err == nil) != tc.activatable {
				t.Errorf("ActivateAbility(Nakia) returned error %v, want it activated = %t", err, tc.activatable)
			}
		})
	}
}

// TestSecludedCourtyardManaCastsCreatureSpellsOfTheChosenType checks "to cast a creature spell of the chosen type".
func TestSecludedCourtyardManaCastsCreatureSpellsOfTheChosenType(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		chosen string
		cast   bool
	}{{chosen: "Bear", cast: true}, {chosen: "Elf"}} {
		t.Run(tc.chosen, func(t *testing.T) {
			t.Parallel()

			g := mustGameChoosingAt(t, naming(tc.chosen), mainPhase([]string{"Secluded Courtyard", "Grizzly Bears"}, permanentsNamed("Island")...))
			mustPlayLandAndResolve(t, g)

			if err := g.CastSpell(0, g.Hand(0)[0], engine.CastChoices{}); (err == nil) != tc.cast {
				t.Errorf("CastSpell(0, Grizzly Bears) returned error %v, want it cast = %t", err, tc.cast)
			}
		})
	}
}

// TestSecludedCourtyardAddsColorlessManaForAnything checks "{T}: Add {C}.", which no restriction holds.
func TestSecludedCourtyardAddsColorlessManaForAnything(t *testing.T) {
	t.Parallel()

	g := mustGameChoosingAt(t, naming("Elf"), mainPhase([]string{"Secluded Courtyard", "Mind Stone"}, permanentsNamed("Island")...))
	mustPlayLandAndResolve(t, g)

	if err := g.CastSpell(0, g.Hand(0)[0], engine.CastChoices{}); err != nil {
		t.Errorf("CastSpell(0, Mind Stone) returned unexpected error: %v", err)
	}
}
