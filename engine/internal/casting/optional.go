package casting

import (
	"slices"

	"mtg-engine/engine/internal/choosing"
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

// repeatedCost returns the optional cost of the face paid any number of times, or nil: a face has one at most (model.Check).
func repeatedCost(def *cardtext.Face) *model.OptionalCost {
	for i := range def.OptionalCosts {
		if def.OptionalCosts[i].AnyNumber {
			return &def.OptionalCosts[i]
		}
	}
	return nil
}

// checkTimes returns why the player can't announce that they pay an optional cost that many times for a spell of the face (601.2b).
func checkTimes(def *cardtext.Face, times int) error {
	if times < 0 || times > mostTimes || times > 0 && repeatedCost(def) == nil {
		return refused(spellcast.StageCost, rules.ErrIllegalTimes)
	}
	return nil
}

// withOptionalCosts adds to the mana of a total cost the optional additional costs the player pays for the candidate (118.8a, 601.2f).
func withOptionalCosts(mana model.ManaCost, def *cardtext.Face, cand candidate) model.ManaCost {
	for _, i := range cand.Optional {
		mana = mana.Plus(def.OptionalCosts[i].Extra)
	}
	if repeated := repeatedCost(def); repeated != nil {
		for range cand.times {
			mana = mana.Plus(repeated.Extra)
		}
	}
	return mana
}

// optionalPaid is what the caster of the candidate declared they would pay, by the keyword whose cost it is (601.2b, 607.2i).
func optionalPaid(def *cardtext.Face, cand candidate) model.OptionalPaid {
	var paid model.OptionalPaid
	for _, i := range cand.Optional {
		paid.Pay(def.OptionalCosts[i].Kind, 1)
	}
	if repeated := repeatedCost(def); repeated != nil {
		paid.Pay(repeated.Kind, cand.times)
	}
	return paid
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

// chooseTimes has the player of the context choose how many times they pay the optional cost of the candidate's face paid any number of times, up to the most
// they can pay (601.2b, 608.2d), asked about the object, and returns it, 0 for a face without one.
func (c *Casting) chooseTimes(g interface {
	payableChecking
	copiableReading
	choiceAsking
}, cc *castCtx, cand candidate, object model.ObjectID,
) int {
	if repeatedCost(g.Copiable(cc.id, cand.Way.Form)) == nil {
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
