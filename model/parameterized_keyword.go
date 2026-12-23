package model

import "errors"

// ParameterizedKeyword is a static keyword ability with a parameter, each instance of which is an ability of its own (702.1, 113.2c): toxic N (702.164a),
// hexproof from [quality] (702.11d). It functions on the battlefield, where rules read it and no layer does.
// Equip, station and cycling are keyword abilities too, written as the [ActivatedAbility] they are, and ward as the [TriggeredAbility] it is ([Ward]).
type ParameterizedKeyword struct {
	Keyword Keyword
	// N is toxic's N; 0 for another keyword.
	N int
	// From is the quality of "hexproof from [quality]": colors, the only quality a card of the catalog names; none for another keyword.
	From Colors
}

// Toxic returns "toxic N" (702.164a), whose N adds to its creature's total toxic value (702.164b).
func Toxic(n int) ParameterizedKeyword { return ParameterizedKeyword{Keyword: KeywordToxic, N: n} }

// HexproofFrom returns "hexproof from [color]" (702.11d). "Hexproof from A and from B" is two of them (702.11f).
func HexproofFrom(c Color) ParameterizedKeyword {
	return ParameterizedKeyword{Keyword: KeywordHexproofFrom, From: NewColors(c)}
}

// check returns why the keyword isn't one the engine plays, if it isn't: a static keyword with a parameter, toxic with an N above 0 (702.164a, 107.1b)
// or hexproof from at least one color (702.11d).
func (k ParameterizedKeyword) check() error {
	switch {
	case k.Keyword == KeywordToxic && k.N > 0 && k.From == 0,
		k.Keyword == KeywordHexproofFrom && k.N == 0 && k.From != 0:
		return nil
	default:
		return errors.New("a keyword with a parameter that isn't toxic N or hexproof from colors") // 702.1
	}
}
