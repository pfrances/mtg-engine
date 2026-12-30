package cards

import "mtg-engine/model"

// subtypeArmy is the creature type amassing is about (205.3m).
const subtypeArmy = "Army"

// amass is "amass [subtype] N" (701.47a): if you don't control an Army creature, create a 0/0 black [subtype] Army creature token. Choose an Army creature you control,
// put N +1/+1 counters on it, and if it isn't a [subtype], it becomes one in addition to its other types.
func amass(ctx model.Ctx, subtype string, n int) {
	army := youControl(creature())
	army.Subtypes = model.ListOf(subtypeArmy)
	if len(ctx.Permanents(army)) == 0 {
		ctx.CreateTokens(armyToken(subtype), 1)
	}
	purpose := model.Purpose{Action: model.ActionPutCounters, Counter: model.CounterKindPlusOnePlusOne}
	amassed, ok := ctx.Choose(ctx.You(), purpose, ctx.Permanents(army))
	if !ok {
		return
	}
	ctx.PutCounters(model.CounterKindPlusOnePlusOne, n, amassed)
	if !ctx.Object(amassed).Subtypes.Has(subtype) {
		ctx.Create(model.UntilEndOfGame, model.Continuous{
			Objects: model.TheseObjects{amassed},
			Mods:    []model.Mod{model.AddSubtypes{Subtypes: model.ListOf(subtype)}},
		})
	}
}

// armyToken is the "0/0 black [subtype] Army creature token" amass creates, named after its subtypes (111.4).
func armyToken(subtype string) *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name: subtype + " " + subtypeArmy + " Token", Types: model.NewTypeSet(model.CardTypeCreature), Subtypes: model.ListOf(subtype, subtypeArmy),
		ColorIndicator: model.NewColors(model.ColorBlack),
	})
}
