package cards

import (
	"slices"

	"mtg-engine/model"
)

// Trample, toxic 1.
// Whenever one or more creatures you control deal combat damage to one or more players, proliferate.
// Corrupted — At the beginning of your end step, if an opponent has three or more poison counters, draw a card, then you may put a land card from your hand onto the battlefield.
func contaminantGrafter() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name: "Contaminant Grafter", ManaCost: model.ManaCost{Symbols: model.Mana{model.ColorGreen: 1}, Generic: 4},
		Types: model.NewTypeSet(model.CardTypeCreature), Subtypes: model.ListOf(phyrexian, druid),
		Keywords: model.NewKeywordSet(model.KeywordTrample), Toxic: 1, Power: 5, Toughness: 5,
		Triggered: []model.TriggeredAbility{
			model.Whenever(oncePer(func(v model.View, e model.DamageDealt) (struct{}, bool) {
				source := v.Object(e.Source)
				return struct{}{}, e.Combat && isPlayer(e.To) && source.Is(model.CardTypeCreature) && source.Controller == v.You()
			}), func(ctx model.Ctx, _ struct{}) { ctx.Proliferate() }),
			model.Whenever(yourStep(model.StepEnd), func(ctx model.Ctx, _ model.StepBegan) {
				ctx.Draw(1, ctx.You())
				lands := slices.DeleteFunc(ctx.Hand(ctx.You()), func(id model.ObjectID) bool { return !ctx.Object(id).Types.Has(model.CardTypeLand) })
				if land, ok := ctx.MayChoose(ctx.You(), lands); ok {
					ctx.PutOntoBattlefield(land)
				}
			}).If(func(v model.View, _ model.StepBegan) bool {
				return slices.ContainsFunc(v.Opponents(), func(p model.PlayerID) bool { return v.PoisonCounters(p) >= 3 })
			}),
		},
	})
}
