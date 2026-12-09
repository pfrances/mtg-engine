package engine_test

import (
	"errors"
	"slices"
	"testing"

	"mtg-engine/engine"
)

// TestRule800_4j_TurnContinuesWithoutTheActivePlayer checks 800.4j: a player who leaves the game during their turn doesn't end it; the turn continues without an active player,
// and priority that would go to them goes to the next player in turn order instead.
func TestRule800_4j_TurnContinuesWithoutTheActivePlayer(t *testing.T) {
	t.Parallel()

	g := mustNewGame(t, 4)
	passAll(g) // player 0 draws from an empty library and loses

	if got, ok := g.PriorityPlayer(); !ok || got != 1 {
		t.Fatalf("PriorityPlayer() in the draw step after player 0 lost = %d, %t, want 1, true", got, ok)
	}
	for range 3 { // the three players left pass
		g.PassPriority()
	}
	if got := g.Step(); got != engine.StepPrecombatMain {
		t.Errorf("Step() after the three remaining players passed = %v, want %v", got, engine.StepPrecombatMain)
	}
	if got, ok := g.PriorityPlayer(); !ok || got != 1 {
		t.Errorf("PriorityPlayer() at the start of %v = %d, %t, want 1, true", g.Step(), got, ok)
	}
}

// TestRule800_4k_PlayerWhoLeftTakesNoMoreTurns checks 800.4k: a turn that a player who has left the game would begin doesn't begin.
func TestRule800_4k_PlayerWhoLeftTakesNoMoreTurns(t *testing.T) {
	t.Parallel()

	g := mustNewGame(t, 4)
	for _, p := range []engine.PlayerID{0, 2, 3} {
		engine.PutOnTopOfLibrary(g, p, "Island", "Island")
	}

	for g.Turn() < 5 {
		passRound(g)
	}
	if got := g.ActivePlayer(); got != 0 {
		t.Fatalf("ActivePlayer() on turn 5 = %d, want 0", got)
	}
	if !g.HasLost(1) {
		t.Fatalf("HasLost(1) = false, want true: player 1 drew from an empty library on turn 2")
	}

	for g.Turn() < 6 {
		passRound(g)
	}
	if got := g.ActivePlayer(); got != 2 {
		t.Errorf("ActivePlayer() on turn 6 = %d, want 2: player 1 has left the game", got)
	}
}

// TestRule104_2a_LastPlayerInTheGameWins checks 104.2a: a player still in the game wins once all of their opponents have left it.
func TestRule104_2a_LastPlayerInTheGameWins(t *testing.T) {
	t.Parallel()

	g := mustNewGame(t, 4)
	engine.PutOnTopOfLibrary(g, 0, "Island", "Island")

	for range 4 * 12 { // more than enough steps for players 1, 2 and 3 to reach their draw step
		passRound(g)
	}

	winner, ok := g.Winner()
	if !ok {
		t.Fatalf("Winner() after players 1, 2 and 3 lost = _, false, want 0, true")
	}
	if winner != 0 {
		t.Errorf("Winner() = %d, want 0", winner)
	}
}

// TestRule800_4a_PlayerWhoLeftCantAct checks 800.4: a player who has left the game takes no more actions.
func TestRule800_4a_PlayerWhoLeftCantAct(t *testing.T) {
	t.Parallel()

	g := mustNewGame(t, 4)
	for _, p := range []engine.PlayerID{1, 2, 3} {
		engine.PutOnTopOfLibrary(g, p, "Island")
	}
	island := engine.PutOntoBattlefield(g, 0, "Island")
	hand := engine.PutInHand(g, 0, "Forest", "Opt")
	passAll(g) // player 0 draws from an empty library and loses

	if err := g.TapForMana(0, island, engine.ManaChoice{}); !errors.Is(err, engine.ErrLeftGame) {
		t.Errorf("TapForMana(0, Island) after player 0 lost error = %v, want %v", err, engine.ErrLeftGame)
	}
	passRound(g) // the draw step ends; player 0's main phase goes on without them
	if _, err := g.PlayLand(0, hand[0]); !errors.Is(err, engine.ErrLeftGame) {
		t.Errorf("PlayLand(0, Forest) after player 0 lost error = %v, want %v", err, engine.ErrLeftGame)
	}
	if err := g.CastSpell(0, hand[1], engine.CastChoices{}); !errors.Is(err, engine.ErrLeftGame) {
		t.Errorf("CastSpell(0, Opt) after player 0 lost error = %v, want %v", err, engine.ErrLeftGame)
	}
}

// TestRule800_4a_ObjectsThePlayerOwnsLeaveWithThem checks 800.4a: as soon as a player leaves the game, every object they own leaves it too,
// from the battlefield, the stack, their hand, library and graveyard, and the command zone.
func TestRule800_4a_ObjectsThePlayerOwnsLeaveWithThem(t *testing.T) {
	t.Parallel()

	g := mustNewCommanderGameInMainPhase(t)
	tomb := engine.PutOntoBattlefield(g, 1, "Ancient Tomb")
	engine.PutInHand(g, 1, "Opt", "Opt", "Forest")
	engine.AddMana(g, 1, engine.ColorBlue)
	engine.AddMana(g, 1, engine.ColorBlue)
	engine.SetLife(g, 1, 2)
	g.PassPriority() // player 0
	mustCast(t, g, 1, "Opt")
	passAll(g) // the first Opt resolves into player 1's graveyard, and player 0 receives priority
	g.PassPriority()
	mustCast(t, g, 1, "Opt") // the second Opt stays on the stack

	mustTapForMana(t, g, 1, tomb) // Ancient Tomb deals player 1 their last 2 life

	if !g.HasLost(1) {
		t.Fatalf("HasLost(1) after Ancient Tomb dealt 2 damage at 2 life = false, want true")
	}
	if got := names(g, g.Stack()); len(got) != 0 {
		t.Errorf("Stack() = %q, want empty: player 1's Opt left the game", got)
	}
	if got := permanentNames(g, 1); len(got) != 0 {
		t.Errorf("Permanents(1) = %q, want empty", got)
	}
	if got := names(g, g.Hand(1)); len(got) != 0 {
		t.Errorf("Hand(1) = %q, want empty", got)
	}
	if got := names(g, g.Graveyard(1)); len(got) != 0 {
		t.Errorf("Graveyard(1) = %q, want empty", got)
	}
	if got := g.LibrarySize(1); got != 0 {
		t.Errorf("LibrarySize(1) = %d, want 0", got)
	}
	if got := names(g, g.CommandZone(1)); len(got) != 0 {
		t.Errorf("CommandZone(1) = %q, want empty", got)
	}
}

// TestRule800_4a_PermanentsTheyControlButDontOwnAreExiled checks 800.4a, 110.2: a permanent the player owns leaves the game with them even under another player's control,
// and one they control without owning it is exiled.
func TestRule800_4a_PermanentsTheyControlButDontOwnAreExiled(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	engine.PutOntoBattlefieldOwnedBy(g, 1, 0, "Grizzly Bears")
	engine.PutOntoBattlefieldOwnedBy(g, 0, 1, "Hill Giant")
	engine.SetLife(g, 1, 0)

	g.PassPriority() // state-based actions are checked as player 1 would receive priority

	if !g.HasLost(1) {
		t.Fatalf("HasLost(1) at 0 life = false, want true")
	}
	if got := permanentNames(g, 0); len(got) != 0 {
		t.Errorf("Permanents(0) = %q, want empty: player 1's Grizzly Bears left the game", got)
	}
	if got := permanentNames(g, 1); len(got) != 0 {
		t.Errorf("Permanents(1) = %q, want empty", got)
	}
	if got, want := names(g, g.Exile()), []string{"Hill Giant"}; !slices.Equal(got, want) {
		t.Errorf("Exile() = %q, want %q", got, want)
	}
}

// TestRule800_4a_CreaturesOfAPlayerWhoLeftLeaveCombat checks 800.4a, 506.4: the attacking creatures of a player who leaves the game leave the battlefield with them,
// so they're removed from combat and deal no combat damage.
func TestRule800_4a_CreaturesOfAPlayerWhoLeftLeaveCombat(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	bears := engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
	tomb := engine.PutOntoBattlefield(g, 0, "Ancient Tomb")
	engine.SetLife(g, 0, 2)
	mustReachDeclareAttackers(t, g)
	mustDeclareAttackers(t, g, engine.Attack{Attacker: bears, Defender: 1})

	mustTapForMana(t, g, 0, tomb) // Ancient Tomb deals player 0 their last 2 life
	mustPassUntil(t, g, 1, engine.StepEndOfCombat)

	if !g.HasLost(0) {
		t.Fatalf("HasLost(0) after Ancient Tomb dealt 2 damage at 2 life = false, want true")
	}
	if got := g.Life(1); got != 40 {
		t.Errorf("Life(1) after combat = %d, want 40: player 0's Grizzly Bears left combat with them", got)
	}
}

// TestRule104_1_NoActionsOnceTheGameIsOver checks 104.1: a game ends immediately when a player wins, so not even the winner acts afterward.
func TestRule104_1_NoActionsOnceTheGameIsOver(t *testing.T) {
	t.Parallel()

	g := mustNewGame(t, 2)
	engine.PutOnTopOfLibrary(g, 0, "Island")
	island := engine.PutOntoBattlefield(g, 0, "Island")
	hand := engine.PutInHand(g, 0, "Forest", "Opt")
	for g.ActivePlayer() == 0 || g.Step() != engine.StepDraw {
		passAll(g)
	}
	if winner, ok := g.Winner(); !ok || winner != 0 {
		t.Fatalf("Winner() after player 1 drew from an empty library = %d, %t, want 0, true", winner, ok)
	}

	if err := g.TapForMana(0, island, engine.ManaChoice{}); !errors.Is(err, engine.ErrGameOver) {
		t.Errorf("TapForMana(0, Island) after the game ended error = %v, want %v", err, engine.ErrGameOver)
	}
	if _, err := g.PlayLand(0, hand[0]); !errors.Is(err, engine.ErrGameOver) {
		t.Errorf("PlayLand(0, Forest) after the game ended error = %v, want %v", err, engine.ErrGameOver)
	}
	if err := g.CastSpell(0, hand[1], engine.CastChoices{}); !errors.Is(err, engine.ErrGameOver) {
		t.Errorf("CastSpell(0, Opt) after the game ended error = %v, want %v", err, engine.ErrGameOver)
	}
}

// mustCast has the player cast the named card from their hand.
func mustCast(t *testing.T, g *engine.Game, p engine.PlayerID, name string) {
	t.Helper()

	if err := g.CastSpell(p, inHand(t, g, p, name), engine.CastChoices{}); err != nil {
		t.Fatalf("CastSpell(%d, %s) returned unexpected error: %v", p, name, err)
	}
}

// TestRule704_3_StateBasedActionsAreSimultaneous checks 704.3, 800.4a, 704.5g: state-based actions are performed simultaneously, as a single event.
// Player 1 drops to 0 life as the creature they control but player 2 owns takes lethal damage, so it is destroyed at the same time as player 1 loses:
// it goes to player 2's graveyard instead of being exiled as player 1 leaves the game.
func TestRule704_3_StateBasedActionsAreSimultaneous(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	bears, giant := engine.PutOntoBattlefield(g, 0, "Grizzly Bears"), engine.PutOntoBattlefield(g, 0, "Hill Giant")
	blocker := engine.PutOntoBattlefieldOwnedBy(g, 2, 1, "Grizzly Bears")
	engine.SetLife(g, 1, 2)
	mustReachDeclareAttackers(t, g)
	mustDeclareAttackers(t, g, engine.Attack{Attacker: bears, Defender: 1}, engine.Attack{Attacker: giant, Defender: 1})
	passAll(g)
	mustDeclareBlockers(t, g, 1, engine.Block{Blocker: blocker, Attacker: bears})
	passAll(g) // combat damage: Hill Giant deals player 1 their last 2 life, and Grizzly Bears deal lethal damage to the blocker

	if !g.HasLost(1) {
		t.Fatalf("HasLost(1) after 3 combat damage at 2 life = false, want true")
	}
	if got, want := names(g, g.Graveyard(2)), []string{"Grizzly Bears"}; !slices.Equal(got, want) {
		t.Errorf("Graveyard(2) = %q, want %q: the blocker was destroyed as player 1 lost", got, want)
	}
	if got := names(g, g.Exile()); len(got) != 0 {
		t.Errorf("Exile() = %q, want empty", got)
	}
}

// TestRule800_4a_SpellControlledButNotOwnedIsExiled checks 800.4a: Hostage Taker: a spell the player who left controls but doesn't own, another player's card, is exiled with them.
func TestRule800_4a_SpellControlledButNotOwnedIsExiled(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	engine.PutOntoBattlefield(g, 1, "Grizzly Bears")
	mustCastID(t, g, 0, engine.PutInHand(g, 0, "Hostage Taker")[0], engine.CastChoices{}, U, B, B, B)
	mustResolveStack(t, g)
	var bears engine.ObjectID
	for _, id := range g.Exile() {
		if g.Name(id) == "Grizzly Bears" {
			bears = id
		}
	}
	mustCastID(t, g, 0, bears, engine.CastChoices{}, G, G)
	engine.SetLife(g, 0, 0)
	g.PassPriority() // player 0 loses and leaves

	if !g.HasLost(0) {
		t.Fatal("HasLost(0) = false, want true")
	}
	if got := names(g, g.Stack()); len(got) != 0 {
		t.Errorf("Stack() after player 0 left = %q, want empty", got)
	}
	if got := names(g, g.Exile()); !slices.Contains(got, "Grizzly Bears") {
		t.Errorf("Exile() after player 0 left = %q, want the Grizzly Bears in it", got)
	}
}

// TestRule800_4a_AnEffectOfAPlayerWhoLeftThatIsNotControlDoesntEnd checks 800.4a: in a game of three players, player 2's Turn to Frog makes player 1's Grizzly Bears a 1/1 Frog until end of turn.
// Player 2 then loses and leaves: only the effects that give them control of objects end, so the Bears stay a Frog.
func TestRule800_4a_AnEffectOfAPlayerWhoLeftThatIsNotControlDoesntEnd(t *testing.T) {
	t.Parallel()

	g := mustNewGameOfThreePlayersInMainPhase(t)
	bears := engine.PutOntoBattlefield(g, 1, "Grizzly Bears")
	mustPassToPlayer(t, g, 2)
	mustCastWith(t, g, 2, "Turn to Frog", engine.CastChoices{Targets: oneEach(engine.TargetObject(bears))}, engine.ColorBlue, engine.ColorColorless)
	resolveStack(t, g)
	wantPower(t, g, bears, 1, 1, "Grizzly Bears under Turn to Frog")
	engine.SetLife(g, 2, 0)
	g.PassPriority() // player 2 loses and leaves

	if !g.HasLost(2) {
		t.Fatal("HasLost(2) = false, want true")
	}
	wantPower(t, g, bears, 1, 1, "Grizzly Bears once the player whose Turn to Frog it is left")
	if !engine.HasSubtype(g, bears, "Frog") || engine.HasSubtype(g, bears, "Bear") {
		t.Errorf("Grizzly Bears is a Frog = %t, a Bear = %t, want a Frog that is no longer a Bear: Turn to Frog gives no control, so it doesn't end", engine.HasSubtype(g, bears, "Frog"), engine.HasSubtype(g, bears, "Bear"))
	}
}

// TestRule800_4c_ACreatureActOfTreasonTookFromAPlayerWhoLeftIsExiledAsItsEffectEnds checks 800.4c, 611.2a, 514.2: in a game of three players, player 0's Hostage Taker takes player 1's
// Grizzly Bears, and player 0 casts them. In player 2's turn, Act of Treason gives them to player 2, and player 0 loses and leaves: the Bears stay with player 2 until the turn ends.
// The effect then ends in the cleanup step, no effect gives them to a player in the game, and the player they entered the battlefield under has left, so they are exiled.
func TestRule800_4c_ACreatureActOfTreasonTookFromAPlayerWhoLeftIsExiledAsItsEffectEnds(t *testing.T) {
	t.Parallel()

	g := mustNewGameOfThreePlayersInMainPhase(t)
	engine.PutOntoBattlefield(g, 1, "Grizzly Bears")
	mustCastID(t, g, 0, engine.PutInHand(g, 0, "Hostage Taker")[0], engine.CastChoices{}, U, B, B, B)
	mustResolveStack(t, g)
	var bears engine.ObjectID
	for _, id := range g.Exile() {
		if g.Name(id) == "Grizzly Bears" {
			bears = id
		}
	}
	mustCastID(t, g, 0, bears, engine.CastChoices{}, G, G)
	mustResolveStack(t, g)
	bears = lastIn(g.Permanents(0))
	mustPassUntil(t, g, 3, engine.StepPrecombatMain)
	castActOfTreason(t, g, 2, bears)
	passAll(g)
	engine.SetLife(g, 0, 0)
	g.PassPriority() // player 0 loses and leaves
	if !g.HasLost(0) || !controls(g, 2, bears) {
		t.Fatalf("HasLost(0) = %v, Permanents(2) = %q, want player 0 gone and the Grizzly Bears with player 2 until the turn ends", g.HasLost(0), permanentNames(g, 2))
	}

	mustPassUntil(t, g, 4, engine.StepPrecombatMain)

	if got := names(g, g.Exile()); !slices.Contains(got, "Grizzly Bears") {
		t.Errorf("Exile() = %q, Permanents(1) = %q, Permanents(2) = %q, want the Grizzly Bears exiled as Act of Treason's effect ended", got, permanentNames(g, 1), permanentNames(g, 2))
	}
	if controls(g, 2, bears) || controls(g, 1, bears) {
		t.Errorf("Permanents(1) = %q, Permanents(2) = %q, want the Grizzly Bears with neither", permanentNames(g, 1), permanentNames(g, 2))
	}
}

// TestUnknownPlayerCantAct checks that a player ID no player has is refused with ErrUnknownPlayer, not a panic, by every call that takes a player to act:
// the entry points reject invalid input (docs/adr/0001).
func TestUnknownPlayerCantAct(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	id := engine.PutInHand(g, 0, "Arcane Signet")[0]
	land := engine.PutInHand(g, 0, "Island")[0]
	perm := engine.PutOntoBattlefield(g, 0, "Sol Ring")
	for _, p := range []engine.PlayerID{-1, 99} {
		calls := map[string]func() error{
			"CastSpell":        func() error { return g.CastSpell(p, id, engine.CastChoices{}) },
			"CastCost":         func() error { _, err := g.CastCost(p, id, engine.CastChoices{}); return err },
			"CastCommander":    func() error { return g.CastCommander(p, id, engine.CastChoices{}) },
			"PlayLand":         func() error { _, err := g.PlayLand(p, land); return err },
			"TapForMana":       func() error { return g.TapForMana(p, perm, engine.ManaChoice{}) },
			"ActivateAbility":  func() error { return g.ActivateAbility(p, perm, 0, engine.CastChoices{}) },
			"DeclareAttackers": func() error { return g.DeclareAttackers(p, nil) },
			"DeclareBlockers":  func() error { return g.DeclareBlockers(p, nil) },
		}
		for name, call := range calls {
			func() {
				defer func() {
					if r := recover(); r != nil {
						t.Errorf("%s(%d) panicked: %v", name, p, r)
					}
				}()
				if err := call(); !errors.Is(err, engine.ErrUnknownPlayer) {
					t.Errorf("%s(%d) = %v, want %v", name, p, err, engine.ErrUnknownPlayer)
				}
			}()
		}
	}
}
