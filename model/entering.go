package model

// Entering is what an instruction to put cards onto the battlefield says of how they enter.
// Its zero value is what one that says nothing more means: under your control (110.2a), untapped (110.5b).
type Entering struct {
	// Under is who controls the permanents when the instruction doesn't give them to you (110.2a); nil if it does.
	Under EnteringControl
	// Tapped has them enter tapped (110.5b): they are seen so as they enter.
	Tapped bool
	// Attacking has the creatures enter attacking, during the combat phase: their controller chooses what each attacks, and they were never declared as attackers (508.4).
	// What enters otherwise than as a creature, or under the control of a player other than the attacking one, enters but never attacks (506.3a-b).
	Attacking bool
	// Counters are the counters the permanents enter with, besides those the rules give them (122.6): "put it onto the battlefield with a +1/+1 counter on it".
	// Their controller puts them (122.6a), through the replacement effects of counters put.
	Counters Counters
	// AlsoIf are the counters a permanent of a kind enters with besides: "If a Hero enters this way, it enters with an additional +1/+1 counter on it".
	// Its zero value gives none.
	AlsoIf CountersIf
	// ThatIs are the modifications of the continuous effect that says the permanents put "[are] [characteristic]", "[have] [characteristic]" or don't have one (611.2e):
	// "That creature is a black Zombie in addition to its other colors and types." The effect applies simultaneously with their entering (611.2e), so what triggers
	// on their entering sees them with it (611.3c), and the effects of their own static abilities have an earlier timestamp (613.7n). The modifications, with fixed values
	// as [Ctx.Create]'s, are about the permanents put, the effect lasts until the end of the game (611.2a), and its "you" is the controller of what resolves.
	// What "becomes [characteristic]" or "gains [an ability]" applies once the permanent is on the battlefield (611.2e): that is [Ctx.Create], after the permanent is put.
	ThatIs []Mod
	// Attached is what the permanents enter attached to (303.4, 301.5), if the instruction says: "attached to that creature". An Aura then enchants that or stays where it is,
	// and nobody chooses what it enchants (303.4f, 303.4i); what isn't an Aura or an Equipment, or can't be attached there, enters unattached (303.4h, 301.5e).
	Attached Attachment
}

// CountersIf are counters a permanent enters with if it is of a kind, as it would exist on the battlefield (614.12).
type CountersIf struct {
	Is       ObjectFilter
	Counters Counters
}

// SelfReplacement returns the self-replacement effect of the spell or ability whose instruction says them (614.15).
func (c CountersIf) SelfReplacement() Replacement[ProposedZoneChange] {
	return Replacement[ProposedZoneChange]{
		Text: "If it is of the kind said as it enters, it enters with the additional counters.",
		Kind: ReplacementKindSelf,
		Applies: func(v View, m ProposedZoneChange) bool {
			return m.To == ZoneBattlefield && c.Is.Matches(v, v.Object(m.Object))
		},
		Modify: func(_ Replacing, m ProposedZoneChange) ProposedZoneChange {
			for kind, n := range c.Counters.All() {
				m.Counters = m.Counters.With(kind, m.Counters.Of(kind)+n)
			}
			return m
		},
	}
}
