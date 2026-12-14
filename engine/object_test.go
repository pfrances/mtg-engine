package engine_test

import (
	"errors"
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestUnknownObjectReadsAsZero checks that an ID no object has ever had, ID 0 included, reads as no object: the zero value of every getter, and no panic.
func TestUnknownObjectReadsAsZero(t *testing.T) {
	t.Parallel()

	g := newStockedGame(t) // its first card is an Island

	for _, id := range []engine.ObjectID{0, -1, 9999} {
		if got := g.Name(id); got != "" {
			t.Errorf("Name(%d) = %q, want empty", id, got)
		}
		if got := g.Damage(id); got != 0 {
			t.Errorf("Damage(%d) = %d, want 0", id, got)
		}
		if got := g.Counters(id, engine.CounterKindMinusOneMinusOne); got != 0 {
			t.Errorf("Counters(%d, -1/-1) = %d, want 0", id, got)
		}
		if got := g.Power(id); got != 0 {
			t.Errorf("Power(%d) = %d, want 0", id, got)
		}
		if got := g.Toughness(id); got != 0 {
			t.Errorf("Toughness(%d) = %d, want 0", id, got)
		}
		if got := g.Source(id); got != 0 {
			t.Errorf("Source(%d) = %d, want 0", id, got)
		}
		if tapped, ok := g.IsTapped(id); tapped || ok {
			t.Errorf("IsTapped(%d) = %t, %t, want false, false", id, tapped, ok)
		}
	}
}

// TestUnknownPlayerReadsAsZero checks that a PlayerID no player has reads as no player: the zero value of every getter, and no panic.
func TestUnknownPlayerReadsAsZero(t *testing.T) {
	t.Parallel()

	g := newStockedGame(t)

	for _, p := range []engine.PlayerID{-1, 4} {
		if got := g.LibrarySize(p); got != 0 {
			t.Errorf("LibrarySize(%d) = %d, want 0", p, got)
		}
		if got := g.Hand(p); got != nil {
			t.Errorf("Hand(%d) = %v, want nil", p, got)
		}
		if got := g.Graveyard(p); got != nil {
			t.Errorf("Graveyard(%d) = %v, want nil", p, got)
		}
		if got := g.CommandZone(p); got != nil {
			t.Errorf("CommandZone(%d) = %v, want nil", p, got)
		}
		if got := g.Permanents(p); got != nil {
			t.Errorf("Permanents(%d) = %v, want nil", p, got)
		}
		if got := g.Commanders(p); got != nil {
			t.Errorf("Commanders(%d) = %v, want nil", p, got)
		}
		if got := g.Life(p); got != 0 {
			t.Errorf("Life(%d) = %d, want 0", p, got)
		}
		if got := g.HasLost(p); got {
			t.Errorf("HasLost(%d) = %t, want false", p, got)
		}
		if got := g.PoisonCounters(p); got != 0 {
			t.Errorf("PoisonCounters(%d) = %d, want 0", p, got)
		}
		if got := g.ManaInPool(p, engine.ColorBlue); got != 0 {
			t.Errorf("ManaInPool(%d, blue) = %d, want 0", p, got)
		}
		if got := g.CommanderDamage(p, 0); got != 0 {
			t.Errorf("CommanderDamage(%d, 0) = %d, want 0", p, got)
		}
	}
}

// TestRule400_7_ObjectThatChangesZonesIsANewObject checks 400.7: a card that moves from one zone to another becomes a new object with a new ID,
// and the old ID no longer names anything a player can act on or find in a zone.
func TestRule400_7_ObjectThatChangesZonesIsANewObject(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t) // player 0 holds the Island they drew
	inHandIsland := inHand(t, g, 0, "Island")

	island, err := g.PlayLand(0, inHandIsland)
	if err != nil {
		t.Fatalf("PlayLand(0, Island) returned unexpected error: %v", err)
	}
	if island == inHandIsland {
		t.Errorf("PlayLand(0, %d) = %d, want a new ID", inHandIsland, island)
	}
	if err := g.TapForMana(0, inHandIsland, engine.ManaChoice{}); !errors.Is(err, engine.ErrNoSuchPermanent) {
		t.Errorf("TapForMana(0, %d) with the Island's ID in hand error = %v, want %v", inHandIsland, err, engine.ErrNoSuchPermanent)
	}
	if _, ok := g.IsTapped(inHandIsland); ok {
		t.Errorf("IsTapped(%d) ok = true, want false: the ID in hand isn't on the battlefield", inHandIsland)
	}

	// Floating mana pays for Sol Ring, which goes from hand to the stack, then resolves onto the battlefield.
	engine.AddMana(g, 0, engine.ColorColorless)
	inHandRing := engine.PutInHand(g, 0, "Sol Ring")[0]
	if err := g.CastSpell(0, inHandRing, engine.CastChoices{}); err != nil {
		t.Fatalf("CastSpell(0, Sol Ring) returned unexpected error: %v", err)
	}
	onStack := g.Stack()[0]
	passAll(g)
	ring := g.Permanents(0)[1]

	if onStack == inHandRing || ring == onStack || ring == inHandRing {
		t.Errorf("Sol Ring IDs in hand, on the stack, on the battlefield = %d, %d, %d, want three different IDs", inHandRing, onStack, ring)
	}
	for _, old := range []engine.ObjectID{inHandIsland, inHandRing, onStack} {
		if zones := slices.Concat(g.Hand(0), g.Stack(), g.Permanents(0), g.Graveyard(0), g.Exile()); slices.Contains(zones, old) {
			t.Errorf("ID %d is still in a zone, want in none", old)
		}
	}
	if err := g.CastSpell(0, inHandRing, engine.CastChoices{}); !errors.Is(err, engine.ErrNoPermission) {
		t.Errorf("CastSpell(0, %d) with Sol Ring's ID in hand error = %v, want %v", inHandRing, err, engine.ErrNoPermission)
	}
	if err := g.TapForMana(0, onStack, engine.ManaChoice{}); !errors.Is(err, engine.ErrNoSuchPermanent) {
		t.Errorf("TapForMana(0, %d) with Sol Ring's ID on the stack error = %v, want %v", onStack, err, engine.ErrNoSuchPermanent)
	}
	if err := g.TapForMana(0, ring, engine.ManaChoice{}); err != nil {
		t.Errorf("TapForMana(0, %d) with Sol Ring's ID on the battlefield returned unexpected error: %v", ring, err)
	}
}

// TestRule115_3_AnObjectGivenTwiceIsExiledOnce checks 115.3, 400.7: a permanent given twice to one exile is exiled once, with one result.
func TestRule115_3_AnObjectGivenTwiceIsExiledOnce(t *testing.T) {
	t.Parallel()

	var got []model.LeftZone
	exile := instant("Exile Twice", model.Do(func(ctx model.Ctx) {
		creatures := ctx.Permanents(model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeCreature)})
		got = ctx.Exile(creatures[0], creatures[0])
	}))
	cfg, decks := testConfig(t, exile)
	g := mustNewGameFrom(t, cfg, decks)
	mustPassUntil(t, g, 1, engine.StepPrecombatMain)
	engine.PutOntoBattlefield(g, 0, bears)

	mustCastWith(t, g, 0, "Exile Twice", engine.CastChoices{})
	mustResolveStack(t, g)

	if len(got) != 1 {
		t.Errorf("Exile = %+v, want one result", got)
	}
}
