package model

import "errors"

// ParameterizedKeyword is a static keyword ability with a parameter, each instance of which is an ability of its own (702.1, 113.2c): toxic N (702.164a),
// hexproof from [quality] (702.11d), landwalk (702.14a), protection from [quality] (702.16a), suspend N—[cost] (702.62a), morph (702.37a), miracle (702.94a). Rules read it and no layer does: it functions on the battlefield,
// but suspend and miracle, which function in a hand, and morph, which functions wherever the card could be played from.
// Equip, station and cycling are keyword abilities too, written as the [ActivatedAbility] they are, and ward, bushido, flanking, rampage and afflict
// as the [TriggeredAbility] each is ([Ward], [Bushido], [Flanking], [Rampage], [Afflict]).
type ParameterizedKeyword struct {
	Keyword Keyword
	// N is toxic's N or suspend's; 0 for another keyword.
	N int
	// Cost is what a player pays to suspend the card (702.62a), to turn a permanent with morph face up (702.37e), or to cast the card for its miracle cost
	// (702.94a); zero for another keyword.
	Cost ManaCost
	// From is the quality of "hexproof from [quality]": colors, the only quality a card of the catalog names; none for another keyword.
	From Colors
	// Quality is the quality of "protection from [quality]": what the objects it protects from are (702.16a), every object for the zero filter
	// (702.16j); or the land of "[type]walk" (702.14a). nil for another keyword.
	Quality *ObjectFilter
}

// Toxic returns "toxic N" (702.164a), whose N adds to its creature's total toxic value (702.164b).
func Toxic(n int) ParameterizedKeyword { return ParameterizedKeyword{Keyword: KeywordToxic, N: n} }

// Morph returns "Morph [cost]" (702.37a): its card may be cast as a 2/2 face-down creature for {3}, and turned face up by paying the cost (702.37e).
func Morph(cost ManaCost) ParameterizedKeyword {
	return ParameterizedKeyword{Keyword: KeywordMorph, Cost: cost}
}

// HexproofFrom returns "hexproof from [color]" (702.11d). "Hexproof from A and from B" is two of them (702.11f).
func HexproofFrom(c Color) ParameterizedKeyword {
	return ParameterizedKeyword{Keyword: KeywordHexproofFrom, From: NewColors(c)}
}

// ProtectionFrom returns "protection from [quality]" (702.16a). "Protection from A and from B" is two of them (702.16g).
// The quality says what an object is, never how it stands to a permanent or a player: a filter that does is rejected.
func ProtectionFrom(quality ObjectFilter) ParameterizedKeyword {
	return ParameterizedKeyword{Keyword: KeywordProtection, Quality: &quality}
}

// Landwalk returns "[type]walk" (702.14a), for a land that the defending player mustn't control: "islandwalk" is a land with the subtype Island,
// "nonbasic landwalk" a land that isn't basic.
func Landwalk(land ObjectFilter) ParameterizedKeyword {
	return ParameterizedKeyword{Keyword: KeywordLandwalk, Quality: &land}
}

// check returns why the keyword isn't one the engine plays, if it isn't: a static keyword with a parameter, toxic with an N above 0 (702.164a, 107.1b),
// hexproof from at least one color (702.11d), landwalk for a land (702.14a), protection from a quality (702.16a), miracle with a cost without X, or suspend or morph ([ParameterizedKeyword.checkCosted]).
func (k ParameterizedKeyword) check() error {
	switch {
	case k.Keyword == KeywordSuspend || k.Keyword == KeywordMorph:
		return k.checkCosted()
	case k.Keyword == KeywordMiracle && k.Cost.X != 0:
		return errors.New("a miracle with X in its cost (#718)")
	case k.Keyword == KeywordMiracle && k.N == 0 && k.From == 0 && k.Quality == nil:
		return nil
	case k.Cost != (ManaCost{}):
		return errors.New("a cost for a keyword other than suspend, morph and miracle")
	case k.Keyword == KeywordToxic && k.N > 0 && k.From == 0 && k.Quality == nil,
		k.Keyword == KeywordHexproofFrom && k.N == 0 && k.From != 0 && k.Quality == nil,
		k.Keyword == KeywordProtection && k.N == 0 && k.From == 0 && k.Quality != nil && isQuality(*k.Quality),
		k.Keyword == KeywordLandwalk && k.N == 0 && k.From == 0 && k.Quality != nil && isQuality(*k.Quality) && k.Quality.Types == NewTypeSet(CardTypeLand): // another card type is said through Where
		return nil
	default:
		return errors.New("a keyword with a parameter that isn't toxic N, hexproof from colors, landwalk for a land, protection from a quality, suspend N—cost, morph cost or miracle cost (#439)") // 702.1
	}
}

// checkCosted returns why suspend or morph isn't one the engine plays, if it isn't: suspend with an N above 0 (702.62a), morph with none (702.37a),
// and a cost without X: "Suspend X—[cost]" (702.62a) and a morph cost with X (702.37f) aren't built.
func (k ParameterizedKeyword) checkCosted() error {
	if k.Cost.X != 0 {
		return errors.New("a suspend or morph with X in its cost (#718)")
	}
	if k.N < 0 || (k.N > 0) != (k.Keyword == KeywordSuspend) || k.From != 0 || k.Quality != nil {
		return errors.New("a suspend or morph whose N or quality the engine doesn't play")
	}
	return nil
}

// isQuality reports whether the filter says only what an object is (702.16a): nothing of the permanent that has the ability, nor of who controls what.
func isQuality(f ObjectFilter) bool {
	return !f.This && !f.Another && !f.AttachedToSource && f.Controller == APlayer()
}
