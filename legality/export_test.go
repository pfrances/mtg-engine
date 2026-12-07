package legality

import "mtg-engine/engine"

// CheckWith is [Check] against the snapshot in the JSON of legalities.json given, for the cases the checked-in one holds none of.
func CheckWith(f Format, d Deck, catalog *engine.Catalog, snapshot string) ([]Violation, error) {
	l, err := parseLegalities([]byte(snapshot))
	if err != nil {
		return nil, err
	}
	return check(f, d, catalog, l)
}
