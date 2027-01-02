package cards_test

import (
	"testing"

	"mtg-engine/model"
)

// TestRapidHybridizationAndResculptReplaceAPermanentWithAToken checks "Destroy target creature. It can't be regenerated. That creature's controller creates
// a 3/3 green Frog Lizard creature token." and "Exile target artifact or creature. Its controller creates a 4/4 blue and red Elemental creature token.".
func TestRapidHybridizationAndResculptReplaceAPermanentWithAToken(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		spell, target, token string
		size                 int
		zone                 model.Zone
	}{
		{spell: "Rapid Hybridization", target: "Grizzly Bears", token: "Frog Lizard Token", size: 3, zone: model.ZoneGraveyard},
		{spell: "Resculpt", target: "Sol Ring", token: "Elemental Token", size: 4, zone: model.ZoneExile},
	} {
		t.Run(tc.spell, func(t *testing.T) {
			t.Parallel()

			g := mustGameAt(t, mainPhase([]string{tc.spell}, with(opponents(tc.target), "Island", "Island")...))
			target := mustPermanentNamed(t, g, 1, tc.target).ID

			mustCast(t, g, tc.spell, model.TargetObject(target))
			mustResolveStack(t, g)

			token := mustPermanentNamed(t, g, 1, tc.token)
			if token.Power != tc.size || token.Toughness != tc.size {
				t.Errorf("%s is %d/%d, want %d/%d", tc.token, token.Power, token.Toughness, tc.size, tc.size)
			}
			inGraveyard := len(g.Graveyard(1)) == 1
			if inGraveyard != (tc.zone == model.ZoneGraveyard) {
				t.Errorf("Graveyard(1) = %q", names(g, g.Graveyard(1)))
			}
		})
	}
}
