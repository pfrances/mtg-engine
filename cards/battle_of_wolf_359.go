package cards

import "mtg-engine/model"

func battleOfWolf359() *model.OracleCard {
	nonartifactCreature := where(creature(), func(_ model.View, o model.Object) bool { return !o.Types.Has(model.CardTypeArtifact) })
	return model.Sorcery(face("Battle of Wolf 359", model.CopiableValues{
		Abilities: []model.Ability{
			model.SpellAbility{Effect: model.Do(func(ctx model.Ctx) {
				x := len(ctx.Permanents(artifactCreatureYouControl()))
				ctx.Create(model.UntilEndOfTurn, model.Continuous{
					Objects: model.TheseObjects(ctx.Permanents(nonartifactCreature)),
					Mods:    []model.Mod{model.ModifyPT{PT: model.Fixed(model.PT{Power: -x, Toughness: -x})}},
				})
			})},
		},
	}))
}
