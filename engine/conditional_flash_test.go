package engine_test

// A spell that has flash only as long as a condition holds (601.3d): its grant to itself functions on the stack (113.6e), so the card in the hand
// has no flash, and its controller may begin to cast it as though it had flash if the condition holds as they begin.

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// merfolk and desert are the cards the conditions of Crashing Tide and Colossal Rattlewurm look for, which no card of the catalog is.
func merfolk() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name: "Test Merfolk", Types: model.NewTypeSet(model.CardTypeCreature), Subtypes: model.ListOf("Merfolk"), Power: 1, Toughness: 1,
	})
}

func desert() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name: "Test Desert", Types: model.NewTypeSet(model.CardTypeLand), Subtypes: model.ListOf("Desert"),
	})
}

// inHandCost is the offer to cast the card from the hand for its mana cost, which is what the tests of timing look for.
func inHandCost(generic int, symbols ...engine.Color) castOffer {
	return castOffer{Way: engine.CastWay{From: model.ZoneHand}, Cost: manaCost(generic, symbols...)}
}

// toBeginningOfCombat goes to the beginning of combat of player 0's first turn, where they could cast an instant but no sorcery, and it has priority.
func toBeginningOfCombat(t *testing.T, g *engine.Game) {
	t.Helper()

	mustPassUntil(t, g, 1, engine.StepBeginningOfCombat)
	priorityToPlayer0(t, g)
}

// TestRule601_3d_CrashingTideIsCastAtInstantSpeedWhileYouControlAMerfolk checks 601.3d: Crashing Tide, "This spell has flash as long as you control a Merfolk":
// a sorcery that may be cast outside the main phase only while its controller controls a Merfolk, not an opponent.
func TestRule601_3d_CrashingTideIsCastAtInstantSpeedWhileYouControlAMerfolk(t *testing.T) {
	t.Parallel()

	g := mustNewTestGameInMainPhase(t, merfolk())
	engine.PutOntoBattlefield(g, 1, "Grizzly Bears")
	engine.PutInHand(g, 0, "Crashing Tide")
	wantOffers(t, g, "Crashing Tide", inHandCost(2, U)) // a sorcery in its controller's main phase, as ever
	toBeginningOfCombat(t, g)
	wantOffers(t, g, "Crashing Tide")
	engine.PutOntoBattlefield(g, 1, "Test Merfolk") // "you control": an opponent's Merfolk is none
	wantOffers(t, g, "Crashing Tide")
	merfolk := engine.PutOntoBattlefield(g, 0, "Test Merfolk")
	wantOffers(t, g, "Crashing Tide", inHandCost(2, U))
	engine.PutIntoGraveyard(g, merfolk)
	wantOffers(t, g, "Crashing Tide")
}

// TestRule601_3d_TheCardInHandHasNoFlashButTheSpellOnTheStackHasWhileTheConditionHolds checks 601.3d, 113.6e, 611.3a: the grant functions only on the stack,
// where it isn't locked in as the spell is cast: the spell has flash for as long as its controller controls a Merfolk.
func TestRule601_3d_TheCardInHandHasNoFlashButTheSpellOnTheStackHasWhileTheConditionHolds(t *testing.T) {
	t.Parallel()

	g := mustNewTestGameInMainPhase(t, merfolk())
	bears := engine.PutOntoBattlefield(g, 1, "Grizzly Bears")
	merfolk := engine.PutOntoBattlefield(g, 0, "Test Merfolk")
	tide := engine.PutInHand(g, 0, "Crashing Tide")[0]
	wantKeyword(t, g, tide, model.KeywordFlash, false, "in the hand")
	toBeginningOfCombat(t, g)
	mustCastID(t, g, 0, tide, engine.CastChoices{Targets: oneEach(engine.TargetObject(bears))}, U, U, U)
	spell := lastIn(g.Stack())
	wantKeyword(t, g, spell, model.KeywordFlash, true, "on the stack with a Merfolk")
	engine.PutIntoGraveyard(g, merfolk)
	wantKeyword(t, g, spell, model.KeywordFlash, false, "on the stack once the Merfolk is gone")
}

// TestRule601_3d_RattlewurmHasFlashOnlyWhileYouControlADesert checks 601.3d, 702.8a: Colossal Rattlewurm, a creature spell with flash as long as you control a Desert.
func TestRule601_3d_RattlewurmHasFlashOnlyWhileYouControlADesert(t *testing.T) {
	t.Parallel()

	g := mustNewTestGameInMainPhase(t, desert())
	engine.PutInHand(g, 0, "Colossal Rattlewurm")
	toBeginningOfCombat(t, g)
	wantOffers(t, g, "Colossal Rattlewurm")
	engine.PutOntoBattlefield(g, 0, "Test Desert")
	wantOffers(t, g, "Colossal Rattlewurm", inHandCost(2, G, G))
}

// TestRule604_2_DressDownLeavesTheRattlewurmInTheHandItsFlashAndTakesItFromOneOnTheBattlefield checks 604.2, 613.1f: Dress Down, "Creatures lose all abilities",
// affects the creatures on the battlefield: the card in the hand is still cast with flash, and the permanent has none while it lasts.
func TestRule604_2_DressDownLeavesTheRattlewurmInTheHandItsFlashAndTakesItFromOneOnTheBattlefield(t *testing.T) {
	t.Parallel()

	g := mustNewTestGameInMainPhase(t, desert())
	engine.PutOntoBattlefield(g, 0, "Test Desert")
	engine.PutInHand(g, 0, "Colossal Rattlewurm")
	onBattlefield := engine.PutOntoBattlefield(g, 0, "Colossal Rattlewurm")
	wantKeyword(t, g, onBattlefield, model.KeywordFlash, true, "on the battlefield")
	engine.PutOntoBattlefield(g, 1, "Dress Down")
	wantKeyword(t, g, onBattlefield, model.KeywordFlash, false, "on the battlefield under Dress Down")
	toBeginningOfCombat(t, g)
	wantOffers(t, g, "Colossal Rattlewurm", inHandCost(2, G, G))
}

// TestRule613_8a_HumilityTakesTheFlashOfAPermanentAMutualDestructionLooksFor checks 604.2, 613.8a: Mutual Destruction's condition reads a keyword
// Colossal Rattlewurm's grant gives, which Humility removes: it is cast as though it had flash while the Rattlewurm has it, and not once Humility is there.
func TestRule613_8a_HumilityTakesTheFlashOfAPermanentAMutualDestructionLooksFor(t *testing.T) {
	t.Parallel()

	g := mustNewTestGameInMainPhase(t, desert())
	engine.PutOntoBattlefield(g, 1, "Grizzly Bears")
	engine.PutOntoBattlefield(g, 0, "Test Desert")
	engine.PutOntoBattlefield(g, 0, "Colossal Rattlewurm")
	engine.PutInHand(g, 0, "Mutual Destruction")
	toBeginningOfCombat(t, g)
	wantOffers(t, g, "Mutual Destruction", inHandCost(0, B))
	engine.PutOntoBattlefield(g, 1, "Humility")
	wantOffers(t, g, "Mutual Destruction")
}

// TestRule601_3d_TheConditionIsReadAsTheCastingBeginsNotAsTheCostIsPaid checks 601.3d, 601.2h: Mutual Destruction is cast by sacrificing the only permanent with flash
// that made it castable: it was when the player began, and the spell on the stack no longer has flash.
func TestRule601_3d_TheConditionIsReadAsTheCastingBeginsNotAsTheCostIsPaid(t *testing.T) {
	t.Parallel()

	g := mustNewTestGameInMainPhase(t, desert())
	bears := engine.PutOntoBattlefield(g, 1, "Grizzly Bears")
	engine.PutOntoBattlefield(g, 0, "Test Desert")
	wurm := engine.PutOntoBattlefield(g, 0, "Colossal Rattlewurm")
	destruction := engine.PutInHand(g, 0, "Mutual Destruction")[0]
	toBeginningOfCombat(t, g)
	mustCastID(t, g, 0, destruction, engine.CastChoices{Targets: oneEach(engine.TargetObject(bears)), Paid: []engine.ObjectID{wurm}}, B)
	wantKeyword(t, g, lastIn(g.Stack()), model.KeywordFlash, false, "on the stack once the Rattlewurm is sacrificed")
}

// TestRule601_3d_TeferiTimeRavelerStillProhibitsTheSpellOutsideSorcerySpeed checks 601.3, 601.3d: Teferi, Time Raveler: "can't cast" wins over the flash the spell would have.
func TestRule601_3d_TeferiTimeRavelerStillProhibitsTheSpellOutsideSorcerySpeed(t *testing.T) {
	t.Parallel()

	g := mustNewTestGameInMainPhase(t, merfolk())
	engine.PutOntoBattlefield(g, 1, "Grizzly Bears")
	engine.PutOntoBattlefield(g, 0, "Test Merfolk")
	engine.PutCounters(g, engine.PutOntoBattlefield(g, 1, "Teferi, Time Raveler"), engine.CounterKindLoyalty, 4) // with no loyalty it would be put into the graveyard (704.5i)
	engine.PutInHand(g, 0, "Crashing Tide")
	wantOffers(t, g, "Crashing Tide", inHandCost(2, U)) // it is a time they could cast a sorcery
	toBeginningOfCombat(t, g)
	wantOffers(t, g, "Crashing Tide")
}
