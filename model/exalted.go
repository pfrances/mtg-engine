package model

// Exalted returns exalted (702.83a), whose words are "Whenever a creature you control attacks alone, that creature gets +1/+1 until end of turn". Each instance triggers on its own (113.2c).
func Exalted() TriggeredAbility {
	yours := A(ObjectFilter{Types: NewTypeSet(CardTypeCreature), Controller: You()})
	return keywordTrigger(KeywordExalted, WheneverThat(attacksAlone(yours), DoThat(func(ctx Ctx, attacks List[AttackerDeclared]) {
		a, _ := attacks.First()
		ctx.Create(UntilEndOfTurn, Continuous{Objects: TheseObjects{a.Attacker}, Mods: []Mod{ModifyPT{PT: Fixed(PT{Power: 1, Toughness: 1})}}})
	})))
}

// attacksAlone is "[creatures] attack alone" (506.5, 702.83b): [Attacks], for the one creature declared as an attacker when no other was.
func attacksAlone(creatures Objects) TriggerCondition[List[AttackerDeclared]] {
	c := Attacks(creatures)
	attacking := c.occurrences
	c.occurrences = func(v View, b Batch) []occurrence[List[AttackerDeclared]] {
		declared := 0
		for _, e := range b.Events {
			if _, ok := e.(AttackerDeclared); ok {
				declared++
			}
		}
		if declared != 1 {
			return nil
		}
		return attacking(v, b)
	}
	return c
}
