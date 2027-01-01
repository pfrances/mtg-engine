package model

import (
	"fmt"
)

// Characteristics are the characteristics of an object other than its abilities (109.3).
type Characteristics struct {
	Name         string
	ManaCost     ManaCost
	Supertypes   SupertypeSet
	Types        TypeSet
	Subtypes     List[string]
	Keywords     KeywordSet
	Restrictions RestrictionSet
	// Power and Toughness are 0 both for what is 0 and for what has none, such as a noncreature permanent (208.3).
	Power     int
	Toughness int
	// Loyalty is the loyalty printed on a planeswalker card (209.1, 306.5a), which it enters the battlefield with that many loyalty counters (306.5b); 0 for another card.
	Loyalty int
	// ColorIndicator is the colors of its color indicator (204), which a face without a mana cost usually has: the back face of a nonmodal double-faced card.
	ColorIndicator Colors
}

// Layout is what kind of card it is by how its faces and sets of characteristics are laid out, which says what it may be cast as.
// The rules give each kind its own section and no word for all of them. Its constructor sets it; an import of card data (#117) chooses the constructor.
type Layout int

const (
	LayoutNormal           Layout = iota + 1 // one face, with only its normal characteristics
	LayoutSplit                              // a split card (709), never cast as itself (709.3)
	LayoutAdventurer                         // an adventurer card (716)
	LayoutPrototype                          // a prototype card (719)
	LayoutModalDoubleFaced                   // a modal double-faced card (712.1, 712.3)
	// LayoutNonmodalDoubleFaced is a nonmodal double-faced card (712.1, 712.2): its back face is cast only transformed (712.8a) and has its front face's mana value (712.6b, 712.6d).
	LayoutNonmodalDoubleFaced
)

// String returns the name the rules give the kind of card.
func (l Layout) String() string {
	switch l {
	case LayoutNormal:
		return "normal"
	case LayoutSplit:
		return "split"
	case LayoutAdventurer:
		return "adventurer"
	case LayoutPrototype:
		return "prototype"
	case LayoutModalDoubleFaced:
		return "modal double-faced"
	case LayoutNonmodalDoubleFaced:
		return "nonmodal double-faced"
	}
	return fmt.Sprintf("Layout(%d)", l)
}

// CastAsItself reports whether a card of the layout may be cast as itself: a split card is never, only as one of its halves, or both fused (709.3).
func (l Layout) CastAsItself() bool { return l != LayoutSplit }

// BackFaceTransformedOnly reports whether the back face of a card of the layout is cast only transformed, with its front face's mana value:
// that of a nonmodal double-faced card (712.8a, 712.6b).
func (l Layout) BackFaceTransformedOnly() bool { return l == LayoutNonmodalDoubleFaced }
