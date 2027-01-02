package model

// Suspend returns the abilities of "Suspend N—[cost]" (702.62a), for a card whose Oracle text prints it as the paragraph ([TriggeredAbility.Paragraph]):
//   - in a hand, the static ability that has its owner pay the cost and exile it with N time counters, as a special action (116.2f);
//   - in exile, "At the beginning of your upkeep, if this card is suspended, remove a time counter from it";
//   - in exile, "When the last time counter is removed from this card, if it's exiled, you may play it without paying its mana cost if able".
//
// A card is suspended while it is in exile, has suspend and has a time counter on it (702.62b). A creature spell cast this way has haste until its controller
// loses control of it or of the permanent it becomes (702.62a).
func Suspend(n int, cost ManaCost, paragraph int) []Ability {
	upkeep, lastRemoved := suspendedInExile()
	return []Ability{ParameterizedKeyword{Keyword: KeywordSuspend, N: n, Cost: cost}, upkeep.Paragraph(paragraph), lastRemoved.Paragraph(paragraph)}
}

// GainSuspend returns what has a card in exile gain suspend, as "it gains suspend" does (702.62a): the two abilities of suspend that function there.
func GainSuspend() []Mod {
	upkeep, lastRemoved := suspendedInExile()
	return []Mod{GrantAbility{Ability: upkeep}, GrantAbility{Ability: lastRemoved}}
}

// suspendedInExile returns the triggered abilities of suspend that function while the card is in exile (702.62a).
func suspendedInExile() (upkeep, lastCounterRemoved TriggeredAbility) {
	suspended := func(v View, _ StepBegan) bool { return v.Object(v.Source()).Counters.Of(CounterKindTime) > 0 }
	lastRemoved := Each(func(v View, e CountersRemoved) bool {
		return e.Object == v.Source() && e.Kind == CounterKindTime && e.Has == 0
	})
	upkeep = keywordTrigger(KeywordSuspend, Whenever(BeginningOf(You(), StepUpkeep).If(suspended), Do(func(ctx Ctx) {
		ctx.RemoveCounters(CounterKindTime, 1, ctx.Source())
	}))).FunctioningIn(ZoneExile)
	lastCounterRemoved = keywordTrigger(KeywordSuspend, Whenever(lastRemoved, Do(func(ctx Ctx) {
		if ctx.MayPlayWithoutPaying(ctx.Source()) {
			giveHasteToTheCreatureSpellCast(ctx)
		}
	}))).FunctioningIn(ZoneExile)
	return upkeep, lastCounterRemoved
}

// giveHasteToTheCreatureSpellCast gives the spell cast from the source, if it is a creature spell, haste for as long as you control it or the permanent it becomes,
// which the effect goes on applying to (702.62a, 400.7a). One that can't be seen, as a phased-out permanent, hasn't changed control (702.26d). A card played as a
// land is no spell.
func giveHasteToTheCreatureSpellCast(ctx Ctx) {
	spell, ok := ctx.Became(ctx.Source())
	if !ok || ctx.Object(spell).Zone != ZoneStack || !ctx.Object(spell).Types.Has(CardTypeCreature) {
		return
	}
	stillYours := func(v View) bool {
		cast, ok := v.Became(v.Source())
		if permanent, resolved := v.Became(cast); resolved {
			cast = permanent
		}
		o := v.Object(cast)
		return ok && (o.ID != cast || o.Controller == v.You())
	}
	ctx.Create(ForAsLongAs(stillYours), Continuous{Objects: TheseObjects{spell}, Mods: []Mod{AddKeywords{Keywords: NewKeywordSet(KeywordHaste)}}})
}
