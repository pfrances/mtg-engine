package cards_test

import (
	"errors"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

func TestSpeakerOfTheHeavensCreatesAnAngelOnlyAtSevenLifeOverTheStartingTotal(t *testing.T) {
	t.Parallel()

	for _, test := range []struct {
		format model.Format
		life   int
		may    bool
	}{
		{model.FormatNoCommander, 26, false},
		{model.FormatNoCommander, 27, true},
		{model.FormatCommander, 46, false},
		{model.FormatCommander, 47, true},
	} {
		players := []engine.PlayerStart{{Life: test.life}, {Life: 20}}
		if test.format == model.FormatCommander {
			for i := range players {
				players[i].Commanders = []engine.Commander{{Card: "Tobias Andrion"}}
			}
		}
		g := mustGameOfFormatAt(t, test.format, nil, engine.Start{
			Turn: 3, Step: model.StepPrecombatMain,
			Players:     players,
			Battlefield: []engine.Permanent{{Card: "Speaker of the Heavens"}},
		})

		err := g.ActivateAbility(0, g.Permanents(0)[0], 0, engine.CastChoices{})

		if !test.may {
			if !errors.Is(err, engine.ErrCantActivateNow) {
				t.Errorf("ActivateAbility() at %d life in format %d = %v, want %v", test.life, test.format, err, engine.ErrCantActivateNow)
			}
			continue
		}
		if err != nil {
			t.Fatalf("ActivateAbility() at %d life in format %d returned unexpected error: %v", test.life, test.format, err)
		}
		mustResolveStack(t, g)
		if angel := mustPermanentNamed(t, g, 0, "Angel Token"); angel.Power != 4 || !angel.Keywords.Has(model.KeywordFlying) {
			t.Errorf("token = %d power, keywords %v, want a 4/4 with flying", angel.Power, angel.Keywords)
		}
	}
}
