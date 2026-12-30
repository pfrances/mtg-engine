package cards

import "mtg-engine/model"

func magmaquake() *model.OracleCard {
	// One filter for both, so that a permanent that is both is dealt the damage once.
	quaked := where(creatureOrPlaneswalker(), func(_ model.View, o model.Object) bool {
		return o.Types.Has(model.CardTypePlaneswalker) || !o.Keywords.Has(model.KeywordFlying)
	})
	return model.Instant(face("Magmaquake", model.CopiableValues{
		Abilities: []model.Ability{
			model.SpellAbility{Effect: model.Do(func(ctx model.Ctx) {
				ctx.Damage(ctx.Source(), ctx.X(), model.RecipientObjects(ctx.Permanents(quaked)...)...)
			})},
		},
	}))
}
