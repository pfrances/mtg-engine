package cards

import "mtg-engine/model"

// cantBlock is "This creature can't block." (509.1b).
func cantBlock() model.Static {
	return model.Static{Effect: model.Continuous{Rules: []model.ScopedRulesMod{{Scope: model.Matching{Filter: this()}, Mod: model.CantBlock{}}}}}
}
