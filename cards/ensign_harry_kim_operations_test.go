package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestEnsignHarryKimGrowsWhenAStrongerCreatureEnters checks "Whenever another creature you control enters, if it has greater power than Ensign Kim, put a +1/+1 counter on Ensign Kim.".
func TestEnsignHarryKimGrowsWhenAStrongerCreatureEnters(t *testing.T) {
	t.Parallel()

	for entering, want := range map[string]int{"Grizzly Bears": 1, "Llanowar Elves": 0} {
		g := mustGameAt(t, engine.Start{
			Turn: 3, Step: model.StepPrecombatMain,
			Players:     []engine.PlayerStart{{Life: 20, Hand: []string{entering}}, {Life: 20}},
			Battlefield: append(permanentsNamed("Forest", "Forest"), engine.Permanent{Card: "Ensign Harry Kim, Operations"}),
		})

		mustCast(t, g, entering)
		mustResolveStack(t, g)

		if got := mustPermanentNamed(t, g, 0, "Ensign Harry Kim, Operations").Counters.Of(model.CounterKindPlusOnePlusOne); got != want {
			t.Errorf("%s entering: +1/+1 counters = %d, want %d", entering, got, want)
		}
	}
}

// TestEnsignHarryKimRemovesTwoPlusOneCountersToDraw checks "{2}, Remove two +1/+1 counters from among creatures you control: Draw a card.": counters of another kind don't pay it.
func TestEnsignHarryKimRemovesTwoPlusOneCountersToDraw(t *testing.T) {
	t.Parallel()

	for name, tc := range map[string]struct {
		bears model.Counters
		paid  bool
	}{
		"one +1/+1 on each":        {bears: model.CountersOf(model.CounterKindPlusOnePlusOne, 1), paid: true},
		"charge counters on Bears": {bears: model.CountersOf(model.CounterKindCharge, 3)},
	} {
		g := mustGameAt(t, engine.Start{
			Turn: 3, Step: model.StepPrecombatMain,
			Players: []engine.PlayerStart{{Life: 20, Library: engine.NewLibrary("Forest")}, {Life: 20}},
			Battlefield: append(permanentsNamed("Island", "Island"),
				engine.Permanent{Card: "Ensign Harry Kim, Operations", Counters: model.CountersOf(model.CounterKindPlusOnePlusOne, 1)},
				engine.Permanent{Card: "Grizzly Bears", Counters: tc.bears}),
		})
		kim := mustPermanentNamed(t, g, 0, "Ensign Harry Kim, Operations").ID

		err := g.ActivateAbility(0, kim, 1, engine.CastChoices{})
		if (err == nil) != tc.paid {
			t.Fatalf("%s: ActivateAbility(0, Ensign Harry Kim) = %v, want paid %t", name, err, tc.paid)
		}
		mustResolveStack(t, g)

		if got := len(g.Hand(0)); (got == 1) != tc.paid {
			t.Errorf("%s: len(Hand(0)) = %d, want the draw only if paid", name, got)
		}
	}
}

// TestEnsignHarryKimCountsOnlyYourCreatures checks "another creature you control" and "creatures you control": an opponent's stronger creature entering gives no counter,
// and an opponent's counters pay nothing.
func TestEnsignHarryKimCountsOnlyYourCreatures(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, engine.Start{
		Turn: 3, Active: 1, Step: model.StepPrecombatMain,
		Players: []engine.PlayerStart{{Life: 20, Library: engine.NewLibrary("Island")}, {Life: 20, Hand: []string{"Grizzly Bears"}}},
		Battlefield: []engine.Permanent{
			{Card: "Ensign Harry Kim, Operations"}, {Card: "Island"}, {Card: "Island"},
			{Card: "Forest", Owner: 1, EnteredUnder: 1}, {Card: "Forest", Owner: 1, EnteredUnder: 1},
			{Card: "Llanowar Elves", Owner: 1, EnteredUnder: 1, Counters: model.CountersOf(model.CounterKindPlusOnePlusOne, 2)},
		},
	})

	if err := g.CastSpell(1, g.Hand(1)[0], engine.CastChoices{}); err != nil {
		t.Fatalf("CastSpell(1, Grizzly Bears) returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)
	kim := mustPermanentNamed(t, g, 0, "Ensign Harry Kim, Operations")
	if got := kim.Counters.Of(model.CounterKindPlusOnePlusOne); got != 0 {
		t.Errorf("an opponent's Bears entered: +1/+1 counters = %d, want 0", got)
	}

	mustPass(t, g, 1)
	if err := g.ActivateAbility(0, kim.ID, 1, engine.CastChoices{}); err == nil {
		t.Errorf("ActivateAbility(0, Ensign Harry Kim) paid with an opponent's counters, want an error")
	}
}
