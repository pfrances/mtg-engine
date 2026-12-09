package cards

import "mtg-engine/model"

const friendsForever = "Friends forever" // the [text] of the "partner—[text]" abilities (702.124i) of the pair of Friends forever cards

// First strike, menace, trample
// Partner (You can have two commanders if both have partner.)
func rograkhSonOfRohgahh() *model.OracleCard {
	return creatureCard(face("Rograkh, Son of Rohgahh", model.CopiableValues{
		Keywords: keywords(model.KeywordFirstStrike, model.KeywordMenace, model.KeywordTrample),
		Partners: []model.PartnerAbility{model.Partner()},
	}))
}

// Flying
// Whenever an opponent casts a spell, put a +1/+1 counter on Ishai.
// Partner (You can have two commanders if both have partner.)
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

// Partner with Sylvia Brightspear (When this creature enters, target player may put Sylvia into their hand from their library, then shuffle.)
// Flying, haste
// Knights your team controls have flying and haste.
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

// Partner with Khorvath Brightflame (When this creature enters, target player may put Khorvath into their hand from their library, then shuffle.)
// Double strike
// Dragons your team controls have double strike.
func sylviaBrightspear() *model.OracleCard {
	return creatureCard(face("Sylvia Brightspear", model.CopiableValues{
		Keywords: keywords(model.KeywordDoubleStrike),
		Partners: []model.PartnerAbility{model.PartnerWith("Khorvath Brightflame")},
		Abilities: []model.Ability{
			partnerWithSearch("Khorvath Brightflame").Paragraph(1),
			model.Static{Effect: teamControls("Dragon", keywords(model.KeywordDoubleStrike))},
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
	if found, ok := ctx.Search(p, model.ObjectFilter{Where: func(_ model.View, o model.Object) bool { return o.Name == name }}); ok {
		ctx.PutIntoHand(found)
	}
	ctx.Shuffle(p) // 701.24a: even a search that finds nothing
}

// Haste
// Whenever you cast your second spell each turn, untap target creature, then investigate. (Create a colorless Clue artifact token with "{2}, Sacrifice this artifact: Draw a card.")
// Partner—Friends forever (You can have two commanders if both have this ability.)
//
// TODO(#91): the triggered ability, which needs a count of the spells cast this turn and the Clue token (701.16), neither of which the engine has.
func elmarUlvenwaldInformant() *model.OracleCard {
	return creatureCard(face("Elmar, Ulvenwald Informant", model.CopiableValues{
		Keywords: keywords(model.KeywordHaste),
		Partners: []model.PartnerAbility{model.PartnerDash(friendsForever)},
	}))
}

// Menace
// Whenever Sophina, Spearsage Deserter attacks, investigate once for each nontoken attacking creature. (To investigate, create a Clue token. It's an artifact with "{2}, Sacrifice this artifact: Draw a card.")
// Partner—Friends forever (You can have two commanders if both have this ability.)
//
// TODO(#91): the triggered ability, which needs the Clue token (701.16), which the engine doesn't have.
func sophinaSpearsageDeserter() *model.OracleCard {
	return creatureCard(face("Sophina, Spearsage Deserter", model.CopiableValues{
		Keywords: keywords(model.KeywordMenace),
		Partners: []model.PartnerAbility{model.PartnerDash(friendsForever)},
	}))
}
