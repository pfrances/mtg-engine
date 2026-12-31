package model

// Unearth returns "Unearth [cost]" (702.84a): "[Cost]: Return this card from your graveyard to the battlefield. It gains haste. Exile it at the beginning of the next end
// step. If it would leave the battlefield, exile it instead of putting it anywhere else. Activate only as a sorcery.", which functions only in a graveyard.
func Unearth(cost Cost) ActivatedAbility {
	return ActivatedAbility{Cost: cost, SorcerySpeed: true, FromGraveyard: true, Keyword: KeywordUnearth, Effect: Do(unearth)}
}

// unearth returns the card from the graveyard, and has the permanent it becomes gain haste, be exiled at the next end step and be exiled if it would leave the battlefield.
func unearth(ctx Ctx) {
	for _, put := range ctx.PutOntoBattlefield(Entering{}, ctx.Source()) {
		if put.To != ZoneBattlefield {
			continue // a replacement put it elsewhere (614.1a)
		}
		permanent := TheseObjects{put.Became}
		ctx.Create(UntilEndOfGame, Continuous{
			Objects:      permanent,
			Mods:         []Mod{AddKeywords{Keywords: NewKeywordSet(KeywordHaste)}}, // 611.2e: it gains haste once on the battlefield
			Replacements: []ScopedReplacement{{Affected: permanent, Effect: exileInsteadOfLeaving()}},
		})
		ctx.CreateDelayedTrigger(Whenever(BeginningOf(APlayer(), StepEnd), Do(func(ctx Ctx) { ctx.Exile(put.Became) }))) // 603.7c
	}
}

// exileInsteadOfLeaving returns "If it would leave the battlefield, exile it instead of putting it anywhere else" (614.1a), of the objects its effect names.
func exileInsteadOfLeaving() Replacement[ProposedZoneChange] {
	return Replacement[ProposedZoneChange]{
		Text:    "If it would leave the battlefield, exile it instead of putting it anywhere else.",
		Applies: func(_ View, m ProposedZoneChange) bool { return m.To != ZoneExile }, // a permanent's every zone change leaves the battlefield
		Modify: func(_ Replacing, m ProposedZoneChange) ProposedZoneChange {
			m.To = ZoneExile
			return m
		},
	}
}
