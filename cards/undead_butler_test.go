package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestUndeadButlerMillsThreeAsItEnters checks "When this creature enters, mill three cards.".
func TestUndeadButlerMillsThreeAsItEnters(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mainPhase([]string{"Undead Butler"}, swamps(2)...))

	mustCastAndResolve(t, g, "Undead Butler")

	if got := len(g.Graveyard(0)); got != 3 {
		t.Errorf("Graveyard(0) has %d cards, want 3", got)
	}
	if got := len(g.Graveyard(1)); got != 0 {
		t.Errorf("Graveyard(1) has %d cards, want the opponent to mill none", got)
	}
}

// TestUndeadButlerIsExiledAsItDiesToReturnACreatureCard checks "When this creature dies, you may exile it. When you do, return target creature card from your
// graveyard to your hand.": declined, it stays in the graveyard and returns nothing.
func TestUndeadButlerIsExiledAsItDiesToReturnACreatureCard(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name            string
		chooser         engine.Chooser
		hand, graveyard []string
		exiled          []string
	}{
		{"exiled", nil, []string{"Hill Giant"}, []string{"Rout"}, []string{"Undead Butler"}},
		{"declined", decliner{declined: []model.Action{model.ActionExile}}, nil, []string{"Hill Giant", "Rout", "Undead Butler"}, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			s := routStart(permanentsNamed("Undead Butler")...)
			s.Players[0].Graveyard = []string{"Hill Giant"}
			s.Players[1].Graveyard = []string{"Grizzly Bears"}
			g := mustGameChoosingAt(t, tc.chooser, s)

			mustCastAndResolve(t, g, "Rout")

			if got := names(g, g.Hand(0)); !slices.Equal(got, tc.hand) {
				t.Errorf("Hand(0) = %q, want %q", got, tc.hand)
			}
			if got := slices.Sorted(slices.Values(names(g, g.Graveyard(0)))); !slices.Equal(got, tc.graveyard) {
				t.Errorf("Graveyard(0) = %q, want %q", got, tc.graveyard)
			}
			if got := names(g, g.Exile()); !slices.Equal(got, tc.exiled) {
				t.Errorf("Exile() = %q, want %q", got, tc.exiled)
			}
			if got := names(g, g.Graveyard(1)); !slices.Equal(got, []string{"Grizzly Bears"}) {
				t.Errorf("Graveyard(1) = %q, want the opponent's Bears kept", got)
			}
		})
	}
}

// TestUndeadButlerThatLeftTheGraveyardReturnsNothing checks "When you do": Cemetery Reaper exiles the Butler before its ability resolves, which then
// can't exile it (603.12).
func TestUndeadButlerThatLeftTheGraveyardReturnsNothing(t *testing.T) {
	t.Parallel()

	s := mainPhase([]string{"Go for the Throat"}, with(swamps(5), "Undead Butler", "Cemetery Reaper")...)
	s.Players[0].Graveyard = []string{"Hill Giant"}
	g := mustGameAt(t, s)
	reaper := mustPermanentNamed(t, g, 0, "Cemetery Reaper").ID

	mustCast(t, g, "Go for the Throat", model.TargetObject(mustPermanentNamed(t, g, 0, "Undead Butler").ID))
	passRound(t, g) // the Butler dies, and its ability waits on the stack
	if err := g.ActivateAbility(0, reaper, 1, targetingObject(mustCardIn(t, g, 0, "Undead Butler"))); err != nil {
		t.Fatalf("ActivateAbility(Cemetery Reaper) returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)

	if got := handSize(g); got != 0 {
		t.Errorf("player 0 has %d cards in hand, want none", got)
	}
}

// TestUndeadButlerReturnsNoNoncreatureCard checks "target creature card".
func TestUndeadButlerReturnsNoNoncreatureCard(t *testing.T) {
	t.Parallel()

	s := routStart(permanentsNamed("Undead Butler")...)
	s.Players[0].Graveyard = []string{"Opt"}
	g := mustGameAt(t, s)

	mustCastAndResolve(t, g, "Rout")

	if got := names(g, g.Hand(0)); len(got) != 0 {
		t.Errorf("Hand(0) = %q, want nothing returned", got)
	}
}
