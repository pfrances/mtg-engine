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
func zombieToken() model.Token {
	return model.CreatureToken(2, 2, model.NewColors(model.ColorBlack), subtypeZombie)
}

// createAZombie is "create a 2/2 black Zombie creature token".
func createAZombie(ctx model.Ctx) { ctx.CreateTokens(zombieToken(), 1) }

// createTwoZombies is "create two 2/2 black Zombie creature tokens".
func createTwoZombies(ctx model.Ctx) { ctx.CreateTokens(zombieToken(), 2) }
