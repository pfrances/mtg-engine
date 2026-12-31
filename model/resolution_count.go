package model

import "errors"

// ThenCountingResolutions returns the effect of a triggered ability followed by instructions that depend on how many times that ability of its object has resolved
// this turn, this resolution included, as in "Then if this is the first time this ability has resolved this turn, [instructions]." (608.2c): then is given that number.
// A resolution the ability doesn't get to, countered or with no legal target left (608.2b), isn't counted.
func (e Effect) ThenCountingResolutions(then func(ctx Ctx, times int)) Effect {
	switch {
	case then == nil:
		return e.failing(errNoInstructions)
	case e.counting != nil:
		return e.failing(errors.New("an effect that counts its resolutions twice"))
	}
	e.counting = then
	return e
}

// CountingResolutions returns what an effect does after the rest, given the number of times its ability has resolved this turn; ok is false for an effect that doesn't count them.
func (e Effect) CountingResolutions() (then func(ctx Ctx, times int), ok bool) {
	return e.counting, e.counting != nil
}

// CountsResolutions reports whether the ability does something that depends on how many times it has resolved this turn.
func (a TriggeredAbility) CountsResolutions() bool { return a.sample.counting != nil }
