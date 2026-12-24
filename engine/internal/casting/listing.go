package casting

import (
	"mtg-engine/engine/internal/payment"
	"mtg-engine/engine/internal/rules"
	"mtg-engine/engine/spellcast"
	"mtg-engine/internal/cardtext"
	"mtg-engine/model"
)

// Listing is what listing what a player can do with their cards reads once: the context of each card they might cast or play from where it is,
// which the lands it may be played as and the spells it may be cast as share, so that its characteristics as a spell are read once (601.3, 116.2a).
type Listing struct {
	cards []castCtx
}

// List returns the listing of the cards player p might cast from where they are, under the rules in force among the effects, which the cards share.
func (c *Casting) List(g interface {
	views
	zoneListing
}, p model.PlayerID, effects []rules.Effect) Listing {
	shared := c.castingRulesIn(g, effects)
	game := g.View(0, p)
	ids := c.castable(g, p)
	cards := make([]castCtx, len(ids))
	for i, id := range ids {
		cards[i] = castCtx{p: p, id: id, shared: shared, game: game}
	}
	return Listing{cards: cards}
}

// Lands visits each face of a card listed that the player may play as a land, but for the timing and the land drop (116.2a, 712.9).
func (c *Casting) Lands(g landListing, l Listing, visit func(id model.ObjectID, face model.Form)) {
	for i := range l.cards { // a land is played from where it may be cast from, when a rule lets them (116.2a)
		for _, face := range c.landFaces(g, &l.cards[i]) {
			visit(l.cards[i].id, face)
		}
	}
}

// Offer is a spell the player may begin to cast (601.3), with the cost it would have as the game is now.
type Offer struct {
	Object   model.ObjectID
	Proposal spellcast.Proposal
	// Cost is the total cost with the cheapest value of X, before any mode or target is chosen (601.2f).
	Cost cardtext.Cost
	// Payable reports whether the player could pay Cost with what affords says (601.2g, 609.4b).
	Payable bool
}

// Spells visits each way a card listed may be begun to be cast, with its cost and whether affords (paying.Affording) says they can pay it.
func (c *Casting) Spells(g interface {
	beginning
	costDetermining
}, l Listing, affords func(id model.ObjectID, pay payment.Payment, x int) bool, visit func(Offer)) {
	for i := range l.cards {
		cc := &l.cards[i]
		candidates, _ := c.canBegin(g, cc)
		for _, cand := range candidates {
			cand.x = cand.xs.Min() // the cheapest value of X, whose cost the offer shows
			cost, spell, _ := c.costToCast(g, cc, cand)
			visit(Offer{Object: cc.id, Proposal: cand.Proposal, Cost: cost, Payable: c.canAffordCast(g, cc, cand, cost, spell, affords)})
		}
	}
}
