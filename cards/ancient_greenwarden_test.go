package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

func TestAncientGreenwardenPlaysALandFromTheGraveyardAndLandfallTriggersTwice(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players:     []engine.PlayerStart{{Life: 20, Graveyard: []string{"Forest"}}, {Life: 20}},
		Battlefield: permanentsNamed("Ancient Greenwarden", "Lotus Cobra"),
	})

	if _, err := g.PlayLand(0, g.Graveyard(0)[0]); err != nil {
		t.Fatalf("PlayLand(0, Forest in the graveyard) returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)

	mana := 0
	for _, c := range []model.Color{model.ColorWhite, model.ColorBlue, model.ColorBlack, model.ColorRed, model.ColorGreen} {
		mana += mustPlayer(t, g, 0).ManaPool[c]
	}
	if mana != 2 {
		t.Errorf("mana in player 0's pool = %d, want 2, one for each time Lotus Cobra's ability triggered", mana)
	}
}
