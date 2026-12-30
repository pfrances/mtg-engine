package engine_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/engine/choices"
	"mtg-engine/model"
)

// choosesX returns a chooser that records what it is asked and announces the value of X.
func choosesX(x int) *asked {
	return &asked{pick: func(_ engine.PlayerView, c choices.Choice) []int {
		if c.Purpose.Action != model.ActionChooseX {
			return nil
		}
		return []int{slices.IndexFunc(c.Options, func(o choices.Option) bool { return o.Number == x })}
	}}
}

// numbers returns the numbers of the options of the choice.
func numbers(c choices.Choice) []int {
	var ns []int
	for _, o := range c.Options {
		ns = append(ns, o.Number)
	}
	return ns
}

// TestRule107_3i_TheXOfAnAlternativeAndAnAdditionalCostIsOneChoice checks 107.3a, 107.3i, 118.9d, 608.2g: Toxic Deluge cast for "pay X life" rather than its mana cost while
// another spell resolves has both Xs announced at once, asked about that spell, so X is at most half its caster's life,
// though another permission to cast it from there for nothing would let them pay more.
func TestRule107_3i_TheXOfAnAlternativeAndAnAdditionalCostIsOneChoice(t *testing.T) {
	t.Parallel()

	var card model.ObjectID
	caster := instant("Test Caster", model.Do(func(ctx model.Ctx) {
		ctx.MayCastFor(card, model.CostFromAnotherEffect(func(model.Object) model.Cost { return model.Cost{XLife: 1} }))
	}))
	yawgmoth := model.Permanent(model.CopiableValues{
		Name: "Yawgmoth's Gift", Types: model.NewTypeSet(model.CardTypeArtifact),
		Abilities: []model.Ability{model.Static{Effect: model.Continuous{Rules: []model.ScopedRulesMod{{Mod: model.CastPermission{
			From: model.ZoneGraveyard, Spells: model.AnySpell,
			Instead: model.CostFromAnotherEffect(func(model.Object) model.Cost { return model.Cost{} }),
		}}}}}},
	})
	rec := choosesX(2)
	g := newPlayerGame(t, 0, rec, caster, yawgmoth)
	engine.PutOntoBattlefield(g, 0, "Yawgmoth's Gift")
	engine.PutInGraveyard(g, 0, "Toxic Deluge")
	card = g.Graveyard(0)[0]
	engine.SetLife(g, 0, 5)

	spell := mustCastWith(t, g, 0, "Test Caster", engine.CastChoices{})
	resolveStack(t, g)

	if got, want := numbers(rec.about(model.ActionChooseX)), []int{0, 1, 2}; !slices.Equal(got, want) {
		t.Errorf("X offered = %v, want %v", got, want)
	}
	if got := rec.about(model.ActionChooseX).Object; got != spell {
		t.Errorf("X asked about object %d, want the resolving spell %d", got, spell)
	}
	if got := g.Life(0); got != 1 {
		t.Errorf("Life(0) = %d, want 1: 2 life paid twice of 5", got)
	}
}
