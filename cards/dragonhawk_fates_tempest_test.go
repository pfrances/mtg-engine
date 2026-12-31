package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestDragonhawkDamagesForTheCardsStillExiled checks "exile the top X cards of your library, where X is the number of creatures you control with power 4 or greater
// [...] At the beginning of your next end step, Dragonhawk deals 2 damage to each opponent for each of those cards that are still exiled": Grave Titan and Dragonhawk
// make X 2, while your Grizzly Bears and the opponent's Colossal Dreadmaw count for nothing.
func TestDragonhawkDamagesForTheCardsStillExiled(t *testing.T) {
	t.Parallel()

	g, _ := mustEnterDragonhawk(t)
	mustPassTo(t, g, 3, model.StepEnd)
	mustResolveStack(t, g)

	if got := mustPlayer(t, g, 1).Life; got != 16 {
		t.Errorf("player 1's life = %d, want 16", got)
	}
}

// TestDragonhawkDealsNoDamageForACardPlayed checks "you may play those cards" and "each of those cards that are still exiled": the land played is no longer one.
func TestDragonhawkDealsNoDamageForACardPlayed(t *testing.T) {
	t.Parallel()

	g, exiled := mustEnterDragonhawk(t)
	if _, err := g.PlayLand(0, exiled[0]); err != nil {
		t.Fatalf("PlayLand(0, %d) returned unexpected error: %v", exiled[0], err)
	}
	mustPassTo(t, g, 3, model.StepEnd)
	mustResolveStack(t, g)

	if got := mustPlayer(t, g, 1).Life; got != 18 {
		t.Errorf("player 1's life = %d, want 18", got)
	}
}

// TestDragonhawkPlaysEndAsYourEndStepBegins checks "until your next end step": the Lightning Bolt exiled can't be cast in it.
func TestDragonhawkPlaysEndAsYourEndStepBegins(t *testing.T) {
	t.Parallel()

	s := dragonhawkToCast()
	s.Players[0].Library = engine.NewLibrary("Lightning Bolt", "Island")
	s.Battlefield = append(s.Battlefield, lands("Mountain", 1)...)
	g := mustGameAt(t, s)
	mustCastFromHandAndResolve(t, g)
	mustResolveStack(t, g)
	bolt := g.Exile()[0]
	mustPassTo(t, g, 3, model.StepEnd)

	err := g.CastSpell(0, bolt, engine.CastChoices{Targets: [][]model.Target{{model.TargetPlayer(1)}}})

	if err == nil {
		t.Errorf("CastSpell(0, Lightning Bolt) in the end step returned no error, want one")
	}
}

// TestDragonhawkAttackingExilesAndStillDealsDamageOnceGone checks the attack trigger, and that the delayed trigger deals its damage once Dragonhawk has left.
func TestDragonhawkAttackingExilesAndStillDealsDamageOnceGone(t *testing.T) {
	t.Parallel()

	s := dragonhawkToCast()
	s.Players[0].Hand = []string{"Swords to Plowshares"}
	s.Battlefield = append([]engine.Permanent{{Card: "Dragonhawk, Fate's Tempest"}}, lands("Plains", 1)...)
	g := mustGameAt(t, s)
	dragonhawk := g.Permanents(0)[0]
	mustPassTo(t, g, 3, model.StepDeclareAttackers)
	mustDeclareAttackers(t, g, model.Attack{Attacker: dragonhawk, Defender: 1})
	mustResolveStack(t, g)
	if got := len(g.Exile()); got != 1 {
		t.Fatalf("cards exiled = %d, want 1", got)
	}

	mustCastAt(t, g, dragonhawk)
	mustPassTo(t, g, 3, model.StepEnd)
	mustResolveStack(t, g)

	// Its controller gains 5 life from Swords to Plowshares, and the attack is removed with its creature.
	if got := mustPlayer(t, g, 1).Life; got != 18 {
		t.Errorf("player 1's life = %d, want 18", got)
	}
}

// dragonhawkToCast is player 0's main phase with Dragonhawk in hand, its mana, and the creatures, over a library of Mountains.
func dragonhawkToCast(creatures ...string) engine.Start {
	s := mainPhase([]string{"Dragonhawk, Fate's Tempest"}, append(lands("Mountain", 5), permanentsNamed(creatures...)...)...)
	s.Players[0].Library = engine.NewLibrary("Mountain", "Mountain", "Island")
	return s
}

// mustEnterDragonhawk casts Dragonhawk beside a Grave Titan and a Grizzly Bears, facing a Colossal Dreadmaw, and resolves its enters trigger, which exiles two cards.
func mustEnterDragonhawk(t *testing.T) (g *engine.Game, exiled []model.ObjectID) {
	t.Helper()

	s := dragonhawkToCast("Grave Titan", "Grizzly Bears")
	s.Battlefield = append(s.Battlefield, opponents("Colossal Dreadmaw")...)
	g = mustGameAt(t, s)
	mustCastFromHandAndResolve(t, g)
	mustResolveStack(t, g)
	exiled = g.Exile()
	if len(exiled) != 2 {
		t.Fatalf("cards exiled = %v, want two", names(g, exiled))
	}
	return g, exiled
}
