package cards_test

import (
	"testing"

	"mtg-engine/model"
)

// TestVibraniumStrikeGauntletsAttachAsTheyEnter checks "When this Equipment enters, attach it to target creature you control. Equipped creature gets +3/+0 and
// has trample and "Whenever this creature deals combat damage to a player, draw a card."".
func TestVibraniumStrikeGauntletsAttachAsTheyEnter(t *testing.T) {
	t.Parallel()

	g := mustGameChoosingAt(t, targeting{"Grizzly Bears"},
		mainPhase([]string{"Vibranium Strike Gauntlets"}, with(lands("Forest", 4), "Grizzly Bears")...))

	mustCastAndResolve(t, g, "Vibranium Strike Gauntlets")

	wantStats(t, g, model.KeywordTrample, stats{0, "Grizzly Bears", 5, 2, true})

	mustAttackWith(t, g, []string{"Grizzly Bears"}, []model.PlayerID{1})

	if got := [2]int{lifeOfEach(g)[1], handSize(g)}; got != [2]int{15, 1} {
		t.Errorf("opponent's life and cards in hand = %v, want [15 1]", got)
	}
}

// TestVibraniumStrikeGauntletsTargetOnlyYourCreatures checks "target creature you control": an opponent's creature is left alone.
func TestVibraniumStrikeGauntletsTargetOnlyYourCreatures(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mainPhase([]string{"Vibranium Strike Gauntlets"}, with(theirs("Grizzly Bears"), "Forest", "Forest", "Forest", "Forest")...))

	mustCastAndResolve(t, g, "Vibranium Strike Gauntlets")

	wantStats(t, g, model.KeywordTrample, stats{1, "Grizzly Bears", 2, 2, false})
}

// TestVibraniumStrikeGauntletsEquipForThree checks "Equip {3}".
func TestVibraniumStrikeGauntletsEquipForThree(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mainPhase(nil, with(lands("Forest", 3), "Vibranium Strike Gauntlets", "Grizzly Bears")...))

	mustActivateAndResolve(t, g, "Vibranium Strike Gauntlets", 2, model.TargetObject(mustPermanentNamed(t, g, 0, "Grizzly Bears").ID))

	wantStats(t, g, model.KeywordTrample, stats{0, "Grizzly Bears", 5, 2, true})
}
