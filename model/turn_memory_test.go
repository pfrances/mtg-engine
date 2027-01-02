package model_test

import (
	"testing"

	"mtg-engine/model"
)

// TestCheckRejectsAMemoryThatDependsOnWhatHappened checks that whether an ability chooses a mode not chosen before, or counts its resolutions, can't
// depend on what its trigger event determined: the game knows as it triggers whether it remembers.
func TestCheckRejectsAMemoryThatDependsOnWhatHappened(t *testing.T) {
	t.Parallel()

	gains := model.Batch{Events: []model.Event{model.GainedLife{Amount: 1, Nth: 1}}}
	for name, then := range map[string]func(model.Effect) model.Effect{
		"modes not chosen this turn": model.Effect.NotChosenThisTurn,
		"modes not chosen":           model.Effect.NotChosen,
		"resolutions counted":        func(e model.Effect) model.Effect { return e.ThenCountingResolutions(nothingCounted) },
	} {
		ability := model.WheneverThat(model.GainsLife(model.You()), func(e model.GainedLife) model.Effect {
			effect := model.ChooseOne(model.NewMode("Nothing.", model.Do(nothing)))
			if e.Amount == 0 {
				return effect
			}
			return then(effect)
		})

		triggered := ability.Triggers(you{}, gains)

		if err := triggered[0].Check(); err == nil {
			t.Errorf("Check() of the ability with %s = nil, want an error", name)
		}
	}
}
