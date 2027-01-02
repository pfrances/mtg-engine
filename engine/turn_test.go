package engine_test

import (
	"errors"
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestRule500_StepsProceedInOrderWhenAllPlayersPass checks 500.1, 500.2: a turn goes through its steps in a fixed order, and a step ends once every player passes in succession with an empty stack.
// 502.4, 514.3: nobody receives priority during untap and cleanup, so they are never observed; 508.8: with no attackers, the declare blockers and combat damage steps are skipped.
func TestRule500_StepsProceedInOrderWhenAllPlayersPass(t *testing.T) {
	t.Parallel()

	g := newStockedGame(t)

	want := []model.Step{
		model.StepUpkeep, model.StepDraw, model.StepPrecombatMain,
		model.StepBeginningOfCombat, model.StepDeclareAttackers, model.StepEndOfCombat,
		model.StepPostcombatMain, model.StepEnd,
	}
	for _, s := range want {
		if got := g.Step(); got != s {
			t.Fatalf("Step() = %v, want %v", got, s)
		}
		if got := g.ActivePlayer(); got != 0 {
			t.Fatalf("ActivePlayer() during %v = %d, want 0", s, got)
		}
		passAll(t, g)
	}

	if got := g.ActivePlayer(); got != 1 {
		t.Errorf("ActivePlayer() after the first turn = %d, want 1", got)
	}
	if got := g.Step(); got != model.StepUpkeep {
		t.Errorf("Step() after the first turn = %v, want %v", got, model.StepUpkeep)
	}
	if got := g.Turn(); got != 2 {
		t.Errorf("Turn() after the first turn = %d, want 2", got)
	}
}

// TestRule117_PriorityPassesInTurnOrder checks 117.3a, 117.3d: the active player receives priority first, then it moves on in turn order.
func TestRule117_PriorityPassesInTurnOrder(t *testing.T) {
	t.Parallel()

	g := newStockedGame(t)
	for _, p := range []model.PlayerID{0, 1, 2, 3} {
		if got, ok := engine.PriorityPlayer(g); !ok || got != p {
			t.Fatalf("PriorityPlayer() = %d, %t, want %d, true", got, ok, p)
		}
		mustPass(t, g, g.WaitsOn().Player)
	}

	if got := g.Step(); got != model.StepDraw {
		t.Errorf("Step() after 4 passes = %v, want %v", got, model.StepDraw)
	}
	if got, ok := engine.PriorityPlayer(g); !ok || got != 0 {
		t.Errorf("PriorityPlayer() after 4 passes = %d, %t, want 0, true", got, ok)
	}
}

// TestRule500_2_AStepDoesntEndAsTheStackBecomesEmpty checks 500.2, 405.5: resolving the last object on the stack doesn't end the step; every player then passes in succession
// with the stack empty before it does.
func TestRule500_2_AStepDoesntEndAsTheStackBecomesEmpty(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	mustCastWithManaInPool(t, g, 0, "Opt", model.ColorBlue)

	passAll(t, g) // Opt resolves

	for p := range model.PlayerID(4) {
		if got := g.Step(); got != model.StepPrecombatMain {
			t.Fatalf("Step() before player %d passed = %v, want %v", p, got, model.StepPrecombatMain)
		}
		mustPass(t, g, g.WaitsOn().Player)
	}
	if got := g.Step(); got != model.StepBeginningOfCombat {
		t.Errorf("Step() after all passed with the stack empty = %v, want %v", got, model.StepBeginningOfCombat)
	}
}

// TestRule117_3c_ThePlayerWhoActsReceivesPriorityAgain checks 117.3c, 116.3, 117.4: a player who casts a spell, activates an ability or takes a special action
// receives priority again, not the active player or the next one, and the passes made before don't count toward all players passing in succession.
// Playing a land is the special action (116.2a), which only the active player can take.
func TestRule117_3c_ThePlayerWhoActsReceivesPriorityAgain(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		actor model.PlayerID // the players before them pass first
		act   func(t *testing.T, g *engine.Game) error
	}{
		{name: "cast_a_spell", actor: 3, act: func(t *testing.T, g *engine.Game) error {
			t.Helper()

			engine.PutInHand(g, 3, "Opt")
			engine.AddMana(g, 3, model.ColorBlue)
			return g.CastSpell(3, inHand(t, g, 3, "Opt"), engine.CastChoices{})
		}},
		{name: "activate_an_ability", actor: 3, act: func(_ *testing.T, g *engine.Game) error {
			monolith := engine.PutOntoBattlefield(g, 3, grimMonolith)
			for range 4 {
				engine.AddMana(g, 3, model.ColorColorless)
			}
			return g.ActivateAbility(3, monolith, grimMonolithsUntap, engine.CastChoices{})
		}},
		{name: "activate_a_mana_ability", actor: 3, act: func(_ *testing.T, g *engine.Game) error {
			return g.TapForMana(3, engine.PutOntoBattlefield(g, 3, "Forest"), engine.ManaChoice{})
		}},
		{name: "play_a_land", actor: 0, act: func(t *testing.T, g *engine.Game) error {
			t.Helper()

			// The active player has priority again with three passes made: player 1 acts, then everyone else passes.
			mustPass(t, g, 0) // player 0
			mustTapForMana(t, g, 1, engine.PutOntoBattlefield(g, 1, "Forest"))
			for range 3 {
				mustPass(t, g, g.WaitsOn().Player) // players 1, 2 and 3
			}
			_, err := g.PlayLand(0, inHand(t, g, 0, "Island"))
			return err
		}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			g := mustNewGameInMainPhase(t)
			for range tc.actor {
				mustPass(t, g, g.WaitsOn().Player)
			}

			if err := tc.act(t, g); err != nil {
				t.Fatalf("player %d's action returned unexpected error: %v", tc.actor, err)
			}

			if got, ok := engine.PriorityPlayer(g); !ok || got != tc.actor {
				t.Fatalf("PriorityPlayer() after acting = %d, %t, want %d, true", got, ok, tc.actor)
			}
			stack := len(g.Stack())
			for range 3 {
				mustPass(t, g, g.WaitsOn().Player)
			}
			if got := len(g.Stack()); got != stack {
				t.Errorf("len(Stack()) after three passes = %d, want %d: the fourth player hasn't passed since the action", got, stack)
			}
			if got := g.Step(); got != model.StepPrecombatMain {
				t.Errorf("Step() after three passes = %v, want %v", got, model.StepPrecombatMain)
			}
		})
	}
}

// TestRule117_5_StateBasedActionsThenWaitingTriggersBeforePriority checks 117.5, 704.3, 603.3b: before a player receives priority, state-based actions are performed,
// and only then do the waiting triggered abilities go on the stack, together. Player 1 casts Opt, which triggers player 3's Ishai, while player 0's Zulaport Cutthroat
// has 0 toughness: Cutthroat dies first, so its ability and Ishai's go on the stack in APNAP order, the active player's below.
func TestRule117_5_StateBasedActionsThenWaitingTriggersBeforePriority(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	zulaport := engine.PutOntoBattlefield(g, 0, "Zulaport Cutthroat")
	ishaisID := engine.PutOntoBattlefield(g, 3, ishai)
	mustPass(t, g, 0) // player 0
	engine.PutInHand(g, 1, "Opt")
	engine.AddMana(g, 1, model.ColorBlue)
	engine.PutCounters(g, zulaport, model.CounterKindMinusOneMinusOne, 1) // no check until a player would receive priority

	if err := g.CastSpell(1, inHand(t, g, 1, "Opt"), engine.CastChoices{}); err != nil {
		t.Fatalf("CastSpell(1, Opt) returned unexpected error: %v", err)
	}

	if got, want := names(g, g.Graveyard(0)), []string{"Zulaport Cutthroat"}; !slices.Equal(got, want) {
		t.Errorf("Graveyard(0) = %q, want %q", got, want)
	}
	stack := g.Stack()
	if len(stack) != 3 {
		t.Fatalf("Stack() = %q, want Opt and two triggered abilities", names(g, stack))
	}
	if got, want := []model.ObjectID{g.Source(stack[1]), g.Source(stack[2])}, []model.ObjectID{zulaport, ishaisID}; !slices.Equal(got, want) {
		t.Errorf("sources of the abilities, bottom first = %v, want %v: Zulaport Cutthroat's, then Ishai's", got, want)
	}
	if got, ok := engine.PriorityPlayer(g); !ok || got != 1 {
		t.Errorf("PriorityPlayer() = %d, %t, want 1, true", got, ok)
	}
}

// TestNewGameRejectsFewerThanTwoPlayers checks that a game can't start with nobody to play against.
func TestNewGameRejectsFewerThanTwoPlayers(t *testing.T) {
	t.Parallel()

	if _, err := engine.NewGame(engine.Config{}, make([]engine.Deck, 1)); !errors.Is(err, engine.ErrTooFewPlayers) {
		t.Errorf("NewGame(one deck) error = %v, want %v", err, engine.ErrTooFewPlayers)
	}
}

// TestRule109_3_CardsOutsideTheCatalogCantStartTheGame checks 109.3: the engine doesn't know the characteristics of a card outside its catalog,
// so a game can't start with one in a library.
func TestRule109_3_CardsOutsideTheCatalogCantStartTheGame(t *testing.T) {
	t.Parallel()

	cfg, decks := engine.Config{Format: model.FormatNoCommander}, []engine.Deck{{Library: []string{"Island", "Black Lotus"}}, {}}
	if _, err := engine.NewGame(cfg, decks); !errors.Is(err, engine.ErrUnknownCard) {
		t.Errorf("NewGame(%+v, %+v) error = %v, want %v", cfg, decks, err, engine.ErrUnknownCard)
	}
}

// TestRule514_3a_PlayersReceivePriorityInCleanupOnlyIfSomethingHappens checks 514.3a: Zulaport Cutthroat dies to state-based actions during the cleanup step,
// so its ability triggers and players receive priority in that step; once it has resolved and everyone passes, another cleanup step begins,
// in which nothing happens, so nobody receives priority and the next turn begins.
func TestRule514_3a_PlayersReceivePriorityInCleanupOnlyIfSomethingHappens(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	zulaport := engine.PutOntoBattlefield(g, 0, "Zulaport Cutthroat")
	mustPassUntil(t, g, 1, model.StepEnd)
	for range 3 {
		mustPass(t, g, g.WaitsOn().Player)
	}
	engine.PutCounters(g, zulaport, model.CounterKindMinusOneMinusOne, 1) // after the last check before cleanup

	mustPass(t, g, 3) // the end step ends, and the cleanup step begins

	if got := g.Step(); got != model.StepCleanup {
		t.Fatalf("Step() = %v, want %v", got, model.StepCleanup)
	}
	if got := g.Graveyard(0); !slices.Contains(names(g, got), "Zulaport Cutthroat") {
		t.Errorf("Graveyard(0) = %q, want Zulaport Cutthroat", names(g, got))
	}
	if got := len(g.Stack()); got != 1 {
		t.Fatalf("len(Stack()) = %d, want 1: Zulaport Cutthroat's ability", got)
	}
	if got, ok := engine.PriorityPlayer(g); !ok || got != 0 {
		t.Errorf("PriorityPlayer() = %d, %t, want 0, true", got, ok)
	}

	passAll(t, g) // the ability resolves

	if got := g.Life(0); got != 41 {
		t.Errorf("Life(0) = %d, want 41", got)
	}
	if got := g.Step(); got != model.StepCleanup {
		t.Fatalf("Step() after the ability resolved = %v, want %v", got, model.StepCleanup)
	}

	passAll(t, g) // another cleanup step, then the next turn

	if got, want := g.Turn(), 2; got != want {
		t.Errorf("Turn() = %d, want %d", got, want)
	}
	if got := g.Step(); got != model.StepUpkeep {
		t.Errorf("Step() = %v, want %v", got, model.StepUpkeep)
	}
}

// TestRule117_1_OnlyThePlayerWithPriorityIsOfferedActions checks 117.1, 305.1: a player without priority is offered nothing, and one who receives it in another player's main phase
// is offered neither a land to play nor to equip, which takes their own (116.2a, 602.5d, 702.6a).
func TestRule117_1_OnlyThePlayerWithPriorityIsOfferedActions(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	engine.PutInHand(g, 1, "Island")
	boots := engine.PutOntoBattlefield(g, 1, "Swiftfoot Boots")
	bears := engine.PutOntoBattlefield(g, 1, "Grizzly Bears")
	engine.AddMana(g, 1, model.ColorColorless)

	if got := g.Actions(1); got != nil {
		t.Errorf("Actions(1) while player 0 has priority = %+v, want none", got)
	}

	mustPass(t, g, 0) // player 1 has priority in player 0's main phase

	if got := g.Actions(0); got != nil {
		t.Errorf("Actions(0) once player 0 has passed = %+v, want none", got)
	}
	actions := g.Actions(1)
	if len(actions) == 0 {
		t.Fatal("Actions(1) with priority = none, want to pass at least")
	}
	for _, a := range actions {
		if a.Kind == engine.ActionKindPlayLand || a.Object == boots {
			t.Errorf("Actions(1) in player 0's main phase offer %+v, want neither a land nor equip", a)
		}
	}
	err := g.ActivateAbility(1, boots, equipAbility, engine.CastChoices{Targets: oneEach(model.TargetObject(bears))})
	if !errors.Is(err, engine.ErrCantActivateNow) {
		t.Errorf("ActivateAbility(1, Swiftfoot Boots) in player 0's main phase = %v, want %v", err, engine.ErrCantActivateNow)
	}
}

// TestRule103_8_PlayerZeroReceivesPriorityInTheirUpkeepAsTheGameStarts checks 103.8, 117.3a, 502.4: once the opening hands are kept, the starting player takes their first turn,
// and is the first to receive priority in it, in its upkeep.
func TestRule103_8_PlayerZeroReceivesPriorityInTheirUpkeepAsTheGameStarts(t *testing.T) {
	t.Parallel()

	decks := []engine.Deck{{Library: slices.Repeat([]string{"Island"}, 10)}, {Library: slices.Repeat([]string{"Island"}, 10)}}
	g := mustNewGameWithOpeningHands(t, engine.Config{}, decks)

	if p, ok := engine.PriorityPlayer(g); !ok || p != 0 || g.Step() != model.StepUpkeep || g.Turn() != 1 {
		t.Errorf("PriorityPlayer() = %d, %t in step %v of turn %d, want 0 in the upkeep of turn 1", p, ok, g.Step(), g.Turn())
	}
}
