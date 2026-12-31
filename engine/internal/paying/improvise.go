package paying

import (
	"slices"

	"mtg-engine/engine/choices"
	"mtg-engine/engine/internal/payment"
	"mtg-engine/engine/internal/rules"
	"mtg-engine/engine/internal/world"
	"mtg-engine/model"
)

// offeringArtifacts returns the payment with the artifacts player p may tap to improvise it ([ImprovisableArtifacts]), if it improvises.
func offeringArtifacts(w *world.State, p model.PlayerID, pay payment.Payment) payment.Payment {
	if !pay.Improvises() {
		return pay
	}
	return pay.OfferingToImprovise(ImprovisableArtifacts(w, p))
}

// ImprovisableArtifacts returns the artifacts player p may tap to improvise a spell, the untapped ones they control (702.126a).
func ImprovisableArtifacts(w *world.State, p model.PlayerID) []model.ObjectID {
	var artifacts []model.ObjectID
	for _, id := range w.Battlefield() {
		if w.Controller(id) == p && !w.Objects.Object(id).Tapped() && w.Characteristics(id).Types.Has(model.CardTypeArtifact) {
			artifacts = append(artifacts, id)
		}
	}
	return artifacts
}

// canPayImprovising is [canPayReserving] of a cost whose generic mana tapping the artifacts may pay too (702.126a): an artifact that is no source is tapped for it,
// as that uses up nothing; one with a free way of adding mana ([manaOption.free]) is not, as that mana pays a generic mana as well; the others are tried both ways.
func canPayImprovising(pool funds, mana model.ManaCost, allows allowance, sources []manaSource, limit tapLimit, artifacts []model.ObjectID) bool {
	var either []model.ObjectID
	for _, id := range artifacts {
		switch i := sourceOf(sources, id); {
		case i < 0 && mana.Generic > 0:
			mana.Generic--
		case i >= 0 && !slices.ContainsFunc(sources[i].options, manaOption.free):
			either = append(either, id)
		}
	}
	return canPayTappingSome(pool, mana, allows, sources, limit, either)
}

// canPayTappingSome reports whether the cost can be paid, with some of the sources tapped to improvise rather than for mana.
func canPayTappingSome(pool funds, mana model.ManaCost, allows allowance, sources []manaSource, limit tapLimit, either []model.ObjectID) bool {
	if canPayReserving(pool, mana, allows, sources, limit) {
		return true
	}
	if mana.Generic == 0 {
		return false
	}
	mana.Generic--
	for n, id := range either {
		i := sourceOf(sources, id)
		if canPayTappingSome(pool, mana, allows, slices.Delete(slices.Clone(sources), i, i+1), limit.tapping(id), either[n+1:]) {
			return true
		}
	}
	return false
}

// announceImprovise has player p announce which artifacts they tap to pay generic mana of a spell with improvise (702.126a), after what they announce of the cost (601.2b)
// and before they activate mana abilities (601.2g), and returns the payment as they announced it, which taps them with the rest of the cost (601.2h).
// Only artifacts whose tapping leaves the cost payable are offered, those that are no source first, then those with no free way of adding mana,
// and the least they may tap is the first of those that leave it payable, so that engine.DefaultChooser announces a legal way if there is one.
func announceImprovise(w *world.State, g Asks, p model.PlayerID, id model.ObjectID, pay payment.Payment, x int, sources []manaSource) payment.Payment {
	artifacts := pay.Improvisable()
	announced := pay.OfferingToImprovise(nil)
	if len(artifacts) == 0 || pay.Mana(x).Generic <= 0 {
		return announced
	}
	life := rules.PayableLife(w, w.Players, p)
	payable := func(improvising payment.Payment) bool {
		usable := usableSources(w, p, sources, id, improvising)
		return canPayAnyWay(fundsFor(w, p, improvising.Use(), usable), improvising, x, allowing(life), usable, tapLimit{})
	}
	var options []choices.Option
	for _, artifact := range inImprovisingOrder(artifacts, sources) {
		if payable(pay.Improvise(artifact)) {
			options = append(options, choices.Option{Kind: choices.OptionKindObject, Object: artifact})
		}
	}
	most := min(pay.Mana(x).Generic, len(options))
	if most == 0 {
		return announced
	}
	least := 0
	for first := announced; least < most && !payable(first); least++ {
		first = first.Improvise(options[least].Object)
	}
	chosen := g.Choose(choices.Choice{Player: p, Object: id, Purpose: model.Purpose{Action: model.ActionImprovise}, Options: options, Least: least, Most: most})
	for _, c := range chosen {
		announced = announced.Improvise(c.Object)
	}
	return announced
}

// inImprovisingOrder returns the artifacts in the order they are offered: those that are no source, then those with no free way of adding mana, then the rest.
func inImprovisingOrder(artifacts []model.ObjectID, sources []manaSource) []model.ObjectID {
	rank := func(id model.ObjectID) int {
		switch i := sourceOf(sources, id); {
		case i < 0:
			return 0
		case !slices.ContainsFunc(sources[i].options, manaOption.free):
			return 1
		}
		return 2
	}
	return slices.SortedStableFunc(slices.Values(artifacts), func(a, b model.ObjectID) int { return rank(a) - rank(b) })
}

// sourceOf returns the index of the permanent among the sources, -1 if it is none.
func sourceOf(sources []manaSource, id model.ObjectID) int {
	return slices.IndexFunc(sources, func(s manaSource) bool { return s.id == id })
}
