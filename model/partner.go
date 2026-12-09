package model

import "slices"

// PartnerKind is which of the partner abilities (702.124a) an ability is.
type PartnerKind int

const (
	// PartnerKindPartner is "partner" (702.124h).
	PartnerKindPartner PartnerKind = iota + 1
	// PartnerKindPartnerDash is "partner—[text]" (702.124i): "partner—Friends forever".
	PartnerKindPartnerDash
	// PartnerKindPartnerWith is "partner with [name]" (702.124j).
	PartnerKindPartnerWith
	// PartnerKindChooseABackground is "choose a Background" (702.124k).
	PartnerKindChooseABackground
	// PartnerKindDoctorsCompanion is "Doctor's companion" (702.124m).
	PartnerKindDoctorsCompanion
)

// SubtypeBackground is the enchantment subtype of the cards a "choose a Background" commander is paired with (702.124k).
const SubtypeBackground = "Background"

// SubtypeTimeLord and SubtypeDoctor are the creature subtypes of the cards a "Doctor's companion" commander is paired with (702.124m).
const (
	SubtypeTimeLord = "Time Lord"
	SubtypeDoctor   = "Doctor"
)

// PartnerAbility is a partner ability a card has (702.124a): it modifies the rules for deck construction and functions before the game begins.
// Different partner abilities are distinct and can't be combined (702.124f).
type PartnerAbility struct {
	Kind PartnerKind
	// Text is the [text] of "partner—[text]", and the [name] of "partner with [name]"; "" for the others.
	Text string
}

// Partner is "partner" (702.124h).
func Partner() PartnerAbility { return PartnerAbility{Kind: PartnerKindPartner} }

// PartnerDash is "partner—[text]" (702.124i).
func PartnerDash(text string) PartnerAbility {
	return PartnerAbility{Kind: PartnerKindPartnerDash, Text: text}
}

// PartnerWith is "partner with [name]" (702.124j), which is the designation only: the triggered ability it also represents is one of the card's [CopiableValues].Abilities.
func PartnerWith(name string) PartnerAbility {
	return PartnerAbility{Kind: PartnerKindPartnerWith, Text: name}
}

// ChooseABackground is "choose a Background" (702.124k).
func ChooseABackground() PartnerAbility { return PartnerAbility{Kind: PartnerKindChooseABackground} }

// DoctorsCompanion is "Doctor's companion" (702.124m).
func DoctorsCompanion() PartnerAbility { return PartnerAbility{Kind: PartnerKindDoctorsCompanion} }

// CanBeCommandersTogether reports whether two cards, as their copiable values print them, may be designated as the two commanders of a player (702.124a):
// one of them has a partner ability whose requirements both meet. A card with several may use any one of them (702.124g).
// It says nothing of whether each is a legendary card that may be a commander at all (903.3), which the caller checks.
func CanBeCommandersTogether(a, b CopiableValues) bool {
	return partnersWith(a, b) || partnersWith(b, a)
}

// PairRuleBroken returns the rule two cards that each can be a commander break as the two commanders of a player, "" if a partner ability lets them be ([CanBeCommandersTogether]).
// It is 702.124k when either is a legendary Background enchantment card or has "choose a Background", which that rule restricts to each other;
// 702.124j when both have "partner with" and don't name each other; 702.124f when both have partner abilities and not the same one, which can't be combined; 702.124a otherwise.
func PairRuleBroken(a, b CopiableValues) string {
	switch {
	case CanBeCommandersTogether(a, b):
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
