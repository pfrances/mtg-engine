package cards_test

import (
	"errors"
	"slices"
	"testing"

	"mtg-engine/engine"
)

// TestSurveilLandSurveilsOne checks "{2}{X}{Y}, {T}: Surveil 1." on each land that says it of its two colors.
func TestSurveilLandSurveilsOne(t *testing.T) {
	t.Parallel()

	for land, basics := range map[string][2]string{
		"Fields of Strife": {"Mountain", "Plains"},
		"Forum of Amity":   {"Plains", "Swamp"},
		"Paradox Gardens":  {"Forest", "Island"},
		"Spectacle Summit": {"Island", "Mountain"},
		"Titan's Grave":    {"Swamp", "Forest"},
	} {
		t.Run(land, func(t *testing.T) {
			t.Parallel()

			g := mustGameChoosingAt(t, surveilingAway{}, mainPhase(nil, permanentsNamed(land, basics[0], basics[1], "Island", "Island")...))

			mustActivate(t, g, land, 3, engine.CastChoices{})
			mustResolveStack(t, g)

			if got, want := names(g, g.Graveyard(0)), []string{"Island"}; !slices.Equal(got, want) {
				t.Errorf("Graveyard(0) = %q, want %q, the top card of the library", got, want)
			}
		})
		for _, basic := range basics {
			t.Run(land+"/only_"+basic, func(t *testing.T) {
				t.Parallel()

				g := mustGameAt(t, mainPhase(nil, permanentsNamed(land, basic, basic, basic, basic)...))

				if err := g.ActivateAbility(0, mustPermanentNamed(t, g, 0, land).ID, 3, engine.CastChoices{}); !errors.Is(err, engine.ErrNotEnoughMana) {
					t.Errorf("ActivateAbility(%s) returned error %v, want %v: one of its two colors is missing", land, err, engine.ErrNotEnoughMana)
				}
			})
		}
	}
}
