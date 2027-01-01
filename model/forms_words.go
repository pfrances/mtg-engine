package model

import (
	"fmt"
)

// A choice of which of its card's characteristics a spell has, made as it is proposed (709.3, 712.8b, 716.3, 719.3), is a form the card may be cast in.
// Only the form is evaluated to see whether the card can be cast (601.3e), and the spell, and the permanent it becomes, have it.

// Form is which of its card's sets of characteristics a spell or permanent has (601.3e), identified by its place on the card, never by a printed name.
// The rules have no one word for these: they are its normal characteristics (716.2, 719.2), a half (709.3), both halves fused (709.4d), the alternative
// characteristics of an Adventure or a prototype (716.2, 719.2), or the back face (712.6). The zero value is the normal ones, which every object has unless
// something gives it another.
// The order of declaration is the order a player is offered forms in (Casting.chooseForm, in engine/internal/casting): reordering it changes seeded games.
type Form int

const (
	// FormNormal is its normal characteristics: its front face up (712.8), a split card's two halves combined (709.4), which is never cast (709.3).
	FormNormal     Form = iota
	FormLeftHalf        // a split card's left half (709.3)
	FormRightHalf       // a split card's right half (709.3)
	FormFused           // a fused split spell, both halves combined, cast from the hand (702.102a, 709.4d)
	FormAdventure       // the alternative characteristics of an Adventure (716.2, 716.3)
	FormPrototyped      // the alternative characteristics of a prototype, cast prototyped (719.2, 719.3, 702.160a)
	FormBackFace        // the back face of a double-faced card, up (712.6b, 712.6d-e, 712.8a-b)
)

// String returns the form as the rules word it.
func (f Form) String() string {
	switch f {
	case FormNormal:
		return "normal"
	case FormLeftHalf:
		return "left half"
	case FormRightHalf:
		return "right half"
	case FormFused:
		return "fused"
	case FormAdventure:
		return "Adventure"
	case FormPrototyped:
		return "prototyped"
	case FormBackFace:
		return "back face"
	}
	return fmt.Sprintf("Form(%d)", f)
}
