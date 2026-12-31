// Package decklist reads a deck list written in text: a line "N Card Name" for N cards of a name, under a header that says which cards they are,
// Commander (903.3), Deck or Sideboard (100.4). Blank lines say nothing.
package decklist

import (
	"bufio"
	"fmt"
	"io"
	"strconv"
	"strings"

	"mtg-engine/engine"
	"mtg-engine/legality"
)

// Parse reads the deck list of r. The catalog tells what a card written with both its names, as "Bonecrusher Giant // Stomp", is called:
// a card it doesn't hold, or written with a second name that isn't its own, is left as written, which [legality.Check] reports.
// It returns an error for a line it can't read, which names it.
func Parse(r io.Reader, catalog *engine.Catalog) (legality.Deck, error) {
	var deck legality.Deck
	var section *[]string // the list of the header last read
	lines := bufio.NewScanner(r)
	for n := 1; lines.Scan(); n++ {
		text := lines.Text()
		if n == 1 {
			text = strings.TrimPrefix(text, "\ufeff") // the byte order mark an editor may begin a file with
		}
		switch line := strings.TrimSpace(text); line {
		case "":
		case "Commander":
			section = &deck.Commanders
		case "Deck":
			section = &deck.Main
		case "Sideboard":
			section = &deck.Sideboard
		default:
			count, name, err := parseCards(line)
			if err != nil {
				return legality.Deck{}, fmt.Errorf("reading line %d: %v", n, err)
			}
			if section == nil {
				return legality.Deck{}, fmt.Errorf("reading line %d: %q is under no Commander, Deck or Sideboard header", n, line)
			}
			name = named(name, catalog)
			for range count {
				*section = append(*section, name)
			}
		}
	}
	if err := lines.Err(); err != nil {
		return legality.Deck{}, fmt.Errorf("reading a deck list: %v", err)
	}
	return deck, nil
}

// parseCards reads a line of cards: how many, 1 or more, and their name.
func parseCards(line string) (count int, name string, err error) {
	number, name, _ := strings.Cut(line, " ")
	count, err = strconv.Atoi(number)
	if err != nil || count < 1 || name == "" {
		return 0, "", fmt.Errorf("%q isn't a header or a number of cards and their name", line)
	}
	return count, strings.TrimSpace(name), nil
}

// named returns the name the catalog gives the card written so: its front face's for a double-faced or adventurer card written with both its names
// (712.6a, 716.4). Any other is as written, a split card having both (709.4a).
func named(written string, catalog *engine.Catalog) string {
	front, back, both := strings.Cut(written, " // ")
	if second, ok := catalog.SecondName(front); both && ok && second == back {
		return front
	}
	return written
}
