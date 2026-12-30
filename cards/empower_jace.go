package cards

import "mtg-engine/model"

// subtypeJace is the planeswalker type empowering Jace is about (205.3j).
const subtypeJace = "Jace"

// empowerJace is "empower Jace N" (701.71a): if you don't control a Jace planeswalker token, create a blue one with 0 loyalty, then choose a Jace planeswalker token you
// control and put N loyalty counters on it. The counters are put before state-based actions would put a token with none into its owner's graveyard (704.5i).
func empowerJace(ctx model.Ctx, n int) {
	jace := token(youControl(model.ObjectFilter{Types: model.NewTypeSet(model.CardTypePlaneswalker), Subtypes: model.ListOf(subtypeJace)}))
	if len(ctx.Permanents(jace)) == 0 {
		ctx.CreateTokens(jaceToken(), 1)
	}
	purpose := model.Purpose{Action: model.ActionPutCounters, Counter: model.CounterKindLoyalty}
	if empowered, ok := ctx.Choose(ctx.You(), purpose, ctx.Permanents(jace)); ok {
		ctx.PutCounters(model.CounterKindLoyalty, n, empowered)
	}
}

// jaceToken is the "blue Jace planeswalker token with 0 loyalty, '[−1]: Surveil 1,' and '[−3]: Draw a card.'".
func jaceToken() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name: "Jace Token", Types: model.NewTypeSet(model.CardTypePlaneswalker), Subtypes: model.ListOf(subtypeJace), ColorIndicator: model.NewColors(model.ColorBlue),
		Abilities: []model.Ability{
			model.LoyaltyAbility(-1, model.Do(func(ctx model.Ctx) { ctx.Surveil(ctx.You(), 1) })),
			model.LoyaltyAbility(-3, model.Do(drawACard)),
		},
	})
}
