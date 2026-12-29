package cards

import "mtg-engine/model"

// What several cards say of Zombies.

const subtypeZombie = "Zombie" // a creature type (205.3m)

// zombie is "Zombie": a permanent or a card with the creature type.
func zombie() model.ObjectFilter {
	return model.ObjectFilter{Subtypes: model.ListOf(subtypeZombie)}
}

// zombieCreature is "Zombie creature".
func zombieCreature() model.ObjectFilter {
	f := creature()
	f.Subtypes = model.ListOf(subtypeZombie)
	return f
}

// zombieToken is a 2/2 black Zombie creature token.
func zombieToken() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name: "Zombie Token", Types: model.NewTypeSet(model.CardTypeCreature), Subtypes: model.ListOf(subtypeZombie),
		Power: 2, Toughness: 2, ColorIndicator: model.NewColors(model.ColorBlack),
	})
}

// createAZombie is "create a 2/2 black Zombie creature token".
func createAZombie(ctx model.Ctx) { ctx.CreateTokens(zombieToken(), 1) }

// createTwoZombies is "create two 2/2 black Zombie creature tokens".
func createTwoZombies(ctx model.Ctx) { ctx.CreateTokens(zombieToken(), 2) }

// getsPlusOnePlusOne is "[what matches] get +1/+1.".
func getsPlusOnePlusOne(f model.ObjectFilter) model.Static {
	return model.Static{Effect: model.Continuous{
		Objects: model.Matching{Filter: f},
		Mods:    []model.Mod{model.ModifyPT{PT: model.Fixed(model.PT{Power: 1, Toughness: 1})}},
	}}
}
