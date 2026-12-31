package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// The additional costs of "As an additional cost to cast this spell, discard a card or pay 3 life.", in the order printed.
const (
	discardACard = iota
	pay3Life
)

// bitterTriumphGame has player 0, in their main phase, hold Bitter Triumph and the other cards, with two Swamps, and player 1 control Grizzly Bears and Liliana, the Last Hope.
func bitterTriumphGame(t *testing.T, others ...string) (g *engine.Game, triumph, bears, liliana model.ObjectID) {
	t.Helper()

	g = mustGameAt(t, engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players: []engine.PlayerStart{
			{Life: 20, Hand: append([]string{"Bitter Triumph"}, others...), Library: engine.NewLibrary("Island")},
			{Life: 20, Library: engine.NewLibrary("Island")},
		},
		Battlefield: []engine.Permanent{
			{Card: "Swamp"},
			{Card: "Swamp"},
			{Card: "Grizzly Bears", Owner: 1, EnteredUnder: 1},
			{Card: "Liliana, the Last Hope", Counters: model.CountersOf(model.CounterKindLoyalty, 3), Owner: 1, EnteredUnder: 1},
		},
	})
	theirs := g.Permanents(1)
	return g, mustInHand(t, g, "Bitter Triumph"), theirs[0], theirs[1]
}

func TestBitterTriumphPaid3LifeDestroysAPlaneswalker(t *testing.T) {
	t.Parallel()

	g, triumph, _, liliana := bitterTriumphGame(t, "Island")

	choices := engine.CastChoices{Targets: [][]model.Target{{model.TargetObject(liliana)}}, AdditionalChoice: pay3Life}
	if err := g.CastSpell(0, triumph, choices); err != nil {
		t.Fatalf("CastSpell(Bitter Triumph) returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)

	if got := mustPlayer(t, g, 0).Life; got != 17 {
		t.Errorf("Player(0).Life = %d, want 17", got)
	}
	if slices.Contains(g.Permanents(1), liliana) {
		t.Errorf("Liliana is still on the battlefield, want it destroyed")
	}
	if got := names(g, g.Hand(0)); !slices.Equal(got, []string{"Island"}) {
		t.Errorf("Hand(0) = %q, want the Island kept", got)
	}
}

func TestBitterTriumphDiscardingACardDestroysACreature(t *testing.T) {
	t.Parallel()

	g, triumph, bears, _ := bitterTriumphGame(t, "Island")

	choices := engine.CastChoices{Targets: [][]model.Target{{model.TargetObject(bears)}}, Paid: []model.ObjectID{mustInHand(t, g, "Island")}, AdditionalChoice: discardACard}
	if err := g.CastSpell(0, triumph, choices); err != nil {
		t.Fatalf("CastSpell(Bitter Triumph) returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)

	if got := mustPlayer(t, g, 0).Life; got != 20 {
		t.Errorf("Player(0).Life = %d, want 20", got)
	}
	if slices.Contains(g.Permanents(1), bears) {
		t.Errorf("Grizzly Bears are still on the battlefield, want them destroyed")
	}
	if got := names(g, g.Graveyard(0)); !slices.Equal(got, []string{"Island", "Bitter Triumph"}) {
		t.Errorf("Graveyard(0) = %q, want the Island discarded and Bitter Triumph", got)
	}
}
