package casting

import (
	"slices"

	"mtg-engine/engine/internal/choosing"
	"mtg-engine/engine/internal/objects"
	"mtg-engine/engine/internal/rules"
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

// checkTimes returns why the player can't announce that they pay an optional cost that many times for the spell (601.2b), which has one to pay so if repeatable.
func checkTimes(repeatable bool, times int) error {
	if times < 0 || times > mostTimes || times > 0 && !repeatable {
		return refused(spellcast.StageCost, rules.ErrIllegalTimes)
	}
	return nil
}

// withOptionalCosts adds to the mana of a total cost the optional additional costs the player pays for the candidate, repeated being the one paid any number of times,
// if the spell has one (118.8a, 601.2f).
func withOptionalCosts(mana model.ManaCost, def *cardtext.Face, repeated *repeatedPayment, cand candidate) model.ManaCost {
	for _, i := range cand.Optional {
		mana = mana.Plus(def.OptionalCosts[i].Extra)
	}
	if repeated != nil {
		for range cand.times {
			mana = mana.Plus(repeated.Extra)
		}
	}
	return mana
}

// declare records on the cast what the caster of the candidate declared they would pay, by the keyword whose cost it is (601.2b, 607.2i), and which instance
// of replicate they paid (702.56b).
func (c *Casting) declare(g spellReading, cc *castCtx, cand candidate, record *objects.CastRecord) {
	def := g.Copiable(cc.id, cand.Way.Form)
	for _, i := range cand.Optional {
		record.OptionalPaid.Pay(def.OptionalCosts[i].Kind, 1)
	}
	if repeated := c.repeatedCost(g, cc, cand.Way); repeated != nil {
		record.OptionalPaid.Pay(repeated.Kind, cand.times)
		if cand.times > 0 {
			record.Replicate = repeated.replicate
		}
	}
}

// chooseOptional has the player of the context choose which of the optional costs of the form they would cast they pay, among those of the candidates begin
// they can pay, asked about the object (601.2b, 608.2d), and returns their indices.
func (c *Casting) chooseOptional(g interface {
	payableChecking
	copiableReading
	choiceAsking
}, cc *castCtx, form model.Form, begin []candidate, resolving model.ObjectID,
) []int {
	var chosen []int
	for _, i := range onceCosts(g.Copiable(cc.id, form)) {
		with := append(slices.Clone(chosen), i)
		if j := slices.IndexFunc(begin, func(c candidate) bool { return slices.Equal(c.Optional, with) }); j >= 0 && c.payableNow(g, cc, begin[j]) &&
			len(g.Choose(choosing.Choice{Player: cc.p, Object: resolving, Purpose: model.Purpose{Action: model.ActionCast}, Options: []choosing.Option{{Kind: choosing.OptionKindDo, Number: i}}, Most: 1})) > 0 {
			chosen = with
		}
	}
	return chosen
}

// chooseTimes has the player of the context choose how many times they pay the optional cost of the candidate's spell paid any number of times, up to the most
// they can pay (601.2b, 608.2d), asked about the object, and returns it, 0 for a spell without one.
func (c *Casting) chooseTimes(g interface {
	payableChecking
	spellReading
	choiceAsking
}, cc *castCtx, cand candidate, object model.ObjectID,
) int {
	if c.repeatedCost(g, cc, cand.Way) == nil {
		return 0
	}
	options := []choosing.Option{{Kind: choosing.OptionKindNumber}}
	for cand.times = 1; cand.times <= mostTimes && c.payableNow(g, cc, cand); cand.times++ {
		options = append(options, choosing.Option{Kind: choosing.OptionKindNumber, Number: cand.times})
	}
	if len(options) == 1 {
		return 0
	}
	return g.Choose(choosing.Choice{Player: cc.p, Object: object, Purpose: model.Purpose{Action: model.ActionChooseTimes}, Options: options, Least: 1, Most: 1})[0].Number
}
