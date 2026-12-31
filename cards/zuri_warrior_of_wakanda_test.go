package cards_test

import (
	"testing"

	"mtg-engine/model"
)

// TestZuriCountersYourCreaturesForABigArtifactSpell checks "Whenever you cast an artifact spell with mana value 4 or greater, put a +1/+1 counter on each
// creature you control.".
func TestZuriCountersYourCreaturesForABigArtifactSpell(t *testing.T) {
	t.Parallel()

	for spell, want := range map[string]int{"Hedron Archive": 1, "Mind Stone": 0, "Hill Giant": 0} {
		permanents := with(theirs("Grizzly Bears"), "Zuri, Warrior of Wakanda", "Grizzly Bears")
		g := mustGameAt(t, mainPhase([]string{spell}, append(permanents, lands("Mountain", 6)...)...))

		mustCast(t, g, spell)
		mustResolveStack(t, g)

		for p, names := range [][]string{{"Zuri, Warrior of Wakanda", "Grizzly Bears"}, {"Grizzly Bears"}} {
			for _, name := range names {
				wantOfIt := want
				if p == 1 {
					wantOfIt = 0
				}
				if got := mustPermanentNamed(t, g, model.PlayerID(p), name).Counters.Of(model.CounterKindPlusOnePlusOne); got != wantOfIt {
					t.Errorf("after %s, player %d's %s has %d counters, want %d", spell, p, name, got, wantOfIt)
				}
			}
		}
	}
}

// TestZuriSeesNoArtifactSpellOfAnOpponents checks the "you cast".
func TestZuriSeesNoArtifactSpellOfAnOpponents(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, opponentsTurn("Hedron Archive", []string{"Forest", "Forest", "Forest", "Forest"}, "Zuri, Warrior of Wakanda"))

	mustOpponentCastAndResolve(t, g)

	if got := mustPermanentNamed(t, g, 0, "Zuri, Warrior of Wakanda").Counters.Of(model.CounterKindPlusOnePlusOne); got != 0 {
		t.Errorf("Zuri's counters = %d, want 0", got)
	}
}
