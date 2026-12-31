package cards

import (
	"slices"

	"mtg-engine/model"
)

const subtypeSphinx = "Sphinx"

func theUrSphinx() *model.OracleCard {
	sphinxes := model.OneOrMore(model.ObjectFilter{Subtypes: model.ListOf(subtypeSphinx)}).ControlledBy(model.You())
	return creatureCard(face("The Ur-Sphinx", model.CopiableValues{
		Keywords: keywords(model.KeywordFlying),
		Abilities: []model.Ability{
			eminenceSpellsCostLess(1, subtypeSphinx),
			model.WheneverThat(model.Attacks(sphinxes), model.DoThat(func(ctx model.Ctx, attacked model.List[model.AttackerDeclared]) {
				castOneMilledByEachPlayer(ctx, ctx.Mill(attacked.Len(), ctx.Players()...))
			})).Paragraph(3),
		},
	}))
}

// eminenceSpellsCostLess is "Eminence — As long as [this card] is in the command zone or on the battlefield, other [subtype] spells you cast cost {n} less to cast".
func eminenceSpellsCostLess(n int, subtype string) model.Static {
	spells := youCastSpellOf(subtype)
	return model.Static{
		Zones: model.NewZoneSet(model.ZoneCommand, model.ZoneBattlefield),
		Effect: model.Continuous{Rules: []model.ScopedRulesMod{{Mod: model.CostLess(n, func(v model.View, c model.AnnouncedCasting) bool {
			return c.Spell.ID != v.Source() && spells(v, c.Casting)
		})}}},
	}
}

// castOneMilledByEachPlayer is "for each player, you may cast a card that player milled this way without paying its mana cost", one at a time,
// among the cards of the players none of whose cards you have cast, so you say in what order.
func castOneMilledByEachPlayer(ctx model.Ctx, milled []model.LeftZone) {
	left := model.Became(milled)
	for {
		cast := ctx.LetCastOneWithoutPaying(ctx.You(), left, model.AnySpell, model.AtLeast(0))
		if cast == 0 {
			return
		}
		owner := ctx.Object(cast).Owner
		left = slices.DeleteFunc(left, func(id model.ObjectID) bool { return ctx.Object(id).Owner == owner })
	}
}
