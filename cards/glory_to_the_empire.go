package cards

import "mtg-engine/model"

func gloryToTheEmpire() *model.OracleCard {
	return model.Permanent(face("Glory to the Empire!", model.CopiableValues{
		Abilities: []model.Ability{
			model.Whenever(model.Enters(model.This()), model.Do(func(ctx model.Ctx) { ctx.CreateTokens(klingonWarriorToken(), len(ctx.Opponents())) })).Paragraph(1),
			model.Static{Effect: model.Continuous{Objects: model.Matching{Filter: creatureYouControl()}, Mods: []model.Mod{model.GrantAbility{Ability: model.Melee()}}}},
		},
	}))
}

// klingonWarriorToken is a "2/1 red Klingon Warrior creature token with haste".
func klingonWarriorToken() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name: "Klingon Warrior Token", Types: model.NewTypeSet(model.CardTypeCreature), Subtypes: model.ListOf("Klingon", warrior), Power: 2, Toughness: 1,
		ColorIndicator: model.NewColors(model.ColorRed), Keywords: keywords(model.KeywordHaste),
	})
}
