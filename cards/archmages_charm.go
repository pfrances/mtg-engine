package cards

import "mtg-engine/model"

// Choose one —
// • Counter target spell.
// • Target player draws two cards.
// • Gain control of target nonland permanent with mana value 1 or less.
func archmagesCharm() *model.OracleCard {
	return model.Instant(model.CopiableValues{
		Name: "Archmage's Charm", ManaCost: model.ManaCost{Symbols: model.Mana{model.ColorBlue: 3}},
		Abilities: []model.Ability{
			model.SpellAbility{Effect: model.ChooseOne(
				model.NewMode("Counter target spell.",
					model.On(model.TargetSpell(model.ObjectFilter{}), func(ctx model.Ctx, targets []model.ObjectID) { ctx.Counter(targets...) })),
				model.NewMode("Target player draws two cards.",
					model.On(model.TargetAPlayer(nil), func(ctx model.Ctx, players []model.PlayerID) { ctx.Draw(2, players...) })),
				model.NewMode("Gain control of target nonland permanent with mana value 1 or less.",
					model.On(model.TargetPermanent(where(nonland(), func(_ model.View, o model.Object) bool { return o.ManaValue() <= 1 })),
						func(ctx model.Ctx, targets []model.ObjectID) {
							ctx.Create(model.UntilEndOfGame, model.Continuous{Objects: model.TheseObjects(targets), Mods: []model.Mod{model.GainControl{}}})
						})),
			)},
		},
	})
}
