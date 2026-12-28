package model

// BattleCry returns battle cry (702.91a), whose words are "Whenever this creature attacks, each other attacking creature gets +1/+0 until end of turn".
func BattleCry() TriggeredAbility {
	return keywordTrigger(KeywordBattleCry, Whenever(Attacks(This()), Do(func(ctx Ctx) {
		others := ctx.Permanents(ObjectFilter{Attacking: true, Another: true})
		ctx.Create(UntilEndOfTurn, Continuous{Objects: TheseObjects(others), Mods: []Mod{ModifyPT{PT: Fixed(PT{Power: 1})}}})
	})))
}
