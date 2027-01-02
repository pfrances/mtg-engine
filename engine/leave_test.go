package engine_test

import (
	"errors"
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/engine/choices"
	"mtg-engine/model"
)

// TestRule800_4j_TurnContinuesWithoutTheActivePlayer checks 800.4j: a player who leaves the game during their turn doesn't end it; the turn continues without an active player,
// and priority that would go to them goes to the next player in turn order instead.
func TestRule800_4j_TurnContinuesWithoutTheActivePlayer(t *testing.T) {
	t.Parallel()

	g := mustNewGame(t, 4)
	passAll(t, g) // player 0 draws from an empty library and loses

	if got, ok := engine.PriorityPlayer(g); !ok || got != 1 {
		t.Fatalf("PriorityPlayer() in the draw step after player 0 lost = %d, %t, want 1, true", got, ok)
	}
	for range 3 { // the three players left pass
		mustPass(t, g, waitedOn(g))
	}
	if got := g.Step(); got != model.StepPrecombatMain {
		t.Errorf("Step() after the three remaining players passed = %v, want %v", got, model.StepPrecombatMain)
	}
	if got, ok := engine.PriorityPlayer(g); !ok || got != 1 {
		t.Errorf("PriorityPlayer() at the start of %v = %d, %t, want 1, true", g.Step(), got, ok)
	}
}

// TestRule800_4k_PlayerWhoLeftTakesNoMoreTurns checks 800.4k: a turn that a player who has left the game would begin doesn't begin.
func TestRule800_4k_PlayerWhoLeftTakesNoMoreTurns(t *testing.T) {
	t.Parallel()

	g := mustNewGame(t, 4)
	for _, p := range []model.PlayerID{0, 2, 3} {
		engine.PutOnTopOfLibrary(g, p, "Island", "Island")
	}

	for g.Turn() < 5 {
		passRound(t, g)
	}
	if got := g.ActivePlayer(); got != 0 {
		t.Fatalf("ActivePlayer() on turn 5 = %d, want 0", got)
	}
	if !g.HasLost(1) {
		t.Fatalf("HasLost(1) = false, want true: player 1 drew from an empty library on turn 2")
	}

	for g.Turn() < 6 {
		passRound(t, g)
	}
	if got := g.ActivePlayer(); got != 2 {
		t.Errorf("ActivePlayer() on turn 6 = %d, want 2: player 1 has left the game", got)
	}
}

// TestRule104_2a_LastPlayerInTheGameWins checks 104.2a: a player still in the game wins once all of their opponents have left it.
func TestRule104_2a_LastPlayerInTheGameWins(t *testing.T) {
	t.Parallel()

	g := mustNewGame(t, 4)
	if w, ok := g.Winner(); ok {
		t.Fatalf("Winner() while all four players are in the game = %d, true, want _, false", w)
	}
	engine.PutOnTopOfLibrary(g, 0, "Island", "Island")

	for range 4 * 4 * 12 { // more than enough passes for players 1, 2 and 3 to reach their draw step
		if _, ok := g.Question(); !ok {
			break
		}
		mustPass(t, g, waitedOn(g))
	}

	winner, ok := g.Winner()
	if !ok {
		t.Fatalf("Winner() after players 1, 2 and 3 lost = _, false, want 0, true")
	}
	if winner != 0 {
		t.Errorf("Winner() = %d, want 0", winner)
	}
}

// TestRule104_4a_TheGameIsADrawWhenAllThePlayersLeftLoseAtOnce checks 104.4a, 704.3: both players are at 0 life at the same check, so both lose and nobody wins.
func TestRule104_4a_TheGameIsADrawWhenAllThePlayersLeftLoseAtOnce(t *testing.T) {
	t.Parallel()

	g := mustNewGame(t, 2)
	island := engine.PutOntoBattlefield(g, 0, "Island")
	engine.SetLife(g, 0, 0)
	engine.SetLife(g, 1, 0)

	mustPass(t, g, 0)

	if !g.HasLost(0) || !g.HasLost(1) {
		t.Fatalf("HasLost(0), HasLost(1) at 0 life = %t, %t, want true, true", g.HasLost(0), g.HasLost(1))
	}
	if winner, ok := g.Winner(); ok {
		t.Errorf("Winner() after both players lost at once = %d, true, want _, false", winner)
	}
	if err := g.TapForMana(0, island, engine.ManaChoice{}); !errors.Is(err, engine.ErrGameOver) {
		t.Errorf("TapForMana(0, Island) after the game ended in a draw error = %v, want %v", err, engine.ErrGameOver)
	}
}

// TestRule104_2a_TheLastPlayerInTheGameIsntAskedToOrderTheirTriggeredAbilities checks 104.1, 104.2a, 603.3b: player 1's Grizzly Bears die in the event
// in which players 0, 2 and 3 lose. Player 1 wins at once, so the abilities of their two Zulaport Cutthroats, which triggered, are neither ordered nor put on the stack.
func TestRule104_2a_TheLastPlayerInTheGameIsntAskedToOrderTheirTriggeredAbilities(t *testing.T) {
	t.Parallel()

	var asked []model.Action
	g := mustNewGameInMainPhaseWith(t, picker{pick: func(_ engine.PlayerView, c choices.Choice) []int {
		asked = append(asked, c.Purpose.Action)
		return nil
	}})
	engine.PutOntoBattlefield(g, 1, "Zulaport Cutthroat")
	engine.PutOntoBattlefield(g, 1, "Zulaport Cutthroat")
	engine.PutCounters(g, engine.PutOntoBattlefield(g, 1, "Grizzly Bears"), model.CounterKindMinusOneMinusOne, 2)
	for _, p := range []model.PlayerID{0, 2, 3} {
		engine.GivePoisonCounters(g, p, 10)
	}
	asked = nil

	mustPass(t, g, 0)

	if winner, ok := g.Winner(); !ok || winner != 1 {
		t.Fatalf("Winner() after players 0, 2 and 3 lost = %d, %t, want 1, true", winner, ok)
	}
	if len(asked) > 0 {
		t.Errorf("choices asked = %v, want none", asked)
	}
	if len(g.Stack()) > 0 {
		t.Errorf("Stack() = %v, want empty", g.Stack())
	}
}

// TestRule104_2a_TheLastPlayerInTheGameIsntAskedAboutTheirCommander checks 104.1, 104.2a, 903.9a: player 1's commander dies in the event in which player 0 loses.
// Player 1 wins at once, so state-based actions aren't checked again, and the commander stays in the graveyard.
func TestRule104_2a_TheLastPlayerInTheGameIsntAskedAboutTheirCommander(t *testing.T) {
	t.Parallel()

	var asked []model.Action
	g := mustNewAtraxaGameInTurn1(t, picker{pick: func(_ engine.PlayerView, c choices.Choice) []int {
		asked = append(asked, c.Purpose.Action)
		return nil
	}})
	engine.PutCounters(g, engine.PutCommanderOntoBattlefield(g, 1, 1), model.CounterKindMinusOneMinusOne, 4)
	engine.SetLife(g, 0, 0)
	asked = nil

	mustPass(t, g, 0)

	if winner, ok := g.Winner(); !ok || winner != 1 {
		t.Fatalf("Winner() after player 0 lost = %d, %t, want 1, true", winner, ok)
	}
	if len(asked) > 0 {
		t.Errorf("choices asked = %v, want none", asked)
	}
	if got, want := names(g, g.Graveyard(1)), []string{atraxa}; !slices.Equal(got, want) {
		t.Errorf("Graveyard(1) = %q, want %q", got, want)
	}
}

// TestRule800_4a_PlayerWhoLeftCantAct checks 800.4: a player who has left the game takes no more actions.
func TestRule800_4a_PlayerWhoLeftCantAct(t *testing.T) {
	t.Parallel()

	g := mustNewGame(t, 4)
	for _, p := range []model.PlayerID{1, 2, 3} {
		engine.PutOnTopOfLibrary(g, p, "Island")
	}
	island := engine.PutOntoBattlefield(g, 0, "Island")
	hand := engine.PutInHand(g, 0, "Forest", "Opt")
	passAll(t, g) // player 0 draws from an empty library and loses

	if err := g.TapForMana(0, island, engine.ManaChoice{}); !errors.Is(err, engine.ErrLeftGame) {
		t.Errorf("TapForMana(0, Island) after player 0 lost error = %v, want %v", err, engine.ErrLeftGame)
	}
	passRound(t, g) // the draw step ends; player 0's main phase goes on without them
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
	engine.AddMana(g, 1, model.ColorBlue)
	engine.AddMana(g, 1, model.ColorBlue)
	engine.SetLife(g, 1, 2)
	mustPass(t, g, 0) // player 0
	mustCast(t, g, 1, "Opt")
	passAll(t, g) // the first Opt resolves into player 1's graveyard, and player 0 receives priority
	mustPass(t, g, 0)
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

// TestRule603_6c_APermanentThatLeavesTheGameWithItsOwnerTriggersLeavesTheBattlefieldAbilities checks 603.6c, 603.10a, 800.4a: player 0's Control Magic gives them player 1's
// Grizzly Bears, beside their Luminous Phantom, "Whenever another creature you control leaves the battlefield, you gain 1 life". As player 1 leaves the game,
// the Bears leave it with them, and player 0 gains 1 life.
func TestRule603_6c_APermanentThatLeavesTheGameWithItsOwnerTriggersLeavesTheBattlefieldAbilities(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	bears := engine.PutOntoBattlefield(g, 1, "Grizzly Bears")
	mustAttach(t, g, engine.PutOntoBattlefield(g, 0, "Control Magic"), bears)
	phantom := engine.PutOntoBattlefield(g, 0, "Lunarch Veteran")
	if got := engine.TransformPermanent(g, phantom); len(got) != 1 {
		t.Fatalf("Transform(Lunarch Veteran) = %v, want it transformed to Luminous Phantom", got)
	}
	before := g.Life(0)

	engine.SetLife(g, 1, 0)
	engine.PerformStateBasedActions(g)
	mustPass(t, g, 0) // the trigger is put onto the stack as a player would receive priority
	mustResolveStack(t, g)

	if got := g.Life(0); got != before+1 {
		t.Errorf("Life(0) = %d, want %d: the Bears left the battlefield as player 1 left the game", got, before+1)
	}
}

// TestRule800_4a_ObjectsThatLeaveWithTheirOwnerAreKnownAsTheyAllWere checks 800.4a, 608.2h: the objects a player owns leave the game together, so each is known
// as it last existed with all the others still there. Player 1's Grizzly Bears, under their Glorious Anthem, which entered the battlefield first, are last a 3/3.
func TestRule800_4a_ObjectsThatLeaveWithTheirOwnerAreKnownAsTheyAllWere(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	engine.PutOntoBattlefield(g, 1, "Glorious Anthem")
	bears := engine.PutOntoBattlefield(g, 1, "Grizzly Bears")
	engine.SetLife(g, 1, 0)
	engine.PerformStateBasedActions(g)
	if !g.HasLost(1) {
		t.Fatalf("HasLost(1) at 0 life = false, want true")
	}

	if got, want := []int{g.Power(bears), g.Toughness(bears)}, []int{3, 3}; !slices.Equal(got, want) {
		t.Errorf("the Grizzly Bears that left the game are last %v, want %v: they left with Glorious Anthem", got, want)
	}
}

// TestRule800_4a_CardsThatLeaveWithTheirOwnerAreKnownAsTheyAllWere checks 800.4a, 608.2h: the cards a player owns outside the battlefield leave the game together with
// their permanents, so each is known as it last existed with them still there. Player 1's Biotransference makes the Grizzly Bears and Hill Giant cards in their hand
// artifacts, which each is last known as.
func TestRule800_4a_CardsThatLeaveWithTheirOwnerAreKnownAsTheyAllWere(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	engine.PutOntoBattlefield(g, 1, "Biotransference")
	cards := engine.PutInHand(g, 1, "Grizzly Bears", "Hill Giant")
	engine.SetLife(g, 1, 0)
	engine.PerformStateBasedActions(g)
	if !g.HasLost(1) {
		t.Fatalf("HasLost(1) at 0 life = false, want true")
	}

	for i, name := range []string{"Grizzly Bears", "Hill Giant"} {
		if got := g.Name(cards[i]); got != name || !engine.HasType(g, cards[i], model.CardTypeArtifact) {
			t.Errorf("the %s card that left the game from a hand is last %q, an artifact = %t, want an artifact %s: it left with Biotransference",
				name, got, engine.HasType(g, cards[i], model.CardTypeArtifact), name)
		}
	}
}

// TestRule800_4a_ObjectsThatLeaveWithTheirOwnerKeepTheControllerTheyAllHad checks 800.4a, 608.2h, 613.7: the objects a player owns leave the game together, so each is
// known under the control it had with all the others still there. Player 1's Control Magic enchants player 2's Grizzly Bears, then player 1's Llanowar Elves enter.
// In turn 3, player 2's Act of Treason takes the Elves; player 0's Aura Graft then takes Control Magic and moves it onto them, so that player 0 controls them, Control Magic
// being later. As player 1 leaves, the Elves are last known as player 0's, although Control Magic comes first among the objects that leave, and without it Act of Treason
// would give them to player 2.
func TestRule800_4a_ObjectsThatLeaveWithTheirOwnerKeepTheControllerTheyAllHad(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	bears := engine.PutOntoBattlefield(g, 2, "Grizzly Bears")
	controlMagic := engine.PutOntoBattlefield(g, 1, "Control Magic")
	mustAttach(t, g, controlMagic, bears)
	elves := engine.PutOntoBattlefield(g, 1, "Llanowar Elves")
	mustPassUntil(t, g, 3, model.StepPrecombatMain)
	mustCastWith(t, g, 2, "Act of Treason", engine.CastChoices{Targets: oneEach(model.TargetObject(elves))}, model.ColorColorless, model.ColorColorless, model.ColorRed)
	resolveStack(t, g)
	mustPassToPlayer(t, g, 0)
	castAuraGraft(t, g, 0, controlMagic)
	resolveStack(t, g)
	if !controls(g, 0, elves) || g.AttachedTo(controlMagic) != elves {
		t.Fatalf("Permanents(0) = %q, AttachedTo(Control Magic) = %d, want player 0 to control the Elves through Control Magic", permanentNames(g, 0), g.AttachedTo(controlMagic))
	}
	engine.SetLife(g, 1, 0)
	engine.PerformStateBasedActions(g)
	if !g.HasLost(1) {
		t.Fatalf("HasLost(1) at 0 life = false, want true")
	}

	if got, _ := g.Controller(elves); got != 0 {
		t.Errorf("Controller(the Llanowar Elves that left the game) = %d, want 0: they left together with Control Magic, which gave them to player 0", got)
	}
}

// TestRule800_4a_ObjectsLeaveAsTheControlEffectsOfTheirOwnerEnd checks 800.4a, 608.2h: the objects a player owns leave the game at once with the end of the effects that
// give them control, so each is known as it was with those effects still in force. Player 1's Act of Treason takes player 2's Myr Galvanizer ("Other Myr creatures you
// control get +1/+1"): as player 1 leaves, their Darksteel Myr is last a 1/2.
func TestRule800_4a_ObjectsLeaveAsTheControlEffectsOfTheirOwnerEnd(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	galvanizer := engine.PutOntoBattlefield(g, 2, "Myr Galvanizer")
	myr := engine.PutOntoBattlefield(g, 1, "Darksteel Myr")
	mustPassUntil(t, g, 2, model.StepPrecombatMain)
	mustCastWith(t, g, 1, "Act of Treason", engine.CastChoices{Targets: oneEach(model.TargetObject(galvanizer))}, model.ColorColorless, model.ColorColorless, model.ColorRed)
	resolveStack(t, g)
	if g.Power(myr) != 1 {
		t.Fatalf("Power(Darksteel Myr) under the Myr Galvanizer player 1 took = %d, want 1", g.Power(myr))
	}
	engine.SetLife(g, 1, 0)
	engine.PerformStateBasedActions(g)
	if !g.HasLost(1) {
		t.Fatalf("HasLost(1) at 0 life = false, want true")
	}

	if got, want := []int{g.Power(myr), g.Toughness(myr)}, []int{1, 2}; !slices.Equal(got, want) {
		t.Errorf("the Darksteel Myr that left the game is last %v, want %v: it left as Act of Treason ended, with Myr Galvanizer under player 1", got, want)
	}
}

// TestRule800_4a_APermanentLeavesUnderTheControlEffectThatEndsWithItsOwner checks 800.4a, 608.2h: player 2's Control Magic takes player 1's Grizzly Bears, and player 1's
// Act of Treason, later, takes them back. As player 1 leaves, the Bears leave as Act of Treason ends, so they are last known under player 1, not under Control Magic.
func TestRule800_4a_APermanentLeavesUnderTheControlEffectThatEndsWithItsOwner(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	bears := engine.PutOntoBattlefield(g, 1, "Grizzly Bears")
	controlMagic := engine.PutOntoBattlefield(g, 2, "Control Magic")
	mustAttach(t, g, controlMagic, bears)
	mustPassUntil(t, g, 2, model.StepPrecombatMain)
	mustCastWith(t, g, 1, "Act of Treason", engine.CastChoices{Targets: oneEach(model.TargetObject(bears))}, model.ColorColorless, model.ColorColorless, model.ColorRed)
	resolveStack(t, g)
	if !controls(g, 1, bears) {
		t.Fatalf("Permanents(1) = %q, want the Bears back under Act of Treason", permanentNames(g, 1))
	}
	engine.SetLife(g, 1, 0)
	engine.PerformStateBasedActions(g)
	if !g.HasLost(1) {
		t.Fatalf("HasLost(1) at 0 life = false, want true")
	}

	if got, _ := g.Controller(bears); got != 1 {
		t.Errorf("Controller(the Grizzly Bears that left the game) = %d, want 1: they left as Act of Treason ended", got)
	}
}

// ownsOneObjectOrTwo has player p own nothing but what the test puts onto the battlefield, their library drawn out, and, unless alone, an Island in their graveyard:
// so that the tests of a player who owns a single object check it against one who owns more.
func ownsOneObjectOrTwo(g *engine.Game, p model.PlayerID, alone bool) {
	engine.EmptyLibrary(g, p)
	if !alone {
		engine.PutInGraveyard(g, p, "Island")
	}
}

// TestRule800_4a_ALoneOwnedObjectLeavesAsTheControlEffectsEnd checks 800.4a, 608.2h: a player who owns a single object takes it along as the effects that give them
// control end, as one who owns more. Player 1 owns only Darksteel Myr; player 2's Myr Galvanizer ("Other Myr creatures you control get +1/+1") is theirs through player 0's
// Control Magic, which entered under player 1 (Grenzo, Havoc Raiser's cast). As player 1 leaves, the Myr is last a 1/2.
func TestRule800_4a_ALoneOwnedObjectLeavesAsTheControlEffectsEnd(t *testing.T) {
	t.Parallel()

	for _, alone := range []bool{true, false} {
		g := mustNewGameInMainPhase(t)
		ownsOneObjectOrTwo(g, 1, alone)
		galvanizer := engine.PutOntoBattlefield(g, 2, "Myr Galvanizer")
		controlMagic := engine.PutOntoBattlefieldOwnedBy(g, 0, 1, "Control Magic")
		mustAttach(t, g, controlMagic, galvanizer)
		myr := engine.PutOntoBattlefield(g, 1, "Darksteel Myr")
		if !controls(g, 1, galvanizer) || g.Power(myr) != 1 {
			t.Fatalf("Permanents(1) = %q, Power(Darksteel Myr) = %d, want the Galvanizer player 1's and the Myr a 1/2", permanentNames(g, 1), g.Power(myr))
		}
		engine.SetLife(g, 1, 0)
		engine.PerformStateBasedActions(g)
		if !g.HasLost(1) {
			t.Fatalf("HasLost(1) at 0 life = false, want true")
		}

		if got, want := []int{g.Power(myr), g.Toughness(myr)}, []int{1, 2}; !slices.Equal(got, want) {
			t.Errorf("owning only the Myr %t: the Darksteel Myr that left the game is last %v, want %v: it left with the Galvanizer player 1's", alone, got, want)
		}
	}
}

// TestRule800_4a_ALoneOwnedPermanentLeavesUnderTheStaticControlEffectThatEndsWithIt checks 800.4a, 608.2h: player 1 owns only Grizzly Bears, which player 2's
// Control Magic takes; player 0's Control Magic, which entered under player 1, enchants them later and gives them back. As player 1 leaves, the Bears are last theirs.
func TestRule800_4a_ALoneOwnedPermanentLeavesUnderTheStaticControlEffectThatEndsWithIt(t *testing.T) {
	t.Parallel()

	for _, alone := range []bool{true, false} {
		g := mustNewGameInMainPhase(t)
		ownsOneObjectOrTwo(g, 1, alone)
		bears := engine.PutOntoBattlefield(g, 1, "Grizzly Bears")
		theirs := engine.PutOntoBattlefield(g, 2, "Control Magic")
		mustAttach(t, g, theirs, bears)
		back := engine.PutOntoBattlefieldOwnedBy(g, 0, 1, "Control Magic")
		mustAttach(t, g, back, bears)
		if !controls(g, 1, bears) {
			t.Fatalf("Permanents(1) = %q, want the Bears back under the later Control Magic", permanentNames(g, 1))
		}
		engine.SetLife(g, 1, 0)
		engine.PerformStateBasedActions(g)
		if !g.HasLost(1) {
			t.Fatalf("HasLost(1) at 0 life = false, want true")
		}

		if got, _ := g.Controller(bears); got != 1 {
			t.Errorf("owning only the Bears %t: Controller(the Grizzly Bears that left the game) = %d, want 1: they left as the effect that gave them to player 1 ended", alone, got)
		}
	}
}

// TestRule800_4a_ALoneOwnedPermanentLeavesUnderTheResolutionEffectThatEndsWithIt checks 800.4a, 608.2h: in a game of three players, player 0 owns only Grizzly Bears,
// which player 1's Control Magic takes; player 0's Kellogg, Dangerous Mind, player 2's card that entered under player 0, takes them back for as long as player 0
// controls Kellogg. As player 0 leaves, Kellogg's effect ends with them, and the Bears are last theirs.
func TestRule800_4a_ALoneOwnedPermanentLeavesUnderTheResolutionEffectThatEndsWithIt(t *testing.T) {
	t.Parallel()

	for _, alone := range []bool{true, false} {
		cfg, decks := testConfig(t)
		decks = append(decks, engine.Deck{Library: []string{"Island", "Island", "Island"}})
		g := mustNewGameFrom(t, cfg, decks)
		mustPassUntil(t, g, 1, model.StepPrecombatMain)
		ownsOneObjectOrTwo(g, 0, alone)
		bears := engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
		controlMagic := engine.PutOntoBattlefield(g, 1, "Control Magic")
		mustAttach(t, g, controlMagic, bears)
		kellogg := engine.PutOntoBattlefieldOwnedBy(g, 2, 0, kelloggName)
		var tokens []model.ObjectID
		for range 5 {
			tokens = append(tokens, engine.PutTokenOntoBattlefield(g, 0, model.TreasureToken()))
		}
		mustGainControlWithKellogg(t, g, kellogg, tokens, bears)
		engine.PerformStateBasedActions(g) // the sacrificed Treasures cease to exist (704.5d)
		engine.SetLife(g, 0, 0)
		engine.PerformStateBasedActions(g)
		if !g.HasLost(0) {
			t.Fatalf("HasLost(0) at 0 life = false, want true")
		}

		if got, _ := g.Controller(bears); got != 0 {
			t.Errorf("owning only the Bears %t: Controller(the Grizzly Bears that left the game) = %d, want 0: they left as Kellogg's effect ended", alone, got)
		}
	}
}

// TestRule800_4a_ALoneOwnedPermanentLeavesUnderTheNabbersEffectThatEndsWithIt checks 800.4a, 608.2h: player 1 owns only Sol Ring, which player 0 controls (Hostage
// Taker's cast). Player 1 controls player 2's Treasure Nabber (Grenzo's cast): player 0 taps Sol Ring for mana, and the Nabber gives it to player 1 until the end of
// their next turn. As player 1 leaves, the Nabber's effect ends with them, and Sol Ring is last theirs.
func TestRule800_4a_ALoneOwnedPermanentLeavesUnderTheNabbersEffectThatEndsWithIt(t *testing.T) {
	t.Parallel()

	for _, alone := range []bool{true, false} {
		g := mustNewGameInMainPhase(t)
		ownsOneObjectOrTwo(g, 1, alone)
		engine.PutOntoBattlefieldOwnedBy(g, 2, 1, "Treasure Nabber")
		ring := engine.PutOntoBattlefieldOwnedBy(g, 1, 0, "Sol Ring")
		mustTapForMana(t, g, 0, ring)
		passAll(t, g)
		if !controls(g, 1, ring) {
			t.Fatalf("Permanents(1) = %q, want Sol Ring player 1's through the Nabber", permanentNames(g, 1))
		}
		engine.SetLife(g, 1, 0)
		engine.PerformStateBasedActions(g)
		if !g.HasLost(1) {
			t.Fatalf("HasLost(1) at 0 life = false, want true")
		}

		if got, _ := g.Controller(ring); got != 1 {
			t.Errorf("owning only Sol Ring %t: Controller(the Sol Ring that left the game) = %d, want 1: it left as the Nabber's effect ended", alone, got)
		}
	}
}

// TestRule800_4a_ASpellExiledAsItsControllerLeavesIsKnownWithThePermanentsExiledWithIt checks 800.4a, 608.2h: player 0's Hostage Taker exiles player 1's Grizzly Bears,
// and player 0 casts them under their Biotransference ("Creature spells you control are artifacts"). Player 0 loses with the spell on the stack. A Biotransference they
// don't own (Grenzo's cast) is exiled together with the spell, which is last an artifact; their own left the game first, and the spell, exiled then, is last no artifact.
func TestRule800_4a_ASpellExiledAsItsControllerLeavesIsKnownWithThePermanentsExiledWithIt(t *testing.T) {
	t.Parallel()

	for _, theirs := range []bool{true, false} {
		g := mustNewGameInMainPhase(t)
		if theirs {
			engine.PutOntoBattlefieldOwnedBy(g, 2, 0, "Biotransference")
		} else {
			engine.PutOntoBattlefield(g, 0, "Biotransference")
		}
		engine.PutOntoBattlefield(g, 1, "Grizzly Bears")
		mustCastID(t, g, 0, engine.PutInHand(g, 0, "Hostage Taker")[0], engine.CastChoices{}, U, B, B, B)
		mustResolveStack(t, g)
		var bears model.ObjectID
		for _, id := range g.Exile() {
			if g.Name(id) == "Grizzly Bears" {
				bears = id
			}
		}
		mustCastID(t, g, 0, bears, engine.CastChoices{}, G, G)
		spell := g.Stack()[0] // under Biotransference's trigger
		if !engine.HasType(g, spell, model.CardTypeArtifact) {
			t.Fatalf("the Grizzly Bears spell under Biotransference is an artifact = false, want true")
		}
		engine.SetLife(g, 0, 0)
		engine.PerformStateBasedActions(g)
		if !g.HasLost(0) {
			t.Fatalf("HasLost(0) at 0 life = false, want true")
		}

		if got := engine.HasType(g, spell, model.CardTypeArtifact); got != theirs {
			t.Errorf("Biotransference another player's %t: the Grizzly Bears spell exiled as player 0 left is last an artifact = %t, want %t", theirs, got, theirs)
		}
	}
}

// TestRule800_4a_PermanentsExiledAsTheirControllerLeavesAreKnownTogether checks 800.4a, 608.2h: the permanents a leaving player controls but doesn't own are exiled together,
// so each is known as it was with the others there. Player 1 controls player 0's Glorious Anthem and Grizzly Bears; as player 1 leaves, the Bears are last a 3/3.
func TestRule800_4a_PermanentsExiledAsTheirControllerLeavesAreKnownTogether(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	engine.PutOntoBattlefieldOwnedBy(g, 0, 1, "Glorious Anthem")
	bears := engine.PutOntoBattlefieldOwnedBy(g, 0, 1, "Grizzly Bears")
	if g.Power(bears) != 3 {
		t.Fatalf("Power(Grizzly Bears) under Glorious Anthem = %d, want 3", g.Power(bears))
	}
	engine.SetLife(g, 1, 0)
	engine.PerformStateBasedActions(g)
	if !g.HasLost(1) {
		t.Fatalf("HasLost(1) at 0 life = false, want true")
	}

	if got, want := []int{g.Power(bears), g.Toughness(bears)}, []int{3, 3}; !slices.Equal(got, want) {
		t.Errorf("the Grizzly Bears exiled as player 1 left are last %v, want %v: they were exiled with Glorious Anthem", got, want)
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

	mustPass(t, g, 0) // state-based actions are checked as player 1 would receive priority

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
	mustDeclareAttackers(t, g, model.Attack{Attacker: bears, Defender: 1})

	mustTapForMana(t, g, 0, tomb) // Ancient Tomb deals player 0 their last 2 life
	mustPassUntil(t, g, 1, model.StepEndOfCombat)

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
	for g.ActivePlayer() == 0 || g.Step() != model.StepDraw {
		passAll(t, g)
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
func mustCast(t *testing.T, g *engine.Game, p model.PlayerID, name string) {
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
	mustDeclareAttackers(t, g, model.Attack{Attacker: bears, Defender: 1}, model.Attack{Attacker: giant, Defender: 1})
	passAll(t, g)
	mustDeclareBlockers(t, g, 1, model.Block{Blocker: blocker, Attacker: bears})
	passAll(t, g) // combat damage: Hill Giant deals player 1 their last 2 life, and Grizzly Bears deal lethal damage to the blocker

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

// TestRule704_3_ACreatureThatDiesAsAnotherDoesSeesItDie checks 704.3, 704.5f, 704.5g, 603.10a: Luminous Phantom, with toughness 0, and Grizzly Bears, lethally damaged,
// are put into the graveyard in one event, so the Phantom's ability sees the Bears leave the battlefield and its controller gains 1 life.
func TestRule704_3_ACreatureThatDiesAsAnotherDoesSeesItDie(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	bears := engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
	phantom := engine.PutOntoBattlefield(g, 0, "Lunarch Veteran")
	engine.TransformPermanent(g, phantom)
	before := g.Life(0)
	engine.MarkDamage(g, bears, 2)
	engine.PutCounters(g, phantom, model.CounterKindMinusOneMinusOne, 1)

	mustPass(t, g, 0)
	resolveStack(t, g)

	if got, want := g.Life(0), before+1; got != want {
		t.Errorf("Life(0) after %s and Grizzly Bears died at once = %d, want %d", luminousPhantom, got, want)
	}
}

// TestRule800_4a_SpellControlledButNotOwnedIsExiled checks 800.4a: Hostage Taker: a spell the player who left controls but doesn't own, another player's card, is exiled with them.
func TestRule800_4a_SpellControlledButNotOwnedIsExiled(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	engine.PutOntoBattlefield(g, 1, "Grizzly Bears")
	mustCastID(t, g, 0, engine.PutInHand(g, 0, "Hostage Taker")[0], engine.CastChoices{}, U, B, B, B)
	mustResolveStack(t, g)
	var bears model.ObjectID
	for _, id := range g.Exile() {
		if g.Name(id) == "Grizzly Bears" {
			bears = id
		}
	}
	mustCastID(t, g, 0, bears, engine.CastChoices{}, G, G)
	engine.SetLife(g, 0, 0)
	mustPass(t, g, 0) // player 0 loses and leaves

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
	mustCastWith(t, g, 2, "Turn to Frog", engine.CastChoices{Targets: oneEach(model.TargetObject(bears))}, model.ColorBlue, model.ColorColorless)
	resolveStack(t, g)
	wantPower(t, g, bears, 1, 1, "Grizzly Bears under Turn to Frog")
	engine.SetLife(g, 2, 0)
	mustPass(t, g, 0) // player 2 loses and leaves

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
	var bears model.ObjectID
	for _, id := range g.Exile() {
		if g.Name(id) == "Grizzly Bears" {
			bears = id
		}
	}
	mustCastID(t, g, 0, bears, engine.CastChoices{}, G, G)
	mustResolveStack(t, g)
	bears = lastIn(g.Permanents(0))
	mustPassUntil(t, g, 3, model.StepPrecombatMain)
	castActOfTreason(t, g, 2, bears)
	passAll(t, g)
	engine.SetLife(g, 0, 0)
	mustPass(t, g, 2) // player 0 loses and leaves
	if !g.HasLost(0) || !controls(g, 2, bears) {
		t.Fatalf("HasLost(0) = %v, Permanents(2) = %q, want player 0 gone and the Grizzly Bears with player 2 until the turn ends", g.HasLost(0), permanentNames(g, 2))
	}

	mustPassUntil(t, g, 4, model.StepPrecombatMain)

	if got := names(g, g.Exile()); !slices.Contains(got, "Grizzly Bears") {
		t.Errorf("Exile() = %q, Permanents(1) = %q, Permanents(2) = %q, want the Grizzly Bears exiled as Act of Treason's effect ended", got, permanentNames(g, 1), permanentNames(g, 2))
	}
	if controls(g, 2, bears) || controls(g, 1, bears) {
		t.Errorf("Permanents(1) = %q, Permanents(2) = %q, want the Grizzly Bears with neither", permanentNames(g, 1), permanentNames(g, 2))
	}
}

// TestRule800_4c_PermanentsExiledAsTheEffectsThatGaveThemEndAreKnownTogether checks 800.4c, 608.2h: player 0's Myr Galvanizer ("Other Myr creatures you control get +1/+1")
// and Darksteel Myr entered the battlefield under player 2; player 1 takes each with an Act of Treason, and player 2 loses. In the cleanup step both effects end, and both
// permanents are exiled together, so the Myr is last known as the 1/2 it was under player 2's Galvanizer.
func TestRule800_4c_PermanentsExiledAsTheEffectsThatGaveThemEndAreKnownTogether(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	galvanizer := engine.PutOntoBattlefieldOwnedBy(g, 0, 2, "Myr Galvanizer")
	myr := engine.PutOntoBattlefieldOwnedBy(g, 0, 2, "Darksteel Myr")
	mustPassUntil(t, g, 2, model.StepPrecombatMain)
	castActOfTreason(t, g, 1, galvanizer)
	resolveStack(t, g)
	castActOfTreason(t, g, 1, myr)
	resolveStack(t, g)
	engine.SetLife(g, 2, 0)
	engine.PerformStateBasedActions(g)
	if !g.HasLost(2) || !controls(g, 1, galvanizer) || !controls(g, 1, myr) {
		t.Fatalf("HasLost(2) = %t, Permanents(1) = %q, want player 2 gone and both Myr with player 1 until the turn ends", g.HasLost(2), permanentNames(g, 1))
	}

	mustPassUntil(t, g, 3, model.StepUpkeep)
	if got := names(g, g.Exile()); !slices.Contains(got, "Darksteel Myr") || !slices.Contains(got, "Myr Galvanizer") {
		t.Fatalf("Exile() = %q, want both Myr exiled as the Act of Treason effects ended", got)
	}

	if got, want := []int{g.Power(myr), g.Toughness(myr)}, []int{1, 2}; !slices.Equal(got, want) {
		t.Errorf("the Darksteel Myr exiled as Act of Treason ended is last %v, want %v: it was exiled with Myr Galvanizer", got, want)
	}
}

// TestRule800_4a_AStaticAbilitysControlEffectEndsAsItsPlayerLeaves checks 800.4a: player 2's Myr Galvanizer ("Other Myr creatures you control get +1/+1") is player 1's through
// player 0's Control Magic, which entered under player 1. Player 1 loses: the effect that gives them the Galvanizer ends, so it goes back to player 2 and only Control Magic is exiled,
// and the Darksteel Myr that left the game with them is last a 1/2, without the Galvanizer's bonus (608.2h).
func TestRule800_4a_AStaticAbilitysControlEffectEndsAsItsPlayerLeaves(t *testing.T) {
	t.Parallel()

	for _, alone := range []bool{true, false} {
		g := mustNewGameInMainPhase(t)
		engine.EmptyLibrary(g, 1)
		if !alone {
			engine.PutInGraveyard(g, 1, "Island")
		}
		galvanizer := engine.PutOntoBattlefield(g, 2, "Myr Galvanizer")
		controlMagic := engine.PutOntoBattlefieldOwnedBy(g, 0, 1, "Control Magic")
		mustAttach(t, g, controlMagic, galvanizer)
		myr := engine.PutOntoBattlefield(g, 1, "Darksteel Myr")
		if !controls(g, 1, galvanizer) || g.Power(myr) != 1 {
			t.Fatalf("Permanents(1) = %q, Power(Myr) = %d, want the Galvanizer player 1's and the Myr 1/2", permanentNames(g, 1), g.Power(myr))
		}
		engine.SetLife(g, 1, 0)
		engine.PerformStateBasedActions(g)

		if got, want := []int{g.Power(myr), g.Toughness(myr)}, []int{1, 2}; !slices.Equal(got, want) {
			t.Errorf("alone %t: the Darksteel Myr that left the game is last %v, want %v", alone, got, want)
		}
		if !controls(g, 2, galvanizer) {
			t.Errorf("alone %t: Permanents(2) = %q, Exile() = %q, want the Galvanizer back with player 2", alone, permanentNames(g, 2), names(g, g.Exile()))
		}
	}
}

// TestUnknownPlayerCantAct checks that a player ID no player has is refused with ErrUnknownPlayer, not a panic, by every call that takes a player to act:
// the entry points reject invalid input (docs/adr/0001).
func TestUnknownPlayerCantAct(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	id := engine.PutInHand(g, 0, "Arcane Signet")[0]
	land := engine.PutInHand(g, 0, "Island")[0]
	permanent := engine.PutOntoBattlefield(g, 0, "Sol Ring")
	for _, p := range []model.PlayerID{-1, 99} {
		calls := map[string]func() error{
			"CastSpell":        func() error { return g.CastSpell(p, id, engine.CastChoices{}) },
			"CastCost":         func() error { _, err := g.CastCost(p, id, engine.CastChoices{}); return err },
			"PlayLand":         func() error { _, err := g.PlayLand(p, land); return err },
			"TapForMana":       func() error { return g.TapForMana(p, permanent, engine.ManaChoice{}) },
			"ActivateAbility":  func() error { return g.ActivateAbility(p, permanent, 0, engine.CastChoices{}) },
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

// TestRule800_4a_WhatEachPlayerWhoLosesAtOnceControlsButDoesntOwnIsDealtWith checks 704.3, 800.4a: players 1 and 2 lose at once, so what each controls but doesn't own is exiled,
// the control effect player 2 gave themself ends, and player 2's spell is exiled.
func TestRule800_4a_WhatEachPlayerWhoLosesAtOnceControlsButDoesntOwnIsDealtWith(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	mustPassUntil(t, g, 3, model.StepPrecombatMain)
	engine.PutOntoBattlefield(g, 3, "Grizzly Bears")
	mustCastID(t, g, 2, engine.PutInHand(g, 2, "Hostage Taker")[0], engine.CastChoices{}, U, B, B, B)
	mustResolveStack(t, g)
	bears := lastIn(g.Exile())
	engine.PutOntoBattlefieldOwnedBy(g, 3, 1, "Hill Giant")
	engine.PutOntoBattlefieldOwnedBy(g, 3, 2, "Gnat Miser")
	elves := engine.PutOntoBattlefield(g, 3, "Llanowar Elves")
	castActOfTreason(t, g, 2, elves)
	mustResolveStack(t, g)
	mustCastID(t, g, 2, bears, engine.CastChoices{}, G, G)
	engine.SetLife(g, 1, 0)
	engine.SetLife(g, 2, 0)
	engine.PerformStateBasedActions(g)

	if got := names(g, g.Stack()); len(got) != 0 {
		t.Errorf("Stack() after players 1 and 2 left = %q, want empty", got)
	}
	if got, want := permanentNames(g, 3), []string{"Llanowar Elves"}; !slices.Equal(got, want) {
		t.Errorf("Permanents(3) = %q, want %q: the effect that gave player 2 the Elves ended", got, want)
	}
	got := names(g, g.Exile())
	slices.Sort(got)
	if want := []string{"Gnat Miser", "Grizzly Bears", "Hill Giant"}; !slices.Equal(got, want) {
		t.Errorf("Exile() = %q, want %q", got, want)
	}
	if got := engine.EffectsAbout(g, elves); got != 1 {
		t.Errorf("EffectsAbout(the Llanowar Elves) = %d, want 1: of Act of Treason's effects, the one that gave control of them ended", got)
	}
}

// TestRule800_4a_AbilitiesOfEachPlayerWhoLosesAtOnceCeaseToExist checks 704.3, 800.4a: players 1 and 2 lose at once, and player 2's ability on the stack ceases to exist.
func TestRule800_4a_AbilitiesOfEachPlayerWhoLosesAtOnceCeaseToExist(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	zulaport := engine.PutOntoBattlefieldOwnedBy(g, 3, 2, "Zulaport Cutthroat")
	engine.PutCounters(g, zulaport, model.CounterKindMinusOneMinusOne, 1)
	mustPass(t, g, 0) // Zulaport Cutthroat dies, and its ability, which player 2 controls, triggers
	if got := len(g.Stack()); got != 1 {
		t.Fatalf("len(Stack()) = %d, want 1", got)
	}
	engine.SetLife(g, 1, 0)
	engine.SetLife(g, 2, 0)
	engine.PerformStateBasedActions(g)

	if got := names(g, g.Stack()); len(got) != 0 {
		t.Errorf("Stack() = %q, want empty", got)
	}
	if got := names(g, g.Exile()); len(got) != 0 {
		t.Errorf("Exile() = %q, want empty: an ability ceases to exist, it isn't exiled", got)
	}
}

// TestRule800_4a_PhasedOutPermanentsOfEachPlayerWhoLosesAtOnceAreExiled checks 704.3, 800.4a, 702.26n: players 1 and 2 lose at once, and the phased-out permanent
// each controls but doesn't own is exiled.
func TestRule800_4a_PhasedOutPermanentsOfEachPlayerWhoLosesAtOnceAreExiled(t *testing.T) {
	t.Parallel()

	start := startAt(model.StepPrecombatMain,
		engine.Permanent{Card: "Hill Giant", Owner: 3, EnteredUnder: 1, PhasedOut: true},
		engine.Permanent{Card: "Grizzly Bears", Owner: 3, EnteredUnder: 2, PhasedOut: true},
	)
	other := engine.PlayerStart{Life: 20, Library: engine.NewLibrary("Island", "Island")}
	start.Players = append(start.Players, other, other)
	start.Players[1].Life, start.Players[2].Life = 0, 0
	g := mustStartAt(t, engine.Config{}, start)

	got := names(g, g.Exile())
	slices.Sort(got)
	if want := []string{"Grizzly Bears", "Hill Giant"}; !slices.Equal(got, want) {
		t.Errorf("Exile() = %q, want %q", got, want)
	}
}

// TestRule800_4b_ControlDoesntGoToAPlayerWhoHasLeft checks 800.4b: an effect that would give control of a permanent to a player who has left the game does nothing.
func TestRule800_4b_ControlDoesntGoToAPlayerWhoHasLeft(t *testing.T) {
	t.Parallel()

	g := mustStartAt(t, engine.Config{}, leftPlayerStart())
	bears := engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
	g.Concede(1)

	giveToPlayer1(g, bears)

	if !controls(g, 0, bears) {
		t.Errorf("Permanents(0) = %q, want Grizzly Bears still, player 1 having left", permanentNames(g, 0))
	}
}

// TestRule800_4b_APermanentPhasesInUnderNoPlayerWhoHasLeft checks 800.4b and 702.26d: that effect doesn't have a permanent phase in under the player who left either.
func TestRule800_4b_APermanentPhasesInUnderNoPlayerWhoHasLeft(t *testing.T) {
	t.Parallel()

	g := mustStartAt(t, engine.Config{}, leftPlayerStart("Brokers Confluence"))
	bears := engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
	g.Concede(1)
	giveToPlayer1(g, bears)
	choices := engine.CastChoices{Modes: []int{0, 0, 1}, Targets: [][]model.Target{{model.TargetObject(bears)}}}
	if err := g.CastSpell(0, g.Hand(0)[0], choices); err != nil {
		t.Fatalf("CastSpell(0, Brokers Confluence) returned unexpected error: %v", err)
	}
	resolveStack(t, g)

	if o, _ := g.Object(bears); !o.PhasedOut || o.Controller != 0 {
		t.Errorf("Object(%d) = phased out %t under player %d, want phased out under player 0", bears, o.PhasedOut, o.Controller)
	}

	for g.Turn() < 5 || g.Step() != model.StepUpkeep {
		passRound(t, g)
	}

	if !controls(g, 0, bears) {
		t.Errorf("Permanents(0) = %q, want Grizzly Bears phased back in", permanentNames(g, 0))
	}
}

// leftPlayerStart is a start of player 0's main phase in a game of 3 players, with the card in their hand and the lands to cast Brokers Confluence.
func leftPlayerStart(hand ...string) engine.Start {
	return engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players: []engine.PlayerStart{
			{Life: 20, Hand: hand, Library: engine.NewLibrary("Island")},
			{Life: 20, Library: engine.NewLibrary("Island")},
			{Life: 20, Library: engine.NewLibrary("Island")},
		},
		Battlefield: []engine.Permanent{{Card: "Forest"}, {Card: "Forest"}, {Card: "Forest"}, {Card: "Plains"}, {Card: "Island"}},
	}
}

// giveToPlayer1 has player 1, who has left the game, gain control of the permanent. Such a player is no legal target, so no card can name them:
// the effect is made as a resolution would.
func giveToPlayer1(g *engine.Game, id model.ObjectID) {
	engine.Create(g, id, 0, model.UntilEndOfGame, model.Continuous{Objects: model.TheseObjects{id}, Mods: []model.Mod{model.PlayerGainsControl{Player: 1}}})
}
