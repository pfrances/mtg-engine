package cards

import "mtg-engine/model"

// destroyAll is "destroy all [what matches]".
func destroyAll(f model.ObjectFilter) model.Effect {
	return model.Do(func(ctx model.Ctx) { ctx.Destroy(ctx.Permanents(f)...) })
}
