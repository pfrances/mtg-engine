package cards

import (
	"slices"

	"mtg-engine/model"
)

// Archangel Avacyn {3}{W}{W} (Legendary Creature — Angel, 4/4): see the Oracle field of each face.
// Left out: the enters trigger, creatures you control gain indestructible until end of turn, as the engine has no until-end-of-turn grant to creatures.
func archangelAvacyn() *model.OracleCard {
	angel := model.ListOf("Angel")
	archangel := model.Permanent(model.CopiableValues{
		Name: "Archangel Avacyn", ManaCost: mana(3, model.ColorWhite, model.ColorWhite), Supertypes: model.NewSupertypeSet(model.SupertypeLegendary),
		Types: model.NewTypeSet(model.CardTypeCreature), Subtypes: angel, Power: 4, Toughness: 4,
		Oracle: "Flash\nFlying, vigilance\nWhen this creature enters, creatures you control gain indestructible until end of turn.\n" +
			"When a non-Angel creature you control dies, transform this creature at the beginning of the next upkeep.",
		Keywords: model.NewKeywordSet(model.KeywordFlash, model.KeywordFlying, model.KeywordVigilance),
		Abilities: []model.Ability{
			model.Whenever(model.Dies(model.A(youControl(nonAngel(creature())))), model.Do(func(ctx model.Ctx) {
				avacyn := ctx.Source()
				ctx.CreateDelayedTrigger(model.Whenever(model.BeginningOf(model.APlayer(), model.StepUpkeep), model.Do(func(ctx model.Ctx) { ctx.Transform(avacyn) })))
			})).Paragraph(4),
		},
	})
	purifier := model.Permanent(model.CopiableValues{
		Name: "Avacyn, the Purifier", Supertypes: model.NewSupertypeSet(model.SupertypeLegendary), ColorIndicator: model.NewColors(model.ColorRed),
		Oracle: "Flying\nWhen this creature transforms into Avacyn, the Purifier, it deals 3 damage to each other creature and each opponent.",
		Types:  model.NewTypeSet(model.CardTypeCreature), Subtypes: angel, Power: 6, Toughness: 5, Keywords: model.NewKeywordSet(model.KeywordFlying),
		Abilities: []model.Ability{
			model.Whenever(model.Transforms(model.This()), model.Do(func(ctx model.Ctx) {
				ctx.Damage(ctx.Source(), 3, slices.Concat(model.RecipientObjects(ctx.Permanents(another(creature()))...), model.RecipientPlayers(ctx.Opponents()...))...)
			})).Paragraph(2),
		},
	})
	return model.NonmodalDFC(archangel, purifier)
}
