package cards

import "mtg-engine/model"

// Flying. Toxic 1.
func voidwingHybrid() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name: "Voidwing Hybrid", ManaCost: model.ManaCost{Symbols: model.Mana{model.ColorBlue: 1, model.ColorBlack: 1}},
		Types: model.NewTypeSet(model.CardTypeCreature), Subtypes: model.ListOf(phyrexian, "Bat"),
		Keywords: model.NewKeywordSet(model.KeywordFlying), Toxic: 1, Power: 2, Toughness: 1,
		Triggered: []model.TriggeredAbility{model.NewTriggeredAbility(voidwingReturns{})},
	})
}

// When you proliferate, return Voidwing Hybrid from your graveyard to your hand.
type voidwingReturns struct{ model.YouProliferate }

// FunctionsIn is the zone the effect moves the card from (113.6m).
func (voidwingReturns) FunctionsIn() []model.Zone { return []model.Zone{model.ZoneGraveyard} }

func (voidwingReturns) Resolve(ctx model.Ctx, _ model.Proliferated) { ctx.ReturnToHand(ctx.Source()) }
