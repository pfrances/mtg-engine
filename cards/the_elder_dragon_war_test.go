package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/engine/choices"
	"mtg-engine/model"
)

// discardingAll chooses the greatest number of cards to discard.
type discardingAll struct{}

func (discardingAll) Choose(v engine.PlayerView, c choices.Choice) ([]int, bool) {
	if c.Purpose.Action == model.ActionDiscard && c.Options[0].Kind == choices.OptionKindNumber {
		return []int{len(c.Options) - 1}, true
	}
	return engine.DefaultChooser{}.Choose(v, c)
}

// TestTheElderDragonWarDamagesEachCreatureAndEachOpponent checks chapter I, "This Saga deals 2 damage to each creature and each opponent".
func TestTheElderDragonWarDamagesEachCreatureAndEachOpponent(t *testing.T) {
	t.Parallel()

	s := mainPhase([]string{"The Elder Dragon War"}, append(with(lands("Mountain", 4), "Grizzly Bears", "Grave Titan"), opponents("Grizzly Bears")...)...)
	g := mustGameAt(t, s)

	mustCastFromHandAndResolve(t, g)
	mustResolveStack(t, g)

	if got := countNamed(g, 0, "Grizzly Bears") + countNamed(g, 1, "Grizzly Bears"); got != 0 {
		t.Errorf("Grizzly Bears left = %d, want none", got)
	}
	if got := mustPermanentNamed(t, g, 0, "Grave Titan").Damage; got != 2 {
		t.Errorf("damage on the Grave Titan = %d, want 2", got)
	}
	if got, want := [2]int{mustPlayer(t, g, 0).Life, mustPlayer(t, g, 1).Life}, [2]int{20, 18}; got != want {
		t.Errorf("life = %v, want %v", got, want)
	}
}

// TestTheElderDragonWarDrawsAsManyCardsAsItDiscards checks chapter II, "Discard any number of cards, then draw that many cards".
func TestTheElderDragonWarDrawsAsManyCardsAsItDiscards(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		chooser   engine.Chooser
		discarded int
	}{
		{name: "all", chooser: discardingAll{}, discarded: 3},
		{name: "none", chooser: engine.DefaultChooser{}, discarded: 0},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			g := mustGameChoosingAt(t, tc.chooser, elderDragonWarUpkeep(1))

			mustPassTo(t, g, 3, model.StepPrecombatMain)
			mustResolveStack(t, g)

			// The hand is the two Grizzly Bears and the card drawn in the draw step.
			if got := len(g.Graveyard(0)); got != tc.discarded {
				t.Errorf("cards discarded = %d, want %d", got, tc.discarded)
			}
			if got := len(g.Hand(0)); got != 3 {
				t.Errorf("cards in hand = %d, want 3", got)
			}
		})
	}
}

// TestTheElderDragonWarCreatesADragon checks chapter III, "Create a 4/4 red Dragon creature token with flying".
func TestTheElderDragonWarCreatesADragon(t *testing.T) {
	t.Parallel()

	g := mustGameChoosingAt(t, engine.DefaultChooser{}, elderDragonWarUpkeep(2))

	mustPassTo(t, g, 3, model.StepPrecombatMain)
	mustResolveStack(t, g)

	dragon := mustPermanentNamed(t, g, 0, "Dragon Token")
	if dragon.Power != 4 || dragon.Toughness != 4 || !dragon.Keywords.Has(model.KeywordFlying) {
		t.Errorf("the Dragon is %d/%d with %v, want 4/4 with flying", dragon.Power, dragon.Toughness, dragon.Keywords)
	}
}

// elderDragonWarUpkeep is the upkeep of player 0 with the Saga at that many lore counters, and two Grizzly Bears in hand.
func elderDragonWarUpkeep(lore int) engine.Start {
	library := []string{"Island", "Island", "Island", "Island", "Island", "Island"}
	return engine.Start{
		Turn: 3, Step: model.StepUpkeep,
		Players:     []engine.PlayerStart{{Life: 20, Library: engine.NewLibrary(library...), Hand: []string{"Grizzly Bears", "Grizzly Bears"}}, {Life: 20, Library: engine.NewLibrary(library...)}},
		Battlefield: []engine.Permanent{{Card: "The Elder Dragon War", Counters: model.CountersOf(model.CounterKindLore, lore)}},
	}
}
