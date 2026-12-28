package model

// ExertAsItAttacks returns the two abilities of "You may exert [this creature] as it attacks. When you do, [effect]." (701.43d), for a card whose Oracle text prints it as the
// paragraph ([TriggeredAbility.Paragraph]): the static ability that lets the creature be exerted as an optional cost to attack (508.1g), and the triggered ability linked to it (607.2h).
// onceEachTurn is for the card that says "If this creature hasn't been exerted this turn, you may exert it as it attacks".
func ExertAsItAttacks(onceEachTurn bool, paragraph int, whenYouDo Effect) []Ability {
	// The one way to exert is this cost, so the creature's being exerted is its being exerted as it attacked.
	youDo := Each(func(v View, e Exerted) bool { return e.Object == v.Source() })
	return []Ability{
		Static{Effect: Continuous{Rules: []ScopedRulesMod{{Scope: itself, Mod: MayExert{UnlessExerted: onceEachTurn}}}}},
		Whenever(youDo, whenYouDo).Paragraph(paragraph),
	}
}

// MayExert is "you may exert [the permanents of the Scope] as they attack" (701.43d, 508.1g), only those not exerted this turn yet if UnlessExerted is set.
type MayExert struct{ UnlessExerted bool }

func (MayExert) isRulesMod() {}
