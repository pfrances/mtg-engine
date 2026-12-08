package engine

import (
	"cmp"
	"fmt"

	"mtg-engine/model"
)

// Catalog is the cards that decks can name.
// Nothing changes it once it is built, so any number of games share one, concurrently too.
type Catalog struct {
	cards map[string]*entry // by name
}

// NewCatalog returns the catalog of the cards. It returns an error for a card that isn't one the rules know ([model.OracleCard.Check]), two cards with the same name,
// or a card with a triggered ability that functions in a hand or library, which the engine doesn't look through (603.2f).
func NewCatalog(cards ...*model.OracleCard) (*Catalog, error) {
	c := &Catalog{cards: make(map[string]*entry, len(cards))}
	for _, card := range cards {
		if err := card.Check(); err != nil {
			return nil, fmt.Errorf("building a catalog: %w", err)
		}
		e := newEntry(card)
		if _, ok := c.cards[e.Name]; ok {
			return nil, fmt.Errorf("building a catalog: two cards named %s", e.Name)
		}
		for _, f := range e.faces() {
			for i := range f.abilities {
				if zones := f.abilities[i].zones; zones.Has(zoneLibrary) || zones.Has(zoneHand) {
					return nil, fmt.Errorf("building a catalog: card %s: face %s: triggered ability %d functions in a hand or library", e.Name, f.Name, i)
				}
			}
		}
		c.cards[e.Name] = e
	}
	return c, nil
}

// newEntry returns the entry of the card, which has been checked.
func newEntry(card *model.OracleCard) *entry {
	e := &entry{face: *newFace(card.Front()), castAsItself: card.CastAsItself()}
	for _, f := range card.Forms() {
		e.forms = append(e.forms, formFace{name: f.Name, face: newFace(f.Values), kind: f.Kind})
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

// newFace returns the face with the copiable values, and the abilities they give: what the engine plays of them.
func newFace(v model.CopiableValues) *face {
	f := &face{CopiableValues: v}
	f.additional = costOf(v.AdditionalCost)
	usual := model.NewZoneSet(zoneBattlefield) // 113.6
	if !v.Types.IsPermanent() {
		usual = model.NewZoneSet(zoneStack)
	}
	if v.ManaAbility.Exists() {
		f.abilities = append(f.abilities, Ability{Mana: v.ManaAbility})
	}
	for i := range v.Activated {
		a, effect := &v.Activated[i], v.Activated[i].Effect
		f.abilities = append(f.abilities, Ability{Activated: true, Cost: costOf(a.Cost), SorcerySpeed: a.SorcerySpeed, Loyalty: a.Loyalty, effect: &effect})
	}
	for i := range v.Triggered {
		a := &v.Triggered[i]
		f.abilities = append(f.abilities, Ability{triggered: a, zones: cmp.Or(a.Zones(), usual)})
	}
	if s, ok := v.Spell(); ok {
		f.abilities = append(f.abilities, Ability{effect: &s})
	}
	for _, e := range v.Statics.Layered {
		f.layered = append(f.layered, compileStatic(objectsOf(e.Objects), e.Mods))
	}
	for _, grant := range v.SelfGrants {
		objects := func(v model.View, o model.Object) bool { return o.ID == v.Source() && grant.AsLongAs(v) }
		f.granted = append(f.granted, compileStatic(objects, []model.Mod{model.AddKeywords{Keywords: grant.Keywords}}))
	}
	f.becomes = make([]*parts, len(v.AlternativeCosts))
	for i, a := range v.AlternativeCosts {
		if a.Becomes != nil {
			p := compileAll(a.Becomes, 0)
			f.becomes[i] = &p
		}
	}
	return f
}

// costOf returns the cost the engine pays of what a card says it costs (118.8).
func costOf(c model.Cost) Cost {
	cost := Cost{Mana: c.Mana, Tap: c.Tap, SacrificeSelf: c.SacrificeSelf, Life: Fixed(c.Life), TapUntapped: c.TapUntapped, RemoveCounters: c.RemoveCounters, PutCounters: c.PutCounters, SacrificeN: c.SacrificeN, RemoveCountersAmong: c.RemoveCountersAmong}
	if c.XLife {
		cost.Life = ValueOfX()
	}
	return cost
}
