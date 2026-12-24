package engine_test

// A spell that has flash only as long as a condition holds (601.3d): its grant to itself functions only on the stack (113.6e), so neither the card in the hand
// nor the permanent it becomes has flash, and its controller may begin to cast it as though it had flash if the condition holds as they begin.

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/engine/spellcast"
	"mtg-engine/model"
)

const merfolkOfThePearlTrident = "Merfolk of the Pearl Trident"

// inHandCost is the offer to cast the card from the hand for its mana cost, which is what the tests of timing look for.
func inHandCost(generic int, symbols ...model.Color) castOffer {
	return castOffer{Way: spellcast.Way{From: model.ZoneHand}, Cost: manaCost(generic, symbols...)}
}

// toBeginningOfCombat goes to the beginning of combat of player 0's first turn, where they could cast an instant but no sorcery, and it has priority.
func toBeginningOfCombat(t *testing.T, g *engine.Game) {
	t.Helper()

	mustPassUntil(t, g, 1, model.StepBeginningOfCombat)
	priorityToPlayer0(t, g)
}

// TestRule601_3d_CrashingTideIsCastAtInstantSpeedWhileYouControlAMerfolk checks 601.3d: Crashing Tide, "This spell has flash as long as you control a Merfolk":
// a sorcery that may be cast outside the main phase only while its controller controls a Merfolk, not an opponent.
func TestRule601_3d_CrashingTideIsCastAtInstantSpeedWhileYouControlAMerfolk(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	engine.PutOntoBattlefield(g, 1, "Grizzly Bears")
	engine.PutInHand(g, 0, "Crashing Tide")
	wantOffers(t, g, "Crashing Tide", inHandCost(2, U)) // a sorcery in its controller's main phase, as ever
	toBeginningOfCombat(t, g)
	wantOffers(t, g, "Crashing Tide")
	engine.PutOntoBattlefield(g, 1, merfolkOfThePearlTrident) // "you control": an opponent's Merfolk is none
	wantOffers(t, g, "Crashing Tide")
	merfolk := engine.PutOntoBattlefield(g, 0, merfolkOfThePearlTrident)
	wantOffers(t, g, "Crashing Tide", inHandCost(2, U))
	engine.PutIntoGraveyard(g, merfolk)
	wantOffers(t, g, "Crashing Tide")
}

// TestRule601_3d_TheCardInHandHasNoFlashButTheSpellOnTheStackHasWhileTheConditionHolds checks 601.3d, 113.6e, 611.3a: the grant functions only on the stack,
// where it isn't locked in as the spell is cast: the spell has flash for as long as its controller controls a Merfolk.
func TestRule601_3d_TheCardInHandHasNoFlashButTheSpellOnTheStackHasWhileTheConditionHolds(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	bears := engine.PutOntoBattlefield(g, 1, "Grizzly Bears")
	merfolk := engine.PutOntoBattlefield(g, 0, merfolkOfThePearlTrident)
	tide := engine.PutInHand(g, 0, "Crashing Tide")[0]
	wantKeyword(t, g, tide, model.KeywordFlash, false, "in the hand")
	toBeginningOfCombat(t, g)
	mustCastID(t, g, 0, tide, engine.CastChoices{Targets: oneEach(model.TargetObject(bears))}, U, U, U)
	spell := lastIn(g.Stack())
	wantKeyword(t, g, spell, model.KeywordFlash, true, "on the stack with a Merfolk")
	engine.PutIntoGraveyard(g, merfolk)
	wantKeyword(t, g, spell, model.KeywordFlash, false, "on the stack once the Merfolk is gone")
}

// TestRule601_3d_RattlewurmHasFlashOnlyWhileYouControlADesert checks 601.3d, 702.8a: Colossal Rattlewurm, a creature spell with flash as long as you control a Desert.
func TestRule601_3d_RattlewurmHasFlashOnlyWhileYouControlADesert(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	engine.PutInHand(g, 0, "Colossal Rattlewurm")
	toBeginningOfCombat(t, g)
	wantOffers(t, g, "Colossal Rattlewurm")
	engine.PutOntoBattlefield(g, 0, "Desert")
	wantOffers(t, g, "Colossal Rattlewurm", inHandCost(2, G, G))
}

// TestRule601_3d_TheConditionOfFlashIsReadForThePlayerWhoWouldCastTheSpell checks 601.3d, 109.5: on player 0's turn, player 1 may cast Colossal Rattlewurm, "as long as you control a Desert",
// as they control one, though player 0 doesn't.
func TestRule601_3d_TheConditionOfFlashIsReadForThePlayerWhoWouldCastTheSpell(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	engine.PutOntoBattlefield(g, 1, "Desert")
	engine.PutInHand(g, 1, "Colossal Rattlewurm")
	mustPassToPlayer(t, g, 1)
	if got := castOffers(g, 1, "Colossal Rattlewurm"); len(got) != 1 {
		t.Errorf("Actions(1) to cast Colossal Rattlewurm = %+v, want one offer, as player 1 controls a Desert", got)
	}
}

// TestRule113_6e_RattlewurmHasFlashOnTheStackButNotOnTheBattlefield checks 113.6e, 601.3d: "Colossal Rattlewurm has flash as long as you control a Desert" grants it an ability
// that modifies how it can be cast, so it functions only on the stack. A Rattlewurm on the battlefield has no flash, so Mutual Destruction, "This spell has flash as long as you control
// a permanent with flash", isn't cast outside the main phase; a second Rattlewurm is, as its spell has flash, and the permanent it becomes has none.
func TestRule113_6e_RattlewurmHasFlashOnTheStackButNotOnTheBattlefield(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	engine.PutOntoBattlefield(g, 1, "Grizzly Bears")
	engine.PutOntoBattlefield(g, 0, "Desert")
	wurm := engine.PutOntoBattlefield(g, 0, "Colossal Rattlewurm")
	engine.PutInHand(g, 0, "Mutual Destruction")
	second := engine.PutInHand(g, 0, "Colossal Rattlewurm")[0]
	toBeginningOfCombat(t, g)

	wantKeyword(t, g, wurm, model.KeywordFlash, false, "a Rattlewurm on the battlefield")
	wantOffers(t, g, "Mutual Destruction")
	mustCastID(t, g, 0, second, engine.CastChoices{}, G, G, G, G)
	wantKeyword(t, g, lastIn(g.Stack()), model.KeywordFlash, true, "the second Rattlewurm on the stack")
	mustResolveStack(t, g)
	wantKeyword(t, g, lastIn(g.Permanents(0)), model.KeywordFlash, false, "the permanent the second Rattlewurm became")
}

// TestRule604_2_DressDownLeavesTheRattlewurmInTheHandItsFlash checks 604.2, 613.1f, 601.3d: Dress Down, "Creatures lose all abilities", affects the creatures on the battlefield:
// the card in the hand is still cast with flash.
func TestRule604_2_DressDownLeavesTheRattlewurmInTheHandItsFlash(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	engine.PutOntoBattlefield(g, 0, "Desert")
	engine.PutInHand(g, 0, "Colossal Rattlewurm")
	onBattlefield := engine.PutOntoBattlefield(g, 0, "Colossal Rattlewurm")
	wantKeyword(t, g, onBattlefield, model.KeywordFlash, false, "on the battlefield, where its grant doesn't function (113.6e)")
	engine.PutOntoBattlefield(g, 1, "Dress Down")
	toBeginningOfCombat(t, g)
	wantOffers(t, g, "Colossal Rattlewurm", inHandCost(2, G, G))
}

// TestRule613_1f_HumilityTakesThePrintedFlashMutualDestructionLooksFor checks 604.2, 613.1f: Mutual Destruction's condition reads the flash printed on Archangel Avacyn,
// which Humility removes: it is cast as though it had flash while Avacyn has it, and not once Humility is there.
func TestRule613_1f_HumilityTakesThePrintedFlashMutualDestructionLooksFor(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	engine.PutOntoBattlefield(g, 1, "Grizzly Bears")
	engine.PutOntoBattlefield(g, 0, "Archangel Avacyn")
	engine.PutInHand(g, 0, "Mutual Destruction")
	toBeginningOfCombat(t, g)
	wantOffers(t, g, "Mutual Destruction", inHandCost(0, B))
	engine.PutOntoBattlefield(g, 1, "Humility")
	wantOffers(t, g, "Mutual Destruction")
}

// TestRule601_3d_TheConditionIsReadAsTheCastingBeginsNotAsTheCostIsPaid checks 601.3d, 601.2h: Mutual Destruction is cast by sacrificing Archangel Avacyn, the only permanent with flash
// that made it castable: it was when the player began, and the spell on the stack no longer has flash.
func TestRule601_3d_TheConditionIsReadAsTheCastingBeginsNotAsTheCostIsPaid(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	bears := engine.PutOntoBattlefield(g, 1, "Grizzly Bears")
	avacyn := engine.PutOntoBattlefield(g, 0, "Archangel Avacyn")
	destruction := engine.PutInHand(g, 0, "Mutual Destruction")[0]
	toBeginningOfCombat(t, g)
	mustCastID(t, g, 0, destruction, engine.CastChoices{Targets: oneEach(model.TargetObject(bears)), Paid: []model.ObjectID{avacyn}}, B)
	wantKeyword(t, g, lastIn(g.Stack()), model.KeywordFlash, false, "on the stack once Archangel Avacyn is sacrificed")
}

// TestRule601_3d_TeferiTimeRavelerStillProhibitsTheSpellOutsideSorcerySpeed checks 601.3, 601.3d: Teferi, Time Raveler: "can't cast" wins over the flash the spell would have.
func TestRule601_3d_TeferiTimeRavelerStillProhibitsTheSpellOutsideSorcerySpeed(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	engine.PutOntoBattlefield(g, 1, "Grizzly Bears")
	engine.PutOntoBattlefield(g, 0, merfolkOfThePearlTrident)
	engine.PutCounters(g, engine.PutOntoBattlefield(g, 1, "Teferi, Time Raveler"), model.CounterKindLoyalty, 4) // with no loyalty it would be put into the graveyard (704.5i)
	engine.PutInHand(g, 0, "Crashing Tide")
	wantOffers(t, g, "Crashing Tide", inHandCost(2, U)) // it is a time they could cast a sorcery
	toBeginningOfCombat(t, g)
	wantOffers(t, g, "Crashing Tide")
}
