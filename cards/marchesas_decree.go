package cards

import "mtg-engine/model"

func marchesasDecree() *model.OracleCard {
	planeswalker := model.ObjectFilter{Types: model.NewTypeSet(model.CardTypePlaneswalker)}
	loseALife := model.DoThat(func(ctx model.Ctx, attacks model.List[model.AttackerDeclared]) {
		a, _ := attacks.First()
		ctx.LoseLife(1, ctx.Object(a.Attacker).Controller)
	})
	// "Attacks you or a planeswalker you control" is one ability, written as two triggers: a creature attacks only one of them.
	return model.Permanent(face("Marchesa's Decree", model.CopiableValues{
		Abilities: []model.Ability{
			model.Whenever(model.Enters(model.This()), model.Do(becomeMonarch)).Paragraph(1),
			model.WheneverThat(model.Attacks(model.A(creature()), model.You()), loseALife).Paragraph(2),
			model.WheneverThat(model.Attacks(model.A(creature()), model.A(youControl(planeswalker))), loseALife).Paragraph(2),
		},
	}))
}
