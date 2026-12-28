package engine_test

import (
	"errors"
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// holyStrength is Holy Strength, a plain Aura:
//
//	Enchant creature
//	Enchanted creature gets +1/+2.
func holyStrength() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name: "Holy Strength", ManaCost: model.ManaCost{Symbols: model.Mana{model.ColorWhite: 1}},
		Types: model.NewTypeSet(model.CardTypeEnchantment), Subtypes: model.ListOf(model.SubtypeAura),
		Enchant: model.EnchantCreature(),
		Abilities: []model.Ability{
			model.Static{Effect: model.Continuous{
				Objects: model.Matching{Filter: model.ObjectFilter{AttachedToSource: true}},
				Mods:    []model.Mod{model.ModifyPT{PT: model.Fixed(model.PT{Power: 1, Toughness: 2})}},
			}},
		},
	})
}

// TestRule303_4a_AnAuraSpellTargetsWhatItsEnchantAllows checks 303.4a, 702.5a: an Aura spell requires a target, which its enchant ability defines.
func TestRule303_4a_AnAuraSpellTargetsWhatItsEnchantAllows(t *testing.T) {
	t.Parallel()

	g := mustNewTestGameInMainPhase(t, holyStrength())
	bears := engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
	island := engine.PutOntoBattlefield(g, 0, "Island")
	aura := engine.PutInHand(g, 0, "Holy Strength")[0]
	engine.AddMana(g, 0, W)

	if got := g.CastOptions(0, aura, engine.CastChoices{}).Modes; len(got) != 1 || !slices.Equal(got[0].Targets[0].Candidates, []model.Target{model.TargetObject(bears)}) {
		t.Errorf("CastOptions(0, Holy Strength).Modes = %+v, want one target among the creatures only", got)
	}
	if err := g.CastSpell(0, aura, engine.CastChoices{}); !errors.Is(err, engine.ErrWrongNumberOfTargets) {
		t.Errorf("CastSpell(0, Holy Strength) without a target = %v, want %v", err, engine.ErrWrongNumberOfTargets)
	}
	if err := g.CastSpell(0, aura, engine.CastChoices{Targets: oneEach(model.TargetObject(island))}); !errors.Is(err, engine.ErrIllegalTarget) {
		t.Errorf("CastSpell(0, Holy Strength) at an Island = %v, want %v", err, engine.ErrIllegalTarget)
	}
	if err := g.CastSpell(0, aura, engine.CastChoices{Targets: oneEach(model.TargetObject(bears))}); err != nil {
		t.Fatalf("CastSpell(0, Holy Strength) at Grizzly Bears returned unexpected error: %v", err)
	}
	if got := g.Targets(g.Stack()[0]); !slices.Equal(got, []model.Target{model.TargetObject(bears)}) {
		t.Errorf("Targets(Holy Strength) = %v, want Grizzly Bears", got)
	}
}

// TestRule608_3c_AnAuraSpellEntersAttachedToItsTarget checks 608.3c, 303.4b, 303.4m: the Aura spell resolves into a permanent attached to its target,
// and its "enchanted creature" is that creature.
func TestRule608_3c_AnAuraSpellEntersAttachedToItsTarget(t *testing.T) {
	t.Parallel()

	g := mustNewTestGameInMainPhase(t, holyStrength())
	bears := engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
	other := engine.PutOntoBattlefield(g, 1, "Grizzly Bears")
	mustCastWith(t, g, 0, "Holy Strength", engine.CastChoices{Targets: oneEach(model.TargetObject(bears))}, W)
	mustResolveStack(t, g)

	aura := g.Permanents(0)[1]
	if got := g.AttachedTo(aura); got != bears {
		t.Errorf("AttachedTo(Holy Strength) = %d, want Grizzly Bears (%d)", got, bears)
	}
	if p, tough := g.Power(bears), g.Toughness(bears); p != 3 || tough != 4 {
		t.Errorf("enchanted Grizzly Bears is %d/%d, want 3/4", p, tough)
	}
	if p, tough := g.Power(other), g.Toughness(other); p != 2 || tough != 2 {
		t.Errorf("other Grizzly Bears is %d/%d, want 2/2", p, tough)
	}
}

// TestRule608_3b_AnAuraSpellWithAnIllegalTargetDoesntResolve checks 608.3b: the Aura spell whose target left is put into its owner's graveyard,
// not onto the battlefield.
func TestRule608_3b_AnAuraSpellWithAnIllegalTargetDoesntResolve(t *testing.T) {
	t.Parallel()

	g := mustNewTestGameInMainPhase(t, holyStrength())
	bears := engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
	mustCastWith(t, g, 0, "Holy Strength", engine.CastChoices{Targets: oneEach(model.TargetObject(bears))}, W)
	engine.ExilePermanent(g, bears)
	mustResolveStack(t, g)

	if got := names(g, g.Permanents(0)); len(got) != 0 {
		t.Errorf("Permanents(0) = %v, want none", got)
	}
	if got := names(g, g.Graveyard(0)); !slices.Equal(got, []string{"Holy Strength"}) {
		t.Errorf("Graveyard(0) = %v, want Holy Strength", got)
	}
}

// TestRule704_5m_AnAuraAttachedToNothingGoesToTheGraveyard checks 704.5m, 303.4c: once the enchanted creature leaves, the Aura is put into its owner's graveyard.
func TestRule704_5m_AnAuraAttachedToNothingGoesToTheGraveyard(t *testing.T) {
	t.Parallel()

	g := mustNewTestGameInMainPhase(t, holyStrength())
	bears := engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
	mustCastWith(t, g, 0, "Holy Strength", engine.CastChoices{Targets: oneEach(model.TargetObject(bears))}, W)
	mustResolveStack(t, g)
	engine.ExilePermanent(g, bears)
	engine.PerformStateBasedActions(g)

	if got := names(g, g.Permanents(0)); len(got) != 0 {
		t.Errorf("Permanents(0) = %v, want none", got)
	}
	if got := names(g, g.Graveyard(0)); !slices.Equal(got, []string{"Holy Strength"}) {
		t.Errorf("Graveyard(0) = %v, want Holy Strength", got)
	}
}
