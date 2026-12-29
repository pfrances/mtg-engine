package engine_test

// A noncreature permanent has no power or toughness (208.3).

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestRule208_3a_ACounterOnANoncreaturePermanentShowsOnceItIsACreature checks 208.3, 208.3a: a Forest with a +1/+1 counter has no power or toughness, and is a 3/3 once
// Nature's Revolt makes it a 2/2 creature.
func TestRule208_3a_ACounterOnANoncreaturePermanentShowsOnceItIsACreature(t *testing.T) {
	t.Parallel()

	g, ids := newNamedCostGame(t, []*model.OracleCard{naturesRevolt()}, "Forest")
	engine.PutCounters(g, ids[0], model.CounterKindPlusOnePlusOne, 1)
	wantPT(t, g, ids[0], 0, 0)

	engine.PutOntoBattlefield(g, 0, "Nature's Revolt")

	wantPT(t, g, ids[0], 3, 3)
}

// TestRule208_3_ACreatureTurnedIntoATreasureHasNoPowerOrToughness checks 208.3, 208.3a, 613.4, 608.2h: Grizzly Bears, which Turn to Frog makes a 1/1 and Supernatural Stamina gives +2/+0,
// has no power or toughness once Vraska, Betrayal's Sting makes it a Treasure: neither effect does anything, and it is last known so as it is sacrificed for mana.
// The card in the graveyard is a 2/2.
func TestRule208_3_ACreatureTurnedIntoATreasureHasNoPowerOrToughness(t *testing.T) {
	t.Parallel()

	g := newPlayerGame(t, 0, nil)
	walker := putWalker(g, 0, vraska, vraskaLoyalty)
	bear := engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
	frog := engine.PutInHand(g, 0, "Turn to Frog")[0]
	stamina := engine.PutInHand(g, 0, "Supernatural Stamina")[0]
	engine.AddMana(g, 0, model.ColorColorless)
	engine.AddMana(g, 0, model.ColorBlue)
	engine.AddMana(g, 0, model.ColorBlack)
	for _, spell := range []model.ObjectID{frog, stamina} {
		if err := g.CastSpell(0, spell, engine.CastChoices{Targets: oneEach(model.TargetObject(bear))}); err != nil {
			t.Fatalf("CastSpell(0, %s) returned unexpected error: %v", g.Name(spell), err)
		}
		resolveStack(t, g)
	}
	wantPT(t, g, bear, 3, 1)

	if err := g.ActivateAbility(0, walker, vraskaMinusTwo, engine.CastChoices{Targets: oneEach(model.TargetObject(bear))}); err != nil {
		t.Fatalf("ActivateAbility(0, Vraska, -2) returned unexpected error: %v", err)
	}
	resolveStack(t, g)
	wantPT(t, g, bear, 0, 0)

	if err := g.TapForMana(0, bear, engine.ManaChoice{Color: model.ColorGreen}); err != nil {
		t.Fatalf("TapForMana(0, the Treasure) returned unexpected error: %v", err)
	}
	wantPT(t, g, bear, 0, 0)
	graveyard := g.Graveyard(0)
	wantPT(t, g, graveyard[len(graveyard)-1], 2, 2)
}

// TestRule702_26d_APhasedOutNoncreaturePermanentHasNoPowerOrToughness checks 702.26d, 208.3: a bestowed Nyxborn Rollicker, an Aura, has no power or toughness, phased out with its creature or not.
func TestRule702_26d_APhasedOutNoncreaturePermanentHasNoPowerOrToughness(t *testing.T) {
	t.Parallel()

	g := newPlayerGame(t, 0, nil)
	bear := engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
	card := engine.PutInHand(g, 0, "Nyxborn Rollicker")[0]
	engine.AddMana(g, 0, model.ColorColorless)
	engine.AddMana(g, 0, model.ColorRed)
	if err := g.CastSpell(0, card, bestowed(bear)); err != nil {
		t.Fatalf("CastSpell(0, Nyxborn Rollicker bestowed) returned unexpected error: %v", err)
	}
	resolveStack(t, g)
	rollicker := g.Permanents(0)[1]
	wantPT(t, g, rollicker, 0, 0)

	mustPhaseOut(t, g, bear)

	if !g.IsPhasedOut(rollicker) {
		t.Fatalf("IsPhasedOut(Nyxborn Rollicker) = false, want it phased out with the creature")
	}
	wantPT(t, g, rollicker, 0, 0)
}
