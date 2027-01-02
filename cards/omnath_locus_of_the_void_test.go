package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestOmnathLocusOfTheVoidMakesUnspentManaColorlessInsteadOfLost checks "If you would lose unspent mana, that mana becomes colorless instead." (614.1a, 500.5):
// the opponent's mana empties as ever.
func TestOmnathLocusOfTheVoidMakesUnspentManaColorlessInsteadOfLost(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players:     []engine.PlayerStart{{Life: 20}, {Life: 20}},
		Battlefield: []engine.Permanent{{Card: "Omnath, Locus of the Void"}, {Card: "Mountain"}, {Card: "Mountain", Owner: 1, EnteredUnder: 1}},
	})
	if err := g.TapForMana(0, g.Permanents(0)[1], engine.ManaChoice{}); err != nil {
		t.Fatalf("TapForMana(0, Mountain) returned unexpected error: %v", err)
	}
	mustPass(t, g, 0)
	if err := g.TapForMana(1, g.Permanents(1)[0], engine.ManaChoice{}); err != nil {
		t.Fatalf("TapForMana(1, Mountain) returned unexpected error: %v", err)
	}

	mustPassTo(t, g, 3, model.StepBeginningOfCombat)

	for p, want := range []model.Mana{{model.ColorColorless: 1}, {}} {
		if got := mustPlayer(t, g, model.PlayerID(p)).ManaPool; got != want {
			t.Errorf("player %d's pool = %v, want %v", p, got, want)
		}
	}
}

// TestOmnathLocusOfTheVoidMakesManaKeptUntilEndOfTurnColorlessAtCleanup checks that mana kept until end of turn is lost at cleanup (514.2), where it becomes colorless instead,
// and is kept from then on by Omnath alone: once Omnath has left, it empties (500.5).
func TestOmnathLocusOfTheVoidMakesManaKeptUntilEndOfTurnColorlessAtCleanup(t *testing.T) {
	t.Parallel()

	g := mustGameChoosingAt(t, colorPicker{color: model.ColorRed}, engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players: []engine.PlayerStart{{Life: 20, Hand: []string{"Terminate"}}, {Life: 20, Library: engine.NewLibrary("Mountain")}},
		Battlefield: []engine.Permanent{
			{Card: "Qo'noS Quartermaster"}, {Card: "Omnath, Locus of the Void"}, {Card: "Swamp"}, {Card: "Mountain"},
		},
	})
	mustAttackWithFirstAndResolve(t, g)
	mustPassTo(t, g, 4, model.StepUpkeep)
	if got, want := mustPlayer(t, g, 0).ManaPool, (model.Mana{model.ColorColorless: 1}); got != want {
		t.Fatalf("player 0's pool on the next turn = %v, want %v", got, want)
	}

	mustPass(t, g, 1)
	omnath := model.TargetObject(g.Permanents(0)[1])
	if err := g.CastSpell(0, g.Hand(0)[0], engine.CastChoices{Targets: [][]model.Target{{omnath}}}); err != nil {
		t.Fatalf("CastSpell(0, Terminate) returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)
	mustPassTo(t, g, 4, model.StepDraw)

	if got := mustPlayer(t, g, 0).ManaPool; got != (model.Mana{}) {
		t.Errorf("player 0's pool after Omnath left = %v, want none", got)
	}
}

// TestOmnathLocusOfTheVoidLeavesKeptManaItsType checks that mana its controller doesn't lose has no loss to replace (614.6): Leyline Tyrant's red stays red.
func TestOmnathLocusOfTheVoidLeavesKeptManaItsType(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players:     []engine.PlayerStart{{Life: 20}, {Life: 20}},
		Battlefield: []engine.Permanent{{Card: "Omnath, Locus of the Void"}, {Card: "Leyline Tyrant"}, {Card: "Mountain"}},
	})
	if err := g.TapForMana(0, g.Permanents(0)[2], engine.ManaChoice{}); err != nil {
		t.Fatalf("TapForMana(0, Mountain) returned unexpected error: %v", err)
	}

	mustPassTo(t, g, 3, model.StepBeginningOfCombat)

	if got, want := mustPlayer(t, g, 0).ManaPool, (model.Mana{model.ColorRed: 1}); got != want {
		t.Errorf("player 0's pool = %v, want %v", got, want)
	}
}

// TestOmnathLocusOfTheVoidGetsPlusOnePlusOneForEachUnspentMana checks "Omnath gets +1/+1 for each unspent mana you have." (613.4c), as mana is added, spent and lost.
func TestOmnathLocusOfTheVoidGetsPlusOnePlusOneForEachUnspentMana(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players:     []engine.PlayerStart{{Life: 20, Hand: []string{"Arcane Signet"}}, {Life: 20}},
		Battlefield: []engine.Permanent{{Card: "Omnath, Locus of the Void"}, {Card: "Ancient Tomb"}, {Card: "Mountain"}},
	})
	omnath := g.Permanents(0)[0]
	wantSize := func(when string, size int) {
		t.Helper()

		if o := mustPermanent(t, g, omnath); o.Power != size || o.Toughness != size {
			t.Errorf("Omnath %s is %d/%d, want %d/%d", when, o.Power, o.Toughness, size, size)
		}
	}
	wantSize("with an empty pool", 6)
	for _, land := range g.Permanents(0)[1:] {
		if err := g.TapForMana(0, land, engine.ManaChoice{}); err != nil {
			t.Fatalf("TapForMana(0, %d) returned unexpected error: %v", land, err)
		}
	}
	wantSize("with three unspent mana", 9)

	if err := g.CastSpell(0, g.Hand(0)[0], engine.CastChoices{}); err != nil {
		t.Fatalf("CastSpell(0, Arcane Signet) returned unexpected error: %v", err)
	}
	wantSize("after two of them are spent", 7)
	mustResolveStack(t, g)
	mustPassTo(t, g, 3, model.StepBeginningOfCombat)
	wantSize("with the one left, now colorless", 7)
}

// TestOmnathLocusOfTheVoidAddsTwoColorlessManaAsALandYouControlEnters checks "Landfall — Whenever a land you control enters, add {C}{C}.", which uses the stack (605.1b).
func TestOmnathLocusOfTheVoidAddsTwoColorlessManaAsALandYouControlEnters(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players:     []engine.PlayerStart{{Life: 20, Hand: []string{"Mountain"}}, {Life: 20}},
		Battlefield: []engine.Permanent{{Card: "Omnath, Locus of the Void"}},
	})
	if _, err := g.PlayLand(0, g.Hand(0)[0]); err != nil {
		t.Fatalf("PlayLand(0, Mountain) returned unexpected error: %v", err)
	}
	if got := mustPlayer(t, g, 0).ManaPool; got != (model.Mana{}) {
		t.Errorf("player 0's pool with the ability on the stack = %v, want none", got)
	}
	mustResolveStack(t, g)

	if got, want := mustPlayer(t, g, 0).ManaPool, (model.Mana{model.ColorColorless: 2}); got != want {
		t.Errorf("player 0's pool = %v, want %v", got, want)
	}
}
