package model

import "errors"

// ActivatedAbility is an activated ability (113.3b, 602.1), "[Cost]: [Effect]", which isn't a mana ability (605.1a): its controller activates it by putting it on the stack
// and paying its cost (602.2), and it does what Effect says as it resolves.
type ActivatedAbility struct {
	Cost Cost
	// SorcerySpeed reports whether it reads "Activate only as a sorcery" (602.5d).
	SorcerySpeed bool
	Effect       Effect
}

// check returns why it isn't an activated ability the engine can play, if it isn't.
func (a ActivatedAbility) check() error {
	if err := a.Effect.check(); err != nil {
		return err
	}
	if a.Cost.Sacrifice != nil || a.Cost.Choose != nil {
		return errors.New("an activated ability whose cost sacrifices or chooses an object other than itself") // not played yet
	}
	if s := a.Cost.SacrificeN; s.N < 0 || s.N > 0 && (s.Filter == nil || a.Cost.TapUntapped != nil) {
		return errors.New("a cost that sacrifices a number of permanents without saying which, or that also taps an untapped one") // the engine reads one list of what the player names
	}
	if c := a.Cost.RemoveCountersAmong; c.N < 0 || c.N > 0 && c.Filter == nil {
		return errors.New("a cost that removes a number of counters from among permanents without saying which") // the engine reads the counters of the permanents the filter matches
	}
	return nil
}
