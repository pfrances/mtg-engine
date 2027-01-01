package model

import "errors"

// PlayerProtection is the rule that [Players] have protection from a quality (702.16a): no spell with it, nor ability of a source with it, can target them (702.16b).
// A card puts it in force with [PlayerProtectionFrom], which prevents the damage such sources would deal to them too.
//
// TODO(#439): a player's protection from a player (702.16k), with its first card,
// and what protection does to the Auras that enchant them, with the first Aura that enchants a player (702.16c).
type PlayerProtection struct {
	Players PlayerFilter
	// Quality is read from the source of the rule; the zero filter is everything (702.16j).
	Quality ObjectFilter
}

func (PlayerProtection) isRulesMod() {} // 613.10

// Protects reports whether the rule protects the player from the source.
func (r PlayerProtection) Protects(v View, p PlayerID, source ObjectID) bool {
	return r.Players.Matches(v, p) && (r.Quality.IsZero() || r.Quality.Matches(v, v.Object(source)))
}

// check returns why the rule's quality isn't one, if it isn't.
func (r PlayerProtection) check() error {
	if !isQuality(r.Quality) {
		return errors.New("a player's protection from what isn't a quality (#439)") // 702.16a
	}
	return nil
}

// ProtectionFromEverything is "[Players] have protection from everything" (702.16j), Teferi's Protection's "you gain protection from everything":
// [PlayerProtectionFrom] every object.
func ProtectionFromEverything(players PlayerFilter) Continuous {
	return PlayerProtectionFrom(players, ObjectFilter{})
}

// PlayerProtectionFrom is "[Players] have protection from [quality]" (702.16a): they can't be targeted by what has it ([PlayerProtection], 702.16b),
// and all damage that sources with it would deal to them is prevented (702.16e).
func PlayerProtectionFrom(players PlayerFilter, quality ObjectFilter) Continuous {
	protection := PlayerProtection{Players: players, Quality: quality}
	return Continuous{
		Rules: []ScopedRulesMod{{Mod: protection}},
		Replacements: []ScopedReplacement{{Effect: PreventDamage("Prevent all damage that would be dealt to a player with protection from its source.", func(v View, d ProposedDamage) bool {
			p, ok := d.To.Player()
			return ok && protection.Protects(v, p, d.Source)
		})}},
	}
}
