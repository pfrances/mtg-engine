package model

import "errors"

// ParameterizedKeyword is a static keyword ability with a parameter, each instance of which is an ability of its own (702.1, 113.2c): toxic N (702.164a),
// hexproof from [quality] (702.11d), protection from [quality] (702.16a). It functions on the battlefield, where rules read it and no layer does.
// Equip, station and cycling are keyword abilities too, written as the [ActivatedAbility] they are, and ward, bushido, flanking, rampage and afflict
// as the [TriggeredAbility] each is ([Ward], [Bushido], [Flanking], [Rampage], [Afflict]).
type ParameterizedKeyword struct {
	Keyword Keyword
	// N is toxic's N; 0 for another keyword.
	N int
	// From is the quality of "hexproof from [quality]": colors, the only quality a card of the catalog names; none for another keyword.
	From Colors
	// Quality is the quality of "protection from [quality]": what the objects it protects from are (702.16a), every object for the zero filter
	// (702.16j). nil for another keyword.
	Quality *ObjectFilter
}

// Toxic returns "toxic N" (702.164a), whose N adds to its creature's total toxic value (702.164b).
func Toxic(n int) ParameterizedKeyword { return ParameterizedKeyword{Keyword: KeywordToxic, N: n} }

// HexproofFrom returns "hexproof from [color]" (702.11d). "Hexproof from A and from B" is two of them (702.11f).
func HexproofFrom(c Color) ParameterizedKeyword {
	return ParameterizedKeyword{Keyword: KeywordHexproofFrom, From: NewColors(c)}
}

// ProtectionFrom returns "protection from [quality]" (702.16a). "Protection from A and from B" is two of them (702.16g).
// The quality says what an object is, never how it stands to a permanent or a player: a filter that does is rejected.
func ProtectionFrom(quality ObjectFilter) ParameterizedKeyword {
	return ParameterizedKeyword{Keyword: KeywordProtection, Quality: &quality}
}

// check returns why the keyword isn't one the engine plays, if it isn't: a static keyword with a parameter, toxic with an N above 0 (702.164a, 107.1b),
// hexproof from at least one color (702.11d) or protection from a quality (702.16a).
func (k ParameterizedKeyword) check() error {
	switch {
	case k.Keyword == KeywordToxic && k.N > 0 && k.From == 0 && k.Quality == nil,
		k.Keyword == KeywordHexproofFrom && k.N == 0 && k.From != 0 && k.Quality == nil,
		k.Keyword == KeywordProtection && k.N == 0 && k.From == 0 && k.Quality != nil && isQuality(*k.Quality):
		return nil
	default:
		return errors.New("a keyword with a parameter that isn't toxic N, hexproof from colors or protection from a quality") // 702.1
	}
}

// isQuality reports whether the filter says only what an object is (702.16a): nothing of the permanent that has the ability, nor of who controls what.
func isQuality(f ObjectFilter) bool {
	return !f.This && !f.Another && !f.AttachedToSource && f.Controller == APlayer()
}
