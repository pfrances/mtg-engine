package cards

import (
	"slices"

	"mtg-engine/model"
)

func pathOfAncestry() *model.OracleCard {
	mana := addsCommanderIdentityColor()
	mana.Terms.Spent = &model.ManaRider{
		On:     castsKindredOfYourCommander,
		When:   "When that mana is spent to cast a creature spell that shares a creature type with your commander",
		Effect: model.Do(func(ctx model.Ctx) { ctx.Scry(ctx.You(), 1) }),
	}
	return model.Permanent(face("Path of Ancestry", model.CopiableValues{
		Abilities: []model.Ability{model.EntersTapped(), mana},
	}))
}

// castsKindredOfYourCommander is "to cast a creature spell that shares a creature type with your commander".
func castsKindredOfYourCommander(v model.View, use model.ManaUse) bool {
	if use.Spell == nil || !use.Spell.Types.Has(model.CardTypeCreature) {
		return false
	}
	return slices.ContainsFunc(v.Commanders(v.You()), func(commander model.ObjectID) bool {
		kindred := v.Object(commander).Subtypes
		for subtype := range use.Spell.Subtypes.All {
			if model.IsCreatureType(subtype) && kindred.Has(subtype) {
				return true
			}
		}
		return false
	})
}
