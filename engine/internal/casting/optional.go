package casting

import (
	"slices"

	"mtg-engine/engine/choices"
	"mtg-engine/engine/internal/objects"
	"mtg-engine/engine/internal/rules"
	"mtg-engine/engine/internal/world"
	"mtg-engine/engine/spellcast"
	"mtg-engine/internal/cardtext"
	"mtg-engine/model"
)

// mostTimes is the most times a cost paid any number of times can be announced: more than a game has mana for, and few enough to add up one by one.
const mostTimes = 1 << 16

// onceCosts returns the indices of the optional costs of the face paid once or not at all, which a proposal lists.
func onceCosts(def *cardtext.Face) []int {
	var indices []int
	for i := range def.OptionalCosts {
		if !def.OptionalCosts[i].AnyNumber {
			indices = append(indices, i)
		}
	}
	return indices
}

// checkTimes returns why the player can't announce that they pay optional costs those numbers of times for a spell that has that many to pay so (601.2b).
func checkTimes(costs int, times []int) error {
	if len(times) > costs || slices.ContainsFunc(times, func(n int) bool { return n < 0 || n > mostTimes }) {
		return refused(spellcast.StageCost, rules.ErrIllegalTimes)
	}
	return nil
}

// withOptionalCosts adds to the mana of a total cost the optional additional costs the player pays for the candidate, repeated being those paid any number of times
// and times how many times each is (118.8a, 601.2f).
func withOptionalCosts(mana model.ManaCost, def *cardtext.Face, cand candidate, repeated []repeatedPayment, times []int) model.ManaCost {
	for _, i := range cand.Optional {
		mana = mana.Plus(def.OptionalCosts[i].Extra)
	}
	for i, n := range times {
		for range n {
			mana = mana.Plus(repeated[i].Extra)
		}
	}
	return mana
}

// declare records on the cast what the caster of the candidate declared they would pay (601.2b): by the keyword whose cost it is (607.2i), and, for replicate,
// by the instance paid (702.56b).
func (c *Casting) declare(w *world.State, cc *castCtx, cand candidate, record *objects.CastRecord) {
	def := w.Layers.Copiable(w, cc.id, cand.Way.Form)
	for _, i := range cand.Optional {
		record.OptionalPaid.Pay(def.OptionalCosts[i].Kind, 1)
	}
	if promised := gift(w, cand); promised != model.GiftNone {
		record.OptionalPaid.Gift, record.OptionalPaid.GiftTo = promised, cc.giftTo
	}
	repeated := c.repeatedCosts(w, cc, cand.Way)
	for i, n := range cc.times {
		switch cost := repeated[i]; {
		case cost.replicate == (cardtext.AbilityKey{}):
			record.OptionalPaid.Pay(cost.Kind, n)
		case n > 0:
			record.Replicates = append(record.Replicates, objects.ReplicatePayment{Instance: cost.replicate, Times: n})
		}
	}
}

// chooseOptional has the player of the context choose which of the optional costs of the form they would cast they pay, among those of the candidates begin
// they can pay, asked about the object (601.2b, 608.2d), and returns their indices.
func (c *Casting) chooseOptional(w *world.State, g Asks, cc *castCtx, form model.Form, begin []candidate, resolving model.ObjectID,
) []int {
	var chosen []int
	for _, i := range onceCosts(w.Layers.Copiable(w, cc.id, form)) {
		with := append(slices.Clone(chosen), i)
		if j := slices.IndexFunc(begin, func(c candidate) bool { return slices.Equal(c.Optional, with) }); j >= 0 && c.payableNow(w, g, cc, begin[j]) &&
			len(g.Choose(choices.Choice{Player: cc.p, Object: resolving, Purpose: model.Purpose{Action: model.ActionCast}, Options: []choices.Option{{Kind: choices.OptionKindDo, Number: i}}, Most: 1})) > 0 {
			chosen = with
		}
	}
	return chosen
}

// chooseTimes has the player of the context choose how many times they pay each optional cost of the candidate's spell paid any number of times, in turn,
// up to the most they can pay with those chosen before (601.2b, 608.2d), asked about the object, and returns the numbers, nil for a spell without such a cost.
// The numbers are offered with the least X the player may announce.
func (c *Casting) chooseTimes(w *world.State, g Asks, cc *castCtx, cand candidate, object model.ObjectID,
) []int {
	repeated := c.repeatedCosts(w, cc, cand.Way)
	if len(repeated) == 0 {
		return nil
	}
	cc.times = make([]int, len(repeated))
	cand.x = cand.xs.Min()
	for i := range repeated {
		options := []choices.Option{{Kind: choices.OptionKindNumber}}
		for cc.times[i] = 1; cc.times[i] <= mostTimes && c.payableNow(w, g, cc, cand); cc.times[i]++ {
			options = append(options, choices.Option{Kind: choices.OptionKindNumber, Number: cc.times[i]})
		}
		cc.times[i] = 0
		if len(options) > 1 {
			cc.times[i] = g.Choose(choices.Choice{Player: cc.p, Object: object, Purpose: model.Purpose{Action: model.ActionChooseTimes}, Cost: repeated[i].OptionalCost, Options: options, Least: 1, Most: 1})[0].Number
		}
	}
	return cc.times
}
