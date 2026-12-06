package cards

import "mtg-engine/model"

// When this Spacecraft enters, mill three cards, then return a creature or Spacecraft card from your graveyard to your hand.
// Station (Tap another creature you control: Put charge counters equal to its power on this Spacecraft. Station only as a sorcery. It's an artifact creature at 8+.)
// 8+ | Flying, lifelink [3/2].
func fellGravship() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name: "Fell Gravship", ManaCost: model.ManaCost{Symbols: model.Mana{model.ColorBlack: 1}, Generic: 2},
		Oracle: "When this Spacecraft enters, mill three cards, then return a creature or Spacecraft card from your graveyard to your hand.\nStation (Tap another creature you control: Put charge counters equal to its power on this Spacecraft. Station only as a sorcery. It's an artifact creature at 8+.)\n8+ | Flying, lifelink",
		Types:  model.NewTypeSet(model.CardTypeArtifact), Subtypes: model.ListOf("Spacecraft"),
		Activated: []model.ActivatedAbility{model.Station()},
		Triggered: []model.TriggeredAbility{model.Whenever(model.Enters(model.This()), model.Do(func(ctx model.Ctx) {
			ctx.Mill(3, ctx.You())
			if card, ok := ctx.Choose(ctx.You(), model.Purpose{Action: model.ActionReturnToHand}, ctx.Graveyard(ctx.You(), creatureOrSpacecraft())); ok {
				ctx.ReturnToHand(card)
			}
		})).Paragraph(1)},
		Statics: model.Statics{Layered: model.Stations(
			model.StationSymbol{N: 8, Keywords: model.NewKeywordSet(model.KeywordFlying, model.KeywordLifelink), PT: &model.PT{Power: 3, Toughness: 2}},
		)},
	})
}
