// Package legality checks a deck against the deck construction rules of a format before a game starts (100.2, 100.4, 903.5, 903.12).
// It sits outside the engine, which plays any decks it is given: the engine imports nothing of it.
//
// A commander that is a Vehicle or a Spacecraft is not handled yet (#157), nor is hybrid mana in a color identity (the model has no hybrid mana in a mana cost),
// nor are the interchangeable names of a card that has them (201.3).
//
// The card list of a format with one (banned, restricted, not legal) is not in the Comprehensive Rules: it is the format's own, and comes from a snapshot of Scryfall's card legalities checked in as legalities.json, which `task legality` refreshes (see [Format.Key]).
// A deck of Constructed, which names no format, and of Limited is checked against no list.
// A card whose own text lets a deck hold any number of it, or that changes the deck construction rules of its commander (113.6n, 903.5e), is not read either: no card data says so yet.
package legality

import (
	"errors"
	"fmt"
	"slices"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// Format is the kind of deck a player builds, as far as the deck construction rules differ.
// The engine's [engine.Format] says less: it tells constructed and limited games apart from neither, and only the decks they are played with are built by different rules.
type Format int

const (
	// Constructed is a deck built ahead of time from any cards, in no format in particular, so no list of cards is checked: at least 60, at most four of a card (100.2a), and a sideboard of at most 15 (100.4a).
	Constructed Format = iota + 1
	// Limited is a deck built from a quantity of product and basic lands: at least 40 cards, with as many duplicates as the product holds (100.2b).
	Limited
	// Commander is a deck of exactly 100 cards led by its commander (903.5).
	Commander
	// Brawl is a Commander deck of exactly 60 cards (903.12), built from the cards of Standard (903.12b).
	Brawl
	// Standard is a constructed format, built by the rules of Constructed, with a list of the cards it allows; so are the five that follow.
	Standard
	Pioneer
	Modern
	Legacy
	Vintage
	Pauper
)

// Formats returns every format.
func Formats() []Format {
	return []Format{Constructed, Limited, Commander, Brawl, Standard, Pioneer, Modern, Legacy, Vintage, Pauper}
}

// Key returns the key of the format in the legalities of a Scryfall card, which is where its card list comes from; "" for a format with no list: Constructed names no format and Limited has none.
// Brawl is Scryfall's "standardbrawl", the 60-card format of 903.12 whose cards come from Standard (903.12b); its "brawl" is Historic Brawl, a different format.
func (f Format) Key() string {
	switch f {
	case Commander:
		return "commander"
	case Brawl:
		return "standardbrawl"
	case Standard:
		return "standard"
	case Pioneer:
		return "pioneer"
	case Modern:
		return "modern"
	case Legacy:
		return "legacy"
	case Vintage:
		return "vintage"
	case Pauper:
		return "pauper"
	case Constructed, Limited:
		return ""
	}
	return ""
}

// Game returns the format of the engine's games that decks of the format are played in.
func (f Format) Game() engine.Format {
	switch f {
	case Commander:
		return engine.FormatCommander
	case Brawl:
		return engine.FormatBrawl
	case Constructed, Limited, Standard, Pioneer, Modern, Legacy, Vintage, Pauper:
		return engine.FormatNoCommander
	}
	return 0
}

// Deck is the cards a player brings to a game, by their English names (100.2a).
type Deck struct {
	// Commanders are the player's commander, or two when a partner ability allows it (702.124a), as [engine.PlayerConfig.Commanders]; none outside a Commander or Brawl deck.
	// They are cards of the deck (903.5a), though not in Main.
	Commanders []string
	// Main is the rest of the deck: the cards of the player's library as [engine.PlayerConfig.Library] has them.
	Main []string
	// Sideboard is the cards the player may use to modify their deck between games of a match (100.4).
	Sideboard []string
}

// Violation is one way a deck breaks the deck construction rules of its format.
type Violation struct {
	// Rule is the Comprehensive Rules number of the rule it breaks, or [RuleBanned], [RuleRestricted], [RuleNotLegal] or [RuleUnlisted] for a card list's; "" for a card the catalog doesn't hold, which is no rule's but the catalog's.
	Rule string
	// Cards are the English names of the cards it concerns, each once, in the order they first appear in the deck; none for a violation of the deck as a whole, such as its size.
	Cards []string
	// Reason says what is wrong, for a person to read.
	Reason string
}

// Check returns every way the deck breaks the deck construction rules of the format, and the card list of the format where it has one, none if it is legal: the catalog tells what each card is.
// It returns [engine.ErrNoFormat] for a format it doesn't know and [engine.ErrCommandersNotAllowed] for commanders in a format without them.
func Check(f Format, d Deck, catalog *engine.Catalog) ([]Violation, error) {
	var l legalities
	if f.Key() != "" {
		var err error
		if l, err = checkedIn(); err != nil {
			return nil, err
		}
	}
	return check(f, d, catalog, l)
}

// check is [Check] against the legalities, which hold the statuses of the cards in the format if it has a list.
func check(f Format, d Deck, catalog *engine.Catalog, l legalities) ([]Violation, error) {
	game := f.Game()
	if game == 0 {
		return nil, fmt.Errorf("checking a deck of format %d: %w", f, engine.ErrNoFormat)
	}
	commanders := engine.CheckCommanders(game, d.Commanders, catalog)
	if errors.Is(commanders, engine.ErrCommandersNotAllowed) {
		return nil, fmt.Errorf("checking a deck of format %d: %w", f, engine.ErrCommandersNotAllowed)
	}
	r := &run{deck: d, catalog: catalog}
	r.commanders, _ = errors.AsType[*engine.CommanderError](commanders) // its other errors are the unknown cards, which reportUnknown reports
	r.reportUnknown()
	switch f {
	case Constructed, Standard, Pioneer, Modern, Legacy, Vintage, Pauper:
		r.checkConstructed()
	case Limited:
		r.checkLimited()
	case Commander:
		r.checkCommander(false)
	case Brawl:
		r.checkCommander(true)
	}
	r.checkLists(f.Key(), l)
	return r.violations, nil
}

// run is a check of a deck.
type run struct {
	deck    Deck
	catalog *engine.Catalog
	// commanders is the rule the engine's check of the deck's commanders found them to break; nil if none.
	commanders *engine.CommanderError
	violations []Violation
}

func (r *run) reportf(rule string, cards []string, format string, args ...any) {
	r.violations = append(r.violations, Violation{Rule: rule, Cards: cards, Reason: fmt.Sprintf(format, args...)})
}

// reportUnknown reports the cards the catalog doesn't hold, which the engine would refuse (109.3).
func (r *run) reportUnknown() {
	var unknown []string
	for _, name := range slices.Concat(r.deck.Commanders, r.deck.Main, r.deck.Sideboard) {
		if _, ok := r.catalog.Card(name); !ok && !slices.Contains(unknown, name) {
			unknown = append(unknown, name)
		}
	}
	if len(unknown) > 0 {
		r.reportf("", unknown, "not in the catalog: %q", unknown)
	}
}

// checkConstructed checks the deck against 100.2a and its sideboard against 100.4a.
func (r *run) checkConstructed() {
	if len(r.deck.Main) < constructedMinimum {
		r.reportf("100.2a", nil, "%d cards, at least %d needed", len(r.deck.Main), constructedMinimum)
	}
	if over := r.over(fourCardLimit, r.deck.Main, r.deck.Sideboard); len(over) > 0 {
		r.reportf("100.2a", over, "more than %d cards of a name", fourCardLimit)
	}
	if len(r.deck.Sideboard) > sideboardMaximum {
		r.reportf("100.4a", nil, "%d cards in the sideboard, at most %d allowed", len(r.deck.Sideboard), sideboardMaximum)
	}
}

const (
	constructedMinimum = 60 // 100.2a
	fourCardLimit      = 4  // 100.2a
	sideboardMaximum   = 15 // 100.4a
	limitedMinimum     = 40 // 100.2b
)

// checkLimited checks the deck against 100.2b.
func (r *run) checkLimited() {
	if len(r.deck.Main) < limitedMinimum {
		r.reportf("100.2b", nil, "%d cards, at least %d needed", len(r.deck.Main), limitedMinimum)
	}
}

// over returns the names of the cards that appear more than limit times in all the lists, other than basic lands (100.2a): each once, in the order they first appear.
// A card the catalog doesn't hold is left out: it has been reported, and what it is isn't known.
func (r *run) over(limit int, lists ...[]string) []string {
	count := map[string]int{}
	var over []string
	for _, name := range slices.Concat(lists...) {
		if v, ok := r.catalog.Card(name); !ok || v.Supertypes.Has(model.SupertypeBasic) {
			continue
		}
		count[name]++
		if count[name] == limit+1 {
			over = append(over, name)
		}
	}
	return over
}
