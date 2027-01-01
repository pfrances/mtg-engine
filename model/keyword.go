package model

import (
	"iter"
	"math/bits"
)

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
	// KeywordShadow has the creature blocked only by creatures with shadow, and block only creatures with shadow (702.28).
	KeywordShadow
	// KeywordCycling is "Cycling [cost]" (702.29a), an activated ability: an [ActivatedAbility] says it is one, never a [KeywordSet].
	KeywordCycling
	// KeywordProtection is "protection from [quality]" (702.16a), a static ability with a parameter: a [ParameterizedKeyword] says it is one, never a [KeywordSet].
	KeywordProtection
	// KeywordDefender keeps the creature from attacking (702.3).
	KeywordDefender
	// KeywordUnearth is "Unearth [cost]" (702.84a), an activated ability: an [ActivatedAbility] says it is one, never a [KeywordSet].
	KeywordUnearth
	// KeywordReadAhead is read ahead (702.155a), which some Sagas have: its controller chooses the lore counters it enters with, and the chapters skipped don't trigger (715.3b).
	KeywordReadAhead
	// KeywordBushido is "bushido N" (702.45a), a triggered ability: a [TriggeredAbility] says it is one, never a [KeywordSet].
	KeywordBushido
	// KeywordFlanking is "flanking" (702.25a), a triggered ability: a [TriggeredAbility] says it is one, never a [KeywordSet].
	KeywordFlanking
	// KeywordRampage is "rampage N" (702.23a), a triggered ability: a [TriggeredAbility] says it is one, never a [KeywordSet].
	KeywordRampage
	// KeywordAfflict is "afflict N" (702.130a), a triggered ability: a [TriggeredAbility] says it is one, never a [KeywordSet].
	KeywordAfflict
	// KeywordMelee is melee (702.121a), a triggered ability: a [TriggeredAbility] says it is one, never a [KeywordSet].
	KeywordMelee
	// KeywordHideaway is "hideaway N" (702.75a), a triggered ability: a [TriggeredAbility] says it is one, never a [KeywordSet].
	KeywordHideaway
	// KeywordBattleCry is battle cry (702.91a), a triggered ability: a [TriggeredAbility] says it is one, never a [KeywordSet].
	KeywordBattleCry
	// KeywordSquad is "squad [cost]" (702.157a), whose triggered ability says it is one, never a [KeywordSet].
	KeywordSquad
	// KeywordFear has the creature blocked only by artifact creatures and/or black creatures (702.36).
	KeywordFear
	// KeywordLandwalk is "[type]walk" (702.14a), a static ability with a parameter: a [ParameterizedKeyword] says it is one, never a [KeywordSet].
	KeywordLandwalk
	// KeywordRebound is rebound (702.88a), which the resolution of the spell reads; instances of it are redundant (702.88c).
	KeywordRebound
	// KeywordSuspend is suspend (702.62a): its static ability is a [ParameterizedKeyword], and [Suspend] gives the two it triggers.
	KeywordSuspend
	// KeywordReplicate is replicate (702.56a): [Replicate] gives its static and triggered abilities as one.
	KeywordReplicate
	// KeywordExalted is exalted (702.83a), a triggered ability: a [TriggeredAbility] says it is one, never a [KeywordSet].
	KeywordExalted
	// KeywordCrew is "Crew N" (702.122a), an activated ability: an [ActivatedAbility] says it is one, never a [KeywordSet].
	KeywordCrew
	// KeywordMyriad is myriad (702.116a), a triggered ability: a [TriggeredAbility] says it is one, never a [KeywordSet].
	KeywordMyriad
	// KeywordDethrone is dethrone (702.105a), a triggered ability: a [TriggeredAbility] says it is one, never a [KeywordSet].
	KeywordDethrone
	// KeywordImprovise is improvise (702.126a): a static ability of a spell, whose caster may tap artifacts to pay its generic mana. A second instance adds nothing (702.126c).
	KeywordImprovise
	// KeywordConvoke is convoke (702.51a): a static ability of a spell, whose caster may tap creatures to pay its mana. A second instance adds nothing (702.51d).
	KeywordConvoke
	// KeywordMorph is "Morph [cost]" (702.37a), a static ability with a parameter: a [ParameterizedKeyword] says it is one, never a [KeywordSet].
	KeywordMorph
)

// Listed reports whether each instance of the keyword is an entry of a list of abilities (113.2c, 702.1): an activated or triggered keyword, or a static one with a parameter,
// each instance of which counts, where the bits of a [KeywordSet] would make them one. The Keywords of [CopiableValues] never hold one;
// those of an [Object] do, for each it has an instance of.
func (k Keyword) Listed() bool { return listedKeywords.Has(k) }

// listedKeywords are the keywords that are [Keyword.Listed].
const listedKeywords KeywordSet = 1<<KeywordEquip | 1<<KeywordStation | 1<<KeywordToxic | 1<<KeywordHexproofFrom | 1<<KeywordWard | 1<<KeywordCycling | 1<<KeywordProtection | 1<<KeywordUnearth | 1<<KeywordBushido | 1<<KeywordFlanking | 1<<KeywordRampage | 1<<KeywordAfflict | 1<<KeywordMelee | 1<<KeywordHideaway | 1<<KeywordBattleCry | 1<<KeywordSquad | 1<<KeywordLandwalk | 1<<KeywordSuspend | 1<<KeywordReplicate | 1<<KeywordExalted | 1<<KeywordCrew | 1<<KeywordMyriad | 1<<KeywordDethrone | 1<<KeywordMorph

// KeywordsWithRules are the keywords whose [RulesOfKeyword] isn't nil: the cheap filter of the walk over the keywords in force; a test checks that the two agree.
const KeywordsWithRules KeywordSet = 1<<KeywordFlying | 1<<KeywordMenace | 1<<KeywordShadow | 1<<KeywordDefender | 1<<KeywordFear

// keywordsAPlayerCanHave are the keyword abilities a [PlayerKeywords] rule can give a player (702.11c, 702.18a); protection is its own rule,
// [PlayerProtection].
const keywordsAPlayerCanHave KeywordSet = 1<<KeywordHexproof | 1<<KeywordShroud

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

// All returns the keywords of the set, in the order of their values.
func (s KeywordSet) All() iter.Seq[Keyword] {
	return func(yield func(Keyword) bool) {
		for ; s != 0; s &= s - 1 {
			if !yield(Keyword(bits.TrailingZeros64(uint64(s)))) {
				return
			}
		}
	}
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

// Restriction is a static ability that restricts whether a spell can be countered (113.6g); the catalog holds only the ones the engine applies.
type Restriction int

const (
	// RestrictionCantBeCountered is "this spell can't be countered".
	RestrictionCantBeCountered Restriction = iota + 1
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

// RulesOfKeyword returns the rules of the game the keyword ability changes, a keyword being a static ability (113.3d, 604.1), each about the object that has it (a Scope of This):
// flying's restriction on blocking (702.9b, with reach as its exception, 702.17b), menace's minimum of blockers (702.111b), shadow's two restrictions (702.28b), fear's restriction on blocking (702.36b) and defender's restriction on attacking (702.3b). It is nil for a keyword that changes none.
// One instance is all it takes (702.3c, 702.9c, 702.28c, 702.36c, 702.111c), which a bit of a [KeywordSet] is. The slice is shared: the caller must not modify it.
// A walk over every keyword in force asks for these once for each permanent that has one, on each question about the rules; building them anew costs 3 allocations a call,
// for each keyword in force and each card a player could cast.
func RulesOfKeyword(k Keyword) []ScopedRulesMod {
	switch k {
	case KeywordFlying:
		return flyingRules
	case KeywordMenace:
		return menaceRules
	case KeywordShadow:
		return shadowRules
	case KeywordDefender:
		return defenderRules
	case KeywordFear:
		return fearRules
	case KeywordInfect, KeywordReach, KeywordVigilance, KeywordDeathtouch, KeywordLifelink, KeywordHaste, KeywordFirstStrike, KeywordDoubleStrike, KeywordTrample,
		KeywordHexproof, KeywordShroud, KeywordIndestructible, KeywordFlash, KeywordCompleated, KeywordEquip, KeywordStation, KeywordToxic, KeywordHexproofFrom, KeywordWard, KeywordCycling, KeywordProtection, KeywordUnearth, KeywordReadAhead, KeywordBushido, KeywordFlanking, KeywordRampage, KeywordAfflict, KeywordMelee, KeywordHideaway, KeywordBattleCry, KeywordSquad, KeywordLandwalk, KeywordRebound, KeywordSuspend, KeywordReplicate, KeywordExalted, KeywordCrew, KeywordMyriad, KeywordDethrone, KeywordImprovise, KeywordConvoke, KeywordMorph:
	}
	return nil
}

// The rules of the keywords that change some, each about the creature that has it.
var (
	flyingRules = []ScopedRulesMod{{Scope: itself, Mod: CantBeBlocked{By: ObjectFilter{ExcludedKeywords: NewKeywordSet(KeywordFlying, KeywordReach)}}}} //nolint:gochecknoglobals // read-only, shared by every question
	menaceRules = []ScopedRulesMod{{Scope: itself, Mod: MinimumBlockers{N: 2}}}                                                                         //nolint:gochecknoglobals // read-only, shared by every question
	// shadowRules are 702.28b's two halves, each from the side of the creature with shadow, as a Scope of This needs: it can't be blocked by creatures without shadow,
	// and a creature without shadow can't be blocked by it.
	shadowRules = []ScopedRulesMod{ //nolint:gochecknoglobals // read-only, shared by every question
		{Scope: itself, Mod: CantBeBlocked{By: ObjectFilter{ExcludedKeywords: NewKeywordSet(KeywordShadow)}}},
		{Scope: itself, Mod: CantBlock{Attackers: ObjectFilter{ExcludedKeywords: NewKeywordSet(KeywordShadow)}}},
	}
	defenderRules = []ScopedRulesMod{{Scope: itself, Mod: CantAttack{}}} //nolint:gochecknoglobals // read-only, shared by every question
	// fearRules forbid the blockers that are neither artifacts nor black (702.36b).
	fearRules = []ScopedRulesMod{{Scope: itself, Mod: CantBeBlocked{By: ObjectFilter{ExcludedTypes: NewTypeSet(CardTypeArtifact), ExcludedColors: NewColors(ColorBlack)}}}} //nolint:gochecknoglobals // read-only, shared by every question
	itself    = Matching{Filter: ObjectFilter{This: true}}                                                                                                                  //nolint:gochecknoglobals // read-only, shared by every question
)
