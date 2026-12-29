package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestDiregrafColossusEntersWithACounterForEachZombieCardInYourGraveyard checks "This creature enters with a +1/+1 counter on it for each Zombie card in your
// graveyard.".
func TestDiregrafColossusEntersWithACounterForEachZombieCardInYourGraveyard(t *testing.T) {
	t.Parallel()

	s := mainPhase([]string{"Diregraf Colossus"}, swamps(3)...)
	s.Players[0].Graveyard = []string{"Severed Legion", "Khenra Eternal", "Grizzly Bears"}
	s.Players[1].Graveyard = []string{"Severed Legion"}
	g := mustGameAt(t, s)

	mustCastAndResolve(t, g, "Diregraf Colossus")

	if got := mustPermanentNamed(t, g, 0, "Diregraf Colossus").Counters.Of(model.CounterKindPlusOnePlusOne); got != 2 {
		t.Errorf("Diregraf Colossus has %d +1/+1 counters, want 2", got)
	}
}

// TestDiregrafColossusCreatesATappedZombieAsYouCastAZombieSpell checks "Whenever you cast a Zombie spell, create a tapped 2/2 black Zombie creature token.".
func TestDiregrafColossusCreatesATappedZombieAsYouCastAZombieSpell(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		caster model.PlayerID
		card   string
		tokens int
	}{
		{0, "Severed Legion", 1},
		{0, "Grizzly Bears", 0},
		{1, "Severed Legion", 0},
	} {
		s := mainPhase(nil, with(theirs("Swamp", "Swamp", "Forest"), "Diregraf Colossus", "Swamp", "Swamp", "Forest")...)
		s.Active = tc.caster
		s.Players[tc.caster].Hand = []string{tc.card}
		g := mustGameAt(t, s)

		if err := g.CastSpell(tc.caster, g.Hand(tc.caster)[0], engine.CastChoices{}); err != nil {
			t.Fatalf("CastSpell(%d, %s) returned unexpected error: %v", tc.caster, tc.card, err)
		}
		mustResolveStack(t, g)

		if got, want := tappedOf(t, g, "Zombie Token"), slices.Repeat([]bool{true}, tc.tokens); !slices.Equal(got, want) {
			t.Errorf("player %d casting %s: the Zombie tokens are tapped: %v, want %v", tc.caster, tc.card, got, want)
		}
	}
}
