package cards

import "mtg-engine/model"

func thopterSpyNetwork() *model.OracleCard {
	withAnArtifact := youControlA(artifact())
	return model.Permanent(face("Thopter Spy Network", model.CopiableValues{
		Abilities: []model.Ability{
			model.Whenever(
				model.BeginningOf(model.You(), model.StepUpkeep).If(func(v model.View, _ model.StepBegan) bool { return withAnArtifact(v) }),
				model.Do(createAThopter),
			).Paragraph(1),
			model.Whenever(model.DealCombatDamage(model.OneOrMore(artifactCreature()).ControlledBy(model.You()), model.APlayer()), model.Do(drawACard)).Paragraph(2),
		},
	}))
}
