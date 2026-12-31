package cards_test

import (
	"testing"

	"mtg-engine/model"
)

// TestThranDynamoAddsThreeColorlessMana checks "{T}: Add {C}{C}{C}.".
func TestThranDynamoAddsThreeColorlessMana(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mainPhase(nil, permanentsNamed("Thran Dynamo")...))

	mustTapAbility(t, g, g.Permanents(0)[0], 0)

	if got, want := mustPlayer(t, g, 0).ManaPool, (model.Mana{model.ColorColorless: 3}); got != want {
		t.Errorf("player 0's pool = %v, want %v", got, want)
	}
}
