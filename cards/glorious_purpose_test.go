package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// gloriousPurposeStart is a start of Kang's controller's main phase with Glorious Purpose holding the plan counters, and the cards in their library from the bottom up.
func gloriousPurposeStart(plan int, library []string, others ...string) engine.Start {
	s := engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players: []engine.PlayerStart{{Life: 20, Library: engine.NewLibrary(library...)}, {Life: 20}},
		Battlefield: []engine.Permanent{
			{Card: "Kang, Temporal Tyrant"}, {Card: "Glorious Purpose", Counters: model.CountersOf(model.CounterKindPlan, plan)},
		},
	}
	for _, name := range others {
		s.Battlefield = append(s.Battlefield, engine.Permanent{Card: name})
	}
	return s
}

// TestGloriousPurposeCountsEachCreatureYouControlConniving checks "Whenever a creature you control connives, put a +1/+1 counter on that creature and a plan counter on
// this enchantment.".
func TestGloriousPurposeCountsEachCreatureYouControlConniving(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, gloriousPurposeStart(0, []string{"Forest"}))

	mustAttackWithFirstAndResolve(t, g)

	if got := mustPermanentNamed(t, g, 0, "Kang, Temporal Tyrant").Counters.Of(model.CounterKindPlusOnePlusOne); got != 1 {
		t.Errorf("+1/+1 counters on Kang = %d, want 1", got)
	}
	if got := mustPermanentNamed(t, g, 0, "Glorious Purpose").Counters.Of(model.CounterKindPlan); got != 1 {
		t.Errorf("plan counters = %d, want 1", got)
	}
}

// TestGloriousPurposeIsSacrificedForTheTopFourCardsOnTheSixthPlanCounter checks "When the sixth plan counter is put on this enchantment, sacrifice it. If you do, exile the
// top four cards of your library. You may cast any number of spells from among them without paying their mana costs. Put the rest into your hand.": both creatures are cast
// and the Forest goes to the hand. With Vorinclex the counters go from 5 to 7, past the sixth (122.7).
func TestGloriousPurposeIsSacrificedForTheTopFourCardsOnTheSixthPlanCounter(t *testing.T) {
	t.Parallel()

	for name, others := range map[string][]string{"the_sixth": nil, "past_the_sixth": {"Vorinclex, Monstrous Raider"}} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			// Kang connives the Island away, the top card.
			g := mustGameAt(t, gloriousPurposeStart(5, []string{"Forest", "Grizzly Bears", "Sol Ring", "Hill Giant", "Island"}, others...))

			mustAttackWithFirstAndResolve(t, g)

			permanents := names(g, g.Permanents(0))
			for _, want := range []string{"Grizzly Bears", "Sol Ring", "Hill Giant"} {
				if !slices.Contains(permanents, want) {
					t.Errorf("Permanents(0) = %q, want %s cast", permanents, want)
				}
			}
			if slices.Contains(permanents, "Glorious Purpose") {
				t.Errorf("Permanents(0) = %q, want Glorious Purpose sacrificed", permanents)
			}
			if got := names(g, g.Hand(0)); !slices.Equal(got, []string{"Forest"}) {
				t.Errorf("Hand(0) = %q, want the Forest", got)
			}
		})
	}
}

// TestGloriousPurposeStaysPastItsSixthPlanCounter checks "the sixth plan counter is put" (122.7): the seventh is not it.
func TestGloriousPurposeStaysPastItsSixthPlanCounter(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, gloriousPurposeStart(6, []string{"Forest"}))

	mustAttackWithFirstAndResolve(t, g)

	if got := mustPermanentNamed(t, g, 0, "Glorious Purpose").Counters.Of(model.CounterKindPlan); got != 7 {
		t.Errorf("plan counters = %d, want 7", got)
	}
}

// TestGloriousPurposeDoesntCountAnOpponentsCreatureConniving checks "a creature you control": Kang is player 1's, and connives for his own counter alone.
func TestGloriousPurposeDoesntCountAnOpponentsCreatureConniving(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, engine.Start{
		Turn: 3, Active: 1, Step: model.StepPrecombatMain,
		Players:     []engine.PlayerStart{{Life: 20}, {Life: 20, Library: engine.NewLibrary("Grizzly Bears")}},
		Battlefield: []engine.Permanent{{Card: "Kang, Temporal Tyrant", Owner: 1, EnteredUnder: 1}, {Card: "Glorious Purpose"}},
	})
	kang := g.Permanents(1)[0]
	mustPassTo(t, g, 3, model.StepDeclareAttackers)

	if err := g.DeclareAttackers(1, []model.Attack{{Attacker: kang, Defender: 0}}); err != nil {
		t.Fatalf("DeclareAttackers(1, Kang) returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)

	plan := mustPermanentNamed(t, g, 0, "Glorious Purpose").Counters.Of(model.CounterKindPlan)
	if counters := mustPermanentNamed(t, g, 1, "Kang, Temporal Tyrant").Counters.Of(model.CounterKindPlusOnePlusOne); plan != 0 || counters != 1 {
		t.Errorf("plan counters = %d, +1/+1 counters on Kang = %d, want 0 and 1", plan, counters)
	}
}
