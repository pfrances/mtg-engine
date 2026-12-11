package engine

import (
	"fmt"
	"slices"

	"mtg-engine/model"
)

// Catalog is the cards that decks can name.
// Nothing changes it once it is built, so any number of games share one, concurrently too.
type Catalog struct {
	cards   map[string]*entry   // by name
	missing map[string][]string // what of each partly wired card's Oracle text the engine doesn't play ([model.PartlyWired]), by name
}

// NewCatalog returns the catalog of the cards. It returns an error for a card that isn't one the rules know ([model.OracleCard.Check]), two cards with the same name,
// or a card with a triggered ability that functions in a hand or library, which the engine doesn't look through (603.2f).
func NewCatalog(cards ...*model.OracleCard) (*Catalog, error) {
	c := &Catalog{cards: make(map[string]*entry, len(cards)), missing: map[string][]string{}}
	for _, card := range cards {
		if err := card.Check(); err != nil {
			return nil, fmt.Errorf("building a catalog: %w", err)
		}
		e := newEntry(card)
		if _, ok := c.cards[e.Name]; ok {
			return nil, fmt.Errorf("building a catalog: two cards named %s", e.Name)
		}
		for _, f := range e.faces() {
			for i, h := range f.abilities {
				if t, ok := h.def.(*triggeredDef); ok && (t.zones.Has(zoneLibrary) || t.zones.Has(zoneHand)) {
					return nil, fmt.Errorf("building a catalog: card %s: face %s: triggered ability %d functions in a hand or library", e.Name, f.Name, i)
				}
			}
		}
		c.cards[e.Name] = e
		if missing := card.Missing(); len(missing) > 0 {
			c.missing[e.Name] = missing
		}
	}
	return c, nil
}

// newEntry returns the entry of the card, which has been checked.
func newEntry(card *model.OracleCard) *entry {
	e := &entry{layout: card.Layout()}
	e.face.build(card.Front()) // its abilities are keyed on the face in the entry
	for _, f := range card.Forms() {
		e.forms = append(e.forms, formFace{form: f.Form, face: newFace(f.Values)})
	}
	return e
}

// lookup returns the entry of the named card; ok is false for a card the catalog doesn't hold. A nil catalog holds none.
func (c *Catalog) lookup(name string) (e *entry, ok bool) {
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

// Missing returns what of the named card's Oracle text the engine doesn't play, which a game plays the card without ([model.PartlyWired]):
// nil for a card it plays whole, or one the catalog doesn't hold.
func (c *Catalog) Missing(name string) []string {
	if c == nil {
		return nil
	}
	return slices.Clone(c.missing[name])
}

// newFace returns the face with the copiable values, and the abilities they give: what the engine plays of them.
func newFace(v model.CopiableValues) *face {
	f := &face{}
	f.build(v)
	return f
}

// build makes the face the one with the copiable values, as [newFace] returns it. The keys of its abilities name it where it is, which nothing moves afterward.
func (f *face) build(v model.CopiableValues) {
	f.CopiableValues = v
	f.additional = costOf(v.AdditionalCost)
	f.keywords = v.Keywords
	for _, a := range v.Abilities {
		h := f.add(compileAbility(a, v.UsualZones()))
		f.keywords |= keywordsOf(h.def)
		s, ok := h.def.(*staticDef)
		if !ok {
			continue
		}
		if len(s.effect.parts.mods) > 0 {
			f.layeredIn |= s.zones
			if s.zones.Has(model.ZoneBattlefield) {
				f.layeredReach |= model.NewZoneSet(model.ZoneBattlefield) | s.effect.reaches
				if s.effect.parts.grantsStatics {
					f.layeredReach = model.EveryZone
				}
			}
		}
		f.controls = f.controls || s.zones.Has(model.ZoneBattlefield) && s.effect.parts.in(layerControl)
		if s.zones.Has(model.ZoneBattlefield) {
			f.grantsTriggers |= s.effect.parts.grantsTriggers
		}
		f.watchesItself = f.watchesItself || slices.ContainsFunc(s.replacements, model.ReplacementEffect.WatchesItself)
	}
	f.becomes = make([]*parts, len(v.AlternativeCosts))
	for i, a := range v.AlternativeCosts {
		if mods := a.Becomes(); mods != nil {
			p := compileAll(mods)
			f.becomes[i] = &p
		}
	}
}

// add adds the ability to those printed on the face, and returns its entry.
func (f *face) add(def abilityDef) held {
	h := held{def: def, key: abilityKey{face: f, part: len(f.abilities)}}
	f.abilities = append(f.abilities, h)
	return h
}

// costOf returns the cost the engine pays of what a card says it costs (118.8).
func costOf(c model.Cost) Cost {
	cost := Cost{Mana: c.Mana, Tap: c.Tap, SacrificeSelf: c.SacrificeSelf, Life: Fixed(c.Life), TapUntapped: c.TapUntapped, RemoveCounters: c.RemoveCounters, PutCounters: c.PutCounters, SacrificeN: c.SacrificeN, RemoveCountersAmong: c.RemoveCountersAmong, Choose: c.Choose}
	if c.Sacrifice != nil {
		cost.SacrificeN = model.SacrificeCost{N: 1, Filter: c.Sacrifice} // a spell's "sacrifice a [filter]" is sacrificed as "Sacrifice N [filter]" is (118.8)
	}
	if c.XLife {
		cost.Life = ValueOfX()
	}
	return cost
}
