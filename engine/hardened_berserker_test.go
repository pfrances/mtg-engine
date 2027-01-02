package engine_test

// Hardened Berserker: "Whenever this creature attacks, the next spell you cast this turn costs {1} less to cast." (611.2f, 601.2f)

import (
	"errors"
	"reflect"
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// newBerserkerGame starts a game of three players in which player 0 attacks player 1 on turn 1 with that many Hardened Berserkers, and their triggers have resolved:
// player 0 has priority in the declare attackers step. It returns the Berserkers.
func newBerserkerGame(t *testing.T, berserkers int) (*engine.Game, []model.ObjectID) {
	t.Helper()

	g := newThreePlayerGame(t, nil)
	var attacks []model.Attack
	var ids []model.ObjectID
	for range berserkers {
		id := engine.PutOntoBattlefield(g, 0, "Hardened Berserker")
		ids = append(ids, id)
		attacks = append(attacks, model.Attack{Attacker: id, Defender: 1})
	}
	mustPassUntil(t, g, 1, model.StepPrecombatMain)
	mustReachDeclareAttackers(t, g)
	mustDeclareAttackers(t, g, attacks...)
	for range berserkers {
		passAll(t, g) // each trigger resolves
	}
	return g, ids
}

// wantCastCost fails the test unless player 0 would pay the cost to cast the card.
func wantCastCost(t *testing.T, g *engine.Game, card model.ObjectID, want model.Cost) {
	t.Helper()

	total, err := g.CastCost(0, card, engine.CastChoices{})
	if err != nil {
		t.Fatalf("CastCost(0, %s) returned unexpected error: %v", g.Name(card), err)
	}
	if got := total.Cost; !reflect.DeepEqual(got, want) {
		t.Errorf("CastCost(0, %s) = %s, want %s", g.Name(card), formatCost(got), formatCost(want))
	}
}

// TestRule611_2f_HardenedBerserkersReductionIsUsedUpByTheNextSpellItsControllerCasts checks 611.2f, 601.2f: after the trigger, Heroic Intervention costs {G}, and casting it with {G}
// uses the reduction up, so the next one costs {1}{G} again.
func TestRule611_2f_HardenedBerserkersReductionIsUsedUpByTheNextSpellItsControllerCasts(t *testing.T) {
	t.Parallel()

	g, _ := newBerserkerGame(t, 1)
	first := engine.PutInHand(g, 0, "Heroic Intervention")[0]
	wantCastCost(t, g, first, manaCost(0, G))

	mustCastWith(t, g, 0, "Heroic Intervention", engine.CastChoices{}, G)

	second := engine.PutInHand(g, 0, "Heroic Intervention")[0]
	wantCastCost(t, g, second, manaCost(1, G))
}

// TestListingActionsLeavesHardenedBerserkersReductionUnused checks that listing what a player can do, which costs each spell they could cast, uses up no reduction (#123 PR 2b):
// only casting does.
func TestListingActionsLeavesHardenedBerserkersReductionUnused(t *testing.T) {
	t.Parallel()

	g, _ := newBerserkerGame(t, 1)
	intervention := engine.PutInHand(g, 0, "Heroic Intervention")[0]

	g.Actions(0)
	g.Actions(0)

	wantCastCost(t, g, intervention, manaCost(0, G))
}

// TestRule611_2f_AnotherPlayersSpellDoesntUseUpHardenedBerserkersReduction checks 611.2f: the reduction is for the next spell "you" cast, so a spell player 1 casts with priority
// leaves it, and player 0 still pays {G} for theirs.
func TestRule611_2f_AnotherPlayersSpellDoesntUseUpHardenedBerserkersReduction(t *testing.T) {
	t.Parallel()

	g, _ := newBerserkerGame(t, 1)
	intervention := engine.PutInHand(g, 0, "Heroic Intervention")[0]
	mustPass(t, g, 0) // player 1 has priority

	mustCastWith(t, g, 1, "Heroic Intervention", engine.CastChoices{}, G, model.ColorColorless)

	wantCastCost(t, g, intervention, manaCost(0, G))
}

// TestRule611_2f_ASpellWithNoGenericManaUsesUpHardenedBerserkersReduction checks 611.2f: the reduction is for the next spell its controller casts, whether or not it takes anything off
// that spell's cost, as the Oracle text says. Supernatural Stamina costs {B}, which {1} less leaves unchanged, and it uses the reduction up all the same.
func TestRule611_2f_ASpellWithNoGenericManaUsesUpHardenedBerserkersReduction(t *testing.T) {
	t.Parallel()

	g, berserkers := newBerserkerGame(t, 1)

	mustCastWith(t, g, 0, "Supernatural Stamina", engine.CastChoices{Targets: oneEach(model.TargetObject(berserkers[0]))}, B)

	intervention := engine.PutInHand(g, 0, "Heroic Intervention")[0]
	wantCastCost(t, g, intervention, manaCost(1, G))
}

// TestRule611_2f_TwoHardenedBerserkersReductionsBothApplyToTheNextSpellAndAreBothUsedUp checks 611.2f, 601.2f: two Berserkers that attacked give two reductions, which both apply
// to the next spell, a Hill Giant that costs {1}{R} then, and both are used up by it.
func TestRule611_2f_TwoHardenedBerserkersReductionsBothApplyToTheNextSpellAndAreBothUsedUp(t *testing.T) {
	t.Parallel()

	g, _ := newBerserkerGame(t, 2)
	mustPassUntil(t, g, 1, model.StepPostcombatMain)
	giant := engine.PutInHand(g, 0, "Hill Giant")[0]
	wantCastCost(t, g, giant, manaCost(1, R))

	mustCastWith(t, g, 0, "Hill Giant", engine.CastChoices{}, R, model.ColorColorless)

	intervention := engine.PutInHand(g, 0, "Heroic Intervention")[0]
	wantCastCost(t, g, intervention, manaCost(1, G))
}

// TestRule514_2_HardenedBerserkersUnusedReductionEndsInTheCleanupStep checks 514.2: "this turn" ends the reduction in the cleanup step of the turn it was created in, though no spell used it,
// so Grizzly Bears costs {1}{G} in player 0's next turn, turn 4.
func TestRule514_2_HardenedBerserkersUnusedReductionEndsInTheCleanupStep(t *testing.T) {
	t.Parallel()

	g, _ := newBerserkerGame(t, 1)
	mustPassUntil(t, g, 4, model.StepPrecombatMain)

	bears := engine.PutInHand(g, 0, "Grizzly Bears")[0]
	wantCastCost(t, g, bears, manaCost(1, G))
}

// TestRule601_2e_ARefusedCastLeavesHardenedBerserkersReductionUnused checks 601.2e, 734.1: a cast that can't be paid is refused and its acts undone, so it uses nothing up:
// player 0, with no mana, can't cast Heroic Intervention, and it still costs {G} afterwards.
func TestRule601_2e_ARefusedCastLeavesHardenedBerserkersReductionUnused(t *testing.T) {
	t.Parallel()

	g, _ := newBerserkerGame(t, 1)
	intervention := engine.PutInHand(g, 0, "Heroic Intervention")[0]

	if err := g.CastSpell(0, intervention, engine.CastChoices{}); !errors.Is(err, engine.ErrNotEnoughMana) {
		t.Fatalf("CastSpell(0, Heroic Intervention) with no mana error = %v, want %v", err, engine.ErrNotEnoughMana)
	}

	wantCastCost(t, g, intervention, manaCost(0, G))
}

// TestRule608_2g_ASpellCastAsAnotherResolvesUsesUpHardenedBerserkersReduction checks 608.2g, 611.2f: Shiko's enters trigger has player 0 cast a copy of Heartless Act without paying its mana cost
// while a reduction of {1} for their next spell is in force, and the cast uses it up, though there is no cost to reduce: Heroic Intervention costs {1}{G} afterwards.
// The reduction is the one Hardened Berserker's trigger creates, made as the trigger would have, as only a spell cast in the main phase can put Shiko's trigger on the stack.
func TestRule608_2g_ASpellCastAsAnotherResolvesUsesUpHardenedBerserkersReduction(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhaseWith(t, nil)
	engine.PutOntoBattlefield(g, 1, bears) // a creature for Heartless Act to target
	engine.PutInGraveyard(g, 0, "Heartless Act")
	mustCastWith(t, g, 0, "Shiko, Paragon of the Way", engine.CastChoices{}, model.ColorBlue, model.ColorRed, model.ColorWhite, model.ColorColorless, model.ColorColorless)
	passAll(t, g) // Shiko resolves, and its trigger is put on the stack
	engine.Create(g, g.Permanents(0)[0], 0, model.Next(model.UntilEndOfTurn), model.Continuous{Rules: []model.ScopedRulesMod{{Mod: model.CostLess(1, func(v model.View, c model.AnnouncedCasting) bool { return c.Player == v.You() })}}})
	passAll(t, g) // the trigger resolves, and player 0 casts the copy
	if got := names(g, g.Stack()); !slices.Equal(got, []string{"Heartless Act"}) {
		t.Fatalf("Stack() = %q, want a copy of Heartless Act", got)
	}

	wantCastCost(t, g, engine.PutInHand(g, 0, "Heroic Intervention")[0], manaCost(1, G))
}
