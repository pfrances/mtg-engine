package cards

import (
	"slices"

	"mtg-engine/model"
)

func guardianProject() *model.OracleCard {
	entered := model.Enters(model.A(nontoken(creatureYouControl()))).If(func(v model.View, entered model.List[model.EnteredZone]) bool {
		e, ok := entered.First()
		return ok && !namedLikeAnotherOrABuried(v, e.Object)
	})
	return model.Permanent(face("Guardian Project", model.CopiableValues{
		Abilities: []model.Ability{
			model.Whenever(entered, model.Do(func(ctx model.Ctx) { ctx.Draw(1, ctx.You()) })).Paragraph(1),
		},
	}))
}

// namedLikeAnotherOrABuried reports whether the creature has a name in common with another creature its controller has, or with a creature card in their graveyard.
// A creature with no name has none in common with any object (201.2a).
func namedLikeAnotherOrABuried(v model.View, id model.ObjectID) bool {
	name := v.Object(id).Name
	others := append(v.Permanents(creatureYouControl()), v.Graveyard(v.You(), creature())...)
	return name != "" && slices.ContainsFunc(others, func(other model.ObjectID) bool { return other != id && v.Object(other).Name == name })
}
