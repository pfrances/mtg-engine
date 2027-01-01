package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestLokisScepterBorrowsACreatureUntilEndOfTurn checks "When Loki's Scepter enters, gain control of target creature until end of turn. Untap that creature.
// Until end of turn, it becomes a Villain in addition to its other types and gains haste.".
func TestLokisScepterBorrowsACreatureUntilEndOfTurn(t *testing.T) {
	t.Parallel()

	battlefield := append(lands("Mountain", 3), opponents("Hill Giant")...)
	battlefield[3].Tapped = true
	g := mustGameAt(t, mainPhase([]string{"Loki's Scepter"}, battlefield...))
	giant := mustPermanentNamed(t, g, 1, "Hill Giant").ID

	mustCastAndResolve(t, g, "Loki's Scepter")

	o := mustObject(t, g, giant)
	if o.Controller != 0 || o.Tapped {
		t.Errorf("Hill Giant controller = %d tapped = %t, want 0 and untapped", o.Controller, o.Tapped)
	}
	if !o.Subtypes.Has("Villain") || !o.Subtypes.Has("Giant") || !o.Keywords.Has(model.KeywordHaste) {
		t.Errorf("Hill Giant subtypes = %v, haste = %t, want a Giant Villain with haste", o.Subtypes, o.Keywords.Has(model.KeywordHaste))
	}

	mustPassTo(t, g, 4, model.StepUpkeep)

	o = mustObject(t, g, giant)
	if o.Controller != 1 || o.Subtypes.Has("Villain") || o.Keywords.Has(model.KeywordHaste) {
		t.Errorf("Hill Giant next turn: controller = %d, subtypes = %v, want the opponent's Giant again", o.Controller, o.Subtypes)
	}
}

// TestLokisScepterAddsOneManaOfAnyColor checks "{T}: Add one mana of any color.".
func TestLokisScepterAddsOneManaOfAnyColor(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mainPhase(nil, permanentsNamed("Loki's Scepter")...))

	scepter := mustPermanentNamed(t, g, 0, "Loki's Scepter").ID
	if err := g.TapForMana(0, scepter, engine.ManaChoice{Ability: 1, Color: model.ColorBlue}); err != nil {
		t.Fatalf("TapForMana(Loki's Scepter) returned unexpected error: %v", err)
	}
	if got := mustPlayer(t, g, 0).ManaPool[model.ColorBlue]; got != 1 {
		t.Errorf("Player(0).ManaPool[Blue] = %d, want 1", got)
	}
}
