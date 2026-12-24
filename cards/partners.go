package cards

import "mtg-engine/model"

const friendsForever = "Friends forever" // the [text] of the "partner—[text]" abilities (702.124i) of the pair of Friends forever cards

func rograkhSonOfRohgahh() *model.OracleCard {
	return creatureCard(face("Rograkh, Son of Rohgahh", model.CopiableValues{
		Keywords: keywords(model.KeywordFirstStrike, model.KeywordMenace, model.KeywordTrample),
		Partners: []model.PartnerAbility{model.Partner()},
	}))
}

func ishaiOjutaiDragonspeaker() *model.OracleCard {
	return creatureCard(face("Ishai, Ojutai Dragonspeaker", model.CopiableValues{
		Keywords: keywords(model.KeywordFlying),
		Partners: []model.PartnerAbility{model.Partner()},
		Abilities: []model.Ability{
			model.Whenever(model.Cast(model.AnOpponent(), model.A(model.ObjectFilter{})), model.Do(func(ctx model.Ctx) {
				ctx.PutCounters(model.CounterKindPlusOnePlusOne, 1, ctx.Source())
			})).Paragraph(2),
		},
	}))
}

func khorvathBrightflame() *model.OracleCard {
	return creatureCard(face("Khorvath Brightflame", model.CopiableValues{
		Keywords: keywords(model.KeywordFlying, model.KeywordHaste),
		Partners: []model.PartnerAbility{model.PartnerWith("Sylvia Brightspear")},
		Abilities: []model.Ability{
			partnerWithSearch("Sylvia Brightspear").Paragraph(1),
			model.Static{Effect: teamControls("Knight", keywords(model.KeywordFlying, model.KeywordHaste))},
		},
	}))
}

// teamControls is "[subtype]s your team controls have [keywords]". The engine has no teams (Two-Headed Giant is out of scope), so a player's team is the player.
func teamControls(subtype string, granted model.KeywordSet) model.Continuous {
	return model.Continuous{
		Objects: model.Matching{Filter: model.ObjectFilter{Subtypes: model.ListOf(subtype), Controller: model.You()}},
		Mods:    []model.Mod{model.AddKeywords{Keywords: granted}},
	}
}

// partnerWithSearch is the triggered ability "partner with [name]" also represents (702.124j): "When this permanent enters, target player may search their library
// for a card named [name], reveal it, put it into their hand, then shuffle." Nothing is revealed, as the engine has no hidden information to show.
func partnerWithSearch(name string) model.TriggeredAbility {
	return model.Whenever(model.Enters(model.This()), model.On(model.TargetAPlayer(), func(ctx model.Ctx, players []model.PlayerID) {
		for _, p := range players {
			searchForNamedCard(ctx, p, name)
		}
	}))
}

// searchForNamedCard is "[player] may search their library for a card named [name], reveal it, put it into their hand, then shuffle" (701.23, 701.24a).
// Nothing is revealed, as the engine has no hidden information to show.
func searchForNamedCard(ctx model.Ctx, p model.PlayerID, name string) {
	if !ctx.May(p, model.Purpose{Action: model.ActionSearch}) {
		return
	}
	ctx.PutIntoHand(ctx.Search(p, 1, model.ObjectFilter{Where: func(_ model.View, o model.Object) bool { return o.Name == name }})...)
	ctx.Shuffle(p) // 701.24a: even a search that finds nothing
}

func elmarUlvenwaldInformant() *model.OracleCard {
	second := model.ObjectFilter{Where: func(v model.View, spell model.Object) bool { return v.SpellsCast(spell.Controller) == 2 }}
	return creatureCard(face("Elmar, Ulvenwald Informant", model.CopiableValues{
		Keywords: keywords(model.KeywordHaste),
		Partners: []model.PartnerAbility{model.PartnerDash(friendsForever)},
		Abilities: []model.Ability{
			model.Whenever(model.Cast(model.You(), model.A(second)), model.On(model.TargetPermanent(creature()), func(ctx model.Ctx, targets []model.ObjectID) {
				ctx.Untap(targets...)
				investigate(ctx)
			})).Paragraph(2),
		},
	}))
}

func sophinaSpearsageDeserter() *model.OracleCard {
	return creatureCard(face("Sophina, Spearsage Deserter", model.CopiableValues{
		Keywords: keywords(model.KeywordMenace),
		Partners: []model.PartnerAbility{model.PartnerDash(friendsForever)},
		Abilities: []model.Ability{
			model.Whenever(model.Attacks(model.This()), model.Do(func(ctx model.Ctx) {
				for range ctx.Permanents(model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeCreature), Nontoken: true, Attacking: true}) {
					investigate(ctx)
				}
			})).Paragraph(2),
		},
	}))
}
