package model

// Impending returns "Impending n—[cost]" (702.176a), the keyword at the paragraph of the Oracle text of its face: the alternative cost to list among the face's
// [CopiableValues].AlternativeCosts, and the three abilities to list among its [CopiableValues].Abilities. A permanent whose impending cost was paid enters with n time
// counters, isn't a creature while it has one, and loses one at the beginning of its controller's end step.
func Impending(n int, cost Cost, paragraph int) (AlternativeCost, []Ability) {
	paid := func(v View) bool { return v.Object(v.Source()).AlternativeCost == AlternativeCostKindImpending }
	counting := func(v View) bool { return paid(v) && v.Object(v.Source()).Counters.Of(CounterKindTime) > 0 }

	enters := itsOwn(0, Replacement[ProposedZoneChange]{
		Text:    "If you chose to pay this permanent's impending cost, it enters with time counters on it.",
		Applies: func(v View, m ProposedZoneChange) bool { return m.To == ZoneBattlefield && paid(v) },
		Modify: func(_ Replacing, m ProposedZoneChange) ProposedZoneChange {
			m.Counters = m.Counters.With(CounterKindTime, m.Counters.Of(CounterKindTime)+n)
			return m
		},
	})
	notACreature := Static{Effect: Continuous{
		Objects: Matching{Filter: ObjectFilter{This: true, Where: func(v View, _ Object) bool { return counting(v) }}},
		Mods:    []Mod{NotACreature{}},
	}}
	countsDown := Whenever(BeginningOf(You(), StepEnd).If(func(v View, _ StepBegan) bool { return counting(v) }), Do(func(ctx Ctx) {
		ctx.RemoveCounters(CounterKindTime, 1, ctx.Source())
	})).Paragraph(paragraph)

	return alternative(AlternativeCostKindImpending, cost), []Ability{enters, notACreature, countsDown}
}
