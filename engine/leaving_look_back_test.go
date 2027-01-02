package engine_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestRule603_10a_APermanentThatStaysIsControlledAsBeforeAPlayerLeft checks 603.10a, 603.3a, 800.4d: player 1's Control Magic is on player 0's Extractor Demon
// as player 1 concedes and their Grizzly Bears leave. The Demon goes back to player 0, but its ability is controlled by player 1, who has left, so it isn't put on the stack.
func TestRule603_10a_APermanentThatStaysIsControlledAsBeforeAPlayerLeft(t *testing.T) {
	t.Parallel()

	g := mustStartWithExtractorDemon(t)
	stolenByPlayer1(t, g, g.Permanents(0)[0])
	engine.PutOntoBattlefield(g, 1, "Grizzly Bears")

	mustConcede(t, g, 1)
	mustPass(t, g, 0)

	if got := names(g, g.Stack()); len(got) != 0 {
		t.Errorf("Stack() after the controller of Extractor Demon left = %q, want none", got)
	}
}

// TestRule603_3a_APermanentThatStayedIsControlledAsItIsOnceTheLeaverIsGone checks 603.3a, 603.10a: player 1's Control Magic is on player 0's Extractor Demon as player 1
// concedes. Player 2's Grizzly Bears are destroyed later, and the Demon's ability is player 0's.
func TestRule603_3a_APermanentThatStayedIsControlledAsItIsOnceTheLeaverIsGone(t *testing.T) {
	t.Parallel()

	g := mustStartWithExtractorDemon(t)
	demon := g.Permanents(0)[0]
	stolenByPlayer1(t, g, demon)
	bears := engine.PutOntoBattlefield(g, 2, "Grizzly Bears")

	mustConcede(t, g, 1)
	engine.MarkDamage(g, bears, 2)
	mustPass(t, g, 0)

	wantOneAbilityOfPlayer0(t, g, demon)
}

// TestRule603_10a_AnAbilityAPermanentOfTheLeaverRemovedIsntThereAsTheirPermanentsLeave checks 603.10a, 603.6c, 800.4a: player 1's Humility leaves with their
// Grizzly Bears, and Extractor Demon, which had no abilities immediately before, doesn't trigger.
func TestRule603_10a_AnAbilityAPermanentOfTheLeaverRemovedIsntThereAsTheirPermanentsLeave(t *testing.T) {
	t.Parallel()

	g := mustStartWithExtractorDemon(t)
	engine.PutOntoBattlefield(g, 1, "Humility")
	engine.PutOntoBattlefield(g, 1, "Grizzly Bears")

	mustConcede(t, g, 1)
	mustPass(t, g, 0)

	if got := names(g, g.Stack()); len(got) != 0 {
		t.Errorf("Stack() after Humility's owner left = %q, want none", got)
	}
}

// TestRule603_6c_APermanentThatStaysSeesAPermanentLeaveWithItsOwner checks 603.6c, 800.4a: Extractor Demon triggers once as player 1's Grizzly Bears leave the game.
func TestRule603_6c_APermanentThatStaysSeesAPermanentLeaveWithItsOwner(t *testing.T) {
	t.Parallel()

	g := mustStartWithExtractorDemon(t)
	demon := g.Permanents(0)[0]
	engine.PutOntoBattlefield(g, 1, "Grizzly Bears")

	mustConcede(t, g, 1)
	mustPass(t, g, 0)

	wantOneAbilityOfPlayer0(t, g, demon)
}

// TestRule800_4a_WhatIsExiledAsAPlayerLeavesIsSeenOnceTheirEffectsHaveEnded checks 800.4a, 603.10a: player 1's Control Magic is on player 0's Extractor Demon, and player 1
// controls player 2's Grizzly Bears. As player 1 concedes, their own Grizzly Bears leave with the Control Magic, which the Demon sees as player 1's; player 2's are exiled
// afterwards, which it sees as player 0's again.
func TestRule800_4a_WhatIsExiledAsAPlayerLeavesIsSeenOnceTheirEffectsHaveEnded(t *testing.T) {
	t.Parallel()

	g := mustStartWithExtractorDemon(t)
	demon := g.Permanents(0)[0]
	stolenByPlayer1(t, g, demon)
	engine.PutOntoBattlefield(g, 1, "Grizzly Bears")
	engine.PutOntoBattlefieldOwnedBy(g, 2, 1, "Grizzly Bears")

	mustConcede(t, g, 1)
	mustPass(t, g, 0)

	wantOneAbilityOfPlayer0(t, g, demon)
}

// TestRule800_4a_APermanentTheLeaverOnlyControlledIsSeenToBeExiledOnce checks 800.4a: player 1 controls player 2's Grizzly Bears, which are exiled as player 1 concedes,
// and Extractor Demon triggers once.
func TestRule800_4a_APermanentTheLeaverOnlyControlledIsSeenToBeExiledOnce(t *testing.T) {
	t.Parallel()

	g := mustStartWithExtractorDemon(t)
	demon := g.Permanents(0)[0]
	engine.PutOntoBattlefieldOwnedBy(g, 2, 1, "Grizzly Bears")

	mustConcede(t, g, 1)
	mustPass(t, g, 0)

	wantOneAbilityOfPlayer0(t, g, demon)
}

// TestRule704_8_APermanentThatStaysSeesWhatDiesAsAPlayerLosesAsItWasBefore checks 704.3, 704.8, 603.10a: player 2's Grizzly Bears are destroyed in the event in which
// player 1, whose Control Magic is on player 0's Extractor Demon, loses. The Demon's ability is player 1's, so nothing is put on the stack.
func TestRule704_8_APermanentThatStaysSeesWhatDiesAsAPlayerLosesAsItWasBefore(t *testing.T) {
	t.Parallel()

	g := mustStartWithExtractorDemon(t)
	stolenByPlayer1(t, g, g.Permanents(0)[0])
	bears := engine.PutOntoBattlefield(g, 2, "Grizzly Bears")
	engine.MarkDamage(g, bears, 2)
	engine.SetLife(g, 1, 0)

	mustPass(t, g, 0)

	if got := names(g, g.Stack()); len(got) != 0 {
		t.Errorf("Stack() after the controller of Extractor Demon lost = %q, want none", got)
	}
}

// TestRule704_8_APermanentDestroyedAsAPlayerLosesSeesTheirPermanentsLeaveOnce checks 704.8, 603.10a, 800.4a: Extractor Demon is destroyed in the event in which player 1 loses,
// and triggers once for their Grizzly Bears leaving.
func TestRule704_8_APermanentDestroyedAsAPlayerLosesSeesTheirPermanentsLeaveOnce(t *testing.T) {
	t.Parallel()

	g := mustStartWithExtractorDemon(t)
	demon := g.Permanents(0)[0]
	engine.MarkDamage(g, demon, 5)
	engine.PutOntoBattlefield(g, 1, "Grizzly Bears")
	engine.SetLife(g, 1, 0)

	mustPass(t, g, 0)

	wantOneAbilityOfPlayer0(t, g, demon)
}

// TestRule800_4a_APermanentDestroyedAsAPlayerLosesDoesntSeeWhatIsExiledLater checks 800.4a, 603.10a, 704.3: Extractor Demon is destroyed in the event in which
// player 1 loses, before player 2's Grizzly Bears, which player 1 still controls, are exiled.
func TestRule800_4a_APermanentDestroyedAsAPlayerLosesDoesntSeeWhatIsExiledLater(t *testing.T) {
	t.Parallel()

	g := mustStartWithExtractorDemon(t)
	engine.MarkDamage(g, g.Permanents(0)[0], 5)
	engine.PutOntoBattlefieldOwnedBy(g, 2, 1, "Grizzly Bears")
	engine.SetLife(g, 1, 0)

	mustPass(t, g, 0)

	if got := names(g, g.Stack()); len(got) != 0 {
		t.Errorf("Stack() after Extractor Demon was destroyed = %q, want none", got)
	}
}

// TestRule800_4a_APermanentThatLeftWithItsOwnerDoesntSeeWhatIsExiledLater checks 800.4a, 603.10a: player 0 controls player 1's Extractor Demon, which leaves the game
// with its owner before player 2's Grizzly Bears, which player 1 controls, are exiled. Player 0's own Demon sees both leave.
func TestRule800_4a_APermanentThatLeftWithItsOwnerDoesntSeeWhatIsExiledLater(t *testing.T) {
	t.Parallel()

	g := mustStartWithExtractorDemon(t)
	demon := g.Permanents(0)[0]
	engine.PutOntoBattlefieldOwnedBy(g, 1, 0, "Extractor Demon")
	engine.PutOntoBattlefieldOwnedBy(g, 2, 1, "Grizzly Bears")

	mustConcede(t, g, 1)
	mustPass(t, g, 0)

	stack := g.Stack()
	if len(stack) != 2 || g.Source(stack[0]) != demon || g.Source(stack[1]) != demon {
		t.Errorf("Stack() = %q, want two abilities of the Extractor Demon that stayed", names(g, stack))
	}
}

// mustStartWithExtractorDemon starts a game of three players in player 0's main phase, with their Extractor Demon on the battlefield.
func mustStartWithExtractorDemon(t *testing.T) *engine.Game {
	t.Helper()

	return mustStartAt(t, engine.Config{Catalog: mustCatalog(t, extractorDemon())}, engine.Start{
		Turn: 3, Step: model.StepPrecombatMain, Players: []engine.PlayerStart{{Life: 20}, {Life: 20}, {Life: 20}},
		Battlefield: []engine.Permanent{{Card: "Extractor Demon"}},
	})
}

// extractorDemon is Extractor Demon, wired as far as when it triggers.
func extractorDemon() *model.OracleCard {
	return model.PartlyWired(model.Permanent(model.CopiableValues{
		Name:      "Extractor Demon",
		ManaCost:  model.ManaCost{Generic: 4, Symbols: model.Mana{model.ColorBlack: 2}},
		Types:     model.NewTypeSet(model.CardTypeCreature),
		Subtypes:  model.ListOf("Demon"),
		Power:     5,
		Toughness: 5,
		Keywords:  model.NewKeywordSet(model.KeywordFlying),
		Abilities: []model.Ability{
			model.Whenever(model.LeavesTheBattlefield(model.A(model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeCreature), Another: true})), model.Do(func(model.Ctx) {})),
		},
	}), "the milling and unearth")
}

// stolenByPlayer1 puts player 1's Control Magic onto the battlefield, on the permanent.
func stolenByPlayer1(t *testing.T, g *engine.Game, id model.ObjectID) {
	t.Helper()

	if !engine.Attach(g, engine.PutOntoBattlefield(g, 1, "Control Magic"), id) {
		t.Fatalf("Attach(Control Magic, %s) = false, want true", g.Name(id))
	}
}

// wantOneAbilityOfPlayer0 checks that the stack holds one ability, of the source, controlled by player 0.
func wantOneAbilityOfPlayer0(t *testing.T, g *engine.Game, source model.ObjectID) {
	t.Helper()

	stack := g.Stack()
	if len(stack) != 1 {
		t.Fatalf("Stack() = %q, want one ability of %s", names(g, stack), g.Name(source))
	}
	if from, by := g.Source(stack[0]), mustController(g, stack[0]); from != source || by != 0 {
		t.Errorf("Stack() holds an ability of %s controlled by player %d, want one of %s controlled by player 0", g.Name(from), by, g.Name(source))
	}
}
