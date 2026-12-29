package cards

import "mtg-engine/model"

func theSpearOfBashenga() *model.OracleCard {
	equipped := model.ObjectFilter{AttachedToSource: true}
	return model.Permanent(face("The Spear of Bashenga", model.CopiableValues{
		Abilities: []model.Ability{
			model.Whenever(model.Enters(model.This()).If(func(v model.View, _ model.List[model.EnteredZone]) bool { return thereIsNoMonarch(v) }),
				model.Do(becomeMonarch)).Paragraph(1),
			model.Static{Effect: model.Continuous{
				Objects: model.Matching{Filter: equipped},
				Mods:    []model.Mod{model.ModifyPT{PT: model.Fixed(model.PT{Power: 2, Toughness: 2})}, model.AddKeywords{Keywords: keywords(model.KeywordVigilance)}},
			}},
			model.WheneverThat(model.Attacks(model.A(equipped), model.TheMonarch()), func(attacks model.List[model.AttackerDeclared]) model.Effect {
				a, _ := attacks.First()
				tapped := where(nonland(), func(_ model.View, o model.Object) bool { return o.Tapped })
				return model.On(model.TargetPermanent(controlledBy(a.Defending, tapped)), func(ctx model.Ctx, targets []model.ObjectID) { ctx.Destroy(targets...) })
			}).Paragraph(3),
			model.Equip(model.Cost{Mana: cost(2)}),
		},
	}))
}
