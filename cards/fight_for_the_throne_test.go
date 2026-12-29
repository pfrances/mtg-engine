package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestFightForTheThroneCrownsYouAsTheirCreatureDiesWhileYouControlYourCommander checks "Put a +1/+1 counter on target creature you control. Then it fights target creature an opponent controls.
// When the creature an opponent controls dies this turn, if you control your commander, you become the monarch.".
func TestFightForTheThroneCrownsYouAsTheirCreatureDiesWhileYouControlYourCommander(t *testing.T) {
	t.Parallel()

	for _, tt := range []struct {
		name    string
		yours   string
		crowned bool
	}{
		{name: "with your commander", yours: "Tobias Andrion", crowned: true},
		{name: "without", yours: "Hill Giant"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			battlefield := append(permanentsNamed(tt.yours, "Forest", "Forest"), theirs("Grizzly Bears")...)
			s := monarchStart([]string{"Fight for the Throne"}, battlefield...)
			for i := range s.Players {
				s.Players[i].Life, s.Players[i].Commanders = 40, []engine.Commander{{Card: "Tobias Andrion"}}
			}
			g := mustGameOfFormatAt(t, model.FormatCommander, nil, s)
			mine, bears := mustPermanentNamed(t, g, 0, tt.yours).ID, mustPermanentNamed(t, g, 1, "Grizzly Bears").ID

			choices := engine.CastChoices{Targets: [][]model.Target{{model.TargetObject(mine)}, {model.TargetObject(bears)}}}
			if err := g.CastSpell(0, mustInHand(t, g, "Fight for the Throne"), choices); err != nil {
				t.Fatalf("CastSpell(Fight for the Throne) returned unexpected error: %v", err)
			}
			mustResolveStack(t, g)

			if got := len(g.Permanents(1)); got != 0 {
				t.Fatalf("Permanents(1) = %q, want none", names(g, g.Permanents(1)))
			}
			if _, got := g.Monarch(); got != tt.crowned {
				t.Errorf("there is a monarch = %t, want %t", got, tt.crowned)
			}
		})
	}
}
