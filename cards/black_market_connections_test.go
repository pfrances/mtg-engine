package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/engine/choices"
	"mtg-engine/model"
)

// TestBlackMarketConnectionsBuysAtYourFirstMainPhase checks "At the beginning of your first main phase, choose one or more —" and each of its modes.
func TestBlackMarketConnectionsBuysAtYourFirstMainPhase(t *testing.T) {
	t.Parallel()

	s := mainPhase(nil, permanentsNamed("Black Market Connections")...)
	s.Active = 1
	g := mustGameChoosingAt(t, choosingModes{0, 1, 2}, s)
	mustResolveStack(t, g)
	if got := lifeOfEach(g); got[0] != 20 {
		t.Fatalf("life in the opponent's main phase = %v, want 20 for you", got)
	}
	mustPassTo(t, g, 4, model.StepPrecombatMain)
	hand := handSize(g)
	mustResolveStack(t, g)

	if got := lifeOfEach(g)[0]; got != 14 {
		t.Errorf("life = %d, want 14", got)
	}
	if got := handSize(g) - hand; got != 1 {
		t.Errorf("cards drawn = %d, want 1", got)
	}
	if got := countNamed(g, 0, "Treasure Token"); got != 1 {
		t.Errorf("Treasures = %d, want 1", got)
	}
	token := mustPermanentNamed(t, g, 0, "Shapeshifter Token")
	if token.Power != 3 || token.Toughness != 2 || !token.Subtypes.Has("Hero") || !token.Subtypes.Has("Elf") {
		t.Errorf("token = %d/%d %v, want a 3/2 of every creature type", token.Power, token.Toughness, token.Subtypes)
	}
	mustPassTo(t, g, 4, model.StepPostcombatMain)
	mustResolveStack(t, g)
	if got := lifeOfEach(g)[0]; got != 14 {
		t.Errorf("life after the second main phase = %d, want 14", got)
	}
}

// choosingModes chooses the modes of those indexes, and as [engine.DefaultChooser] does otherwise.
type choosingModes []int

func (m choosingModes) Choose(v engine.PlayerView, c choices.Choice) ([]int, bool) {
	if c.Purpose.Action == model.ActionChooseMode {
		return m, true
	}
	return engine.DefaultChooser{}.Choose(v, c)
}
