package cards

import "mtg-engine/model"

// investigate is "investigate": create a Clue token (701.16a).
func investigate(ctx model.Ctx) { ctx.CreateTokens(model.ClueToken(), 1) }
