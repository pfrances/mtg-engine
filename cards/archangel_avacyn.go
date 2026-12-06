package cards

import "mtg-engine/model"

// Archangel Avacyn {3}{W}{W} (Legendary Creature — Angel, 4/4): Flash. Flying, vigilance.
// When Archangel Avacyn enters, creatures you control gain indestructible until end of turn.
// When a non-Angel creature you control dies, transform Archangel Avacyn at the beginning of the next upkeep.
// (Both triggers left out: the engine has no until-end-of-turn grant to creatures, and no delayed trigger.)
// Avacyn, the Purifier (red; Legendary Creature — Angel, 6/5): Flying. When this creature transforms into Avacyn, the Purifier,
// it deals 3 damage to each other creature and each opponent.
func archangelAvacyn() *model.OracleCard {
	angel := model.ListOf("Angel")
	archangel := model.Permanent(model.CopiableValues{
		Name: "Archangel Avacyn", ManaCost: mana(3, model.ColorWhite, model.ColorWhite), Supertypes: model.NewSupertypeSet(model.SupertypeLegendary),
		Types: model.NewTypeSet(model.CardTypeCreature), Subtypes: angel, Power: 4, Toughness: 4,
		Keywords: model.NewKeywordSet(model.KeywordFlash, model.KeywordFlying, model.KeywordVigilance),
	})
	purifier := model.Permanent(model.CopiableValues{
		Name: "Avacyn, the Purifier", Supertypes: model.NewSupertypeSet(model.SupertypeLegendary), ColorIndicator: model.NewColors(model.ColorRed),
		Types: model.NewTypeSet(model.CardTypeCreature), Subtypes: angel, Power: 6, Toughness: 5, Keywords: model.NewKeywordSet(model.KeywordFlying),
		Triggered: []model.TriggeredAbility{model.Whenever(model.TransformsInto(this()), model.Do(func(ctx model.Ctx) {
			var to []model.Recipient
			for _, id := range ctx.Permanents(another(creature())) {
				to = append(to, model.RecipientObject(id))
			}
			for _, p := range ctx.Opponents() {
				to = append(to, model.RecipientPlayer(p))
			}
			ctx.Damage(ctx.Source(), 3, to...)
		}))},
	})
	return model.NonmodalDFC(archangel, purifier)
}
