package cards

import "mtg-engine/model"

// bounceLand is a land that enters tapped, has its controller return a land they control to its owner's hand when it enters, and taps for one mana of each of two colors.
func bounceLand(name string, first, second model.Color) *model.OracleCard {
	mana := one(first)
	mana.Add(one(second))
	return model.Permanent(face(name, model.CopiableValues{
		Abilities: []model.Ability{
			model.EntersTapped(),
			model.Whenever(model.Enters(model.This()), model.Do(func(ctx model.Ctx) {
				lands := ctx.Permanents(youControl(land()))
				ctx.ReturnToHand(ctx.ChooseSome(ctx.You(), model.Purpose{Action: model.ActionReturnToHand}, 1, 1, lands)...)
			})).Paragraph(2),
			model.ManaAbility{Cost: model.Cost{Tap: true}, Kind: model.ManaAbilityKindFixed, Mana: mana},
		},
	}))
}

func golgariRotFarm() *model.OracleCard { return bounceLand("Golgari Rot Farm", black, green) }

func gruulTurf() *model.OracleCard { return bounceLand("Gruul Turf", red, green) }

func rakdosCarnarium() *model.OracleCard { return bounceLand("Rakdos Carnarium", black, red) }
