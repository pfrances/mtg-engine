package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestStaffOfTheStorytellerCountsTheTokenItEntersWith checks "When this artifact enters, create a 1/1 white Spirit creature token with flying"
// and "Whenever you create one or more creature tokens, put a story counter on this artifact" (111.2).
func TestStaffOfTheStorytellerCountsTheTokenItEntersWith(t *testing.T) {
	t.Parallel()

	g := mustStaffGame(t, 0, []string{"Staff of the Storyteller"})
	mustCastAndResolve(t, g, "Staff of the Storyteller")

	mustPermanentNamed(t, g, 0, "Spirit Token")
	wantStoryCounters(t, g, 1)
}

// TestStaffOfTheStorytellerTriggersOnceForTheTokensCreatedAtOnce checks "one or more" (603.2c): Lingering Souls creates two Spirits at once.
// Then "{W}, {T}, Remove a story counter from this artifact: Draw a card".
func TestStaffOfTheStorytellerTriggersOnceForTheTokensCreatedAtOnce(t *testing.T) {
	t.Parallel()

	g := mustStaffGame(t, 0, []string{"Lingering Souls"}, engine.Permanent{Card: "Staff of the Storyteller"})
	mustCastAndResolve(t, g, "Lingering Souls")

	wantStoryCounters(t, g, 1)
	staff := mustPermanentNamed(t, g, 0, "Staff of the Storyteller")
	if err := g.ActivateAbility(0, staff.ID, 2, engine.CastChoices{}); err != nil {
		t.Fatalf("ActivateAbility(0, Staff of the Storyteller, draw) returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)
	wantStoryCounters(t, g, 0)
	if got, want := names(g, g.Hand(0)), []string{"Island"}; !slices.Equal(got, want) {
		t.Errorf("Hand(0) = %q, want %q", got, want)
	}
}

// TestStaffOfTheStorytellerCountsOnlyYourCreatureTokens checks "you create one or more creature tokens": neither the Lander token Galactic Wayfarer
// has its controller create, which is no creature, nor the Spirits of an opponent's Lingering Souls puts a counter on it.
func TestStaffOfTheStorytellerCountsOnlyYourCreatureTokens(t *testing.T) {
	t.Parallel()

	t.Run("noncreature_token", func(t *testing.T) {
		t.Parallel()

		g := mustStaffGame(t, 0, []string{"Galactic Wayfarer"}, engine.Permanent{Card: "Staff of the Storyteller"})
		mustCastAndResolve(t, g, "Galactic Wayfarer")

		mustPermanentNamed(t, g, 0, "Lander Token")
		wantStoryCounters(t, g, 0)
	})
	t.Run("opponents_tokens", func(t *testing.T) {
		t.Parallel()

		g := mustStaffGame(t, 1, nil, engine.Permanent{Card: "Staff of the Storyteller"})
		if err := g.CastSpell(1, g.Hand(1)[0], engine.CastChoices{}); err != nil {
			t.Fatalf("CastSpell(1, Lingering Souls) returned unexpected error: %v", err)
		}
		mustResolveStack(t, g)

		mustPermanentNamed(t, g, 1, "Spirit Token")
		wantStoryCounters(t, g, 0)
	})
}

// mustStaffGame is a game in the active player's main phase, in which player 0 has the cards in hand and player 1 Lingering Souls, each with four Plains and a Forest,
// and player 0 has what is given on the battlefield besides.
func mustStaffGame(t *testing.T, active model.PlayerID, hand []string, permanents ...engine.Permanent) *engine.Game {
	t.Helper()

	for _, name := range []string{"Plains", "Plains", "Plains", "Plains", "Forest"} {
		permanents = append(permanents, engine.Permanent{Card: name}, engine.Permanent{Card: name, Owner: 1, EnteredUnder: 1})
	}
	return mustGameAt(t, engine.Start{
		Turn: 2, Active: active, Step: model.StepPrecombatMain,
		Players: []engine.PlayerStart{
			{Life: 20, Hand: hand, Library: engine.NewLibrary("Island", "Island")},
			{Life: 20, Hand: []string{"Lingering Souls"}, Library: engine.NewLibrary("Island", "Island")},
		},
		Battlefield: permanents,
	})
}

// wantStoryCounters checks the number of story counters on player 0's Staff of the Storyteller.
func wantStoryCounters(t *testing.T, g *engine.Game, want int) {
	t.Helper()

	staff := mustPermanentNamed(t, g, 0, "Staff of the Storyteller")
	if got := staff.Counters.Of(model.CounterKindStory); got != want {
		t.Errorf("story counters = %d, want %d", got, want)
	}
}
