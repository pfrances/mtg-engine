package cards

import "mtg-engine/model"

// restlessLand is a land that enters tapped, taps for either of two colors, becomes until end of turn a creature of both colors that is still a land,
// with the creature type, the power and toughness and what ability gives it, and does what attacks says as it attacks.
func restlessLand(name string, first, second model.Color, cost model.ManaCost, creatureType string, pt model.PT, ability model.Mod, attacks model.Effect) *model.OracleCard {
	animate := model.Do(func(ctx model.Ctx) {
		ctx.Create(model.UntilEndOfTurn, model.Continuous{Objects: model.TheseObjects{ctx.Source()}, Mods: []model.Mod{
			model.AddTypes{Types: model.NewTypeSet(model.CardTypeCreature)},
			model.AddSubtypes{Subtypes: model.ListOf(creatureType)},
			model.SetColors{Colors: model.NewColors(first, second)},
			ability,
			model.SetPT{PT: model.Fixed(pt)},
		}})
	})
	return model.Permanent(face(name, model.CopiableValues{
		Abilities: []model.Ability{
			model.EntersTapped(),
			model.AddsMana(one(first)),
			model.AddsMana(one(second)),
			model.ActivatedAbility{Cost: model.Cost{Mana: cost}, Effect: animate},
			model.Whenever(model.Attacks(model.This()), attacks).Paragraph(4),
		},
	}))
}
