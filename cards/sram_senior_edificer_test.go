package cards_test

import (
	"testing"

	"mtg-engine/model"
)

// TestSramDrawsForAnAuraEquipmentOrVehicleSpell checks "Whenever you cast an Aura, Equipment, or Vehicle spell, draw a card.".
func TestSramDrawsForAnAuraEquipmentOrVehicleSpell(t *testing.T) {
	t.Parallel()

	for card, draws := range map[string]int{"Holy Mantle": 1, "Adaptive Omnitool": 1, "Cultivator's Caravan": 1, "Sol Ring": 0} {
		t.Run(card, func(t *testing.T) {
			t.Parallel()

			g := mustGameAt(t, mainPhase([]string{card}, append(permanentsNamed("Sram, Senior Edificer"), lands("Plains", 4)...)...))

			action := mustCastAction(t, g, g.Hand(0)[0])
			if !action.Payable {
				t.Fatalf("%s isn't payable", card)
			}
			var targets []model.Target
			if card == "Holy Mantle" {
				targets = []model.Target{model.TargetObject(g.Permanents(0)[0])}
			}
			mustCast(t, g, card, targets...)
			mustResolveStack(t, g)

			if got := len(g.Hand(0)); got != draws {
				t.Errorf("after casting %s, len(Hand(0)) = %d, want %d", card, got, draws)
			}
		})
	}
}
