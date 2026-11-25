package model

import (
	"errors"
	"fmt"
)

// Keyword is a keyword ability (702.1), which the keyword says all of: "flying". One with a number or a quality has a type of its own, as [Toxic].
// The list holds only the ones the engine applies.
type Keyword int

const (
	// KeywordInfect has the object deal its damage as poison counters to players and as -1/-1 counters to creatures (702.90).
	KeywordInfect Keyword = iota + 1
	// KeywordFlying has the creature blocked only by creatures with flying or reach (702.9).
	KeywordFlying
	// KeywordReach lets the creature block creatures with flying (702.17).
	KeywordReach
	// KeywordVigilance has the creature attack without tapping (702.20).
	KeywordVigilance
	// KeywordDeathtouch makes any damage the object deals to a creature destroy it (702.2).
	KeywordDeathtouch
	// KeywordLifelink has its controller gain as much life as the damage the object deals (702.15).
	KeywordLifelink
	// KeywordHaste lets the creature attack and pay {T} costs even if its controller hasn't controlled it since their most recent turn began (702.10).
	KeywordHaste
	// KeywordFirstStrike has the creature deal its combat damage in a combat damage step of its own, before creatures without first strike (702.7).
	KeywordFirstStrike
	// KeywordDoubleStrike has the creature deal its combat damage both in the combat damage step of creatures with first strike and in the regular one (702.4).
	KeywordDoubleStrike
	// KeywordTrample lets the blocked creature assign the combat damage beyond what is lethal to its blockers to the player it attacks (702.19).
	KeywordTrample
	// KeywordMenace has the creature blocked only by two or more creatures (702.111).
	KeywordMenace
	// KeywordHexproof keeps the permanent from being the target of spells or abilities its controller's opponents control (702.11).
	KeywordHexproof
	// KeywordShroud keeps the permanent from being the target of any spell or ability (702.18).
	KeywordShroud
	// KeywordIndestructible keeps the permanent from being destroyed (702.12).
	KeywordIndestructible
	// KeywordToxic is what every [Toxic] ability has, whatever its number: "with toxic" (702.1d, 702.164). It isn't an ability by itself.
	KeywordToxic
)

// Category returns the category of the ability, static for every keyword of the list: 702.11a for hexproof, say.
func (k Keyword) Category() AbilityCategory { return AbilityCategoryStatic }

// Toxic is the keyword ability "toxic N", the number being N (702.164a).
type Toxic int

// Category returns the category of the ability (702.164a).
func (n Toxic) Category() AbilityCategory { return AbilityCategoryStatic }

// keywordOf returns the keyword of a keyword ability; 0 for another ability.
func keywordOf(a Ability) Keyword {
	switch a := a.(type) {
	case Keyword:
		return a
	case Toxic:
		return KeywordToxic
	default:
		return 0
	}
}

func keywordsOf(abilities []Ability) KeywordSet {
	var s KeywordSet
	for _, a := range abilities {
		if k := keywordOf(a); k != 0 {
			s |= NewKeywordSet(k)
		}
	}
	return s
}

// toxicOf returns the total toxic value (702.164b).
func toxicOf(abilities []Ability) int {
	total := 0
	for _, a := range abilities {
		if n, ok := a.(Toxic); ok {
			total += int(n)
		}
	}
	return total
}

// KeywordSet is a set of keyword abilities; its zero value is the empty set.
type KeywordSet uint64

// NewKeywordSet returns the set of the keywords.
func NewKeywordSet(keywords ...Keyword) KeywordSet {
	var s KeywordSet
	for _, k := range keywords {
		s |= 1 << k
	}
	return s
}

// Has reports whether the set holds the keyword.
func (s KeywordSet) Has(k Keyword) bool { return s&(1<<k) != 0 }

// Restriction restricts how a creature blocks or is blocked (509.1b), which isn't a characteristic of it (109.3, 113.12); the list holds only the ones the engine applies.
type Restriction int

const (
	// RestrictionCantBeBlocked is "[this] can't be blocked".
	RestrictionCantBeBlocked Restriction = iota + 1
	// RestrictionCantBlock is "[this] can't block".
	RestrictionCantBlock
)

// CheckRestrictions returns why they aren't restrictions, if they aren't: there is none, or one isn't a restriction.
func CheckRestrictions(restrictions ...Restriction) error {
	if len(restrictions) == 0 {
		return errors.New("no restriction")
	}
	for _, r := range restrictions {
		if r < RestrictionCantBeBlocked || r > RestrictionCantBlock {
			return fmt.Errorf("restriction %d, which isn't one", int(r))
		}
	}
	return nil
}

// RestrictionSet is a set of restrictions; its zero value is the empty set.
type RestrictionSet uint16

// NewRestrictionSet returns the set of the restrictions.
func NewRestrictionSet(restrictions ...Restriction) RestrictionSet {
	var s RestrictionSet
	for _, r := range restrictions {
		s |= 1 << r
	}
	return s
}

// Has reports whether the set holds the restriction.
func (s RestrictionSet) Has(r Restriction) bool { return s&(1<<r) != 0 }
