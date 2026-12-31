package cards

import "mtg-engine/model"

// combatDamageDealt is "that much" or "that many" of combat damage that was dealt.
func combatDamageDealt(dealt model.List[model.CombatDamage]) int {
	n := 0
	for d := range dealt.All {
		n += d.Amount
	}
	return n
}
