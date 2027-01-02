package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// isCrocodile reports whether the permanent is what Veiled Crocodile becomes: a 4/4 Crocodile creature that is no enchantment.
func isCrocodile(g *engine.Game, id model.ObjectID) bool {
	c, ok := g.Object(id)
	return ok && c.Types == model.NewTypeSet(model.CardTypeCreature) && c.Subtypes.Len() == 1 && c.Subtypes.Has("Crocodile") && c.Power == 4 && c.Toughness == 4
}

func TestVeiledCrocodileBecomesACreatureOnceAPlayerHasNoCardsInHand(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players:     []engine.PlayerStart{{Life: 20, Hand: []string{"Island"}}, {Life: 20}},
		Battlefield: []engine.Permanent{{Card: "Veiled Crocodile"}},
	})
	crocodile := g.Permanents(0)[0]
	mustResolveStack(t, g)

	if !isCrocodile(g, crocodile) {
		t.Errorf("Veiled Crocodile isn't a 4/4 Crocodile creature alone, though player 1 has no cards in hand")
	}
}

func TestVeiledCrocodileTriggersOnAHandEmptyOnlyWhileWindfallResolves(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players: []engine.PlayerStart{
			{Life: 20, Hand: []string{"Windfall", "Island"}, Library: engine.NewLibrary("Island", "Island")},
			{Life: 20, Hand: []string{"Island"}, Library: engine.NewLibrary("Island")},
		},
		Battlefield: []engine.Permanent{{Card: "Veiled Crocodile"}, {Card: "Island"}, {Card: "Island"}, {Card: "Island"}},
	})
	crocodile := g.Permanents(0)[0]
	if len(g.Stack()) != 0 {
		t.Fatalf("Stack() = %v while each player has a card, want it empty", names(g, g.Stack()))
	}

	mustCastFromHandAndResolve(t, g)

	if len(g.Hand(0)) == 0 || len(g.Hand(1)) == 0 {
		t.Fatalf("Hand(0) = %v and Hand(1) = %v after Windfall, want a card in each", names(g, g.Hand(0)), names(g, g.Hand(1)))
	}
	if !isCrocodile(g, crocodile) {
		t.Errorf("Veiled Crocodile isn't a creature, though the players had no cards in hand as Windfall resolved")
	}
}

func TestVeiledCrocodileDoesntTriggerOnceItIsNoLongerAnEnchantment(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players:     []engine.PlayerStart{{Life: 20}, {Life: 20}},
		Battlefield: []engine.Permanent{{Card: "Veiled Crocodile"}},
	})
	crocodile := g.Permanents(0)[0]
	mustResolveStack(t, g)
	mustPass(t, g, 0)

	if len(g.Stack()) != 0 || !isCrocodile(g, crocodile) {
		t.Errorf("Stack() = %v, want it empty and Veiled Crocodile a creature: its ability triggers only while it is an enchantment", names(g, g.Stack()))
	}
}
