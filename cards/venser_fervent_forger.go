package cards

import (
	"slices"

	"mtg-engine/model"
)

func venserFerventForger() *model.OracleCard {
	return creatureCard(face("Venser, Fervent Forger", model.CopiableValues{
		Keywords: keywords(model.KeywordFlash),
		Abilities: []model.Ability{
			model.Whenever(model.Enters(model.This()), model.ChooseOne(
				model.NewMode("Copy target instant or sorcery spell an opponent controls twice. You may choose new targets for the copies.",
					model.On(model.TargetSpell(anOpponentControls(model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeInstant, model.CardTypeSorcery)})),
						func(ctx model.Ctx, spells []model.ObjectID) {
							for _, spell := range spells {
								ctx.CopySpellWithNewTargets(spell)
								ctx.CopySpellWithNewTargets(spell)
							}
						})),
				model.NewMode("Create two tokens that are copies of target permanent an opponent controls. They gain haste. At the beginning of the next end step, sacrifice them.",
					model.On(model.TargetPermanent(anOpponentControls(model.ObjectFilter{})), func(ctx model.Ctx, targets []model.ObjectID) {
						for _, target := range targets {
							copyTwiceForATurn(ctx, target)
						}
					})),
			)).Paragraph(2),
		},
	}))
}

// copyTwiceForATurn creates two hasty token copies of the permanent, sacrificed at the beginning of the next end step (603.7).
func copyTwiceForATurn(ctx model.Ctx, of model.ObjectID) {
	tokens := ctx.CreateTokenCopies(of, nil, ctx.You(), ctx.You())
	ctx.Create(model.UntilEndOfGame, model.Continuous{Objects: model.TheseObjects(tokens), Mods: []model.Mod{model.AddKeywords{Keywords: keywords(model.KeywordHaste)}}})
	those := where(model.ObjectFilter{}, func(_ model.View, o model.Object) bool { return slices.Contains(tokens, o.ID) })
	ctx.CreateDelayedTrigger(model.Whenever(model.BeginningOf(model.APlayer(), model.StepEnd), model.Do(func(ctx model.Ctx) {
		ctx.SacrificeChosen(len(tokens), those, ctx.You())
	})))
}
