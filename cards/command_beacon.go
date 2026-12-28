package cards

import "mtg-engine/model"

func commandBeacon() *model.OracleCard {
	return model.Permanent(face("Command Beacon", model.CopiableValues{
		Abilities: []model.Ability{
			model.AddsMana(one(model.ColorColorless)),
			model.ActivatedAbility{Cost: model.Cost{Tap: true, SacrificeSelf: true}, Effect: model.Do(commanderFromTheCommandZoneToHand)},
		},
	}))
}

// commanderFromTheCommandZoneToHand is "put your commander into your hand from the command zone", one of them, which you choose, if you have two there (702.124e).
func commanderFromTheCommandZoneToHand(ctx model.Ctx) {
	var there []model.ObjectID
	for _, id := range ctx.Commanders(ctx.You()) {
		if ctx.Object(id).Zone == model.ZoneCommand {
			there = append(there, id)
		}
	}
	ctx.PutIntoHand(ctx.ChooseSome(ctx.You(), model.Purpose{Action: model.ActionPutIntoHand}, 1, 1, there)...)
}
