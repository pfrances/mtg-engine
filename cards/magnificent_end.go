package cards

import (
	"slices"

	"mtg-engine/model"
)

// This spell costs {3} less to cast if it targets a tapped creature.
// Magnificent End deals 5 damage to target creature.
func magnificentEnd() *model.OracleCard {
	return model.Instant(model.CopiableValues{
		Name: "Magnificent End", ManaCost: model.ManaCost{Symbols: model.Mana{model.ColorWhite: 1}, Generic: 4},
		Cast: model.CostsLessIf(3, func(v model.View, c model.Casting) bool {
			return slices.ContainsFunc(c.Targets, func(t model.Target) bool { return t.Object != 0 && v.Object(t.Object).Tapped })
		}),
		Abilities: []model.Ability{
			model.SpellAbility{Effect: model.On(model.TargetPermanent(creature()), func(ctx model.Ctx, targets []model.ObjectID) {
				ctx.Damage(ctx.Source(), 5, model.RecipientObject(targets[0]))
			})},
		},
	})
}
