package legality

import (
	_ "embed" // legalities.json is the snapshot of the card lists, read once.
	"encoding/json"
	"fmt"
	"slices"
	"sync"
)

// The Rule of a [Violation] of a format's card list, which no Comprehensive Rules number names: the lists are the format's own, and the snapshot takes them from Scryfall.
// A card the catalog doesn't hold has no Rule at all ("").
const (
	// RuleBanned is a card the format bans.
	RuleBanned = "banned"
	// RuleRestricted is a card the format restricts to one copy, the deck and the sideboard together, which the deck holds more of.
	RuleRestricted = "restricted"
	// RuleNotLegal is a card the format doesn't allow, without banning it by name: it isn't in the format's card pool.
	RuleNotLegal = "not legal"
	// RuleUnlisted is a card the snapshot holds nothing of for the format: the snapshot is older than the catalog, and `task legality` refreshes it.
	RuleUnlisted = "unlisted"
)

// Statuses of a card in a format, as Scryfall's legalities spell them.
const (
	statusLegal      = "legal"
	statusNotLegal   = "not_legal"
	statusBanned     = "banned"
	statusRestricted = "restricted"
)

// legalities is each card's status in each format that has a list: by card name, then by [Format.Key].
type legalities map[string]map[string]string

// snapshot is legalities.json, which `task legality` writes from Scryfall's card data.
// Embedded as JSON and not generated as Go: it is data, refreshed whole by a tool, and a diff of it reads as the changes of a ban announcement; a Go literal of the same size would add a compile step to nothing.
//
//go:embed legalities.json
var snapshot []byte

// parseLegalities returns the legalities in the JSON, which holds a known status everywhere: the snapshot is checked here, where it is parsed, and nowhere after.
func parseLegalities(data []byte) (legalities, error) {
	var l legalities
	if err := json.Unmarshal(data, &l); err != nil {
		return nil, fmt.Errorf("reading the legality snapshot: %w", err)
	}
	for name, formats := range l {
		for key, status := range formats {
			switch status {
			case statusLegal, statusNotLegal, statusBanned, statusRestricted:
			default:
				return nil, fmt.Errorf("reading the legality snapshot: %s in %s has the unknown status %q", name, key, status)
			}
		}
	}
	return l, nil
}

// checkedIn is the legalities of the snapshot checked into the repository, parsed once.
var checkedIn = sync.OnceValues(func() (legalities, error) { return parseLegalities(snapshot) }) //nolint:gochecknoglobals // a read-only table, parsed once

// checkLists checks the cards against the format's list, where it has one: the banned, the restricted past one copy, the not legal, and the ones the snapshot doesn't list.
// A card the catalog doesn't hold is left out: it has been reported, and the snapshot is of the catalog's cards.
func (r *run) checkLists(key string, l legalities) {
	if key == "" {
		return
	}
	count := map[string]int{}
	var order, banned, restricted, notLegal, unlisted []string
	for _, name := range slices.Concat(r.deck.Commanders, r.deck.Main, r.deck.Sideboard) {
		if _, ok := r.catalog.Card(name); !ok {
			continue
		}
		if count[name]++; count[name] == 1 {
			order = append(order, name)
		}
	}
	for _, name := range order {
		switch status, listed := l[name][key]; {
		case !listed:
			unlisted = append(unlisted, name)
		case status == statusBanned:
			banned = append(banned, name)
		case status == statusRestricted && count[name] > 1:
			restricted = append(restricted, name)
		case status == statusNotLegal:
			notLegal = append(notLegal, name)
		}
	}
	r.reportList(RuleBanned, banned, "banned in the format")
	r.reportList(RuleRestricted, restricted, "restricted to one copy in the format")
	r.reportList(RuleNotLegal, notLegal, "not legal in the format")
	r.reportList(RuleUnlisted, unlisted, "not in the legality snapshot, which is older than the catalog: run task legality")
}

func (r *run) reportList(rule string, cards []string, reason string) {
	if len(cards) > 0 {
		r.reportf(rule, cards, "%s", reason)
	}
}
