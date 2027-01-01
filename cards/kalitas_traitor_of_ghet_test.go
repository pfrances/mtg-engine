package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/model"
)

// TestKalitasExilesTheNontokenCreaturesAnOpponentControlsThatWouldDie checks "If a nontoken creature an opponent controls would die, instead exile that card and
// create a 2/2 black Zombie creature token.", as Kalitas is destroyed with them (Wrath of God): neither a creature of yours nor a token of theirs. The Zombies
// are created as it applies, and Anointed Procession doubles them (614.16).
func TestKalitasExilesTheNontokenCreaturesAnOpponentControlsThatWouldDie(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		others  []string
		zombies int
	}{
		{zombies: 2},
		{others: []string{"Anointed Procession"}, zombies: 4},
	} {
		board := with(theirs("Grizzly Bears", "Hill Giant", "Grizzly Bears"), "Plains", "Plains", "Plains", "Plains", "Kalitas, Traitor of Ghet", "Grizzly Bears")
		board[len(board)-1].Card, board[len(board)-1].TokenCopyOf = "", board[len(board)-1].Card // their second Bears
		g := mustGameAt(t, mainPhase([]string{"Wrath of God"}, append(board, permanentsNamed(tc.others...)...)...))

		mustCastAndResolve(t, g, "Wrath of God")

		exiled := names(g, g.Exile())
		slices.Sort(exiled)
		if want := []string{"Grizzly Bears", "Hill Giant"}; !slices.Equal(exiled, want) {
			t.Errorf("Exile() = %v, want %v", exiled, want)
		}
		if got := countNamed(g, 0, "Zombie Token"); got != tc.zombies {
			t.Errorf("with %v: %d Zombie tokens, want %d", tc.others, got, tc.zombies)
		}
		if got := names(g, g.Graveyard(0)); !slices.Contains(got, "Kalitas, Traitor of Ghet") || !slices.Contains(got, "Grizzly Bears") {
			t.Errorf("Graveyard(0) = %v, want Kalitas and your Grizzly Bears", got)
		}
	}
}

// TestKalitasSacrificesAnotherVampireOrZombieForTwoCounters checks "{2}{B}, Sacrifice another Vampire or Zombie: Put two +1/+1 counters on Kalitas.", neither
// Kalitas itself nor a Bear.
func TestKalitasSacrificesAnotherVampireOrZombieForTwoCounters(t *testing.T) {
	t.Parallel()

	start := mainPhase(nil, with(swamps(3), "Kalitas, Traitor of Ghet", "Severed Legion", "Welcoming Vampire", "Grizzly Bears")...)

	for _, name := range []string{"Severed Legion", "Welcoming Vampire"} {
		g := mustGameAt(t, start)

		mustActivate(t, g, "Kalitas, Traitor of Ghet", 1, sacrificing(mustPermanentNamed(t, g, 0, name).ID))
		mustResolveStack(t, g)

		if got := mustPermanentNamed(t, g, 0, "Kalitas, Traitor of Ghet").Counters.Of(model.CounterKindPlusOnePlusOne); got != 2 {
			t.Errorf("sacrificing %s: +1/+1 counters on Kalitas = %d, want 2", name, got)
		}
	}

	for _, name := range []string{"Kalitas, Traitor of Ghet", "Grizzly Bears"} {
		g := mustGameAt(t, start)
		kalitas := mustPermanentNamed(t, g, 0, "Kalitas, Traitor of Ghet").ID
		if err := g.ActivateAbility(0, kalitas, 1, sacrificing(mustPermanentNamed(t, g, 0, name).ID)); err == nil {
			t.Errorf("ActivateAbility(sacrificing %s) returned no error, want one: another Vampire or Zombie", name)
		}
	}
}

// TestKalitasLeavesACreatureCardThatDoesNotDie checks "would die" against a creature card an opponent discards (Mind Rot): it goes to their graveyard from their
// hand, so it didn't die (700.4).
func TestKalitasLeavesACreatureCardThatDoesNotDie(t *testing.T) {
	t.Parallel()

	s := mainPhase([]string{"Mind Rot"}, with(swamps(3), "Kalitas, Traitor of Ghet")...)
	s.Players[1].Hand = []string{"Grizzly Bears", "Hill Giant"}
	g := mustGameAt(t, s)

	mustCast(t, g, "Mind Rot", model.TargetPlayer(1))
	mustResolveStack(t, g)

	if got := len(g.Graveyard(1)); got != 2 || countNamed(g, 0, "Zombie Token") != 0 {
		t.Errorf("Graveyard(1) holds %d cards with %d Zombie tokens, want both cards and none", got, countNamed(g, 0, "Zombie Token"))
	}
}
