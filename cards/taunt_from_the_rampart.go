package cards

import "mtg-engine/model"

func tauntFromTheRampart() *model.OracleCard {
	return model.Sorcery(face("Taunt from the Rampart", model.CopiableValues{
		Abilities: []model.Ability{
			model.SpellAbility{Effect: model.Do(func(ctx model.Ctx) {
				theirs := ctx.Permanents(anOpponentControls(creature()))
				ctx.Goad(theirs...)
				ctx.Create(model.UntilYourNextTurn, model.Continuous{Rules: []model.ScopedRulesMod{{Scope: model.TheseObjects(theirs), Mod: model.CantBlock{}}}})
			})},
		},
	}))
}
