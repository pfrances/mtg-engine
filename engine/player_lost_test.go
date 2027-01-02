package engine_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestRule603_9_APlayerConcedingTriggersWhatTriggersOnAPlayerLosing checks 603.9: Blood Tyrant triggers as a player leaves by conceding.
func TestRule603_9_APlayerConcedingTriggersWhatTriggersOnAPlayerLosing(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	tyrant := engine.PutOntoBattlefield(g, 0, "Blood Tyrant")

	mustConcede(t, g, 2)
	mustPass(t, g, 0) // player 0 passes, and the ability goes on the stack before player 1 receives priority
	passRound(t, g)

	if o, _ := g.Object(tyrant); o.Counters.Of(model.CounterKindPlusOnePlusOne) != 5 {
		t.Errorf("+1/+1 counters on Blood Tyrant = %d, want 5", o.Counters.Of(model.CounterKindPlusOnePlusOne))
	}
}

// TestRule603_9_EachPlayerWhoLosesAsStateBasedActionsTriggersIt checks 603.9, 603.2c: two players at 0 life lose at once, and Blood Tyrant triggers once for each.
func TestRule603_9_EachPlayerWhoLosesAsStateBasedActionsTriggersIt(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	tyrant := engine.PutOntoBattlefield(g, 0, "Blood Tyrant")
	engine.SetLife(g, 2, 0)
	engine.SetLife(g, 3, 0)

	mustPass(t, g, 0)
	if got := names(g, g.Stack()); len(got) != 2 {
		t.Errorf("Stack() after two players lost = %q, want two abilities of Blood Tyrant", got)
	}

	passRound(t, g)
	passRound(t, g)

	if o, _ := g.Object(tyrant); o.Counters.Of(model.CounterKindPlusOnePlusOne) != 10 {
		t.Errorf("+1/+1 counters on Blood Tyrant = %d, want 10", o.Counters.Of(model.CounterKindPlusOnePlusOne))
	}
}

// TestRule603_9_APlayerLosingToAnEffectTriggersIt checks 603.9, 104.3e: the ability of Door to Nothingness makes a player lose.
func TestRule603_9_APlayerLosingToAnEffectTriggersIt(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	tyrant := engine.PutOntoBattlefield(g, 0, "Blood Tyrant")

	mustOpenDoor(t, g, 2)
	passRound(t, g)

	if o, _ := g.Object(tyrant); o.Counters.Of(model.CounterKindPlusOnePlusOne) != 5 {
		t.Errorf("+1/+1 counters on Blood Tyrant = %d, want 5", o.Counters.Of(model.CounterKindPlusOnePlusOne))
	}
}

// TestRule603_10f_APlayerLosingTriggersWhatLeavesWithThem checks 603.10f, 800.4a: player 0 controls a Blood Tyrant that player 1 owns, which leaves the game as player 1 loses it,
// and its ability, which looks back in time, triggers all the same.
func TestRule603_10f_APlayerLosingTriggersWhatLeavesWithThem(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	tyrant := engine.PutOntoBattlefieldOwnedBy(g, 1, 0, "Blood Tyrant")

	mustConcede(t, g, 1)
	mustPass(t, g, 0)

	stack := g.Stack()
	if len(stack) != 1 || g.Source(stack[0]) != tyrant {
		t.Errorf("Stack() after Blood Tyrant's owner lost = %q, want the ability of the Tyrant", names(g, stack))
	}
}

// TestRule603_3_APlayerLosingTriggersNothingOntoTheStackBeforeBlockersAreDeclared checks 603.3, 509.1: a defending player concedes while another has blockers to declare,
// so no player receives priority yet and Blood Tyrant's ability waits.
func TestRule603_3_APlayerLosingTriggersNothingOntoTheStackBeforeBlockersAreDeclared(t *testing.T) {
	t.Parallel()

	g := attackedByBears(t)
	engine.PutOntoBattlefield(g, 0, "Blood Tyrant")

	mustConcede(t, g, 1)

	if got := names(g, g.Stack()); len(got) != 0 {
		t.Errorf("Stack() before player 2 declares blockers = %q, want none", got)
	}
}

// TestRule603_10f_APermanentThatStaysIsControlledAsBeforeThePlayerLeft checks 603.10f, 603.3a, 800.4d: player 1's Control Magic is on player 0's Blood Tyrant
// as player 1 concedes. The Tyrant stays and goes back to player 0, but its ability is controlled by player 1, who has left, so it isn't put on the stack.
func TestRule603_10f_APermanentThatStaysIsControlledAsBeforeThePlayerLeft(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	underControlMagic(t, g, "Blood Tyrant", 1)

	mustConcede(t, g, 1)
	mustPass(t, g, 0)

	if got := names(g, g.Stack()); len(got) != 0 {
		t.Errorf("Stack() after the controller of Blood Tyrant lost = %q, want none", got)
	}
}

// TestRule603_10f_APlayerLosingAsStateBasedActionsIsLookedBackOn checks 603.10f, 603.3a for a player who loses as state-based actions are performed (704.5a).
func TestRule603_10f_APlayerLosingAsStateBasedActionsIsLookedBackOn(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	underControlMagic(t, g, "Blood Tyrant", 1)
	engine.SetLife(g, 1, 0)

	mustPass(t, g, 0)

	if got := names(g, g.Stack()); len(got) != 0 {
		t.Errorf("Stack() after the controller of Blood Tyrant lost = %q, want none", got)
	}
}

// TestRule603_10f_AnAbilityAPermanentOfTheLeaverRemovedDoesntTrigger checks 603.10f, 800.4a: player 1's Humility leaves with them,
// and Blood Tyrant, which had no abilities immediately before, doesn't trigger.
func TestRule603_10f_AnAbilityAPermanentOfTheLeaverRemovedDoesntTrigger(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	engine.PutOntoBattlefield(g, 0, "Blood Tyrant")
	engine.PutOntoBattlefield(g, 1, "Humility")

	mustConcede(t, g, 1)
	mustPass(t, g, 0)

	if got := names(g, g.Stack()); len(got) != 0 {
		t.Errorf("Stack() after Humility's owner lost = %q, want none", got)
	}
}

// TestRule704_8_APermanentDestroyedAsAPlayerLosesSeesThemLose checks 603.10f, 704.3, 704.8: Blood Tyrant is destroyed in the event in which a player loses,
// and its ability triggers, as it was on the battlefield immediately before.
func TestRule704_8_APermanentDestroyedAsAPlayerLosesSeesThemLose(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	tyrant := engine.PutOntoBattlefield(g, 0, "Blood Tyrant")
	engine.MarkDamage(g, tyrant, 5)
	engine.SetLife(g, 2, 0)

	mustPass(t, g, 0)

	stack := g.Stack()
	if len(stack) != 1 || g.Source(stack[0]) != tyrant {
		t.Errorf("Stack() after a player lost as Blood Tyrant was destroyed = %q, want the ability of the Tyrant", names(g, stack))
	}
}

// TestRule603_10f_AnOpponentLosingIsSeenWhileTheyAreStillInTheGame checks 603.10f, 603.9: Share the Spoils sees an opponent lose the game
// as it was immediately before, when that player was still its controller's opponent.
func TestRule603_10f_AnOpponentLosingIsSeenWhileTheyAreStillInTheGame(t *testing.T) {
	t.Parallel()

	g := mustStartAt(t, engine.Config{Catalog: mustCatalog(t, shareTheSpoils())}, engine.Start{
		Turn: 3, Step: model.StepPrecombatMain, Players: []engine.PlayerStart{{Life: 20}, {Life: 20}, {Life: 20}},
		Battlefield: []engine.Permanent{{Card: "Share the Spoils"}},
	})
	spoils := g.Permanents(0)[0]

	mustConcede(t, g, 2)
	mustPass(t, g, 0)

	stack := g.Stack()
	if len(stack) != 1 || g.Source(stack[0]) != spoils {
		t.Errorf("Stack() after an opponent lost = %q, want the ability of Share the Spoils", names(g, stack))
	}
}

// shareTheSpoils is Share the Spoils, wired as far as what it does when an opponent loses the game.
func shareTheSpoils() *model.OracleCard {
	return model.PartlyWired(model.Permanent(model.CopiableValues{
		Name:     "Share the Spoils",
		ManaCost: model.ManaCost{Generic: 1, Symbols: model.Mana{model.ColorRed: 1}},
		Types:    model.NewTypeSet(model.CardTypeEnchantment),
		Abilities: []model.Ability{
			model.Whenever(model.LoseTheGame(model.AnOpponent()), model.Do(func(ctx model.Ctx) {
				ctx.ExileTop(1, ctx.Players()...)
			})),
		},
	}), "its enters trigger and the playing of the cards it exiles")
}

// underControlMagic puts the card onto the battlefield under player 0's control, and player p's Control Magic on it.
func underControlMagic(t *testing.T, g *engine.Game, card string, p model.PlayerID) {
	t.Helper()

	id := engine.PutOntoBattlefield(g, 0, card)
	magic := engine.PutOntoBattlefield(g, p, "Control Magic")
	if !engine.Attach(g, magic, id) {
		t.Fatalf("Attach(Control Magic, %s) = false, want true", card)
	}
}
