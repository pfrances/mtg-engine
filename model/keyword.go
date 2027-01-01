package model

// keywordsAPlayerCanHave are the keyword abilities a [PlayerKeywords] rule can give a player (702.11c, 702.18a); protection is its own rule,
// [PlayerProtection].
const keywordsAPlayerCanHave KeywordSet = 1<<KeywordHexproof | 1<<KeywordShroud

// withBases returns the set with the keyword each of its variants is a variant of, hexproof from → hexproof: an effect that looks for hexproof finds "hexproof from [quality]" (702.11d-e).
// [KeywordSet.WithVariants] goes the other way.
func (s KeywordSet) withBases() KeywordSet {
	if s.Has(KeywordHexproofFrom) {
		s |= 1 << KeywordHexproof
	}
	return s
}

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
