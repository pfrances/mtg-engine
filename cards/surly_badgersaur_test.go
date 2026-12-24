package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestSurlyBadgersaurSaysWhatWasDiscarded checks "Whenever you discard a creature card, put a +1/+1 counter on this creature" and "Whenever you discard
// a land card, create a Treasure token.": Delirium Skeins has its caster discard one of each, and a card that is neither triggers neither.
func TestSurlyBadgersaurSaysWhatWasDiscarded(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players: []engine.PlayerStart{
			{Life: 20, Hand: []string{"Delirium Skeins", "Grizzly Bears", "Forest", "Mind Rot"}},
			{Life: 20},
		},
		Battlefield: []engine.Permanent{{Card: "Surly Badgersaur"}, {Card: "Swamp"}, {Card: "Swamp"}, {Card: "Swamp"}},
	})

	mustCastFromHandAndResolve(t, g)

	badgersaur := g.Permanents(0)[slices.IndexFunc(g.Permanents(0), func(id model.ObjectID) bool { return g.Name(id) == "Surly Badgersaur" })]
	if got := g.Counters(badgersaur, model.CounterKindPlusOnePlusOne); got != 1 {
		t.Errorf("Surly Badgersaur has %d +1/+1 counters, want 1", got)
	}
	treasures := slices.DeleteFunc(names(g, g.Permanents(0)), func(n string) bool { return n != "Treasure Token" })
	if len(treasures) != 1 {
		t.Errorf("player 0 has %d Treasure tokens, want 1", len(treasures))
	}
}
