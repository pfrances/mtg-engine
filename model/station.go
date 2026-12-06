package model

// Station returns the station ability (702.184a), which a station card has at all times, whatever charge counters it has (722.4):
// "Tap another untapped creature you control: Put a number of charge counters on this permanent equal to the tapped creature's power. Activate only as a sorcery."
// The creature's power is read as the ability resolves, as it is then or as it last was (608.2h): [View.Paid] is the creature tapped.
func Station() ActivatedAbility {
	return ActivatedAbility{
		Cost:         Cost{TapUntapped: &ObjectFilter{Types: NewTypeSet(CardTypeCreature), Another: true, Controller: ControllerYou}},
		SorcerySpeed: true,
		Effect: Do(func(ctx Ctx) {
			if paid := ctx.Paid(); len(paid) == 1 {
				ctx.PutCounters(CounterKindCharge, ctx.Object(paid[0]).Power, ctx.Source())
			}
		}),
	}
}
