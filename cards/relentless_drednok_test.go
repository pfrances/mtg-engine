package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestRelentlessDrednokIsExiledFromTheGraveyardToDraw checks "{2}{B}, Exile this card from your graveyard: You draw a card and lose 1 life".
func TestRelentlessDrednokIsExiledFromTheGraveyardToDraw(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players:     []engine.PlayerStart{{Life: 20, Graveyard: []string{"Relentless Drednok"}, Library: engine.NewLibrary("Island")}, {Life: 20}},
		Battlefield: []engine.Permanent{{Card: "Swamp"}, {Card: "Swamp"}, {Card: "Swamp"}},
	})
	drednok := g.Graveyard(0)[0]

	if err := g.ActivateAbility(0, drednok, 0, engine.CastChoices{}); err != nil {
		t.Fatalf("ActivateAbility returned unexpected error: %v", err)
	}
	if got := names(g, g.Exile()); len(got) != 1 || got[0] != "Relentless Drednok" {
		t.Errorf("exile as the ability is on the stack = %v, want the Drednok", got)
	}
	mustResolveStack(t, g)

	if got := names(g, g.Hand(0)); len(got) != 1 || got[0] != "Island" {
		t.Errorf("hand = %v, want the card drawn, Island", got)
	}
	if got := mustPlayer(t, g, 0).Life; got != 19 {
		t.Errorf("Player(0).Life = %d, want 19", got)
	}
}
