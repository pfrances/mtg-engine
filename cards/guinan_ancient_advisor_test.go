package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// mustActivateGuinan has player 0 activate "{1}, {T}: Put a +1/+1 counter on each creature you control that entered this turn." and resolves it.
func mustActivateGuinan(t *testing.T, g *engine.Game) {
	t.Helper()

	guinan := mustPermanentNamed(t, g, 0, "Guinan, Ancient Advisor").ID
	if err := g.ActivateAbility(0, guinan, 0, engine.CastChoices{}); err != nil {
		t.Fatalf("ActivateAbility(Guinan) returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)
}

// guinanStart is a start of player 0's main phase with Guinan on the battlefield, the creatures to cast in their hand and lands for them and the ability.
func guinanStart(hand []string, more ...engine.Permanent) engine.Start {
	forest := engine.Permanent{Card: "Forest"}
	return engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players: []engine.PlayerStart{
			{Life: 20, Hand: hand, Library: engine.NewLibrary("Island")},
			{Life: 20, Library: engine.NewLibrary("Island")},
		},
		Battlefield: append([]engine.Permanent{{Card: "Guinan, Ancient Advisor"}, forest, forest, forest, forest, forest, forest}, more...),
	}
}

// TestGuinanPutsACounterOnTheCreaturesThatEnteredThisTurn checks "Put a +1/+1 counter on each creature you control that entered this turn. If you put two or more
// +1/+1 counters on creatures this way, draw a card.": the Grizzly Bears cast this turn gets one and the Hill Giant that was there doesn't, and one counter draws nothing.
func TestGuinanPutsACounterOnTheCreaturesThatEnteredThisTurn(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, guinanStart([]string{"Grizzly Bears"}, engine.Permanent{Card: "Hill Giant"}))
	mustCastFromHandAndResolve(t, g)

	mustActivateGuinan(t, g)

	for name, want := range map[string]int{"Grizzly Bears": 1, "Hill Giant": 0, "Guinan, Ancient Advisor": 0} {
		if got := mustPermanentNamed(t, g, 0, name).Counters.Of(model.CounterKindPlusOnePlusOne); got != want {
			t.Errorf("%s has %d +1/+1 counters, want %d", name, got, want)
		}
	}
	if got := len(g.Hand(0)); got != 0 {
		t.Errorf("Hand(0) has %d cards, want none drawn", got)
	}
}

// TestGuinanDrawsAsSheHasPutTwoCounters checks "If you put two or more +1/+1 counters on creatures this way, draw a card.": two creatures that entered this turn,
// or one that Vorinclex has her put twice as many counters on (614.1, 122.6).
func TestGuinanDrawsAsSheHasPutTwoCounters(t *testing.T) {
	t.Parallel()

	for name, tc := range map[string]struct {
		hand []string
		more []engine.Permanent
	}{
		"two_creatures": {hand: []string{"Grizzly Bears", "Llanowar Elves"}},
		"one_doubled":   {hand: []string{"Grizzly Bears"}, more: []engine.Permanent{{Card: "Vorinclex, Monstrous Raider"}}},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			g := mustGameAt(t, guinanStart(tc.hand, tc.more...))
			for range tc.hand {
				mustCastFromHandAndResolve(t, g)
			}

			mustActivateGuinan(t, g)

			if got := len(g.Hand(0)); got != 1 {
				t.Errorf("Hand(0) has %d cards, want the card drawn", got)
			}
		})
	}
}

// TestGuinanCountsNoCreatureThatCameUnderHerControlAsOneThatEntered checks "that entered this turn": the Hill Giant Act of Treason takes came under her control,
// which isn't entering (400.7).
func TestGuinanCountsNoCreatureThatCameUnderHerControlAsOneThatEntered(t *testing.T) {
	t.Parallel()

	mountain := engine.Permanent{Card: "Mountain"}
	g := mustGameAt(t, guinanStart([]string{"Act of Treason"}, engine.Permanent{Card: "Hill Giant", Owner: 1, EnteredUnder: 1}, mountain, mountain, mountain))
	giant := mustPermanentNamed(t, g, 1, "Hill Giant").ID
	mustCastAt(t, g, giant)

	mustActivateGuinan(t, g)

	if o, _ := g.Object(giant); o.Counters.Of(model.CounterKindPlusOnePlusOne) != 0 {
		t.Errorf("Hill Giant has counters %v, want none", o.Counters)
	}
}

// TestGuinanCountsOnlyTheCountersSheHasPut checks "If you put two or more +1/+1 counters on creatures this way": the one Servant of the Scale entered with isn't
// one of them.
func TestGuinanCountsOnlyTheCountersSheHasPut(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, guinanStart([]string{"Servant of the Scale"}))
	mustCastFromHandAndResolve(t, g)

	mustActivateGuinan(t, g)

	if got := len(g.Hand(0)); got != 0 {
		t.Errorf("Hand(0) has %d cards, want none drawn", got)
	}
}

// TestGuinanPutsNoCounterOnAnOpponentsCreature checks "each creature you control": the Beast that Beast Within gives the opponent entered this turn too.
func TestGuinanPutsNoCounterOnAnOpponentsCreature(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, guinanStart([]string{"Beast Within"}, engine.Permanent{Card: "Sol Ring", Owner: 1, EnteredUnder: 1}))
	mustCastAt(t, g, mustPermanentNamed(t, g, 1, "Sol Ring").ID)

	mustActivateGuinan(t, g)

	if got := mustPermanentNamed(t, g, 1, "Beast Token").Counters.Of(model.CounterKindPlusOnePlusOne); got != 0 {
		t.Errorf("the opponent's Beast has %d +1/+1 counters, want none", got)
	}
}
