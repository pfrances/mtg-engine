package engine_test

import (
	"errors"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestRule702_3b_ACreatureWithDefenderCantAttack checks 702.3b, 508.1c: a declaration of attackers that names a creature with defender, Wall of Omens, is illegal.
func TestRule702_3b_ACreatureWithDefenderCantAttack(t *testing.T) {
	t.Parallel()

	g := mustStartAt(t, engine.Config{}, startAt(model.StepPrecombatMain, engine.Permanent{Card: "Wall of Omens"}, engine.Permanent{Card: "Grizzly Bears"}))
	wall, bears := model.ObjectID(1), model.ObjectID(2)
	mustReachDeclareAttackers(t, g)

	if g.CanAttack(wall) || !g.CanAttack(bears) {
		t.Errorf("CanAttack(Wall of Omens), CanAttack(Grizzly Bears) = %t, %t, want false, true", g.CanAttack(wall), g.CanAttack(bears))
	}
	if err := g.DeclareAttackers(0, []model.Attack{{Attacker: wall, Defender: 1}}); !errors.Is(err, engine.ErrCantAttack) {
		t.Errorf("DeclareAttackers(0, Wall of Omens) = %v, want ErrCantAttack", err)
	}
}

// TestRule702_3b_ADefenderAloneHasNoAttackToDeclare checks 702.3b, 508.1: the game waits on no declaration of a player whose one creature has defender.
func TestRule702_3b_ADefenderAloneHasNoAttackToDeclare(t *testing.T) {
	t.Parallel()

	g := mustStartAt(t, engine.Config{}, startAt(model.StepPrecombatMain, engine.Permanent{Card: "Wall of Omens"}))
	mustReachDeclareAttackers(t, g)

	if p, ok := engine.DeclaringPlayer(g); ok {
		t.Errorf("DeclaringPlayer() = %d, want nobody: Wall of Omens can't attack", p)
	}
}

// TestRule702_3b_ACreatureThatLostDefenderCanAttack checks 702.3b, 613.1f: Turn to Frog has Wall of Omens lose all abilities, defender among them.
func TestRule702_3b_ACreatureThatLostDefenderCanAttack(t *testing.T) {
	t.Parallel()

	s := startAt(model.StepPrecombatMain, engine.Permanent{Card: "Wall of Omens"}, engine.Permanent{Card: "Island"})
	g := mustStartAt(t, engine.Config{}, s)
	wall := model.ObjectID(1)
	mustCastWith(t, g, 0, "Turn to Frog", engine.CastChoices{Targets: [][]model.Target{{model.TargetObject(wall)}}}, model.ColorBlue, model.ColorBlue)
	passAll(g)
	mustReachDeclareAttackers(t, g)

	mustDeclareAttackers(t, g, model.Attack{Attacker: wall, Defender: 1})
}
