package casting

import (
	"slices"

	"mtg-engine/engine/choices"
	"mtg-engine/engine/internal/objects"
	"mtg-engine/engine/internal/world"
	"mtg-engine/engine/spellcast"
	"mtg-engine/internal/cardtext"
	"mtg-engine/model"
)

// gift returns what the candidate promises with its gift cost, [model.GiftNone] if it doesn't pay one (702.174a, 702.174k).
func gift(w *world.State, cand candidate) model.Gift {
	return giftAmong(w.Layers.Copiable(w, cand.id, cand.Way.Form), cand.Optional)
}

// giftAmong returns the gift of the optional costs of the face at the indices, [model.GiftNone] if none is a gift cost.
func giftAmong(def *cardtext.Face, optional []int) model.Gift {
	for _, i := range optional {
		if i < 0 || i >= len(def.OptionalCosts) {
			continue // [Casting.Options] reads them unchecked
		}
		if g := def.OptionalCosts[i].Gift; g != model.GiftNone {
			return g
		}
	}
	return model.GiftNone
}

// targetingAs returns what the card targets and does as the spell cast that way paying the optional costs: with a gift not promised, without the targets
// that need it (702.174m).
func (c *Casting) targetingAs(w *world.State, g Asks, cc *castCtx, way spellcast.Way, optional []int) objects.OnStack {
	targeting := g.TargetingIn(c.castAs(w, cc, way))
	def := w.Layers.Copiable(w, cc.id, way.Form)
	if giftAmong(def, onceCosts(def)) == model.GiftNone || giftAmong(def, optional) != model.GiftNone {
		return targeting
	}
	return withoutGift{targeting}
}

// withoutGift is what a spell with a gift not promised targets and does.
type withoutGift struct{ objects.OnStack }

// Announcement returns what is announced for it (702.174m).
func (s withoutGift) Announcement(t *model.Triggering) model.Announcement {
	return s.OnStack.Announcement(t).WithoutGift()
}

// opponentsOf returns the opponents of the player still in the game, in seat order.
func opponentsOf(w *world.State, p model.PlayerID) []model.PlayerID {
	var opponents []model.PlayerID
	for q := range w.Players.Count() {
		if q != p && w.InGame(q) {
			opponents = append(opponents, q)
		}
	}
	return opponents
}

// chooseGiftOpponent has the player of the context choose the opponent they promise the gift of the candidate to, if it promises one, asked about the object
// (601.2b, 702.174a).
func (c *Casting) chooseGiftOpponent(w *world.State, g Asks, cc *castCtx, cand candidate, object model.ObjectID) model.PlayerID {
	if gift(w, cand) == model.GiftNone {
		return 0
	}
	var options []choices.Option
	for _, q := range opponentsOf(w, cc.p) {
		options = append(options, choices.Option{Kind: choices.OptionKindPlayer, Player: q})
	}
	chosen := g.Choose(choices.Choice{Player: cc.p, Object: object, Purpose: model.Purpose{Action: model.ActionCast}, Options: options, Least: 1, Most: 1})
	return chosen[0].Player
}

// checkGift returns why the player can't promise the gift of the candidate to the player announced (702.174a).
func checkGift(w *world.State, cc *castCtx, cand candidate, announced spellcast.Announced) error {
	if gift(w, cand) != model.GiftNone && !slices.Contains(opponentsOf(w, cc.p), announced.GiftTo) {
		return refused(spellcast.StageCost, ErrNotAnOpponent)
	}
	return nil
}
