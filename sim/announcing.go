package sim

import (
	"slices"

	"mtg-engine/engine"
	"mtg-engine/engine/choices"
	"mtg-engine/model"
)

// announcement makes the choices announced as one spell or ability of the agent is put on the stack (601.2b-d, 602.2b): the value of X, the modes, the targets, the division
// among them, the opponent promised a gift and the permanents or cards named for the cost, each at random, targeting what isn't the player's where it can. It is the game's chooser while the agent performs
// the action, and leaves every other choice, as of the mana that pays the cost or the counters it removes from among permanents, to the chooser it stands in for.
type announcement struct {
	agent    *agent
	player   model.PlayerID
	action   engine.Action
	standsIn engine.Chooser
	x, least int                   // the value of X to announce, and the least the player can pay
	avoid    map[model.Target]bool // the targets of choices the player couldn't pay for, chosen last
	// What the last try chose.
	asked      []announcedChoice // the modes, targets and divisions the game asked for, in order
	targets    []model.Target
	otherModes int            // modes past the first ones needed
	giftTo     model.PlayerID // the opponent promised a gift, their first one until the game asks which
}

// newAnnouncement returns the announcement of the action of player p, among its options. ok is false if they hold fewer modes than it needs, as for a spell with nothing
// to target (601.2c), which [engine.Action.Payable] doesn't tell. The X its cost may have, among the values the player can pay ([choices.Options].X),
// is drawn up to half the permanents they control above the least one, the least being taken where the one drawn isn't among them.
func (a *agent) newAnnouncement(v engine.PlayerView, p model.PlayerID, action engine.Action, options choices.Options) (n *announcement, ok bool) {
	if len(options.Modes) < max(options.Least, 1) {
		return nil, false
	}
	n = &announcement{agent: a, player: p, action: action, avoid: map[model.Target]bool{}, giftTo: firstOpponent(v, p)}
	if xs := options.X; len(xs) > 0 {
		n.least, n.x = xs[0], xs[0]
		if larger := n.least + a.rng.IntN(len(v.Permanents(p))/2+1); slices.Contains(xs, larger) {
			n.x = larger
		}
	}
	return n, true
}

// perform has player p perform the action with the choices of the announcement, and returns why the game refused it, if it did.
func (n *announcement) perform(g table, p model.PlayerID) error {
	n.asked, n.targets, n.otherModes = nil, nil, 0
	n.standsIn = g.SetChooser(n)
	defer g.SetChooser(n.standsIn)
	return g.Perform(p, n.action)
}

// again readies the announcement for another try, the player being unable to pay for what it chose: at the least X, or else avoiding its targets where there are others (#222).
func (n *announcement) again() {
	if n.x != n.least {
		n.x = n.least
		return
	}
	for _, t := range n.targets {
		n.avoid[t] = true
	}
}

// count counts in the agent's stats what the announcement chose of an action the game did.
func (n *announcement) count() {
	n.agent.stats.OtherModes += n.otherModes
	if n.x != n.least {
		n.agent.stats.LargerX++
	}
}

// Choose makes the choices announced for the action, and has the chooser it stands in for make the others.
func (n *announcement) Choose(v engine.PlayerView, c choices.Choice) (chosen []int, ok bool) {
	switch action := c.Purpose.Action; {
	case c.Object != n.action.Object: // of another spell or ability, or of a permanent activated to pay for this one
	case action == model.ActionCast && c.Options[0].Kind == choices.OptionKindPlayer: // whom to promise a gift
		i := n.agent.rng.IntN(len(c.Options))
		n.giftTo = c.Options[i].Player
		return []int{i}, true
	case action == model.ActionChooseX:
		// The least value where the one drawn can't be announced, or none can be paid.
		return []int{max(slices.IndexFunc(c.Options, func(o choices.Option) bool { return o.Number == n.x }), 0)}, true
	case action == model.ActionChooseMode:
		return n.note(c, n.modes(c)), true
	case action == model.ActionTarget:
		return n.note(c, n.target(v, c)), true
	case action == model.ActionDivide:
		return n.note(c, n.divide(c)), true
	case action == 0 && c.LeastTotal > 0: // the creatures that crew
		return n.reachTotal(c), true
	case action == model.ActionSacrifice || action == model.ActionReturnToHand || action == model.ActionDiscard || action == 0: // the zero Action names what a cost taps or chooses
		return n.agent.rng.Perm(len(c.Options))[:c.Least], true
	}
	return n.standsIn.Choose(v, c)
}

// firstOpponent returns the first opponent of player p still in the game, in seat order.
func firstOpponent(v engine.PlayerView, p model.PlayerID) model.PlayerID {
	for q := range model.PlayerID(v.PlayerCount()) {
		if pl, ok := v.Player(q); ok && q != p && !pl.Lost {
			return q
		}
	}
	return p
}

// modes chooses as many modes as are needed or more, at random.
func (n *announcement) modes(c choices.Choice) []int {
	need := max(c.Least, 1)
	most := min(max(c.Most, need), len(c.Options))
	chosen := n.agent.rng.Perm(len(c.Options))[:need+n.agent.rng.IntN(most-need+1)]
	for _, i := range chosen {
		if i >= need {
			n.otherModes++
		}
	}
	return chosen
}

// target chooses a number of targets at random for an instance of the word "target", at least 1 where it may have one, among the candidates at random:
// those that aren't the player's, of those the ones not to avoid first, one of each opponent at most where the choice says so (601.2c),
// then any it still needs, of which a choice that says so needs none.
func (n *announcement) target(v engine.PlayerView, c choices.Choice) []int {
	order := n.agent.rng.Perm(len(c.Options))
	slices.SortStableFunc(order, func(i, j int) int { // the ones to avoid last
		switch x, y := n.avoid[targetOf(c.Options[i])], n.avoid[targetOf(c.Options[j])]; {
		case x == y:
			return 0
		case x:
			return 1
		}
		return -1
	})
	low := min(max(c.Least, 1), c.Most)
	wanted := low + n.agent.rng.IntN(c.Most-low+1)
	var chosen []int
	for _, i := range order {
		if len(chosen) < wanted && !mine(v, c.Player, targetOf(c.Options[i])) && !opponentTaken(c, chosen, i) {
			chosen = append(chosen, i)
		}
	}
	for _, i := range order {
		if len(chosen) < c.Least && !slices.Contains(chosen, i) {
			chosen = append(chosen, i)
		}
	}
	for _, i := range chosen {
		n.targets = append(n.targets, targetOf(c.Options[i]))
	}
	return chosen
}

// opponentTaken reports whether an option of the opponent of option i is chosen, in a choice of which one of each opponent is chosen at most.
func opponentTaken(c choices.Choice, chosen []int, i int) bool {
	return c.Opponents != nil && slices.ContainsFunc(chosen, func(o int) bool { return c.Opponents[o] == c.Opponents[i] })
}

// divide divides an amount among the targets, the options, 1 to each and the rest at random (601.2d).
func (n *announcement) divide(c choices.Choice) []int {
	chosen := make([]int, 0, c.Least)
	for i := range c.Options {
		chosen = append(chosen, i)
	}
	for len(chosen) < c.Least {
		chosen = append(chosen, n.agent.rng.IntN(len(c.Options)))
	}
	return chosen
}

// targetOf returns what the option of a choice of targets targets.
func targetOf(o choices.Option) model.Target {
	if o.Kind == choices.OptionKindPlayer {
		return model.TargetPlayer(o.Player)
	}
	return model.TargetObject(o.Object)
}

// mine reports whether the target is the player or what they control.
func mine(v engine.PlayerView, p model.PlayerID, t model.Target) bool {
	if t.Object == 0 {
		return t.Player == p
	}
	o, ok := v.Object(t.Object)
	return ok && o.Controller == p
}

// reachTotal chooses options of a positive number at random until their numbers reach the least total (702.122a).
func (n *announcement) reachTotal(c choices.Choice) []int {
	var chosen []int
	total := 0
	for _, i := range n.agent.rng.Perm(len(c.Options)) {
		if total < c.LeastTotal && c.Options[i].Number > 0 {
			chosen, total = append(chosen, i), total+c.Options[i].Number
		}
	}
	return chosen
}
