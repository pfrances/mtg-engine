package model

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
