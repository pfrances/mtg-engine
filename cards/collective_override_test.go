package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestCollectiveOverrideDoesBothForAPlayerWhoControlsACommander checks "Choose one. If you control a commander as you cast this spell, you may choose both instead." and its two modes,
// which count the attacking creatures (508.1k): two of player 0's three creatures attack.
func TestCollectiveOverrideDoesBothForAPlayerWhoControlsACommander(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name          string
		modes         []int
		commander     model.PlayerID // who controls their commander
		refused       bool
		tokens, drawn int
	}{
		{name: "both, with their commander", modes: []int{0, 1}, commander: 0, tokens: 2, drawn: 2},
		{name: "both, with an opponent's commander", modes: []int{0, 1}, commander: 1, refused: true},
		{name: "tokens", modes: []int{0}, commander: 1, tokens: 2},
		{name: "cards", modes: []int{1}, commander: 1, drawn: 2},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			islands := []string{"Island", "Island", "Island"}
			g := mustGameOfFormatAt(t, model.FormatCommander, nil, engine.Start{
				Turn: 3, Step: model.StepPrecombatMain,
				Players: []engine.PlayerStart{
					{Life: 40, Commanders: []engine.Commander{{Card: "Tobias Andrion"}}, Hand: []string{"Collective Override"}, Library: engine.NewLibrary(islands...)},
					{Life: 40, Commanders: []engine.Commander{{Card: "Tobias Andrion"}}, Library: engine.NewLibrary(islands...)},
				},
				Battlefield: []engine.Permanent{
					{Card: "Grizzly Bears"}, {Card: "Hill Giant"}, {Card: "Colossal Dreadmaw"},
					{Card: "Tobias Andrion", Owner: tc.commander, EnteredUnder: tc.commander},
					{Card: "Plains"}, {Card: "Island"}, {Card: "Plains"}, {Card: "Island"},
				},
			})
			mustPassTo(t, g, 3, model.StepDeclareAttackers)
			creatures := g.Permanents(0)
			attacks := []model.Attack{{Attacker: creatures[0], Defender: 1}, {Attacker: creatures[1], Defender: 1}}
			if err := g.DeclareAttackers(0, attacks); err != nil {
				t.Fatalf("DeclareAttackers(0, %+v) returned unexpected error: %v", attacks, err)
			}

			err := g.CastSpell(0, g.Hand(0)[0], engine.CastChoices{Modes: tc.modes})
			if (err != nil) != tc.refused {
				t.Fatalf("CastSpell(0, Collective Override, modes %v) error = %v, want an error: %t", tc.modes, err, tc.refused)
			}
			mustResolveStack(t, g)

			if tc.refused {
				return
			}
			tokens := 0
			for _, name := range names(g, g.Permanents(0)) {
				if name == "Borg Token" {
					tokens++
				}
			}
			if tokens != tc.tokens {
				t.Errorf("Permanents(0) = %q, want %d Borg Tokens", names(g, g.Permanents(0)), tc.tokens)
			}
			if drawn := names(g, g.Hand(0)); !slices.Equal(drawn, islands[:tc.drawn]) {
				t.Errorf("Hand(0) = %q, want %d cards drawn", drawn, tc.drawn)
			}
		})
	}
}
