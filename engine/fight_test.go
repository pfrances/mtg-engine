package engine_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// brawlCard is an instant "Target creature fights target creature.", which also lets the two targets be one creature, and says whether they fought.
func brawlCard(fought *bool) *model.OracleCard {
	anyCreature := model.TargetPermanent(model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeCreature)})
	return instant("Brawl", model.OnTwo(anyCreature, anyCreature, func(ctx model.Ctx, one, other []model.ObjectID) {
		if len(one) == 1 && len(other) == 1 {
			*fought = ctx.Fight(one[0], other[0])
		}
	}))
}

// brawlGame is a game in player 0's first main phase with a Brawl in the catalog, and whether the creatures of the last one fought.
func brawlGame(t *testing.T, others ...*model.OracleCard) (*engine.Game, *bool) {
	t.Helper()

	fought := new(bool)
	cfg, decks := testConfig(t, append(others, brawlCard(fought))...)
	g := mustNewGameFrom(t, cfg, decks)
	mustPassUntil(t, g, 1, model.StepPrecombatMain)
	return g, fought
}

// brawl has player 0 cast Brawl on the two creatures, without letting it resolve.
func brawl(t *testing.T, g *engine.Game, one, other model.ObjectID) {
	t.Helper()

	mustCastWith(t, g, 0, "Brawl", engine.CastChoices{Targets: oneEach(model.TargetObject(one), model.TargetObject(other))})
}

// TestRule701_14a_EachFightingCreatureDealsDamageToTheOther checks 701.14a: each deals damage equal to its power to the other, both at once: the one the other's damage kills has dealt its own.
func TestRule701_14a_EachFightingCreatureDealsDamageToTheOther(t *testing.T) {
	t.Parallel()

	g, fought := brawlGame(t)
	giant, bears := engine.PutOntoBattlefield(g, 0, "Hill Giant"), engine.PutOntoBattlefield(g, 1, "Grizzly Bears")

	brawl(t, g, bears, giant)
	resolveStack(t, g)

	if ok := slices.Contains(g.Permanents(1), bears); ok || !*fought {
		t.Errorf("fought = %t, the Bears on the battlefield = %t, want them killed by the Giant", *fought, ok)
	}
	if got := g.Damage(giant); got != 2 {
		t.Errorf("Damage(Hill Giant) = %d, want 2: the Bears deal theirs as they are dealt the Giant's", got)
	}
}

// TestRule701_14b_ACreatureNoLongerOnTheBattlefieldOrNoLongerACreatureDoesntFight checks 701.14b, for either of the two: neither fights nor deals damage.
func TestRule701_14b_ACreatureNoLongerOnTheBattlefieldOrNoLongerACreatureDoesntFight(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		// unmake is what happens to one of the two creatures just before the fight.
		unmake func(ctx model.Ctx, first, second model.ObjectID)
	}{
		{name: "destroyed", unmake: func(ctx model.Ctx, first, _ model.ObjectID) { ctx.Destroy(first) }},
		{name: "the second destroyed", unmake: func(ctx model.Ctx, _, second model.ObjectID) { ctx.Destroy(second) }},
		{name: "no longer a creature", unmake: func(ctx model.Ctx, first, _ model.ObjectID) {
			artifact := model.SetTypes{Types: model.TypeLine{Types: model.NewTypeSet(model.CardTypeArtifact)}}
			ctx.Create(model.UntilEndOfTurn, model.Continuous{Objects: model.TheseObjects{first}, Mods: []model.Mod{artifact}})
		}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			var fought bool
			creature := model.TargetPermanent(model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeCreature)})
			unmake := instant("Unmake", model.OnTwo(creature, creature, func(ctx model.Ctx, one, other []model.ObjectID) {
				tc.unmake(ctx, one[0], other[0])
				fought = ctx.Fight(one[0], other[0])
			}))
			cfg, decks := testConfig(t, unmake)
			g := mustNewGameFrom(t, cfg, decks)
			mustPassUntil(t, g, 1, model.StepPrecombatMain)
			giant, bears := engine.PutOntoBattlefield(g, 0, "Hill Giant"), engine.PutOntoBattlefield(g, 1, "Grizzly Bears")

			mustCastWith(t, g, 0, "Unmake", engine.CastChoices{Targets: oneEach(model.TargetObject(giant), model.TargetObject(bears))})
			resolveStack(t, g)

			if fought || g.Damage(giant) != 0 || g.Damage(bears) != 0 {
				t.Errorf("fought = %t, Damage(Hill Giant) = %d, Damage(Grizzly Bears) = %d, want no fight", fought, g.Damage(giant), g.Damage(bears))
			}
		})
	}
}

// TestRule701_14b_AFightThatCantHappenLeavesTheOtherFightsOfTheSameTime checks 701.14b for fights made at once: the pair with a creature that is gone doesn't fight,
// and the other pair does.
func TestRule701_14b_AFightThatCantHappenLeavesTheOtherFightsOfTheSameTime(t *testing.T) {
	t.Parallel()

	var third model.ObjectID
	creature := model.TargetPermanent(model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeCreature)})
	melee := instant("Melee", model.OnTwo(creature, creature, func(ctx model.Ctx, one, other []model.ObjectID) {
		ctx.Destroy(one[0])
		ctx.FightEach(model.Fighters{One: one[0], Other: other[0]}, model.Fighters{One: third, Other: other[0]})
	}))
	cfg, decks := testConfig(t, melee)
	g := mustNewGameFrom(t, cfg, decks)
	mustPassUntil(t, g, 1, model.StepPrecombatMain)
	bears, giant := engine.PutOntoBattlefield(g, 1, "Grizzly Bears"), engine.PutOntoBattlefield(g, 0, "Hill Giant")
	third = engine.PutOntoBattlefield(g, 1, "Grizzly Bears")

	mustCastWith(t, g, 0, "Melee", engine.CastChoices{Targets: oneEach(model.TargetObject(bears), model.TargetObject(giant))})
	resolveStack(t, g)

	if g.Damage(giant) != 2 || slices.Contains(g.Permanents(1), third) {
		t.Errorf("Damage(Hill Giant) = %d, the other Bears on the battlefield = %t, want their fight", g.Damage(giant), slices.Contains(g.Permanents(1), third))
	}
}

// TestRule701_14c_ACreatureThatFightsItselfDealsTwiceItsPowerToItself checks 701.14c, as one damage: a shield against the next 1 damage takes 1 off it once.
func TestRule701_14c_ACreatureThatFightsItselfDealsTwiceItsPowerToItself(t *testing.T) {
	t.Parallel()

	var dealt []int
	watcher := model.Permanent(model.CopiableValues{
		Name: "Watcher", Types: model.NewTypeSet(model.CardTypeEnchantment),
		Abilities: []model.Ability{model.Static{Effect: model.Continuous{Replacements: []model.ScopedReplacement{{Effect: model.PreventDamage("Watch.",
			func(_ model.View, d model.ProposedDamage) bool { dealt = append(dealt, d.Amount); return false })}}}}},
	})
	g, _ := brawlGame(t, watcher)
	giant := engine.PutOntoBattlefield(g, 0, "Hill Giant")
	engine.PutOntoBattlefield(g, 0, "Watcher")

	brawl(t, g, giant, giant)
	resolveStack(t, g)

	if slices.Contains(g.Permanents(0), giant) {
		t.Error("Hill Giant is on the battlefield, want it dead of twice its power")
	}
	for _, n := range dealt {
		if n != 6 {
			t.Errorf("damage that would be dealt = %d, want 6 as one", n)
		}
	}
	if len(dealt) == 0 {
		t.Error("no damage would be dealt, want 6")
	}
}

// TestRule701_14d_FightDamageIsNotCombatDamage checks 701.14d: what prevents combat damage leaves it.
func TestRule701_14d_FightDamageIsNotCombatDamage(t *testing.T) {
	t.Parallel()

	fog := model.Permanent(model.CopiableValues{
		Name: "Standing Fog", Types: model.NewTypeSet(model.CardTypeEnchantment),
		Abilities: []model.Ability{model.Static{Effect: model.Continuous{Replacements: []model.ScopedReplacement{{Effect: model.PreventDamage("Prevent all combat damage.",
			func(_ model.View, d model.ProposedDamage) bool { return d.Combat })}}}}},
	})
	g, _ := brawlGame(t, fog)
	giant, bears := engine.PutOntoBattlefield(g, 0, "Hill Giant"), engine.PutOntoBattlefield(g, 1, "Grizzly Bears")
	engine.PutOntoBattlefield(g, 0, "Standing Fog")

	brawl(t, g, giant, bears)
	resolveStack(t, g)

	if ok := slices.Contains(g.Permanents(1), bears); ok || g.Damage(giant) != 2 {
		t.Errorf("the Bears on the battlefield = %t, Damage(Hill Giant) = %d, want the fight's damage dealt", ok, g.Damage(giant))
	}
}
