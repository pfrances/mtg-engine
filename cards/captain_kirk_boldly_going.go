package cards

import "mtg-engine/model"

func captainKirkBoldlyGoing() *model.OracleCard {
	spacecraftCreatures := creatureYouControl()
	spacecraftCreatures.Subtypes = model.ListOf("Spacecraft")
	seek := model.Do(seekTheEnterprise)
	return creatureCard(face("Captain Kirk, Boldly Going", model.CopiableValues{
		Keywords: keywords(model.KeywordVigilance),
		Abilities: []model.Ability{
			model.Static{Effect: model.Continuous{
				Objects: model.Matching{Filter: spacecraftCreatures},
				Mods:    []model.Mod{model.ModifyPT{PT: model.Fixed(model.PT{Power: 3, Toughness: 3})}},
			}},
			model.Whenever(model.Enters(model.This()), seek).Paragraph(3),
			model.Whenever(model.Attacks(model.This()), seek).Paragraph(3),
		},
	}))
}

// seekTheEnterprise is "search your library and/or graveyard for a basic land card or a card named Starship Enterprise, reveal it, and put it into your hand.
// If you search your library this way, shuffle.": the graveyard is looked at first, then the player chooses whether to search the library too, for the card
// if they took none. Nothing is revealed, as the engine has no hidden information to show.
func seekTheEnterprise(ctx model.Ctx) {
	sought := where(model.ObjectFilter{}, func(_ model.View, o model.Object) bool {
		return o.Name == enterprise || o.Types.Has(model.CardTypeLand) && o.Supertypes.Has(model.SupertypeBasic)
	})
	card, found := ctx.MayChoose(ctx.You(), model.Purpose{Action: model.ActionReturnToHand}, ctx.Graveyard(ctx.You(), sought))
	if found {
		ctx.ReturnToHand(card)
	}
	if !ctx.May(ctx.You(), model.Purpose{Action: model.ActionSearch}) {
		return
	}
	if !found {
		ctx.PutIntoHand(ctx.Search(ctx.You(), 1, sought)...)
	}
	ctx.Shuffle(ctx.You()) // 701.24a: even a search that finds nothing
}
