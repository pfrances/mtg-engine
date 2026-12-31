package cards

import "mtg-engine/model"

func voxChildOfTheCollective() *model.OracleCard {
	nextAreUndaunted := model.Do(func(ctx model.Ctx) {
		for _, f := range []model.ObjectFilter{artifactCreature(), {Subtypes: model.ListOf("Spacecraft")}} {
			ctx.Create(model.Next(model.UntilEndOfTurn), model.Continuous{Rules: []model.ScopedRulesMod{{Mod: undauntedWhenYouCast(f)}}})
		}
	})
	return model.Permanent(face("Võx, Child of the Collective", model.CopiableValues{
		Abilities: []model.Ability{
			model.Whenever(model.Enters(model.This()), nextAreUndaunted).Paragraph(1),
			model.Whenever(model.BeginningOf(model.You(), model.StepPrecombatMain), nextAreUndaunted).Paragraph(1), // 505.1a
		},
	}))
}

// undauntedWhenYouCast is "[such] spells you cast have undaunted" as what it does to their cost: {1} less for each opponent (702.125a).
func undauntedWhenYouCast(f model.ObjectFilter) model.SpellCostEffect {
	spells := func(v model.View, c model.AnnouncedCasting) bool {
		return youCast(v, c.Casting) && f.Matches(v, c.Spell)
	}
	return model.SpellCostEffect{Spells: spells, Generic: -1, ForEach: model.Opponents}
}
