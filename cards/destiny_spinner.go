package cards

import "mtg-engine/model"

// X is the number of enchantments its controller controls as the ability resolves, and the land keeps that power and toughness for the turn (ruling of 2020-01-24).
func destinySpinner() *model.OracleCard {
	enchantment := model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeEnchantment)}
	return model.Permanent(face("Destiny Spinner", model.CopiableValues{
		Abilities: []model.Ability{
			model.Static{Effect: model.Continuous{Rules: []model.ScopedRulesMod{{
				Scope: model.Matching{Zones: model.NewZoneSet(model.ZoneStack), Filter: youControl(model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeCreature, model.CardTypeEnchantment)})},
				Mod:   model.CantBeCountered{},
			}}}},
			model.ActivatedAbility{
				Cost: model.Cost{Mana: cost(3, green)},
				Effect: model.On(model.TargetPermanent(youControl(land())), func(ctx model.Ctx, targets []model.ObjectID) {
					x := len(ctx.Permanents(youControl(enchantment)))
					ctx.Create(model.UntilEndOfTurn, model.Continuous{Objects: model.TheseObjects(targets), Mods: []model.Mod{
						model.AddTypes{Types: model.NewTypeSet(model.CardTypeCreature)},
						model.AddSubtypes{Subtypes: model.ListOf("Elemental")},
						model.SetPT{PT: model.Fixed(model.PT{Power: x, Toughness: x})},
						model.AddKeywords{Keywords: model.NewKeywordSet(model.KeywordTrample, model.KeywordHaste)},
					}})
				}),
			},
		},
	}))
}
