package engine_test

import (
	"errors"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// mustTithesBlockStart returns a game in which player 0 has attacked player 1 with Archangel of Tithes, the permanent 1, and Grizzly Bears, the permanent 2, and the game waits
// on player 1 to declare blockers, their permanents numbered from 3.
func mustTithesBlockStart(t *testing.T, cfg engine.Config, theirs ...string) *engine.Game {
	t.Helper()

	battlefield := []engine.Permanent{{Card: "Archangel of Tithes"}, {Card: "Grizzly Bears"}}
	for _, name := range theirs {
		battlefield = append(battlefield, permanentOfPlayer(1, name))
	}
	g := mustStartAt(t, cfg, startAt(model.StepPrecombatMain, battlefield...))
	mustReachDeclareAttackers(t, g)
	mustDeclareAttackers(t, g, model.Attack{Attacker: 1, Defender: 1}, model.Attack{Attacker: 2, Defender: 1})
	passAll(t, g)
	if p, ok := engine.DeclaringPlayer(g); !ok || p != 1 {
		t.Fatalf("DeclaringPlayer() = %d, %t, want the game waiting on player 1", p, ok)
	}
	return g
}

// TestRule509_1f_EachBlockingCreatureIsPaidFor checks 509.1d-f: while Archangel of Tithes attacks, player 1 pays {1} for each of their Grizzly Bears that blocks,
// and a declaration they can't pay for is reversed.
func TestRule509_1f_EachBlockingCreatureIsPaidFor(t *testing.T) {
	t.Parallel()

	g := mustTithesBlockStart(t, engine.Config{}, "Grizzly Bears", "Grizzly Bears", "Forest")
	both := []model.Block{{Blocker: 3, Attacker: 2}, {Blocker: 4, Attacker: 2}}

	if got, want := g.BlockCost(1, both), (model.ManaCost{Generic: 2}); got != want {
		t.Errorf("BlockCost(1, both) = %v, want %v", got, want)
	}
	if got := g.BlockCost(0, both); got != (model.ManaCost{}) {
		t.Errorf("BlockCost(0, the blocks of player 1's creatures) = %v, want none", got)
	}
	if err := g.DeclareBlockers(1, both); !errors.Is(err, engine.ErrNotEnoughMana) {
		t.Fatalf("DeclareBlockers error = %v, want %v", err, engine.ErrNotEnoughMana)
	}
	if got := tappedPermanents(g, 5); got != 0 {
		t.Errorf("tapped Forests = %d after the reversed declaration, want 0", got)
	}

	mustDeclareBlockers(t, g, 1, both[0])

	if got := tappedPermanents(g, 5); got != 1 {
		t.Errorf("tapped Forests = %d, want 1", got)
	}
}

// TestRule509_1g_ACreatureSacrificedToPayDoesNotBlock checks 509.1e-g: Basal Thrull sacrifices itself for the mana its block costs, so it becomes no blocking creature
// and the Grizzly Bears it was to block deals its combat damage to player 1.
func TestRule509_1g_ACreatureSacrificedToPayDoesNotBlock(t *testing.T) {
	t.Parallel()

	thrull := basalThrull()
	g := mustTithesBlockStart(t, engine.Config{Catalog: mustCatalog(t, thrull)}, "Basal Thrull")

	mustDeclareBlockers(t, g, 1, model.Block{Blocker: 3, Attacker: 2})
	passAll(t, g)

	if got, want := g.Life(1), 20-3-2; got != want {
		t.Errorf("Life(1) = %d, want %d, the Archangel's and the unblocked Bears' damage", got, want)
	}
}

// TestRule611_3a_ACostToBlockLastsAsLongAsItsConditionHolds checks 509.1d, 611.3a: an Archangel of Tithes that isn't attacking asks nothing to block.
func TestRule611_3a_ACostToBlockLastsAsLongAsItsConditionHolds(t *testing.T) {
	t.Parallel()

	g := mustStartAt(t, engine.Config{}, startAt(model.StepPrecombatMain,
		engine.Permanent{Card: "Grizzly Bears"}, engine.Permanent{Card: "Archangel of Tithes"}, permanentOfPlayer(1, "Grizzly Bears")))
	mustReachDeclareAttackers(t, g)
	mustDeclareAttackers(t, g, model.Attack{Attacker: 1, Defender: 1})
	passAll(t, g)

	mustDeclareBlockers(t, g, 1, model.Block{Blocker: 3, Attacker: 1})
}
