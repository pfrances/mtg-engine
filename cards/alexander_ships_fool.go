package cards

import "mtg-engine/model"

func alexanderShipsFool() *model.OracleCard {
	return creatureCard(face("Alexander, Ship's Fool", model.CopiableValues{
		Keywords:  keywords(model.KeywordVigilance, model.KeywordHaste),
		Abilities: []model.Ability{model.ActivatedAbility{Cost: model.Cost{Tap: true}, Effect: model.Do(foolsGame)}},
	}))
}

// foolsGame has each player reveal the top card of their library, then draw a card, and Alexander deal damage to a random opponent equal to the greatest mana value
// among the revealed cards. Nothing is revealed, as the engine has no hidden information to show.
func foolsGame(ctx model.Ctx) {
	players := ctx.Players()
	greatest := 0
	for _, p := range players {
		for _, id := range ctx.LookAtTop(p, 1) {
			greatest = max(greatest, ctx.Object(id).ManaValue())
		}
	}
	ctx.Draw(1, players...)
	if opponent, ok := ctx.RandomOpponent(); ok {
		ctx.Damage(ctx.Source(), greatest, model.RecipientPlayer(opponent))
	}
}
