package cards

import "mtg-engine/model"

// Flying. Toxic 1. When you proliferate, return Voidwing Hybrid from your graveyard to your hand.
func voidwingHybrid() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name: "Voidwing Hybrid", ManaCost: model.ManaCost{Symbols: model.Mana{model.ColorBlue: 1, model.ColorBlack: 1}},
		Types: model.NewTypeSet(model.CardTypeCreature), Subtypes: []string{phyrexian, "Bat"},
		Keywords: model.NewKeywordSet(model.KeywordFlying), Toxic: 1, Power: 2, Toughness: 1,
		Triggered: []model.TriggeredAbility{returnOnProliferate{}},
	})
}

type returnOnProliferate struct{ model.TriggeredDefaults }

// FunctionsIn returns the graveyard, the zone the effect moves the card from (113.6m).
func (returnOnProliferate) FunctionsIn() model.Zone { return model.ZoneGraveyard }

func (returnOnProliferate) Triggers(v model.View, batch []model.Event) []int {
	return each(batch, func(e model.Proliferated) bool { return e.Player == v.You() })
}

func (returnOnProliferate) Resolve(ctx model.Ctx) { ctx.ReturnToHand(ctx.Source()) }
