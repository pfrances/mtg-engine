package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestMindsEyeMayPayToDrawAsAnOpponentDraws checks "Whenever an opponent draws a card, you may pay {1}. If you do, draw a card.".
func TestMindsEyeMayPayToDrawAsAnOpponentDraws(t *testing.T) {
	t.Parallel()

	for _, test := range []struct {
		name    string
		drawer  model.PlayerID
		chooser engine.Chooser
		want    int
	}{
		{name: "an opponent draws", drawer: 1, chooser: engine.DefaultChooser{}, want: 1},
		{name: "declined", drawer: 1, chooser: decliner{declined: []model.Action{model.ActionPayMana}}, want: 0},
		{name: "you draw", drawer: 0, chooser: engine.DefaultChooser{}, want: 1},
	} {
		s := mainPhase(nil, permanentsNamed("Mind's Eye", "Forest")...)
		s.Active = test.drawer
		s.Players[test.drawer].Hand = []string{"Opt"}
		s.Battlefield = append(s.Battlefield, engine.Permanent{Card: "Island", Owner: test.drawer, EnteredUnder: test.drawer})
		g := mustGameChoosingAt(t, test.chooser, s)
		if err := g.CastSpell(test.drawer, g.Hand(test.drawer)[0], engine.CastChoices{}); err != nil {
			t.Fatalf("%s: CastSpell(Opt) returned unexpected error: %v", test.name, err)
		}
		mustResolveStack(t, g)

		if got := handSize(g); got != test.want {
			t.Errorf("%s: hand = %d cards, want %d", test.name, got, test.want)
		}
	}
}
