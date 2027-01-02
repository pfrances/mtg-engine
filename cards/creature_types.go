package cards

import "mtg-engine/model"

// creaturesNotOfAChosenType has the controller choose a creature type, and returns "all creatures that aren't of the chosen type".
func creaturesNotOfAChosenType(ctx model.Ctx) []model.ObjectID {
	types := model.CreatureTypes()
	chosen := types[ctx.ChooseOption(ctx.You(), model.Purpose{Action: model.ActionChooseCreatureType}, types...)]
	others := creature()
	others.ExcludedSubtypes = model.ListOf(chosen)
	return ctx.Permanents(others)
}
