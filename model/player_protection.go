package model

// PlayerProtection is the rule that [Players] have protection, from everything (702.16j): no spell or ability can target them (702.16b).
// A card puts it in force with [ProtectionFromEverything], which prevents the damage that would be dealt to them too.
//
// TODO(#439): a player's protection from a quality, with its first card, from a player (702.16k),
// and what it does to the Auras that enchant them, with the first Aura that enchants a player (702.16c).
type PlayerProtection struct{ Players PlayerFilter }

func (PlayerProtection) isRulesMod() {} // 613.10

// About reports whether the rule is about the player.
func (r PlayerProtection) About(v View, p PlayerID) bool {
	return r.Players.Matches(v, p)
}

// ProtectionFromEverything is "[Players] have protection from everything" (702.16j): they can't be targeted ([PlayerProtection], 702.16b),
// and all damage that would be dealt to them is prevented (702.16e). Teferi's Protection's "you gain protection from everything" is [You].
func ProtectionFromEverything(players PlayerFilter) Continuous {
	return Continuous{
		Rules: []ScopedRulesMod{{Mod: PlayerProtection{Players: players}}},
		Replacements: []ScopedReplacement{{Effect: PreventDamage("Prevent all damage that would be dealt to a player with protection from everything.", func(v View, d ProposedDamage) bool {
			p, ok := d.To.Player()
			return ok && players.Matches(v, p)
		})}},
	}
}
