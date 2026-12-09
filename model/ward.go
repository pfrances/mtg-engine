package model

// Ward returns "Ward [cost]" for a mana cost (702.21a): "Whenever this permanent becomes the target of a spell or ability an opponent controls,
// counter that spell or ability unless that player pays [cost]." Each instance triggers on its own (113.2c).
func Ward(cost ManaCost) TriggeredAbility {
	return ward(CounterThatUnlessItsControllerPays(cost))
}

// WardPayLife returns "Ward—Pay life equal to [n]" (702.21a), n read for the ability's source as the ability resolves (608.2h, 113.7a), and 0 if it is negative (107.1b, 119.4b).
func WardPayLife[N Number](life N) TriggeredAbility {
	n := countOf(life)
	return ward(counterUnless(func(ctx Ctx, that PlayerID) bool { return ctx.MayPayLife(that, n.in(ctx)) }))
}

// CounterThatUnlessItsControllerPays returns the effect "counter that spell or ability unless its controller pays [cost]", for the spell or ability that targeted the object:
// Frost Titan's, and ward's (702.21a). Ward says "unless that player pays", that player being the opponent who controls the spell or ability: the same player.
// The controller is read as the spell or ability last existed (608.2h), and is asked even if it has left the stack, as the ability that counters it has no target and resolves all the same (118.12a, 608.2b); countering what has left does nothing.
func CounterThatUnlessItsControllerPays(cost ManaCost) func(List[BecameTarget]) Effect {
	return counterUnless(func(ctx Ctx, that PlayerID) bool { return ctx.MayPayMana(that, cost) })
}

// counterUnless is [CounterThatUnlessItsControllerPays] for any payment: pays reports whether the controller of the spell or ability pays, asked of them as they last existed (608.2h).
func counterUnless(pays func(ctx Ctx, that PlayerID) bool) func(List[BecameTarget]) Effect {
	return DoThat(func(ctx Ctx, targeted List[BecameTarget]) {
		e, _ := targeted.First()
		if !pays(ctx, ctx.Object(e.Of).Controller) {
			ctx.Counter(e.Of)
		}
	})
}

// ward returns the ward ability, "Whenever this permanent becomes the target of a spell or ability an opponent controls" followed by the effect.
func ward(effect func(List[BecameTarget]) Effect) TriggeredAbility {
	a := WheneverThat(BecomesTheTargetOfSpellOrAbility(This(), A(ObjectFilter{Controller: ControllerOpponent})), effect)
	a.keyword = KeywordWard
	return a
}
