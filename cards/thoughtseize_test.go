package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/engine/choices"
	"mtg-engine/model"
)

// discardRecorder records the discards it is asked, and picks the last of the cards offered.
type discardRecorder struct{ asked *[]choices.Choice }

func (r discardRecorder) Choose(v engine.PlayerView, c choices.Choice) ([]int, bool) {
	if c.Purpose.Action != model.ActionDiscard {
		return engine.DefaultChooser{}.Choose(v, c)
	}
	*r.asked = append(*r.asked, c)
	return []int{len(c.Options) - 1}, true
}

// TestThoughtseizeHasItsCasterDiscardANonlandCardOfTheTargetAndLoseTwoLife checks "Target player reveals their hand. You choose a nonland card from it.
// That player discards that card. You lose 2 life.".
func TestThoughtseizeHasItsCasterDiscardANonlandCardOfTheTargetAndLoseTwoLife(t *testing.T) {
	t.Parallel()

	asked := new([]choices.Choice)
	g := mustGameChoosingAt(t, discardRecorder{asked: asked}, engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players: []engine.PlayerStart{
			{Life: 20, Hand: []string{"Thoughtseize"}},
			{Life: 20, Hand: []string{"Grizzly Bears", "Hill Giant", "Forest"}},
		},
		Battlefield: []engine.Permanent{{Card: "Swamp"}},
	})

	if err := g.CastSpell(0, g.Hand(0)[0], engine.CastChoices{Targets: [][]model.Target{{{Player: 1}}}}); err != nil {
		t.Fatalf("CastSpell(0, Thoughtseize) returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)

	if len(*asked) != 1 || (*asked)[0].Player != 0 || len((*asked)[0].Options) != 2 {
		t.Errorf("the discards asked were %+v, want one, of player 0 choosing among the 2 nonland cards", *asked)
	}
	if got, want := names(g, g.Graveyard(1)), []string{"Hill Giant"}; !slices.Equal(got, want) {
		t.Errorf("Graveyard(1) = %q, want %q", got, want)
	}
	if mustPlayer(t, g, 0).Life != 18 || mustPlayer(t, g, 1).Life != 20 {
		t.Errorf("Player(0).Life, Player(1).Life = %d, %d, want 18, 20", mustPlayer(t, g, 0).Life, mustPlayer(t, g, 1).Life)
	}
}

// TestThoughtseizeMayTargetItsCaster checks "Target player": its caster may be that player, discarding a card of their own hand and losing the 2 life.
func TestThoughtseizeMayTargetItsCaster(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players: []engine.PlayerStart{
			{Life: 20, Hand: []string{"Thoughtseize", "Hill Giant"}},
			{Life: 20},
		},
		Battlefield: []engine.Permanent{{Card: "Swamp"}},
	})

	if err := g.CastSpell(0, g.Hand(0)[0], engine.CastChoices{Targets: [][]model.Target{{{Player: 0}}}}); err != nil {
		t.Fatalf("CastSpell(0, Thoughtseize) returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)

	if got := names(g, g.Graveyard(0)); !slices.Contains(got, "Hill Giant") || mustPlayer(t, g, 0).Life != 18 {
		t.Errorf("Graveyard(0) = %q, Player(0).Life = %d, want Hill Giant in it and 18", got, mustPlayer(t, g, 0).Life)
	}
}
