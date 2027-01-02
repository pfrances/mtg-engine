package sim

import "cmp"

// Stats counts what the agent did in a game.
type Stats struct {
	Acts               int   // acts of the agent in the game
	Clones             int   // clones of the game played ahead ([PlayOptions].RolloutEvery)
	CloneActs          int   // acts of the agent in the clones
	Answers            int   // choices answered, those the chooser waited for
	Casts              int   // spells cast
	RefusedCasts       int   // casts the game refused for anything but a total cost the player can't pay the mana of, as [engine.PlayerView.CastCost] says (#134)
	UnpayableChoices   int   // casts the game refused as the player couldn't pay the cost of what the agent chose (601.2h), which it then chooses again, up to chooseTries times (#222)
	RefusedAttacks     int   // declarations of attackers the game refused for anything but a cost the player can't pay, which the agent then declared again without one of them or with those that must attack alone
	UnpaidAttacks      int   // declarations of attackers the game refused as the player couldn't pay what attacking asks (508.1h-j), which the agent then declared again as it does a refused one
	RefusedBlocks      int   // declarations of blockers the game refused for anything but a cost the player can't pay: the agent then blocks with none
	UnpaidBlocks       int   // declarations of blockers the game refused as the player couldn't pay what blocking asks (509.1d-f): the agent then blocks with none
	Activations        int   // abilities activated
	RefusedActivations int   // activations the game refused though [engine.Action.Payable] allowed them and the agent chose them
	Suspends           int   // cards suspended
	RefusedSuspends    int   // suspensions the game refused though [engine.Action.Payable] allowed them and the agent chose them
	TurnedFaceUp       int   // permanents turned face up
	RefusedTurnsFaceUp int   // turns face up the game refused though [engine.Action.Payable] allowed them and the agent chose them
	Responses          int   // spells cast and abilities activated while the stack wasn't empty
	OtherModes         int   // modes chosen past the first ones the spell or ability needs, which were the only ones chosen before #199
	LargerX            int   // spells cast and abilities activated with X larger than the least value it may have
	Attackers          int   // creatures declared as attackers
	AttackersOnWalkers int   // of them, those attacking a planeswalker
	Blockers           int   // creatures declared as blockers
	FirstRefusal       error // the first of what the game refused of the agent's choices, for the report of the game; nil if it refused none
	FirstRefusedAttack error // the first refusal counted in RefusedAttacks, nil if none
	FirstRefusedBlock  error // the first refusal counted in RefusedBlocks, nil if none
}

// Add adds what the other counts to what s counts, and keeps each first refusal of s, or else of the other.
func (s *Stats) Add(o Stats) {
	s.Acts += o.Acts
	s.Clones += o.Clones
	s.CloneActs += o.CloneActs
	s.Answers += o.Answers
	s.Casts += o.Casts
	s.RefusedCasts += o.RefusedCasts
	s.UnpayableChoices += o.UnpayableChoices
	s.RefusedAttacks += o.RefusedAttacks
	s.UnpaidAttacks += o.UnpaidAttacks
	s.RefusedBlocks += o.RefusedBlocks
	s.UnpaidBlocks += o.UnpaidBlocks
	s.Activations += o.Activations
	s.RefusedActivations += o.RefusedActivations
	s.Suspends += o.Suspends
	s.RefusedSuspends += o.RefusedSuspends
	s.TurnedFaceUp += o.TurnedFaceUp
	s.RefusedTurnsFaceUp += o.RefusedTurnsFaceUp
	s.Responses += o.Responses
	s.OtherModes += o.OtherModes
	s.LargerX += o.LargerX
	s.Attackers += o.Attackers
	s.AttackersOnWalkers += o.AttackersOnWalkers
	s.Blockers += o.Blockers
	s.FirstRefusal = cmp.Or(s.FirstRefusal, o.FirstRefusal)
	s.FirstRefusedAttack = cmp.Or(s.FirstRefusedAttack, o.FirstRefusedAttack)
	s.FirstRefusedBlock = cmp.Or(s.FirstRefusedBlock, o.FirstRefusedBlock)
}
