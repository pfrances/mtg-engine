package cards

import (
	"slices"

	"mtg-engine/model"
)

func windsOfRath() *model.OracleCard {
	return model.Sorcery(face("Winds of Rath", model.CopiableValues{
		Abilities: []model.Ability{
			// That the creatures can't be regenerated says nothing here, as the engine has no regeneration (701.19).
			model.SpellAbility{Effect: model.Do(func(ctx model.Ctx) {
				ctx.Destroy(ctx.Permanents(where(creature(), notEnchanted))...)
			})},
		},
	}))
}

// notEnchanted reports that no Aura is attached to the object: it isn't enchanted (303.4).
func notEnchanted(v model.View, o model.Object) bool {
	return !slices.ContainsFunc(v.Permanents(model.ObjectFilter{}), func(id model.ObjectID) bool {
		a := v.Object(id)
		return a.AttachedTo == o.ID && a.Subtypes.Has(model.SubtypeAura)
	})
}
