package casting

import (
	"slices"

	"mtg-engine/engine/choices"
	"mtg-engine/engine/internal/layers"
	"mtg-engine/engine/internal/objects"
	"mtg-engine/engine/internal/payment"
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

// spellAnnouncing is what having the player choose the modes, the targets, the divisions and what the total cost names of a spell asks (601.2b-d).
type spellAnnouncing interface {
	spellReading
	TargetingIn(c layers.Characteristics) objects.OnStack
	SpellOptions(a model.Announcement, source model.ObjectID, as layers.ObjectState, you model.PlayerID, x int) choices.Options
	ChooseAnnounced(id model.ObjectID, o choices.Options, p model.PlayerID) (modes []int, targets [][]model.Target, division [][]int, ok bool)
	AnnounceNamedToPay(p model.PlayerID, id model.ObjectID, pay payment.Payment, x int, about model.ObjectID) []model.ObjectID
}

// announcementAsking is what having the player announce every choice of a spell asks (601.2b-d).
type announcementAsking interface {
	payableChecking
	spellAnnouncing
	choiceAsking
	xListing
	ChooseX(p model.PlayerID, id model.ObjectID, values []int, least int) int
}

// ask has the player announce, in this order, how many times they pay the cost paid any number of times, the value of X, the modes, the targets and their divisions,
// then what they name for the total cost (601.2b-d, 601.2f). X is chosen before the modes and targets, as those that are legal may depend on it:
// with priority, among every value the rules allow up to the most they could pay ([Casting.announceableX]), a cast they then can't pay being reversed (601.2e, 734.1);
// during a resolution, among the values they can pay ([Casting.payableX], 608.2d).
// ok is false if fewer modes can be chosen than the spell requires; what was announced before the modes is kept.
func (c *Casting) ask(g announcementAsking, a announcement) (announced spellcast.Announced, ok bool) {
	cc, cand := a.cc, a.cand
	p, id := cc.p, cc.id
	announced.Times = c.chooseTimes(g, cc, cand, a.about)
	var values []int
	if cc.duringResolution() {
		values = c.payableX(g, cc, a.proposal)
	} else {
		values = c.announceableX(g, cc, a.proposal)
	}
	announced.X = g.ChooseX(p, a.about, values, cand.xs.Min())
	asked, options := c.announcing(g, cc, cand.Way, announced.X)
	modes, targets, division, ok := g.ChooseAnnounced(id, options, p)
	if !ok {
		return announced, false
	}
	if asked.Modal {
		announced.Modes = modes
	}
	announced.Targets, announced.Division = targets, division
	cc.modes, cc.targets = modes, slices.Concat(targets...) // the total cost may depend on them (601.2f)
	cand.x, cand.times = announced.X, announced.Times
	total, spell, _ := c.costToCast(g, cc, cand)
	announced.Paid = g.AnnounceNamedToPay(p, id, c.payable(g, cc, total, spell, cand), announced.X, a.about)
	return announced, true
}

// announcing returns what the card announces as the spell cast that way, with that X, and what can be chosen for it (601.2b-c).
func (c *Casting) announcing(g spellAnnouncing, cc *castCtx, way spellcast.Way, x int) (model.Announcement, choices.Options) {
	asked := g.TargetingIn(c.castAs(g, cc, way)).Announcement(nil)
	return asked, g.SpellOptions(asked, cc.id, c.castState(g, cc.id, cc.p, way), cc.p, x)
}
