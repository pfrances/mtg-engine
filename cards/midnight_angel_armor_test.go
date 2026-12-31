package cards_test

import (
	"testing"

	"mtg-engine/model"
)

// TestMidnightAngelArmorEquipsTheSoldierItCreates checks "When this Equipment enters, create a 1/1 white Soldier creature token, then attach this Equipment to
// it. Equipped creature gets +3/+3 and has flying and vigilance.", then "Equip {3}".
func TestMidnightAngelArmorEquipsTheSoldierItCreates(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mainPhase([]string{"Midnight Angel Armor"}, with(lands("Plains", 8), "Grizzly Bears")...))

	mustCastAndResolve(t, g, "Midnight Angel Armor")

	wantStats(t, g, model.KeywordFlying, stats{0, "Soldier Token", 4, 4, true}, stats{0, "Grizzly Bears", 2, 2, false})
	wantStats(t, g, model.KeywordVigilance, stats{0, "Soldier Token", 4, 4, true})

	mustActivateAndResolve(t, g, "Midnight Angel Armor", 2, model.TargetObject(mustPermanentNamed(t, g, 0, "Grizzly Bears").ID))

	wantStats(t, g, model.KeywordFlying, stats{0, "Soldier Token", 1, 1, false}, stats{0, "Grizzly Bears", 5, 5, true})
}
