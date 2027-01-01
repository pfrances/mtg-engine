package model

import "slices"

// PairRuleBroken returns the rule two cards that each can be a commander break as the two commanders of a player, "" if a partner ability lets them be (702.124a):
// one of them has a partner ability whose requirements both meet, and a card with several may use any one of them (702.124g).
// It is 702.124k when either is a legendary Background enchantment card or has "choose a Background", which that rule restricts to each other;
// 702.124j when both have "partner with" and don't name each other; 702.124f when both have partner abilities and not the same one, which can't be combined; 702.124a otherwise.
func PairRuleBroken(a, b CopiableValues) string {
	switch {
	case partnersWith(a, b) || partnersWith(b, a):
		return ""
	case a.isLegendaryBackground() || b.isLegendaryBackground() || hasPartner(a, ChooseABackground()) || hasPartner(b, ChooseABackground()):
		return "702.124k"
	case hasKind(a, PartnerKindPartnerWith) && hasKind(b, PartnerKindPartnerWith):
		return "702.124j"
	case len(a.Partners) > 0 && len(b.Partners) > 0 && !slices.ContainsFunc(a.Partners, func(x PartnerAbility) bool { return hasPartner(b, x) }):
		return "702.124f"
	}
	return "702.124a"
}

// partnersWith reports whether a has a partner ability that b meets as the other commander.
func partnersWith(a, b CopiableValues) bool {
	for _, ability := range a.Partners {
		switch ability.Kind {
		case PartnerKindPartner, PartnerKindPartnerDash:
			// 702.124h, 702.124i: each has the same ability.
			if hasPartner(b, ability) {
				return true
			}
		case PartnerKindPartnerWith:
			// 702.124j: each has a "partner with [name]" ability with the other's name.
			if ability.Text == b.Name && hasPartner(b, PartnerWith(a.Name)) {
				return true
			}
		case PartnerKindChooseABackground:
			// 702.124k: the other is a legendary Background enchantment card.
			if b.isLegendaryBackground() {
				return true
			}
		case PartnerKindDoctorsCompanion:
			// 702.124m: the other is a legendary Time Lord Doctor creature card that has no other creature types.
			if b.Supertypes.Has(SupertypeLegendary) && b.Types.Has(CardTypeCreature) && b.Subtypes.Len() == 2 && b.Subtypes.Has(SubtypeTimeLord) && b.Subtypes.Has(SubtypeDoctor) {
				return true
			}
		}
	}
	return false
}

func hasPartner(v CopiableValues, ability PartnerAbility) bool {
	return slices.Contains(v.Partners, ability)
}

func hasKind(v CopiableValues, kind PartnerKind) bool {
	return slices.ContainsFunc(v.Partners, func(a PartnerAbility) bool { return a.Kind == kind })
}
