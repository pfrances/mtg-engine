package paying

import (
	"slices"

	"mtg-engine/engine/choices"
	"mtg-engine/engine/internal/payment"
	"mtg-engine/engine/internal/rules"
	"mtg-engine/engine/internal/world"
	"mtg-engine/model"
)

// offeringHelpers returns the payment with the permanents player p may tap rather than pay mana of the spell ([Helpers]), if it lets them.
func offeringHelpers(w *world.State, p model.PlayerID, pay payment.Payment) payment.Payment {
	if pay.TappingAbilities() == (payment.Tapping{}) {
		return pay
	}
	return pay.Offering(Helpers(w, p, pay.TappingAbilities()))
}

// Helpers returns the permanents player p may tap rather than pay mana of a spell with those abilities, among the untapped ones they control:
// the creatures to convoke it (702.51a), summoning sick or not, as tapping them so is no {T} ability (302.6), and the artifacts to improvise it (702.126a).
func Helpers(w *world.State, p model.PlayerID, t payment.Tapping) []payment.Helper {
	var helpers []payment.Helper
	for _, id := range w.Battlefield() {
		if w.Controller(id) != p || w.Objects.Object(id).Tapped() {
			continue
		}
		switch c := w.Characteristics(id); {
		case t.Convoke && c.Types.Has(model.CardTypeCreature):
			helpers = append(helpers, payment.Helper{Permanent: id, Colors: c.Colors, Convokes: true})
		case t.Improvise && c.Types.Has(model.CardTypeArtifact):
			helpers = append(helpers, payment.Helper{Permanent: id})
		}
	}
	return helpers
}

// canPayTapping is [canPayReserving] of a cost whose mana tapping the helpers may pay too, with the value x announced for X. A helper that is no source
// is tapped for whatever it can pay, as that uses up nothing; a source is also tried tapped, unless its free mana does all that tapping it would ([paysAsWell]).
func canPayTapping(pool funds, pay payment.Payment, x int, allows allowance, sources []manaSource, limit tapLimit) bool {
	var either []payment.Helper
	// left is the payments the helpers that are no source leave, one for each way of sharing the mana among them.
	left := []payment.Payment{pay}
	for _, h := range pay.Helpers() {
		if i := sourceOf(sources, h.Permanent); i >= 0 {
			if !paysAsWell(sources[i], h) {
				either = append(either, h)
			}
			continue
		}
		left = tapping(left, h, x)
	}
	return slices.ContainsFunc(left, func(pay payment.Payment) bool {
		return canPayTappingSome(pool, pay, x, allows, sources, limit, either)
	})
}

// paysAsWell reports whether the source's free ways of adding mana ([manaOption.free]) that deal no damage, which the life the cost has its controller pay may leave no room for, pay all that tapping it as the helper would: mana of each of its colors, and some mana.
func paysAsWell(s manaSource, h payment.Helper) bool {
	var free model.Mana
	for _, o := range s.options {
		if o.free() && o.damage == 0 {
			free.Add(o.mana)
		}
	}
	for color := range free {
		if h.Colors.Has(model.Color(color)) && free[color] == 0 {
			return false
		}
	}
	return free != (model.Mana{})
}

// tapping returns the payments with the helper tapped for each mana it could pay, one of each that leave the same mana to pay, and those it can't help as they are.
func tapping(payments []payment.Payment, h payment.Helper, x int) []payment.Payment {
	type rest struct {
		mana    model.ManaCost
		colored model.Mana
	}
	var tapped []payment.Payment
	var seen []rest
	for _, pay := range payments {
		taps := pay.TapsBy(h, x)
		if len(taps) == 0 {
			tapped = append(tapped, pay)
		}
		for _, t := range taps {
			next := pay.Tap(t)
			r := rest{mana: next.Mana(x), colored: next.ColorsTapped()}
			if !slices.Contains(seen, r) {
				seen, tapped = append(seen, r), append(tapped, next)
			}
		}
	}
	return tapped
}

// canPayTappingSome reports whether the cost can be paid, with some of the sources tapped as helpers rather than for mana.
func canPayTappingSome(pool funds, pay payment.Payment, x int, allows allowance, sources []manaSource, limit tapLimit, either []payment.Helper) bool {
	if canPayReserving(pool, pay.Mana(x), allows, sources, limit) {
		return true
	}
	for n, h := range either {
		i := sourceOf(sources, h.Permanent)
		for _, t := range pay.TapsBy(h, x) {
			if canPayTappingSome(pool, pay.Tap(t), x, allows, slices.Delete(slices.Clone(sources), i, i+1), limit.tapping(h.Permanent), either[n+1:]) {
				return true
			}
		}
	}
	return false
}

// announceTaps has player p announce which permanents they tap rather than pay mana of a spell with convoke or improvise (702.51a, 702.126a), and which mana each pays,
// after what they announce of the cost (601.2b) and before they activate mana abilities (601.2g), and returns the payment as they announced it, which taps them
// with the rest of the cost (601.2h). They choose one permanent and its mana at a time, among those that leave the cost payable, and must choose one while it isn't
// payable without, so that engine.DefaultChooser announces a legal way if there is one.
func announceTaps(w *world.State, g Asks, p model.PlayerID, id model.ObjectID, pay payment.Payment, x int, sources []manaSource) payment.Payment {
	life := rules.PayableLife(w, w.Players, p)
	payable := func(tapped payment.Payment) bool {
		usable := usableSources(w, p, sources, id, tapped)
		return canPayAnyWay(fundsFor(w, p, tapped.Use(), usable), tapped, x, allowing(life), usable, tapLimit{})
	}
	action := model.ActionImprovise
	if pay.TappingAbilities().Convoke {
		action = model.ActionConvoke
	}
	for {
		var taps []payment.Tap
		var options []choices.Option
		for _, h := range inTappingOrder(pay.Helpers(), sources) {
			for _, t := range pay.TapsBy(h, x) {
				if payable(pay.Tap(t)) {
					taps = append(taps, t)
					options = append(options, choices.Option{Kind: choices.OptionKindObject, Object: t.Permanent, Color: t.Pays})
				}
			}
		}
		if len(options) == 0 {
			break
		}
		least := 0
		if !payable(pay.Offering(nil)) {
			least = 1
		}
		chosen := g.Choose(choices.Choice{Player: p, Object: id, Purpose: model.Purpose{Action: action}, Options: options, Least: least, Most: 1})
		if len(chosen) == 0 {
			break
		}
		pay = pay.Tap(taps[slices.Index(options, chosen[0])])
	}
	return pay.Offering(nil)
}

// inTappingOrder returns the helpers in the order they are offered: those that are no source, then those with no free way of adding mana, then the rest.
func inTappingOrder(helpers []payment.Helper, sources []manaSource) []payment.Helper {
	rank := func(h payment.Helper) int {
		switch i := sourceOf(sources, h.Permanent); {
		case i < 0:
			return 0
		case !slices.ContainsFunc(sources[i].options, manaOption.free):
			return 1
		}
		return 2
	}
	return slices.SortedStableFunc(slices.Values(helpers), func(a, b payment.Helper) int { return rank(a) - rank(b) })
}

// sourceOf returns the index of the permanent among the sources, -1 if it is none.
func sourceOf(sources []manaSource, id model.ObjectID) int {
	return slices.IndexFunc(sources, func(s manaSource) bool { return s.id == id })
}
