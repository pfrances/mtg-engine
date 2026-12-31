package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// mustHideAwayUnder has player 0 play the land with hideaway with the card on top of their library, which it exiles, and pass to their next turn's precombat main
// phase, in which the land is untapped. It gives player 0 their library and puts the land in their hand, before the cards the players have there.
func mustHideAwayUnder(t *testing.T, chooser engine.Chooser, land, card string, players []engine.PlayerStart, battlefield []engine.Permanent) *engine.Game {
	t.Helper()

	players[0].Hand = append([]string{land}, players[0].Hand...)
	players[0].Library = engine.NewLibrary("Mountain", "Island", "Island", "Plains", "Plains", "Swamp", card)
	for p := 1; p < len(players); p++ {
		players[p].Library = engine.NewLibrary("Island", "Island", "Island", "Island")
	}
	g := mustGameChoosingAt(t, chooser, engine.Start{Turn: len(players) + 1, Step: model.StepPrecombatMain, Players: players, Battlefield: battlefield})
	if _, err := g.PlayLand(0, g.Hand(0)[0]); err != nil {
		t.Fatalf("PlayLand(0, %s) returned unexpected error: %v", land, err)
	}
	mustResolveStack(t, g)
	mustPassTo(t, g, 2*len(players)+1, model.StepPrecombatMain)
	return g
}

// mustActivateHideaway has player 0 activate the "you may play the exiled card" of their land with hideaway and everyone pass until the stack is empty.
func mustActivateHideaway(t *testing.T, g *engine.Game, land string) {
	t.Helper()

	id := mustPermanentNamed(t, g, 0, land).ID
	if err := g.ActivateAbility(0, id, 3, engine.CastChoices{}); err != nil {
		t.Fatalf("ActivateAbility(0, %s, 3) returned unexpected error: %v", land, err)
	}
	mustResolveStack(t, g)
}
