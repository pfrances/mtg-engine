package cards

import (
	"slices"

	"mtg-engine/model"
)

// Trample, toxic 1.
func contaminantGrafter() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name: "Contaminant Grafter", ManaCost: model.ManaCost{Symbols: model.Mana{model.ColorGreen: 1}, Generic: 4},
		Types: model.NewTypeSet(model.CardTypeCreature), Subtypes: model.ListOf(phyrexian, druid),
		Keywords: model.NewKeywordSet(model.KeywordTrample), Toxic: 1, Power: 5, Toughness: 5,
		Triggered: []model.TriggeredAbility{model.NewTriggeredAbility(grafterProliferates{}), model.NewTriggeredAbility(grafterCorrupted{})},
	})
}

// Whenever one or more creatures you control deal combat damage to one or more players, proliferate.
type grafterProliferates struct {
	model.Whenever[struct{}]
	proliferates[struct{}]
}

func (grafterProliferates) Condition() model.TriggerCondition[struct{}] {
	creatures := filter[creatureYouControl]()
	return model.OncePer(func(v model.View, e model.DamageDealt) (struct{}, bool) {
		_, toPlayer := e.To.Player()
		return struct{}{}, e.Combat && toPlayer && creatures.Matches(v, v.Object(e.Source))
	}).Described("whenever one or more creatures you control deal combat damage to one or more players")
}

// Corrupted — At the beginning of your end step, if an opponent has three or more poison counters, draw a card, then you may put a land card from your hand onto the battlefield.
type grafterCorrupted struct {
	model.BeginningOfYour[model.EndStep]
}

func (grafterCorrupted) If(v model.View, _ model.StepBegan) bool {
	return slices.ContainsFunc(v.Opponents(), func(p model.PlayerID) bool { return v.PoisonCounters(p) >= 3 })
}

func (grafterCorrupted) Resolve(ctx model.Ctx, _ model.StepBegan) {
	ctx.Draw(1, ctx.You())
	if card, ok := ctx.MayChoose(ctx.You(), ctx.Hand(ctx.You(), filter[land]())); ok {
		ctx.PutOntoBattlefield(card)
	}
}
