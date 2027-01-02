package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestAnointedProcessionDoublesTheTokensYouCreate checks "If an effect would create one or more tokens under your control, it creates twice that many of those
// tokens instead.": two Processions make four times as many, and another player's create none for you.
func TestAnointedProcessionDoublesTheTokensYouCreate(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		processions []string
		opponents   []string
		zombies     int
	}{
		{processions: []string{"Anointed Procession"}, zombies: 4},
		{processions: []string{"Anointed Procession", "Anointed Procession"}, zombies: 8},
		{opponents: []string{"Anointed Procession"}, zombies: 2},
	} {
		g := mustGameAt(t, mainPhase([]string{"Moan of the Unhallowed"}, append(with(theirs(tc.opponents...), "Swamp", "Swamp", "Swamp", "Swamp"), permanentsNamed(tc.processions...)...)...))

		mustCastAndResolve(t, g, "Moan of the Unhallowed")

		if got := countNamed(g, 0, "Zombie Token"); got != tc.zombies {
			t.Errorf("with %d of yours and %d of theirs, %d Zombie tokens, want %d", len(tc.processions), len(tc.opponents), got, tc.zombies)
		}
	}
}

// TestAnointedProcessionDoublesOnlyTheTokensCreatedUnderItsControllersControl checks "under your control" when an effect has each player create tokens
// (Koloth, Tribble Hunter): the player with the Procession creates four Tribbles, and the others two.
func TestAnointedProcessionDoublesOnlyTheTokensCreatedUnderItsControllersControl(t *testing.T) {
	t.Parallel()

	s := searchStart("Beast Within")
	s.Players = append(s.Players, engine.PlayerStart{Life: 20, Library: engine.NewLibrary("Island")})
	s.Battlefield = append(s.Battlefield, engine.Permanent{Card: "Koloth, Tribble Hunter"}, engine.Permanent{Card: "Anointed Procession", Owner: 1, EnteredUnder: 1})
	g := mustGameAt(t, s)

	mustPassTo(t, g, 3, model.StepEnd)
	mustResolveStack(t, g)

	for p, want := range []int{2, 4, 2} {
		if got := countNamed(g, model.PlayerID(p), "Tribble Token"); got != want {
			t.Errorf("player %d has %d Tribble tokens, want %d", p, got, want)
		}
	}
}

// TestAnointedProcessionDoublesTheTokenOfMyriad checks myriad (702.116a) against the doubler: each of the two other opponents is attacked by two copies.
func TestAnointedProcessionDoublesTheTokenOfMyriad(t *testing.T) {
	t.Parallel()

	s := battlefrontStart("Goldlust Triad")
	s.Battlefield = []engine.Permanent{{Card: "Goldlust Triad"}, {Card: "Anointed Procession"}}
	s.Players = append(s.Players, engine.PlayerStart{Life: 20, Library: engine.NewLibrary("Island")})
	g := mustGameChoosingAt(t, copyingForEveryone{}, s)
	mustPassTo(t, g, 3, model.StepBeginningOfCombat)
	passRound(t, g)
	attacks := []model.Attack{{Attacker: g.Permanents(0)[0], Defender: 1}}
	if err := g.DeclareAttackers(0, attacks); err != nil {
		t.Fatalf("DeclareAttackers(0, %+v) returned unexpected error: %v", attacks, err)
	}
	mustPassTo(t, g, 3, model.StepPostcombatMain)

	if got, want := []int{mustPlayer(t, g, 1).Life, mustPlayer(t, g, 2).Life, mustPlayer(t, g, 3).Life}, []int{16, 12, 12}; !slices.Equal(got, want) {
		t.Errorf("life totals of the opponents = %v, want %v", got, want)
	}
}
