package cards

import "mtg-engine/model"

// Silver Surfer, Galactus's Herald {5} (Legendary Creature — Alien Hero, 4/5), a colorless commander for the deck construction tests: its color identity is empty (903.4).
//
// Flying
// When Silver Surfer enters, you may search your library for a card named Galactus, Devourer of Worlds, reveal it, put it into your hand, then shuffle.
// Whenever Silver Surfer deals combat damage to a player, until the end of your next turn, target creature attacks that player each combat if able.
//
// TODO(#95): the second triggered ability, which needs a requirement to attack that lasts until the end of the next turn.
func silverSurferGalactussHerald() *model.OracleCard {
	return creatureCard(model.CopiableValues{
		Name: "Silver Surfer, Galactus's Herald", ManaCost: cost(5), Supertypes: model.NewSupertypeSet(model.SupertypeLegendary), Subtypes: model.ListOf("Alien", "Hero"),
		Oracle: "Flying\nWhen Silver Surfer enters, you may search your library for a card named Galactus, Devourer of Worlds, reveal it, put it into your hand, then shuffle.\n" +
			"Whenever Silver Surfer deals combat damage to a player, until the end of your next turn, target creature attacks that player each combat if able.",
		Keywords: keywords(model.KeywordFlying), Power: 4, Toughness: 5,
		Abilities: []model.Ability{
			model.Whenever(model.Enters(model.This()), model.Do(func(ctx model.Ctx) {
				searchForNamedCard(ctx, ctx.You(), "Galactus, Devourer of Worlds")
			})).Paragraph(2),
		},
	})
}
