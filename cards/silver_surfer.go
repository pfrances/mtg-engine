package cards

import "mtg-engine/model"

// Silver Surfer, Galactus's Herald, a colorless commander for the deck construction tests: its color identity is empty (903.4).
//
// Flying
// When Silver Surfer enters, you may search your library for a card named Galactus, Devourer of Worlds, reveal it, put it into your hand, then shuffle.
// Whenever Silver Surfer deals combat damage to a player, until the end of your next turn, target creature attacks that player each combat if able.
func silverSurferGalactussHerald() *model.OracleCard {
	return model.PartlyWired(creatureCard(face("Silver Surfer, Galactus's Herald", model.CopiableValues{
		Keywords: keywords(model.KeywordFlying),
		Abilities: []model.Ability{
			model.Whenever(model.Enters(model.This()), model.Do(func(ctx model.Ctx) {
				searchForNamedCard(ctx, ctx.You(), "Galactus, Devourer of Worlds")
			})).Paragraph(2),
		},
	})), "its combat damage trigger: the engine has no requirement to attack that lasts until the end of the next turn (#95)")
}
