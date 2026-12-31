package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestDackFaydenGivesEachOpponentOneGoadedCreatureOfYourLibrary checks "reveal cards from the top of your library until you reveal X creature cards, where X is the
// number of opponents you have. Put those creature cards onto the battlefield, then shuffle. They're goaded for the rest of the game. For each of those permanents,
// choose a different opponent. Each opponent gains control of the permanent for which they were chosen.", with two opponents.
func TestDackFaydenGivesEachOpponentOneGoadedCreatureOfYourLibrary(t *testing.T) {
	t.Parallel()

	s := mainPhase([]string{"Dack Fayden, Helping Hand"}, lands("Plains", 6)...)
	s.Players[0].Library = engine.NewLibrary("Plains", "Forest", "Grizzly Bears", "Island", "Hill Giant", "Mountain")
	s.Players = append(s.Players, engine.PlayerStart{Life: 20, Library: engine.NewLibrary("Forest", "Forest")})
	s.Players[1].Library = engine.NewLibrary("Forest", "Forest")
	g := mustGameAt(t, s)

	mustCastAndResolve(t, g, "Dack Fayden, Helping Hand")

	if got := len(g.Library(0)); got != 4 {
		t.Errorf("len(Library(0)) = %d, want the four cards but the two creatures", got)
	}
	theirs := append(names(g, g.Permanents(1)), names(g, g.Permanents(2))...)
	if len(g.Permanents(1)) != 1 || len(g.Permanents(2)) != 1 || theirs[0] == theirs[1] {
		t.Fatalf("players 1 and 2 control %q and %q, want one of the two creatures each", names(g, g.Permanents(1)), names(g, g.Permanents(2)))
	}

	// Goaded for the rest of the game: still so on the turn of player 1 after their next one.
	for _, turn := range []int{4, 5, 7} {
		p := model.PlayerID(turn % 3)
		mustPassTo(t, g, turn, model.StepDeclareAttackers)
		creature := g.Permanents(p)[0]
		if err := g.DeclareAttackers(p, nil); err == nil {
			t.Fatalf("turn %d: DeclareAttackers(%d, nothing) returned no error, want the goaded creature to attack", turn, p)
		}
		if err := g.DeclareAttackers(p, []model.Attack{{Attacker: creature, Defender: 0}}); err == nil {
			t.Fatalf("turn %d: DeclareAttackers(%d, player 0) returned no error, want a player other than the goader", turn, p)
		}
		mustDeclareAttackersOf(t, g, p, model.Attack{Attacker: creature, Defender: 3 - p})
	}
}
