package model

import "errors"

// ActivatedAbility is an activated ability (113.3b, 602.1), "[Cost]: [Effect]", which isn't a mana ability (605.1a): its object's controller, or its owner if it has none,
// activates it by putting it on the stack and paying its cost (602.2), and it does what Effect says as it resolves.
type ActivatedAbility struct {
	Cost Cost
	// CostChange is "This ability costs {N} less (or more) to activate for each ..." (602.2b, 601.2f), counted as the total cost is determined; You is the player who activates it.
	// It has a LeastMana only with a reduction, which no check of the card says. nil for none.
	CostChange func(View) CostChange
	// SorcerySpeed reports whether it reads "Activate only as a sorcery" (602.5d).
	SorcerySpeed bool
	// Loyalty reports whether it is a loyalty ability (606.2): its cost is putting loyalty counters on its permanent or removing them (606.4), and its controller may activate
	// it only as a sorcery and only if none of that permanent's loyalty abilities has been activated that turn (606.3). See [LoyaltyAbility].
	Loyalty bool
	// Condition is what it takes to activate it, "Activate only if ..." or "Activate only during ..." (602.5b); nil for no condition. You is the player who would activate it.
	Condition func(View) bool
	// OncePerTurn reports whether it reads "Activate only once each turn" (602.5b): that instance of the ability, on that object, whoever controls it.
	OncePerTurn bool
	Effect      Effect
	// FromGraveyard reports whether its effect moves its card out of its owner's graveyard, "Return this card from your graveyard to the battlefield",
	// so that it functions there alone (113.6m).
	FromGraveyard bool
	// Keyword is the keyword ability it is (702.1): [KeywordCrew], [KeywordCycling], [KeywordEquip], [KeywordStation], [KeywordUnearth]; 0 for none.
	Keyword Keyword
}

// LoyaltyAbility returns the loyalty ability "[+N]: [Effect]" or "[−N]: [Effect]" (606.2), whose cost puts N loyalty counters on its permanent or removes N from it (606.4);
// a change of 0 is "0: [Effect]". A loyalty ability with a negative cost can't be activated unless its permanent has at least that many loyalty counters on it (606.6).
func LoyaltyAbility(change int, effect Effect) ActivatedAbility {
	a := ActivatedAbility{Loyalty: true, Effect: effect}
	switch {
	case change > 0:
		a.Cost.PutCounters = CounterCost{Kind: CounterKindLoyalty, N: change}
	case change < 0:
		a.Cost.RemoveCounters = CounterCost{Kind: CounterKindLoyalty, N: -change}
	}
	return a
}

// Zones returns the zones it functions in when the abilities of its object usually function elsewhere, and none when it functions where they do.
// A cost payable in one zone alone has it function there (113.6j, 113.6m), as does an effect that moves its card out of one ([ActivatedAbility.FromGraveyard]).
func (a ActivatedAbility) Zones() ZoneSet {
	switch {
	case a.Cost.DiscardSelf:
		return NewZoneSet(ZoneHand)
	case a.Cost.ExileFromGraveyard, a.FromGraveyard:
		return NewZoneSet(ZoneGraveyard)
	}
	return 0
}

// Cycling returns "Cycling [cost]" (702.29a): "[Cost], Discard this card: Draw a card.", which functions only in a hand, as only there is its cost payable (113.6j).
func Cycling(cost Cost) ActivatedAbility {
	return cycling(cost, func(ctx Ctx) { ctx.Draw(1, ctx.You()) })
}

// Typecycling returns "[type]cycling [cost]": "[cost], Discard this card: Search your library for a [type] card, reveal it, and put it into your hand.
// Then shuffle your library" (702.29e), for the cards of the type. It is a cycling ability (702.29f), and carries [KeywordCycling].
func Typecycling(cost Cost, cards ObjectFilter) ActivatedAbility {
	return cycling(cost, func(ctx Ctx) {
		found := ctx.Search(ctx.You(), 1, cards)
		ctx.Reveal(found...)
		ctx.PutIntoHand(found...)
		ctx.Shuffle(ctx.You()) // 701.24a: even a search that finds nothing
	})
}

// cycling returns the cycling ability that costs the cost and discarding its card, and has the effect.
func cycling(cost Cost, effect func(Ctx)) ActivatedAbility {
	cost.DiscardSelf, cost.Cycling = true, true
	return ActivatedAbility{Cost: cost, Keyword: KeywordCycling, Effect: Do(effect)}
}

// check returns why it isn't an activated ability the engine can play, if it isn't.
func (a ActivatedAbility) check() error {
	if err := a.Effect.check(); err != nil {
		return err
	}
	if a.Cost.Choose != nil {
		return errors.New("an activated ability whose cost has its controller choose an object (#158)") // not played yet
	}
	if a.Cost.DiscardSelf && a.Cost.actsOnItsPermanent() {
		return errors.New("an activated ability whose cost discards its card, which only a card in a hand can pay, and acts on its permanent") // 701.9a, 113.6j
	}
	if a.Cost.ExileFromGraveyard && (a.Cost.DiscardSelf || a.Cost.actsOnItsPermanent()) {
		return errors.New("an activated ability whose cost exiles its card from a graveyard, which only a card there can pay, and discards it or acts on its permanent") // 701.13a, 113.6j
	}
	if a.FromGraveyard && (a.Cost.DiscardSelf || a.Cost.ExileFromGraveyard || a.Cost.actsOnItsPermanent()) {
		return errors.New("an ability that returns its card from a graveyard, whose cost discards or exiles it or acts on its permanent, which the card there can't pay") // 113.6m
	}
	if err := a.Cost.checkNamed(); err != nil {
		return err
	}
	if c := a.Cost.RemoveCountersAmong; c.N < 0 || c.N > 0 && c.Filter == nil {
		return errors.New("a cost that removes a number of counters from among permanents without saying which") // the engine reads the counters of the permanents the filter matches
	}
	return nil
}
