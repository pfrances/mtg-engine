package cards

import "mtg-engine/model"

// scryLand is a land that enters tapped, has its controller scry 1 as it enters, and taps for either color.
func scryLand(name string, first, second model.Color) *model.OracleCard {
	return model.Permanent(face(name, model.CopiableValues{
		Abilities: []model.Ability{
			model.EntersTapped(),
			model.Whenever(model.Enters(model.This()), model.Do(func(ctx model.Ctx) { ctx.Scry(ctx.You(), 1) })).Paragraph(2),
			model.AddsMana(one(first)),
			model.AddsMana(one(second)),
		},
	}))
}

func templeOfEnlightenment() *model.OracleCard {
	return scryLand("Temple of Enlightenment", white, blue)
}

func templeOfMystery() *model.OracleCard { return scryLand("Temple of Mystery", green, blue) }

func templeOfPlenty() *model.OracleCard { return scryLand("Temple of Plenty", green, white) }

func templeOfMalice() *model.OracleCard { return scryLand("Temple of Malice", black, red) }
