package casting

import (
	"slices"

	"mtg-engine/engine/choices"
	"mtg-engine/engine/internal/world"
	"mtg-engine/engine/spellcast"
	"mtg-engine/model"
)

// announcement is a spell a player has begun to cast and announces the choices of (601.2b-d), with priority ([Casting.Perform])
// or as a spell or ability has them cast it while it resolves ([Casting.Choose], 608.2g).
type announcement struct {
	cc   *castCtx
	cand candidate // what they have begun to cast it as
	// proposal names what they may have begun to cast it as, whose values of X they are offered: with priority, the listed action's;
	// during a resolution, the one they chose among those the permission granted gives.
	proposal spellcast.Proposal
	// about is what the times, X and what is named for the cost are asked about: the spell or ability resolving, or else the card.
	// The modes, targets and divisions are the card's either way.
	about model.ObjectID
}

// ask has the player announce, in this order, the opponent they promise a gift, how many times they pay each cost paid any number of times, the value of X, the modes, the targets and their divisions,
// then what they name for the total cost (601.2b-d, 601.2f). X is chosen before the modes and targets, as those that are legal may depend on it:
// with priority, among every value the rules allow up to the most they could pay ([Casting.announceableX]), a cast they then can't pay being reversed (601.2e, 734.1);
// during a resolution, among the values they can pay ([Casting.payableX], 608.2d).
// ok is false if fewer modes can be chosen than the spell requires; what was announced before the modes is kept.
func (c *Casting) ask(w *world.State, g Asks, a announcement) (announced spellcast.Announced, ok bool) {
	cc, cand := a.cc, a.cand
	p, id := cc.p, cc.id
	announced.GiftTo = c.chooseGiftOpponent(w, g, cc, cand, a.about)
	announced.Times = c.chooseTimes(w, g, cc, cand, a.about)
	var values []int
	if cc.duringResolution() {
		values = c.payableX(w, g, cc, a.proposal)
	} else {
		values = c.announceableX(w, g, cc, a.proposal)
	}
	announced.X = g.ChooseX(p, a.about, values, cand.xs.Min())
	asked, options := c.announcing(w, g, cc, cand, announced.X)
	modes, targets, division, ok := g.ChooseAnnounced(id, options, p)
	if !ok {
		return announced, false
	}
	if asked.Modal {
		announced.Modes = modes
	}
	announced.Targets, announced.Division = targets, division
	cc.modes, cc.targets = modes, slices.Concat(targets...) // the total cost may depend on them (601.2f)
	cand.x = announced.X
	total, spell, _ := c.costToCast(w, cc, cand)
	announced.Paid = g.AnnounceNamedToPay(p, id, c.payable(w, cc, total, spell, cand), announced.X, a.about)
	return announced, true
}

// announcing returns what the card announces as the candidate, with that X, and what can be chosen for it (601.2b-c).
func (c *Casting) announcing(w *world.State, g Asks, cc *castCtx, cand candidate, x int) (model.Announcement, choices.Options) {
	asked := c.targetingAs(w, g, cc, cand.Way, cand.Optional).Announcement(nil)
	return asked, g.TargetOptions(asked, cc.id, c.castState(w, cc.id, cc.p, cand.Way), cc.p, x)
}
