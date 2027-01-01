package model

import "slices"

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

// GiftPromised is the condition of the linked abilities of a permanent with gift: its gift cost was paid (702.174b).
func GiftPromised(v View, _ List[EnteredZone]) bool {
	return v.Object(v.Source()).OptionalPaid.Gift != GiftNone
}

// IfGiftPromised returns the targets of the part of a spell that applies only if the gift was promised: they are chosen only then (702.174m).
func IfGiftPromised[R any](t Targets[R]) Targets[R] {
	t.instance.ifGiftPromised = true
	return t
}

// NeedsGift reports whether the targets are chosen only if the gift was promised ([IfGiftPromised]).
func (t TargetInstance) NeedsGift() bool { return t.ifGiftPromised }

// WithoutGift returns what is announced for a spell whose gift isn't promised: none of the targets that need it (702.174m).
func (a Announcement) WithoutGift() Announcement {
	a.Modes = slices.Clone(a.Modes)
	for i := range a.Modes {
		targets := slices.Clone(a.Modes[i].Targets)
		for j := range targets {
			if targets[j].NeedsGift() {
				targets[j].least, targets[j].most = count{}, count{}
			}
		}
		a.Modes[i].Targets = targets
	}
	return a
}

// GiftEnters returns the triggered ability a permanent with gift has (702.174b), whose words are "When this permanent enters, if its gift cost was paid, [effect]".
func GiftEnters(g Gift) TriggeredAbility {
	enters := Enters(This()).If(GiftPromised)
	return Whenever(enters, Do(func(ctx Ctx) { GiveGift(ctx, g, ctx.Object(ctx.Source()).OptionalPaid.GiftTo) }))
}

// GiveGift has the chosen player receive the gift (702.174e).
func GiveGift(ctx Ctx, g Gift, chosen PlayerID) {
	switch g {
	case GiftNone:
	case GiftACard:
		ctx.Draw(1, chosen)
	}
}
