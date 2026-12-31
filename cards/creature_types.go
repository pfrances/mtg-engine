package cards

import "mtg-engine/model"

// creaturesNotOfAChosenType has the controller choose a creature type, and returns "all creatures that aren't of the chosen type".
func creaturesNotOfAChosenType(ctx model.Ctx) []model.ObjectID {
	types := model.CreatureTypes()
	chosen := types[ctx.ChooseOption(ctx.You(), model.Purpose{Action: model.ActionChooseCreatureType}, types...)]
	return ctx.Permanents(where(creature(), func(_ model.View, o model.Object) bool { return !o.Subtypes.Has(chosen) }))
}
