package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

const hatutZeraze = "Hatut Zeraze Strike Force"

// TestHatutZerazeIsCopiedForEachTimeYouveCastYourCommander checks "When you cast this spell, copy it for each time you've cast your commander from the command zone
// this game.": both commanders' casts count, and an opponent's don't.
func TestHatutZerazeIsCopiedForEachTimeYouveCastYourCommander(t *testing.T) {
	t.Parallel()

	for name, tc := range map[string]struct {
		yours []engine.Commander
		want  int
	}{
		"never":   {yours: []engine.Commander{{Card: "Tobias Andrion"}}, want: 1},
		"twice":   {yours: []engine.Commander{{Card: "Tobias Andrion", Casts: 2}}, want: 3},
		"partner": {yours: []engine.Commander{{Card: "Rograkh, Son of Rohgahh", Casts: 1}, {Card: "Ishai, Ojutai Dragonspeaker", Casts: 1}}, want: 3},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			g := mustGameOfFormatAt(t, model.FormatCommander, nil, engine.Start{
				Turn: 3, Step: model.StepPrecombatMain,
				Players:     []engine.PlayerStart{{Life: 40, Commanders: tc.yours, Hand: []string{hatutZeraze}}, {Life: 40, Commanders: []engine.Commander{{Card: "Tobias Andrion", Casts: 3}}}},
				Battlefield: []engine.Permanent{{Card: "Plains"}, {Card: "Plains"}, {Card: "Plains"}, {Card: "Plains"}},
			})

			mustCastAndResolve(t, g, hatutZeraze)

			if got := countNamed(g, 0, hatutZeraze); got != tc.want {
				t.Errorf("%s on the battlefield = %d, want %d", hatutZeraze, got, tc.want)
			}
		})
	}
}

// TestHatutZerazeDestroysAnArtifactOrEnchantmentAsItEnters checks "When this creature enters, destroy up to one target artifact or enchantment.".
func TestHatutZerazeDestroysAnArtifactOrEnchantmentAsItEnters(t *testing.T) {
	t.Parallel()

	g := mustGameChoosingAt(t, targeting{"Sol Ring"}, engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players: []engine.PlayerStart{{Life: 20, Hand: []string{hatutZeraze}}, {Life: 20}},
		Battlefield: []engine.Permanent{
			{Card: "Plains"}, {Card: "Plains"}, {Card: "Plains"}, {Card: "Plains"}, {Card: "Sol Ring", Owner: 1, EnteredUnder: 1},
		},
	})

	mustCastAndResolve(t, g, hatutZeraze)

	if got := countNamed(g, 1, "Sol Ring"); got != 0 {
		t.Errorf("Sol Ring on the battlefield = %d, want 0", got)
	}
}
