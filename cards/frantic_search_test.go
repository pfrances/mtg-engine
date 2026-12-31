package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/engine/choices"
	"mtg-engine/model"
)

// TestFranticSearchLootsTwoAndUntapsUpToThreeLands checks "Draw two cards, then discard two cards. Untap up to three lands.".
func TestFranticSearchLootsTwoAndUntapsUpToThreeLands(t *testing.T) {
	t.Parallel()

	g := mustGameChoosingAt(t, untappingAll{}, engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players: []engine.PlayerStart{
			{Life: 20, Hand: []string{"Frantic Search"}, Library: engine.NewLibrary("Forest", "Plains")},
			{Life: 20},
		},
		Battlefield: permanentsNamed("Island", "Island", "Island"),
	})

	mustCast(t, g, "Frantic Search")
	mustResolveStack(t, g)

	if got, want := tappedOf(t, g, "Island"), []bool{false, false, false}; !slices.Equal(got, want) {
		t.Errorf("tapped Islands = %v, want %v", got, want)
	}
	if got := len(g.Hand(0)); got != 0 {
		t.Errorf("len(Hand(0)) = %d, want 0", got)
	}
	if got := len(g.Graveyard(0)); got != 3 {
		t.Errorf("len(Graveyard(0)) = %d, want Frantic Search and the two cards discarded", got)
	}
}

// untappingAll takes as many as it may of what is chosen for a purpose the text doesn't name, as the lands to untap, and chooses as [engine.DefaultChooser] does otherwise.
type untappingAll struct{ engine.DefaultChooser }

func (u untappingAll) Choose(v engine.PlayerView, c choices.Choice) ([]int, bool) {
	if c.Purpose != (model.Purpose{}) {
		return u.DefaultChooser.Choose(v, c)
	}
	chosen := make([]int, c.Most)
	for i := range chosen {
		chosen[i] = i
	}
	return chosen, true
}
