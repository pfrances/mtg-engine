package cards

import "mtg-engine/model"

// First strike, haste
// Whenever Kellogg attacks, create a Treasure token.
// Sacrifice five Treasures: Gain control of target creature for as long as you control Kellogg. Activate only as a sorcery.
func kelloggDangerousMind() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name: "Kellogg, Dangerous Mind", ManaCost: cost(1, black, red),
		Oracle:     "First strike, haste\nWhenever Kellogg attacks, create a Treasure token.\nSacrifice five Treasures: Gain control of target creature for as long as you control Kellogg. Activate only as a sorcery.",
		Supertypes: model.NewSupertypeSet(model.SupertypeLegendary),
		Types:      model.NewTypeSet(model.CardTypeCreature), Subtypes: model.ListOf(human, "Mercenary"), Power: 3, Toughness: 2,
		Keywords: model.NewKeywordSet(model.KeywordFirstStrike, model.KeywordHaste),
		Triggered: []model.TriggeredAbility{
			model.Whenever(model.Attacks(model.This()), model.Do(func(ctx model.Ctx) { ctx.CreateTokens(model.TreasureToken(), 1) })).Paragraph(2),
		},
		Activated: []model.ActivatedAbility{{
			Cost:         model.Cost{SacrificeN: model.SacrificeCost{N: 5, Filter: &model.ObjectFilter{Subtypes: model.ListOf("Treasure")}}},
			SorcerySpeed: true,
			Effect: model.On(model.TargetPermanent(creature()), func(ctx model.Ctx, targets []model.ObjectID) {
				ctx.GainControl(model.UntilObjectsChange, targets...) // "for as long as you control Kellogg" is left out: the control lasts as long as the game
			}),
		}},
	})
}
