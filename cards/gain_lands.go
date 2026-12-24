package cards

import "mtg-engine/model"

// gainLand is a land that enters tapped, gains its controller 1 life as it enters, and taps for either color.
func gainLand(name string, first, second model.Color) *model.OracleCard {
	return model.Permanent(face(name, model.CopiableValues{
		Abilities: []model.Ability{
			model.EntersTapped(),
			model.Whenever(model.Enters(model.This()), model.Do(func(ctx model.Ctx) { ctx.GainLife(1, ctx.You()) })).Paragraph(2),
			model.AddsMana(one(first)),
			model.AddsMana(one(second)),
		},
	}))
}

func earthSector001() *model.OracleCard { return gainLand("Earth, Sector 001", green, blue) }

func risa() *model.OracleCard { return gainLand("Risa", green, white) }

func vulcan() *model.OracleCard { return gainLand("Vulcan", white, blue) }
