package model

// Gift is what a gift ability promises an opponent (702.174a).
type Gift int

const (
	// GiftNone is no gift: none was promised.
	GiftNone Gift = iota
	// GiftACard is "Gift a card": the chosen player draws a card (702.174e).
	GiftACard
)

// Cost returns the gift ability's first: "As an additional cost to cast this spell, you may choose an opponent" (702.174a), an optional cost of the card.
func (g Gift) Cost() OptionalCost { return OptionalCost{Kind: OptionalCostKindGift, Gift: g} }
