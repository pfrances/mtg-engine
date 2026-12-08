package model

// Keyword is a keyword ability (702); the catalog holds only the ones the engine applies.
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
	// KeywordFlash lets the spell be cast any time its controller could cast an instant (702.8).
	KeywordFlash
	// KeywordCompleated has the planeswalker enter with two fewer loyalty counters for each Phyrexian mana symbol of its cost its caster paid life for (702.150a).
	KeywordCompleated
	// KeywordEquip is "Equip [cost]" (702.6a), an activated ability: an [ActivatedAbility] says it is one, never a [KeywordSet].
	KeywordEquip
	// KeywordStation is the station ability (702.184a), an activated ability: an [ActivatedAbility] says it is one, never a [KeywordSet].
	KeywordStation
	// KeywordToxic is "toxic N" (702.164a), a static ability with a parameter: a [ParameterizedKeyword] says it is one, never a [KeywordSet].
	KeywordToxic
	// KeywordHexproofFrom is "hexproof from [quality]" (702.11d), a variant of hexproof with a parameter: a [ParameterizedKeyword] says it is one, never a [KeywordSet].
	KeywordHexproofFrom
	// KeywordWard is "Ward [cost]" (702.21a), a triggered ability: a [TriggeredAbility] says it is one, never a [KeywordSet].
	KeywordWard
)

// Listed reports whether each instance of the keyword is an entry of a list of abilities (113.2c, 702.1): an activated or triggered keyword, or a static one with a parameter,
// each instance of which counts, where the bits of a [KeywordSet] would make them one. The Keywords of [CopiableValues] never hold one;
// those of an [Object] do, for each it has an instance of.
func (k Keyword) Listed() bool { return listedKeywords.Has(k) }

// listedKeywords are the keywords that are [Keyword.Listed].
const listedKeywords KeywordSet = 1<<KeywordEquip | 1<<KeywordStation | 1<<KeywordToxic | 1<<KeywordHexproofFrom | 1<<KeywordWard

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

// Has reports whether the set holds the keyword, its bit alone: an object with hexproof from has hexproof for a filter ([ObjectFilter.Matches]), not for Has (702.11e).
func (s KeywordSet) Has(k Keyword) bool { return s&(1<<k) != 0 }

// WithVariants returns the set with the variants of its keywords, hexproof → hexproof from: an effect that causes an object to lose hexproof removes hexproof from too (702.11e).
// withBases goes the other way.
func (s KeywordSet) WithVariants() KeywordSet {
	if s.Has(KeywordHexproof) {
		s |= 1 << KeywordHexproofFrom
	}
	return s
}

// withBases returns the set with the keyword each of its variants is a variant of, hexproof from → hexproof: an effect that looks for hexproof finds "hexproof from [quality]" (702.11d-e).
// [KeywordSet.WithVariants] goes the other way.
func (s KeywordSet) withBases() KeywordSet {
	if s.Has(KeywordHexproofFrom) {
		s |= 1 << KeywordHexproof
	}
	return s
}

// Restriction is a static ability that restricts how a creature blocks or is blocked (509.1b), or whether a spell can be countered (113.6g), other than a keyword's; the catalog holds only the ones the engine applies.
type Restriction int

const (
	// RestrictionCantBeBlocked is "[this] can't be blocked".
	RestrictionCantBeBlocked Restriction = iota + 1
	// RestrictionCantBlock is "[this] can't block".
	RestrictionCantBlock
	// RestrictionCantBeCountered is "this spell can't be countered".
	RestrictionCantBeCountered
)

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
