package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/engine/choices"
	"mtg-engine/model"
)

// TestFieryTemperDiscardedToPayACostIsCastForItsMadnessCost checks 702.35a: Fiery Temper, discarded to pay for Thrill of Possibility, is cast for {R} and deals
// 3 damage.
func TestFieryTemperDiscardedToPayACostIsCastForItsMadnessCost(t *testing.T) {
	t.Parallel()

	g := mustGameChoosingAt(t, atOpponent{}, engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players: []engine.PlayerStart{
			{Life: 20, Hand: []string{"Thrill of Possibility", "Fiery Temper"}, Library: engine.NewLibrary("Island", "Island")},
			{Life: 20, Library: engine.NewLibrary("Island")},
		},
		Battlefield: []engine.Permanent{{Card: "Mountain"}, {Card: "Mountain"}, {Card: "Mountain"}},
	})

	if err := g.CastSpell(0, g.Hand(0)[0], engine.CastChoices{Paid: []model.ObjectID{g.Hand(0)[1]}}); err != nil {
		t.Fatalf("CastSpell(0, Thrill of Possibility) returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)

	if got := mustPlayer(t, g, 1).Life; got != 17 {
		t.Errorf("Player(1).Life = %d, want 17", got)
	}
	if got := names(g, g.Graveyard(0)); !slices.Contains(got, "Fiery Temper") || len(g.Exile()) != 0 {
		t.Errorf("Graveyard(0) = %q, Exile() = %q, want Fiery Temper in the graveyard", got, names(g, g.Exile()))
	}
}

// atOpponent is a chooser whose players aim at player 1 and otherwise choose as [engine.DefaultChooser] does.
type atOpponent struct{ engine.DefaultChooser }

func (p atOpponent) Choose(v engine.PlayerView, c choices.Choice) (chosen []int, now bool) {
	if c.Purpose.Action == model.ActionTarget {
		return []int{slices.IndexFunc(c.Options, func(o choices.Option) bool { return o.Kind == choices.OptionKindPlayer && o.Player == 1 })}, true
	}
	return p.DefaultChooser.Choose(v, c)
}
