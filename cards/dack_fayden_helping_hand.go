package cards

import (
	"slices"

	"mtg-engine/model"
)

func dackFaydenHelpingHand() *model.OracleCard {
	return creatureCard(face("Dack Fayden, Helping Hand", model.CopiableValues{
		Abilities: []model.Ability{model.Whenever(model.Enters(model.This()), model.Do(giveEachOpponentAGoadedCreature)).Paragraph(1)},
	}))
}

// giveEachOpponentAGoadedCreature puts a creature card of your library onto the battlefield for each of your opponents, goads them for the rest of the game,
// then has a different opponent gain control of each.
func giveEachOpponentAGoadedCreature(ctx model.Ctx) {
	opponents := ctx.Opponents()
	creatures := model.Became(putThatManyCreatureCardsOntoTheBattlefield(ctx, len(opponents)))
	ctx.Create(model.UntilEndOfGame, model.Continuous{Rules: []model.ScopedRulesMod{{Scope: model.TheseObjects(creatures), Mod: model.Goaded{}}}})
	for _, creature := range creatures {
		opponent, ok := ctx.ChoosePlayer(ctx.You(), model.Purpose{}, opponents)
		if !ok {
			return
		}
		opponents = slices.DeleteFunc(opponents, func(p model.PlayerID) bool { return p == opponent })
		ctx.Create(model.UntilEndOfGame, model.Continuous{Objects: model.TheseObjects{creature}, Mods: []model.Mod{model.PlayerGainsControl{Player: opponent}}})
	}
}
