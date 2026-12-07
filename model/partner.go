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

// PartnerWith is "partner with [name]" (702.124j), which is the designation only: the triggered ability it also represents is one of the card's [CopiableValues.Triggered].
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
			if b.Supertypes.Has(SupertypeLegendary) && b.Types.Has(CardTypeEnchantment) && b.Subtypes.Has(SubtypeBackground) {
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
