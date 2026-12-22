package rules

import "mtg-engine/model"

// Spending returns how player p may spend mana to pay a cost, by the rules about spending mana among those in force (609.4b): Chromatic Orrery's.
// Each rule about them applies (609.4a), so the broader says how they may spend it ([model.SpendAsThough.Or]).
// It is the one reader of those rules, for a spell, an activated ability and a payment as a spell or ability resolves alike.
func Spending(spend []Rule[model.SpendMana], p model.PlayerID) model.SpendAsThough {
	var s model.SpendAsThough
	for i := range spend {
		if r := &spend[i]; r.Mod.About(r.View, p) {
			s = s.Or(r.Mod.AsThough)
		}
	}
	return s
}
