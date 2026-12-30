package cards

import "mtg-engine/model"

func kherKeep() *model.OracleCard {
	return model.Permanent(face("Kher Keep", model.CopiableValues{
		Abilities: []model.Ability{
			model.AddsMana(one(model.ColorColorless)),
			model.ActivatedAbility{
				Cost:   model.Cost{Mana: cost(1, red), Tap: true},
				Effect: model.Do(func(ctx model.Ctx) { ctx.CreateTokens(koboldsOfKherKeepToken(), 1) }),
			},
		},
	}))
}

// koboldsOfKherKeepToken is a "0/1 red Kobold creature token named Kobolds of Kher Keep" (111.4).
func koboldsOfKherKeepToken() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name: "Kobolds of Kher Keep", Types: model.NewTypeSet(model.CardTypeCreature), Subtypes: model.ListOf("Kobold"),
		Power: 0, Toughness: 1, ColorIndicator: model.NewColors(model.ColorRed),
	})
}
