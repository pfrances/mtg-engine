package model

// ReplacementKind is what a replacement does that sets its place in the order of 616.1: the zero value is any other, which the affected
// object's controller orders as they choose (616.1e).
type ReplacementKind int

const (
	// ReplacementKindOther is a replacement that none of the other kinds is (616.1e).
	ReplacementKindOther ReplacementKind = iota
	// ReplacementKindSelf is a self-replacement effect (614.15): part of a resolving spell's or ability's own effect, which replaces part of that effect.
	// It isn't a continuous effect, so no card's static ability has one; the engine applies those first (616.1a).
	ReplacementKindSelf
	// ReplacementKindControl modifies under whose control an object enters the battlefield (616.1b).
	ReplacementKindControl
	// ReplacementKindCopy has an object enter the battlefield as a copy of another (616.1c).
	ReplacementKindCopy
	// ReplacementKindBackFaceUp has a card enter the battlefield with its back face up (616.1d).
	ReplacementKindBackFaceUp
	// ReplacementKindPrevention is a prevention effect (615.1a: one that says "prevent"), which watches for damage that would be dealt ([ProposedDamage]) and is chosen
	// as any other is (616.1e). What its Modify takes off the amount is the damage it prevents, which the engine limits: none of damage that can't be prevented (615.12).
	// A shield's prevents no more than what is left of it ([PreventTheNext]), which the damage it prevents then reduces (615.7).
	ReplacementKindPrevention
)

// ProposedCounters is the putting of counters on a permanent or a player that would happen (122.6), as the replacements that apply to it so far have made it:
// "put twice that many of each of those kinds of counters on that permanent or player instead".
type ProposedCounters struct {
	// Putter is the player who puts the counters (122.6a): the controller of the spell or ability whose effect puts them, of the source of the damage that gives them (120.3b, 702.164c),
	// or the player who proliferates.
	Putter PlayerID
	// Object is the permanent that would get them, 0 if a player would.
	Object ObjectID
	// Player is the player who would get them; it means nothing if Object is set.
	Player PlayerID
	// Counters are how many of each kind, all put at once.
	Counters Counters
}

// Affected returns the permanent that would get the counters, or the player if no permanent would (616.1).
func (c ProposedCounters) Affected() (ObjectID, PlayerID) {
	if c.Object != 0 {
		return c.Object, 0
	}
	return 0, c.Player
}

// ProposedProliferate is a player proliferating (701.34) that would happen, as the replacements that apply to it so far have made it:
// "If you would proliferate, proliferate twice instead".
type ProposedProliferate struct {
	Player PlayerID
	// Times is how many times the player proliferates, each with its own choices.
	Times int
}

// Affected returns the player who would proliferate (616.1).
func (p ProposedProliferate) Affected() (ObjectID, PlayerID) { return 0, p.Player }

// ProposedStep is a step of a player's turn that would begin, as the replacements that apply to it so far have made it: "skip your draw step" (614.1b, 500.11).
type ProposedStep struct {
	Step Step
	// Player is the player whose turn it is.
	Player PlayerID
	// Skipped reports whether the step doesn't happen: nothing of it does (614.10).
	Skipped bool
}

// Affected returns the player whose step would begin (616.1).
func (s ProposedStep) Affected() (ObjectID, PlayerID) { return 0, s.Player }

// ProposedDamage is damage that a source would deal to a player or a permanent (120.1), as the replacement and prevention effects that apply to it so far have made it (120.4b):
// "it deals double that damage instead", "prevent all damage that would be dealt to you". Damage that one action deals at once is one such event for each source and recipient (120.2, 510.2).
type ProposedDamage struct {
	// Source is the object that would deal it (120.1).
	Source ObjectID
	To     Recipient
	// Amount is how much would be dealt: damage left at 0, as by an effect that prevents all of it, isn't dealt (615.6, 120.8).
	Amount int
	// Combat reports whether it is combat damage (510.2).
	Combat bool
}

// Affected returns the permanent that would be dealt the damage, whose controller chooses the order of the effects that apply to it, or the player who would (616.1).
func (d ProposedDamage) Affected() (ObjectID, PlayerID) {
	if id, ok := d.To.Object(); ok {
		return id, 0
	}
	p, _ := d.To.Player()
	return 0, p
}

// ProposedLifeGain is a player gaining life (119.3) that would happen, as the replacements that apply to it so far have made it.
// A player who can't gain life has none (119.7, 614.17c).
type ProposedLifeGain struct {
	Player PlayerID
	Amount int
}

// Affected returns the player who would gain the life (616.1).
func (g ProposedLifeGain) Affected() (ObjectID, PlayerID) { return 0, g.Player }

// ProposedLifeLoss is a player losing life (119.3) that would happen, by damage (120.4c), by paying it (119.4) or by an effect, as the replacements that apply to it
// so far have made it. A player who can't lose life loses none (119.8, 614.17c).
type ProposedLifeLoss struct {
	Player PlayerID
	Amount int
}

// Affected returns the player who would lose the life (616.1).
func (l ProposedLifeLoss) Affected() (ObjectID, PlayerID) { return 0, l.Player }

// ProposedTokens is a player creating tokens that would happen (111.2, 701.7a), as the replacements that apply to it so far have made it: "If an effect would create
// one or more tokens under your control, it creates twice that many of those tokens instead". They apply to the tokens an effect of a spell or ability creates,
// and to those a replacement effect does (614.16); a copy of a permanent spell isn't created (111.13).
type ProposedTokens struct {
	Player PlayerID
	// Counts is how many tokens of each set the player would create, all at once. Each set is of tokens that are alike and enter alike: copies of one object
	// attacking one player and copies of it attacking another are two sets.
	Counts []int
}

// Affected returns the player who would create the tokens (616.1).
func (t ProposedTokens) Affected() (ObjectID, PlayerID) { return 0, t.Player }

// Times returns the creation of n times as many tokens of each set, leaving this one as it is.
func (t ProposedTokens) Times(n int) ProposedTokens {
	counts := make([]int, len(t.Counts))
	for i, c := range t.Counts {
		counts[i] = c * n
	}
	t.Counts = counts
	return t
}
