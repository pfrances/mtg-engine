package engine_test

import (
	"errors"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestRule701_43a_AnExertedPermanentStaysTappedThroughItsExertersUntapStepWhoeverControlsIt checks 701.43a: player 0 exerts Combat Celebrant, player 1 takes it with Control Magic and
// has Seedborn Muse untap their permanents in other players' untap steps: it stays tapped in player 0's untap step, which player 0 chose, and untaps in player 1's.
func TestRule701_43a_AnExertedPermanentStaysTappedThroughItsExertersUntapStepWhoeverControlsIt(t *testing.T) {
	t.Parallel()

	g, celebrant := mustExertAndGiveAway(t, seedbornMuse(), engine.Permanent{Card: "Seedborn Muse", Owner: 1, EnteredUnder: 1})

	mustPassUntil(t, g, 5, model.StepUpkeep)
	if !isTapped(g, celebrant) {
		t.Error("Tapped(Combat Celebrant) = false after its exerter's untap step, want true")
	}
	mustPassUntil(t, g, 6, model.StepUpkeep)
	if isTapped(g, celebrant) {
		t.Error("Tapped(Combat Celebrant) = true after its controller's untap step, want false")
	}
}

// TestRule701_43b_TheExertersUntapStepEndsTheExertOfAPermanentTheyDontControlThen checks 701.43b: player 0 exerts Combat Celebrant, which player 1 has with Control Magic in player 0's
// next untap step. Player 1 attacks with it, Naturalize gives it back to player 0 tapped, and it untaps in player 0's untap step after that one.
func TestRule701_43b_TheExertersUntapStepEndsTheExertOfAPermanentTheyDontControlThen(t *testing.T) {
	t.Parallel()

	g, celebrant := mustExertAndGiveAway(t, naturalize())
	aura := g.Permanents(1)[1]
	mustPassUntil(t, g, 6, model.StepDeclareAttackers)
	mustDeclareAttackers(t, g, model.Attack{Attacker: celebrant, Defender: 0})
	mustPass(t, g, 1)
	mustCastWith(t, g, 0, "Naturalize", engine.CastChoices{Targets: [][]model.Target{{model.TargetObject(aura)}}}, model.ColorGreen, model.ColorGreen)
	passAll(t, g)
	if o, _ := g.Object(celebrant); o.Controller != 0 || !isTapped(g, celebrant) {
		t.Fatalf("Combat Celebrant is controlled by %d and tapped: %t, want player 0 and tapped", o.Controller, isTapped(g, celebrant))
	}

	mustPassUntil(t, g, 7, model.StepUpkeep)

	if isTapped(g, celebrant) {
		t.Error("Tapped(Combat Celebrant) = true after its exerter's second untap step, want false")
	}
}

// TestRule701_43b_APermanentExertedTwiceUntapsAfterOneUntapStep checks 701.43b: Test Exerter, which untaps as its first "when you do" resolves, is exerted in both combat phases of player 0's
// turn, and stays tapped through their next untap step alone.
func TestRule701_43b_APermanentExertedTwiceUntapsAfterOneUntapStep(t *testing.T) {
	t.Parallel()

	g := mustStartAt(t, engine.Config{Catalog: mustCatalog(t, testExerter())}, goadStart(2, permanentOfPlayer(0, "Test Exerter")))
	exerter := g.Permanents(0)[0]
	mustReachDeclareAttackers(t, g)
	mustDeclareAttackers(t, g, model.Attack{Attacker: exerter, Defender: 1, Exert: true})
	mustPassUntil(t, g, 3, model.StepEndOfCombat)
	mustPassUntil(t, g, 3, model.StepDeclareAttackers) // of the added combat phase
	if !g.CanExert(exerter) {
		t.Fatalf("CanExert(Test Exerter) = false at %v, want true", g.Step())
	}
	mustDeclareAttackers(t, g, model.Attack{Attacker: exerter, Defender: 1, Exert: true})

	mustPassUntil(t, g, 5, model.StepUpkeep)
	if !isTapped(g, exerter) {
		t.Error("Tapped(Test Exerter) = false after the first untap step, want true")
	}
	mustPassUntil(t, g, 7, model.StepUpkeep)
	if isTapped(g, exerter) {
		t.Error("Tapped(Test Exerter) = true after the second untap step, want false")
	}
}

// TestRule701_43d_OnlyAnAttackingCreatureThatSaysSoMayBeExerted checks 701.43d, 508.1g: of player 0's Combat Celebrant and Grizzly Bears and player 1's Combat Celebrant, only player
// 0's Celebrant may be exerted, not one that can't attack, and a declaration that exerts another creature is refused.
func TestRule701_43d_OnlyAnAttackingCreatureThatSaysSoMayBeExerted(t *testing.T) {
	t.Parallel()

	tapped := permanentOfPlayer(0, "Combat Celebrant")
	tapped.Tapped = true
	g := mustStartAt(t, engine.Config{Catalog: mustCatalog(t)}, goadStart(2,
		permanentOfPlayer(0, "Combat Celebrant"), permanentOfPlayer(0, "Grizzly Bears"), permanentOfPlayer(1, "Combat Celebrant"), tapped))
	celebrant, bears, theirs, down := model.ObjectID(1), model.ObjectID(2), model.ObjectID(3), model.ObjectID(4)
	mustReachDeclareAttackers(t, g)

	for id, want := range map[model.ObjectID]bool{celebrant: true, bears: false, theirs: false, down: false} {
		if got := g.CanExert(id); got != want {
			t.Errorf("CanExert(%d) = %t, want %t", id, got, want)
		}
	}
	if err := g.DeclareAttackers(0, []model.Attack{{Attacker: bears, Defender: 1, Exert: true}}); !errors.Is(err, engine.ErrCantExert) {
		t.Errorf("DeclareAttackers(0, Grizzly Bears exerted) = %v, want ErrCantExert", err)
	}
}

// mustExertAndGiveAway has player 0 attack with Combat Celebrant and exert it on turn 3, then player 1 take it with Control Magic on turn 4, and returns the game and the Celebrant.
// The card is one of the game's catalog, and the permanents start on the battlefield beside the Celebrant.
func mustExertAndGiveAway(t *testing.T, card *model.OracleCard, permanents ...engine.Permanent) (*engine.Game, model.ObjectID) {
	t.Helper()

	battlefield := append([]engine.Permanent{permanentOfPlayer(0, "Combat Celebrant")}, permanents...)
	g := mustStartAt(t, engine.Config{Catalog: mustCatalog(t, card)}, goadStart(2, battlefield...))
	celebrant := model.ObjectID(1)
	mustReachDeclareAttackers(t, g)
	mustDeclareAttackers(t, g, model.Attack{Attacker: celebrant, Defender: 1, Exert: true})
	mustPassUntil(t, g, 4, model.StepPrecombatMain)
	mustCastWith(t, g, 1, "Control Magic", engine.CastChoices{Targets: [][]model.Target{{model.TargetObject(celebrant)}}},
		model.ColorBlue, model.ColorBlue, model.ColorBlue, model.ColorBlue)
	passAll(t, g)
	return g, celebrant
}

// testExerter may be exerted each time it attacks. The first time, it gets a +1/+1 counter, untaps, and there is an additional combat phase.
func testExerter() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name: "Test Exerter", Types: model.NewTypeSet(model.CardTypeCreature), Power: 1, Toughness: 1,
		Oracle: "You may exert this creature as it attacks. When you do, if it has no counters on it, put a +1/+1 counter on it, untap it, and after this phase, there is an additional combat phase.",
		Abilities: model.ExertAsItAttacks(false, 1, model.Do(func(ctx model.Ctx) {
			if ctx.Object(ctx.Source()).Counters.IsZero() {
				ctx.PutCounters(model.CounterKindPlusOnePlusOne, 1, ctx.Source())
				ctx.Untap(ctx.Source())
				ctx.AddPhases(model.PhaseCombat)
			}
		})),
	})
}

// seedbornMuse is Seedborn Muse.
func seedbornMuse() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name: "Seedborn Muse", ManaCost: model.ManaCost{Generic: 3, Symbols: model.Mana{model.ColorGreen: 2}},
		Types: model.NewTypeSet(model.CardTypeCreature), Subtypes: model.ListOf("Spirit"), Power: 2, Toughness: 4,
		Oracle: "Untap all permanents you control during each other player's untap step.",
		Abilities: []model.Ability{model.Static{Effect: model.Continuous{Rules: []model.ScopedRulesMod{{
			Scope: model.Matching{Filter: model.ObjectFilter{Controller: model.You()}},
			Mod:   model.UntapsInOtherUntapSteps{},
		}}}}},
	})
}

// naturalize is Naturalize.
func naturalize() *model.OracleCard {
	return model.Instant(model.CopiableValues{
		Name: "Naturalize", ManaCost: model.ManaCost{Generic: 1, Symbols: model.Mana{model.ColorGreen: 1}},
		Types:  model.NewTypeSet(model.CardTypeInstant),
		Oracle: "Destroy target artifact or enchantment.",
		Abilities: []model.Ability{model.SpellAbility{Effect: model.On(model.TargetPermanent(model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeArtifact, model.CardTypeEnchantment)}),
			func(ctx model.Ctx, targets []model.ObjectID) { ctx.Destroy(targets...) })}},
	})
}
