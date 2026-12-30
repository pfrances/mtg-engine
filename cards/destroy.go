package cards

import (
	"slices"

	"mtg-engine/model"
)

// destroyAll is "destroy all [what matches]".
func destroyAll(f model.ObjectFilter) model.Effect {
	return model.Do(func(ctx model.Ctx) { ctx.Destroy(ctx.Permanents(f)...) })
}

// destroyAllOtherCreatures is "destroy all other creatures", the others than those the spell has just created.
func destroyAllOtherCreatures(ctx model.Ctx, created []model.ObjectID) {
	others := slices.DeleteFunc(ctx.Permanents(creature()), func(id model.ObjectID) bool { return slices.Contains(created, id) })
	ctx.Destroy(others...)
}
