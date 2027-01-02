package cards_test

import (
	"testing"

	"mtg-engine/engine"
)

// TestTranscendentEnvoyMakesYourAuraSpellsCostOneLess checks "Aura spells you cast cost {1} less to cast.": not another enchantment spell.
func TestTranscendentEnvoyMakesYourAuraSpellsCostOneLess(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		card string
		want bool
	}{
		{card: "Holy Mantle", want: true},
		{card: "Anointed Procession"},
	} {
		t.Run(tc.card, func(t *testing.T) {
			t.Parallel()

			g := mustGameAt(t, mainPhase([]string{tc.card}, append(lands("Plains", 3), engine.Permanent{Card: "Transcendent Envoy"})...))

			if got := mustCastAction(t, g, g.Hand(0)[0]).Payable; got != tc.want {
				t.Errorf("%s is payable = %t, want %t", tc.card, got, tc.want)
			}
		})
	}
}
