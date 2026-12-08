package engine

import (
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
			for i, h := range f.abilities {
				if t, ok := h.def.(*triggeredDef); ok && (t.zones.Has(zoneLibrary) || t.zones.Has(zoneHand)) {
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
	e := &entry{castAsItself: card.CastAsItself()}
	e.face.build(card.Front()) // its abilities are keyed on the face in the entry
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
	f := &face{}
	f.build(v)
	return f
}

// build makes the face the one with the copiable values, as [newFace] returns it. The keys of its abilities name it where it is, which nothing moves afterward.
func (f *face) build(v model.CopiableValues) {
	f.CopiableValues = v
	f.additional = costOf(v.AdditionalCost)
	usual := model.NewZoneSet(zoneBattlefield) // 113.6
	if !v.Types.IsPermanent() {
		usual = model.NewZoneSet(zoneStack)
	}
	for _, a := range printedAbilities(&v) {
		h := f.add(compileAbility(a, usual))
		if s, ok := h.def.(*staticDef); ok && len(s.effect.parts.mods) > 0 {
			f.layered = append(f.layered, layeredStatic{key: h.key, s: s})
		}
	}
	for _, grant := range v.SelfGrants {
		s := &staticDef{zones: model.NewZoneSet(zoneBattlefield, zoneStack)} // 113.6e
		objects := func(v model.View, o model.Object) bool { return o.ID == v.Source() && grant.AsLongAs(v) }
		s.effect = compileStatic(objects, []model.Mod{model.AddKeywords{Keywords: grant.Keywords}})
		f.granted = append(f.granted, layeredStatic{key: f.add(s).key, s: s})
	}
	if len(v.Replacements) > 0 {
		own := &staticDef{self: true, zones: model.NewZoneSet(zoneLibrary, zoneHand, zoneBattlefield, zoneGraveyard, zoneStack, zoneExile, zoneCommand)} // 113.6b, 113.6h
		for _, r := range v.Replacements {
			own.replacements = append(own.replacements, r)
		}
		f.add(own)
	}
	f.becomes = make([]*parts, len(v.AlternativeCosts))
	for i, a := range v.AlternativeCosts {
		if a.Becomes != nil {
			p := compileAll(a.Becomes, 0)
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

// printedAbilities returns the abilities the copiable values give, as [face].abilities lists them: those of the fields that held them before Abilities did, then those of Abilities.
// "{T}: Add ..." is a mana ability whose cost is {T}, and sacrificing its permanent if it says so (605.1a).
// TODO(#108): Abilities alone, once the cards are written with it.
func printedAbilities(v *model.CopiableValues) []model.Ability {
	var abilities []model.Ability
	if a := v.ManaAbility; a.Exists() {
		abilities = append(abilities, implicitTap(a))
	}
	for _, a := range v.Activated {
		abilities = append(abilities, a)
	}
	for _, a := range v.Triggered {
		abilities = append(abilities, a)
	}
	if s, ok := v.Spell(); ok {
		abilities = append(abilities, model.SpellAbility{Effect: s})
	}
	if rules := v.Statics.Cast.Mods(); len(rules) > 0 {
		abilities = append(abilities, model.Static{Effect: model.Continuous{Rules: rules}})
	}
	for _, e := range v.Statics.Layered {
		abilities = append(abilities, model.Static{Effect: e})
	}
	for _, e := range v.Statics.Costs {
		abilities = append(abilities, model.Static{Effect: model.Continuous{Rules: []model.ScopedRulesMod{{Mod: e}}}})
	}
	for _, e := range v.Statics.TotalCosts {
		abilities = append(abilities, model.Static{Effect: model.Continuous{Rules: []model.ScopedRulesMod{{Mod: e}}}})
	}
	for _, r := range v.Statics.Replacements {
		abilities = append(abilities, model.Static{Effect: model.Continuous{Replacements: []model.ReplacementEffect{r}}})
	}
	for _, r := range v.Statics.CounterReplacements {
		abilities = append(abilities, model.Static{Effect: model.Continuous{Replacements: []model.ReplacementEffect{model.CounterReplacement(r)}}})
	}
	for _, r := range v.Statics.ProliferateReplacements {
		abilities = append(abilities, model.Static{Effect: model.Continuous{Replacements: []model.ReplacementEffect{model.ProliferateReplacement(r)}}})
	}
	if v.Statics.NoMaximumHandSize {
		abilities = append(abilities, model.Static{Effect: model.Continuous{Rules: []model.ScopedRulesMod{{Mod: model.NoMaximumHandSize{}}}}})
	}
	return append(abilities, v.Abilities...)
}

// implicitTap returns the "{T}: Add ..." mana ability with its cost said: {T}, and sacrificing its permanent if it says so (605.1a).
// TODO(#108): gone once the cards are written with Abilities.
func implicitTap(a model.ManaAbility) model.ManaAbility {
	a.Cost = model.Cost{Tap: true, SacrificeSelf: a.SacrificeSelf}
	a.SacrificeSelf = false
	return a
}

// costOf returns the cost the engine pays of what a card says it costs (118.8).
func costOf(c model.Cost) Cost {
	cost := Cost{Mana: c.Mana, Tap: c.Tap, SacrificeSelf: c.SacrificeSelf, Life: Fixed(c.Life), TapUntapped: c.TapUntapped, RemoveCounters: c.RemoveCounters, PutCounters: c.PutCounters, SacrificeN: c.SacrificeN, RemoveCountersAmong: c.RemoveCountersAmong}
	if c.XLife {
		cost.Life = ValueOfX()
	}
	return cost
}
