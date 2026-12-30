package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/engine/choices"
	"mtg-engine/model"
)

// colorPicker chooses the color when asked for one.
type colorPicker struct {
	engine.DefaultChooser

	color model.Color
}

func (p colorPicker) Choose(v engine.PlayerView, c choices.Choice) (chosen []int, now bool) {
	for i, o := range c.Options {
		if o.Kind == choices.OptionKindColor && o.Color == p.color {
			return []int{i}, true
		}
	}
	return p.DefaultChooser.Choose(v, c)
}

// TestLotusCobraAddsAManaAsALandEnters checks "Landfall — Whenever a land you control enters, add one mana of any color.": a Forest you play adds {U}, the color chosen.
func TestLotusCobraAddsAManaAsALandEnters(t *testing.T) {
	t.Parallel()

	g := mustGameChoosingAt(t, colorPicker{color: model.ColorBlue}, engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players:     []engine.PlayerStart{{Life: 20, Hand: []string{"Forest"}}, {Life: 20}},
		Battlefield: []engine.Permanent{{Card: "Lotus Cobra"}},
	})
	if _, err := g.PlayLand(0, g.Hand(0)[0]); err != nil {
		t.Fatalf("PlayLand(0, Forest) returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)

	if got := mustPlayer(t, g, 0).ManaPool[model.ColorBlue]; got != 1 {
		t.Errorf("Player(0).ManaPool[Blue] = %d, want 1", got)
	}
}
