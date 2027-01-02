package engine_test

import (
	"errors"
	"slices"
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
	passAll(t, g)
	mustReachDeclareAttackers(t, g)

	mustDeclareAttackers(t, g, model.Attack{Attacker: wall, Defender: 1})
}

// TestRule508_1c_ACreatureCanBeKeptFromAttackingSomePlaneswalkersAlone checks 508.1c, 611.2c: Jace, Multiverse Architect of player 1, whose {2} player 0 can't pay, keeps
// player 0's creatures from attacking player 1's Jaces that turn, and neither player 1 nor their Liliana, the Last Hope.
func TestRule508_1c_ACreatureCanBeKeptFromAttackingSomePlaneswalkersAlone(t *testing.T) {
	t.Parallel()

	jaces := model.ObjectFilter{Types: model.NewTypeSet(model.CardTypePlaneswalker), Subtypes: model.ListOf("Jace"), Controller: model.You()}
	jace := model.Permanent(model.CopiableValues{
		Name: "Jace, Multiverse Architect", ManaCost: model.ManaCost{Symbols: model.Mana{model.ColorWhite: 1, model.ColorBlue: 1, model.ColorBlack: 1, model.ColorRed: 1}, Generic: 1},
		Supertypes: model.NewSupertypeSet(model.SupertypeLegendary), Types: model.NewTypeSet(model.CardTypePlaneswalker), Subtypes: model.ListOf("Jace"), Loyalty: 4,
		Abilities: []model.Ability{model.WheneverThat(model.BeginningOf(model.AnOpponent(), model.StepBeginningOfCombat), model.DoThat(func(ctx model.Ctx, began model.StepBegan) {
			if !ctx.MayPayMana(began.Active, model.ManaCost{Generic: 2}) {
				theirs := model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeCreature), Controller: model.ThatPlayer(began.Active)}
				ctx.Create(model.UntilEndOfTurn, model.Continuous{Rules: []model.ScopedRulesMod{{Scope: model.Matching{Filter: theirs}, Mod: model.CantAttackPlaneswalkers{Planeswalkers: jaces}}}})
			}
		}))},
	})
	walkers := []engine.Permanent{permanentOfPlayer(1, "Jace, Multiverse Architect"), permanentOfPlayer(1, "Liliana, the Last Hope")}
	for i := range walkers {
		walkers[i].Counters = model.Counters{}.With(model.CounterKindLoyalty, 4)
	}
	g := mustStartAt(t, engine.Config{Catalog: mustCatalog(t, jace)}, startAt(model.StepPrecombatMain, append([]engine.Permanent{{Card: "Grizzly Bears"}}, walkers...)...))
	passAll(t, g) // precombat main
	passAll(t, g) // the trigger
	passAll(t, g) // beginning of combat

	if err := g.DeclareAttackers(0, []model.Attack{{Attacker: 1, Defender: 1, Planeswalker: 2}}); !errors.Is(err, engine.ErrCantAttack) {
		t.Errorf("DeclareAttackers at Jace error = %v, want %v", err, engine.ErrCantAttack)
	}
	want := []model.Attack{{Attacker: 1, Defender: 1}, {Attacker: 1, Defender: 1, Planeswalker: 3}}
	if got := g.AttackOptions(0); !slices.Equal(got, want) {
		t.Errorf("AttackOptions(0) = %+v, want %+v", got, want)
	}
}
