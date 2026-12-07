package legality

import "mtg-engine/engine"

// CheckWith is [Check] against the snapshot in the JSON of legalities.json given, for the cases the checked-in one holds none of.
func CheckWith(f Format, d Deck, catalog *engine.Catalog, data string) ([]Violation, error) {
	l, err := parseLegalities([]byte(data))
	if err != nil {
		return nil, err
	}
	return check(f, d, catalog, l)
}
