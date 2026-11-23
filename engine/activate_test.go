package engine_test

import (
	"testing"

	"mtg-engine/engine"
)

// contagionEngineProliferate is the index of Contagion Engine's activated ability "{4}, {T}: Proliferate twice", after its enters ability.
const contagionEngineProliferate = 1

// mustActivate puts the mana in the player's pool, then has them activate the ability of the permanent with the choices.
func mustActivate(t *testing.T, g *engine.Game, p engine.PlayerID, id engine.ObjectID, ability int, choices engine.CastChoices, mana ...engine.Color) {
	t.Helper()

	for _, c := range mana {
		engine.AddMana(g, p, c)
	}
	if err := g.ActivateAbility(p, id, ability, choices); err != nil {
		t.Fatalf("ActivateAbility(%d, %s, %d, %+v) returned unexpected error: %v", p, g.Name(id), ability, choices, err)
	}
}

// fourColorless returns the mana that pays {4}.
func fourColorless() []engine.Color {
	return []engine.Color{engine.ColorColorless, engine.ColorColorless, engine.ColorColorless, engine.ColorColorless}
}

// TestRule602_2a_ActivatedAbilityGoesOnTheStackAndResolves checks 602.2a, 602.2b, 601.2h, 608.2c: activating Contagion Engine's "{4}, {T}: Proliferate twice"
// creates the ability on the stack as an object that isn't a card, its controller pays its cost, mana and tapping, and keeps priority (117.3c);
// once every player passes, the ability resolves: an opponent with a poison counter gets two more.
func TestRule602_2a_ActivatedAbilityGoesOnTheStackAndResolves(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	contagion := engine.PutOntoBattlefield(g, 0, "Contagion Engine")
	engine.GivePoisonCounters(g, 1, 1)

	mustActivate(t, g, 0, contagion, contagionEngineProliferate, engine.CastChoices{}, fourColorless()...)

	stack := g.Stack()
	if len(stack) != 1 || g.Source(stack[0]) != contagion {
		t.Fatalf("Stack() = %q, want Contagion Engine's ability", names(g, stack))
	}
	if tapped, _ := g.IsTapped(contagion); !tapped {
		t.Errorf("IsTapped(Contagion Engine) = false, want true: {T} is paid")
	}
	if got := g.ManaInPool(0, engine.ColorColorless); got != 0 {
		t.Errorf("ManaInPool(0, C) = %d, want 0: {4} is paid", got)
	}
	if got, ok := g.PriorityPlayer(); !ok || got != 0 {
		t.Errorf("PriorityPlayer() = %d, %t, want 0, true", got, ok)
	}
	passAll(g)
	if got := g.PoisonCounters(1); got != 3 {
		t.Errorf("PoisonCounters(1) after the ability resolved = %d, want 3", got)
	}
}
