package sim

// Stats counts what the agent did in a game.
type Stats struct {
	Acts               int   // acts of the agent in the game
	Clones             int   // clones of the game played ahead ([PlayOptions].RolloutEvery)
	CloneActs          int   // acts of the agent in the clones
	Answers            int   // choices answered, those the chooser waited for
	Casts              int   // spells cast
	RefusedCasts       int   // casts the game refused though the agent chose them, their total cost payable as [engine.Game.CastCost] said (#134, #222)
	UnpayableChoices   int   // choices of a spell the agent dropped before casting, as [engine.Game.CastCost] said it couldn't pay their total cost (#222)
	RefusedAttacks     int   // declarations of attackers the game refused, which the agent then declared again without one of them or with none
	RefusedBlocks      int   // declarations of blockers the game refused, as one that gives a creature with menace one blocker: the agent then blocks with none
	RefusedLargerX     int   // spells and abilities the game refused with X larger than the least value, which the agent then chose again at the least
	Activations        int   // abilities activated
	RefusedActivations int   // activations the game refused though [engine.Action.Payable] allowed them and the agent chose them
	Responses          int   // spells cast and abilities activated while the stack wasn't empty
	OtherModes         int   // modes chosen past the first ones the spell or ability needs, which were the only ones chosen before #199
	LargerX            int   // spells cast and abilities activated with X larger than the least value it may have
	Attackers          int   // creatures declared as attackers
	AttackersOnWalkers int   // of them, those attacking a planeswalker
	Blockers           int   // creatures declared as blockers
	FirstRefusal       error // the first of what the game refused of the agent's choices, for the report of the game; nil if it refused none
}

// Add adds what the other counts to what s counts, and keeps the first refusal of s, or else of the other.
func (s *Stats) Add(o Stats) {
	s.Acts += o.Acts
	s.Clones += o.Clones
	s.CloneActs += o.CloneActs
	s.Answers += o.Answers
	s.Casts += o.Casts
	s.RefusedCasts += o.RefusedCasts
	s.UnpayableChoices += o.UnpayableChoices
	s.RefusedAttacks += o.RefusedAttacks
	s.RefusedBlocks += o.RefusedBlocks
	s.RefusedLargerX += o.RefusedLargerX
	s.Activations += o.Activations
	s.RefusedActivations += o.RefusedActivations
	s.Responses += o.Responses
	s.OtherModes += o.OtherModes
	s.LargerX += o.LargerX
	s.Attackers += o.Attackers
	s.AttackersOnWalkers += o.AttackersOnWalkers
	s.Blockers += o.Blockers
	if s.FirstRefusal == nil {
		s.FirstRefusal = o.FirstRefusal
	}
}
