package model

// Suspend returns the abilities of "Suspend N—[cost]" (702.62a), for a card whose Oracle text prints it as the paragraph ([TriggeredAbility.Paragraph]):
//   - in a hand, the static ability that has its owner pay the cost and exile it with N time counters, as a special action (116.2f);
//   - in exile, "At the beginning of your upkeep, if this card is suspended, remove a time counter from it";
//   - in exile, "When the last time counter is removed from this card, if it's exiled, you may play it without paying its mana cost if able".
//
// A card is suspended while it is in exile, has suspend and has a time counter on it (702.62b). A creature spell cast this way would have haste, which isn't
// built, so no creature face has suspend ([OracleCard.Check]).
func Suspend(n int, cost ManaCost, paragraph int) []Ability {
	suspended := func(v View, _ StepBegan) bool { return v.Object(v.Source()).Counters.Of(CounterKindTime) > 0 }
	lastRemoved := Each(func(v View, e CountersRemoved) bool {
		return e.Object == v.Source() && e.Kind == CounterKindTime && e.Has == 0
	})
	return []Ability{
		ParameterizedKeyword{Keyword: KeywordSuspend, N: n, Cost: cost},
		keywordTrigger(KeywordSuspend, Whenever(BeginningOf(You(), StepUpkeep).If(suspended), Do(func(ctx Ctx) {
			ctx.RemoveCounters(CounterKindTime, 1, ctx.Source())
		}))).FunctioningIn(ZoneExile).Paragraph(paragraph),
		keywordTrigger(KeywordSuspend, Whenever(lastRemoved, Do(func(ctx Ctx) {
			ctx.MayCastWithoutPaying(ctx.Source(), AtLeast(0))
		}))).FunctioningIn(ZoneExile).Paragraph(paragraph),
	}
}
