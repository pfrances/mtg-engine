package engine_test

import (
	"errors"
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestRule302_1_CreatureSpellResolvesOntoTheBattlefield checks 302.1, 608.3a: a creature card is cast at sorcery speed and becomes a permanent as it resolves.
func TestRule302_1_CreatureSpellResolvesOntoTheBattlefield(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	mustCastWithManaInPool(t, g, 0, "Grizzly Bears", model.ColorGreen, model.ColorBlue)

	passAll(t, g)

	if got, want := permanentNames(g, 0), []string{"Grizzly Bears"}; !slices.Equal(got, want) {
		t.Errorf("Permanents(0) names = %v, want %v", got, want)
	}
}

// TestRule302_6_SummoningSickCreatureCantAttack checks 302.6, 508.1a: a creature can't attack unless its controller has controlled it continuously since their most recent turn began.
func TestRule302_6_SummoningSickCreatureCantAttack(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	engine.PutOntoBattlefield(g, 0, "Grizzly Bears") // controlled since before this turn, so the game waits on a declaration
	newBears := mustCastCreature(t, g, "Grizzly Bears")
	mustReachDeclareAttackers(t, g)
	attacks := []model.Attack{{Attacker: newBears, Defender: 1}}

	if err := g.DeclareAttackers(0, attacks); !errors.Is(err, engine.ErrCantAttack) {
		t.Errorf("DeclareAttackers(0, %+v) with a creature cast this turn error = %v, want %v", attacks, err, engine.ErrCantAttack)
	}
}

// TestRule302_6_CreatureCanAttackOnItsControllersNextTurn checks 302.6: once its controller's next turn begins, a creature that entered the battlefield during their previous turn can attack.
func TestRule302_6_CreatureCanAttackOnItsControllersNextTurn(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	bears := mustCastCreature(t, g, "Grizzly Bears")
	mustPassUntil(t, g, 5, model.StepDeclareAttackers) // player 0's next turn

	if err := g.DeclareAttackers(0, []model.Attack{{Attacker: bears, Defender: 1}}); err != nil {
		t.Errorf("DeclareAttackers(0, Grizzly Bears attacking 1) on player 0's next turn returned unexpected error: %v", err)
	}
}

// TestRule302_6_SummoningSickCreatureCantTapForMana checks 302.6: a creature's {T} ability can't be activated unless its controller has controlled it continuously since their most recent turn began,
// so Llanowar Elves can't tap for mana on the turn it entered, nor during the next player's turn.
func TestRule302_6_SummoningSickCreatureCantTapForMana(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	elves := mustCastCreature(t, g, "Llanowar Elves")

	if err := g.TapForMana(0, elves, engine.ManaChoice{}); !errors.Is(err, engine.ErrSummoningSick) {
		t.Errorf("TapForMana(0, Llanowar Elves) on the turn it entered error = %v, want %v", err, engine.ErrSummoningSick)
	}

	mustPassUntil(t, g, 2, model.StepUpkeep)
	for range 3 { // players 1, 2 and 3 pass, so player 0 has priority
		mustPass(t, g, g.WaitsOn().Player)
	}
	if err := g.TapForMana(0, elves, engine.ManaChoice{}); !errors.Is(err, engine.ErrSummoningSick) {
		t.Errorf("TapForMana(0, Llanowar Elves) on player 1's turn error = %v, want %v", err, engine.ErrSummoningSick)
	}
	if tapped, _ := g.IsTapped(elves); tapped {
		t.Errorf("IsTapped(Llanowar Elves) after a refused activation = true, want false")
	}
}

// TestRule302_6_CreatureTapsForManaOnItsControllersNextTurn checks 302.6, 605.1a: once its controller's next turn begins, Llanowar Elves's "{T}: Add {G}" can be activated.
func TestRule302_6_CreatureTapsForManaOnItsControllersNextTurn(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	elves := mustCastCreature(t, g, "Llanowar Elves")
	mustPassUntil(t, g, 5, model.StepUpkeep) // player 0's next turn

	if err := g.TapForMana(0, elves, engine.ManaChoice{}); err != nil {
		t.Fatalf("TapForMana(0, Llanowar Elves) on player 0's next turn returned unexpected error: %v", err)
	}

	if got := g.ManaInPool(0, model.ColorGreen); got != 1 {
		t.Errorf("ManaInPool(0, %v) = %d, want 1", model.ColorGreen, got)
	}
}

// mustCastCreature has the active player cast the creature with mana put in their pool for it, then has every player pass so it resolves; it returns the permanent the creature becomes.
func mustCastCreature(t *testing.T, g *engine.Game, name string) model.ObjectID {
	t.Helper()

	p := g.ActivePlayer()
	mustCastWithManaInPool(t, g, p, name, model.ColorGreen, model.ColorGreen)
	passAll(t, g)
	permanents := g.Permanents(p)
	if len(permanents) == 0 || g.Name(permanents[len(permanents)-1]) != name {
		t.Fatalf("Permanents(%d) after %s resolved = %q, want %s last", p, name, names(g, permanents), name)
	}
	return permanents[len(permanents)-1]
}
