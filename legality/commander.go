package legality

import (
	"slices"

	"mtg-engine/model"
)

const (
	commanderSize = 100 // 903.5a
	brawlSize     = 60  // 903.12d
)

// basicLandTypes are the basic land types (205.3i) and the color of mana each gives its land (305.6).
var basicLandTypes = []struct { //nolint:gochecknoglobals // a read-only table of the rules
	subtype string
	color   model.Color
}{
	{"Plains", model.ColorWhite},
	{"Island", model.ColorBlue},
	{"Swamp", model.ColorBlack},
	{"Mountain", model.ColorRed},
	{"Forest", model.ColorGreen},
}

// checkCommander checks the deck against the rules of a Commander deck (903.5), or, if it is a Brawl deck, those of a Commander deck as 903.12 modifies them (903.12a).
func (r *run) checkCommander(brawl bool) {
	identity := r.checkCommanders(brawl)
	r.checkCommanderSize(brawl)
	if over := r.over(1, r.deck.Commanders, r.deck.Main); len(over) > 0 {
		r.reportf("903.5b", over, "more than one card of a name")
	}
	if len(r.deck.Commanders) > 0 {
		r.checkIdentity(identity, brawl)
	}
	if len(r.deck.Sideboard) > 0 {
		r.reportf("903.5f", distinct(r.deck.Sideboard), "a Commander deck has no sideboard")
	}
}

// checkCommanders checks the commanders against 903.3 (903.12c in a Brawl deck), 702.124a and 702.124g, which is what the engine checks of them as a game starts, and returns their color identity (903.4),
// the identities of two commanders together (702.124c).
func (r *run) checkCommanders(brawl bool) model.Colors {
	commanders := r.deck.Commanders
	switch {
	case len(commanders) == 0:
		r.reportf("903.3", nil, "a Commander deck has a commander")
	case len(commanders) > 2:
		r.reportf("702.124g", distinct(commanders), "no more than two commanders")
	}
	var identity model.Colors
	for _, name := range distinct(commanders) {
		v, ok := r.catalog.Card(name)
		if !ok {
			continue
		}
		identity |= v.ColorIdentity()
		if len(commanders) <= 2 && !v.CanBeCommander(len(commanders) == 2, brawl) {
			r.reportf("903.3", []string{name}, "%s can't be a commander", name)
		}
	}
	if len(commanders) == 2 {
		a, aOK := r.catalog.Card(commanders[0])
		b, bOK := r.catalog.Card(commanders[1])
		if aOK && bOK && !model.CanBeCommandersTogether(a, b) {
			r.reportf("702.124a", distinct(commanders), "no partner ability lets %s and %s be commanders together", commanders[0], commanders[1])
		}
	}
	return identity
}

// checkCommanderSize checks that the deck has exactly as many cards as its format's decks have, its commanders included (903.5a, 702.124b, 903.12d).
func (r *run) checkCommanderSize(brawl bool) {
	size, rule := commanderSize, "903.5a"
	switch {
	case brawl:
		size, rule = brawlSize, "903.12d"
	case len(r.deck.Commanders) == 2:
		rule = "702.124b"
	}
	if n := len(r.deck.Commanders) + len(r.deck.Main); n != size {
		r.reportf(rule, nil, "%d cards including the commanders, exactly %d needed", n, size)
	}
}

// checkIdentity checks that each card of the deck has every color of its color identity in the commanders' (903.5c), and that each with a basic land type could produce only colors of it (903.5d).
// A Brawl deck whose commanders have no colors may have basic lands of one basic land type instead (903.12e).
func (r *run) checkIdentity(identity model.Colors, brawl bool) {
	var outside, wrongLand, anyNumber []string
	var landTypes []string
	for _, name := range distinct(r.deck.Main) {
		v, ok := r.catalog.Card(name)
		if !ok {
			continue
		}
		if v.ColorIdentity()&^identity != 0 {
			outside = append(outside, name)
		}
		types, produced := basicLandTypesOf(v)
		switch {
		case produced&^identity == 0:
		case brawl && identity == 0 && v.Supertypes.Has(model.SupertypeBasic):
			anyNumber = append(anyNumber, name)
			landTypes = append(landTypes, types...)
		default:
			wrongLand = append(wrongLand, name)
		}
	}
	if len(outside) > 0 {
		r.reportf("903.5c", outside, "color identity outside the commanders'")
	}
	if len(wrongLand) > 0 {
		r.reportf("903.5d", wrongLand, "could produce mana of a color outside the commanders' color identity")
	}
	if len(slices.Compact(slices.Sorted(slices.Values(landTypes)))) > 1 {
		r.reportf("903.12e", anyNumber, "basic lands of more than one basic land type")
	}
}

// basicLandTypesOf returns the basic land types of a land card (205.3i) and the colors of mana its land types let it produce (305.6).
func basicLandTypesOf(v model.CopiableValues) (types []string, produced model.Colors) {
	if !v.Types.Has(model.CardTypeLand) {
		return nil, 0
	}
	for _, t := range basicLandTypes {
		if v.Subtypes.Has(t.subtype) {
			types = append(types, t.subtype)
			produced |= model.NewColors(t.color)
		}
	}
	return types, produced
}

// distinct returns the names, each once, in the order they first appear.
func distinct(names []string) []string {
	var out []string
	for _, name := range names {
		if !slices.Contains(out, name) {
			out = append(out, name)
		}
	}
	return out
}
