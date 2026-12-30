package model_test

import (
	"testing"

	"mtg-engine/model"
)

// you is a view and a resolution of which only the player is read, and which keeps the reflexive triggering.
type you struct {
	model.Ctx

	triggered *model.ReflexiveTriggering
}

func (you) You() model.PlayerID { return 0 }

func (y you) Trigger(t model.ReflexiveTriggering) { *y.triggered = t }

// TestCheckRejectsADoneOnceEachTurnThatDependsOnWhatHappened checks "Do this only once each turn" (603.2h): whether an ability reads it can't depend on what its
// trigger event determined, which the game limits it by as it triggers.
func TestCheckRejectsADoneOnceEachTurnThatDependsOnWhatHappened(t *testing.T) {
	t.Parallel()

	always := func(model.View) bool { return true }
	onSomeGains := func(gained int) model.Effect {
		if gained == 0 {
			return model.Do(nothing)
		}
		return model.Do(nothing).MayOnceEachTurn(model.Purpose{}, always)
	}
	gains := model.Batch{Events: []model.Event{model.GainedLife{Amount: 1, Nth: 1}}}
	ability := model.WheneverThat(model.GainsLife(model.You()), func(e model.GainedLife) model.Effect { return onSomeGains(e.Amount) })
	triggered := ability.Triggers(you{}, gains)
	y := you{triggered: &model.ReflexiveTriggering{}}
	model.ReflexiveThat(func(trigger func(model.Ctx, int)) model.Effect {
		return model.Do(func(ctx model.Ctx) { trigger(ctx, 1) })
	}, "When you do", onSomeGains).Resolve(y, []int{0}, nil, nil)
	reflexive, _ := y.triggered.Triggering()
	onNoGain := model.WheneverThat(model.GainsLife(model.You()), func(e model.GainedLife) model.Effect { return onSomeGains(1 - e.Amount) })
	lost := onNoGain.Triggers(you{}, gains)

	for name, triggering := range map[string]*model.Triggering{"triggered": &triggered[0], "reflexive": reflexive, "triggered without it": &lost[0]} {
		if err := triggering.Check(); err == nil {
			t.Errorf("Check() of the %s ability = nil, want an error", name)
		}
	}
}
