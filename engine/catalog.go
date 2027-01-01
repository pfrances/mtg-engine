package engine

import (
	"fmt"
	"maps"
	"slices"

	"mtg-engine/engine/internal/opening"
	"mtg-engine/internal/cardtext"
	"mtg-engine/model"
)

// ErrUnknownCard is returned when a card the game's catalog doesn't hold enters the game, so whose characteristics it doesn't know (109.3).
var ErrUnknownCard = opening.ErrUnknownCard

// Catalog is the cards that decks can name.
// Nothing changes it once it is built, so any number of games share one, concurrently too.
type Catalog struct {
	cards   map[string]*cardtext.Entry // by name
	missing map[string][]string        // what of each partly wired card's Oracle text the engine doesn't play ([model.PartlyWired]), by name
}

// NewCatalog returns the catalog of the cards. It returns an error for a card that isn't one the rules know ([model.OracleCard.Check]), two cards with the same name,
// or a card with a triggered ability that functions in a hand or library, which the engine doesn't look through (603.2f).
func NewCatalog(cards ...*model.OracleCard) (*Catalog, error) {
	return (&Catalog{}).with(cards...)
}

// with returns a new catalog of the catalog's cards and those given, refusing those given as [NewCatalog] does, a name the catalog already holds included.
// The catalog's own cards aren't checked again.
func (c *Catalog) with(cards ...*model.OracleCard) (*Catalog, error) {
	grown := &Catalog{cards: make(map[string]*cardtext.Entry, len(c.cards)+len(cards)), missing: map[string][]string{}}
	maps.Copy(grown.cards, c.cards)
	maps.Copy(grown.missing, c.missing)
	for _, card := range cards {
		if err := card.Check(); err != nil {
			return nil, fmt.Errorf("building a catalog: %w", err)
		}
		e := cardtext.Compile(card)
		if _, ok := grown.cards[e.Name]; ok {
			return nil, fmt.Errorf("building a catalog: two cards named %s", e.Name)
		}
		for _, f := range e.Faces() {
			for i, ab := range f.Abilities {
				if t, ok := ab.Def.(*cardtext.TriggeredDef); ok && (t.Zones.Has(model.ZoneLibrary) || t.Zones.Has(model.ZoneHand)) {
					return nil, fmt.Errorf("building a catalog: card %s: face %s: triggered ability %d functions in a hand or library (#708)", e.Name, f.Name, i)
				}
			}
		}
		grown.cards[e.Name] = e
		if missing := card.Missing(); len(missing) > 0 {
			grown.missing[e.Name] = missing
		}
	}
	return grown, nil
}

// lookup returns the entry of the named card; ok is false for a card the catalog doesn't hold. A nil catalog holds none.
func (c *Catalog) lookup(name string) (e *cardtext.Entry, ok bool) {
	if c == nil {
		return nil, false
	}
	e, ok = c.cards[name]
	return e, ok
}

// Card returns the copiable values of the named card's front face, which is what its characteristics are in a deck (109.3); ok is false for a card the catalog doesn't hold.
func (c *Catalog) Card(name string) (v model.CopiableValues, ok bool) {
	e, ok := c.lookup(name)
	if !ok {
		return model.CopiableValues{}, false
	}
	return e.CopiableValues, true
}

// ColorIdentity returns the color identity of the named card, every part of it counted (903.4); ok is false for a card the catalog doesn't hold.
func (c *Catalog) ColorIdentity(name string) (identity model.Colors, ok bool) {
	e, ok := c.lookup(name)
	if !ok {
		return 0, false
	}
	return e.ColorIdentity, true
}

// SecondName returns the other name a double-faced or adventurer card is written with besides its own, its back face's or its Adventure's
// (712.6a, 716.4); ok is false for any other card, a split card included, whose name holds both (709.4a).
func (c *Catalog) SecondName(name string) (second string, ok bool) {
	e, ok := c.lookup(name)
	if !ok {
		return "", false
	}
	for _, f := range e.Forms {
		if f.Form == model.FormAdventure || f.Form == model.FormBackFace {
			return f.Face.Name, true
		}
	}
	return "", false
}

// Missing returns what of the named card's Oracle text the engine doesn't play, which a game plays the card without ([model.PartlyWired]):
// nil for a card it plays whole, or one the catalog doesn't hold.
func (c *Catalog) Missing(name string) []string {
	if c == nil {
		return nil
	}
	return slices.Clone(c.missing[name])
}
