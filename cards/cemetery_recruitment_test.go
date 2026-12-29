package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/model"
)

// TestCemeteryRecruitmentReturnsACreatureCardAndDrawsForAZombie checks "Return target creature card from your graveyard to your hand. If it's a Zombie card,
// draw a card.".
func TestCemeteryRecruitmentReturnsACreatureCardAndDrawsForAZombie(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		card  string
		cards int
	}{
		{"Severed Legion", 2},
		{"Hill Giant", 1},
	} {
		s := mainPhase([]string{"Cemetery Recruitment"}, swamps(2)...)
		s.Players[0].Graveyard = []string{tc.card}
		g := mustGameAt(t, s)

		mustCast(t, g, "Cemetery Recruitment", model.TargetObject(mustCardIn(t, g, 0, tc.card)))
		mustResolveStack(t, g)

		if got := handSize(g); got != tc.cards {
			t.Errorf("returning %s: %d cards in hand, want %d", tc.card, got, tc.cards)
		}
	}
}

// TestCemeteryRecruitmentTargetsACreatureCardOfYourGraveyard checks what it can target.
func TestCemeteryRecruitmentTargetsACreatureCardOfYourGraveyard(t *testing.T) {
	t.Parallel()

	s := mainPhase([]string{"Cemetery Recruitment"}, swamps(2)...)
	s.Players[0].Graveyard = []string{"Hill Giant", "Island"}
	s.Players[1].Graveyard = []string{"Grizzly Bears"}
	g := mustGameAt(t, s)

	if got := targetNames(g, g.Hand(0)[0]); !slices.Equal(got, []string{"Hill Giant"}) {
		t.Errorf("targets = %q, want Hill Giant", got)
	}
}
