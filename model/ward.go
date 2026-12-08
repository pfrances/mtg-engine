package model

// Ward returns "Ward [cost]" for a mana cost (702.21a): "Whenever this permanent becomes the target of a spell or ability an opponent controls,
// counter that spell or ability unless that player pays [cost]." Each instance triggers on its own (113.2c).
func Ward(cost ManaCost) TriggeredAbility {
	return ward(func(ctx Ctx, that PlayerID) bool { return ctx.MayPayMana(that, cost) })
}

// WardPayLife returns "Ward—Pay life equal to [n]" (702.21a), n read for the ability's source as the ability resolves (608.2h, 113.7a), and 0 if it is negative (107.1b, 119.4b).
func WardPayLife[N Number](life N) TriggeredAbility {
	n := countOf(life)
	return ward(func(ctx Ctx, that PlayerID) bool { return ctx.MayPayLife(that, n.in(ctx)) })
}

// ward returns the ward ability whose cost the player pays if pays reports that they do. "That player" is the controller of the spell or ability as it last existed (608.2h):
// they are asked even if it has left the stack, as ward has no target and resolves all the same (118.12a, 608.2b), and countering what has left does nothing.
func ward(pays func(ctx Ctx, that PlayerID) bool) TriggeredAbility {
	a := WheneverThat(BecomesTheTargetOfSpellOrAbility(This(), A(ObjectFilter{Controller: ControllerOpponent})), DoThat(func(ctx Ctx, targeted List[BecameTarget]) {
		e, _ := targeted.First()
		if !pays(ctx, ctx.Object(e.Of).Controller) {
			ctx.Counter(e.Of)
		}
	}))
	a.keyword = KeywordWard
	return a
}
