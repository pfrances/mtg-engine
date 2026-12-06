package engine

import (
	"cmp"
	"fmt"

	"mtg-engine/model"
)

// Catalog is the cards that decks can name: those it is built with, and the engine's own, over which they prevail.
// Nothing changes it once it is built, so any number of games share one, concurrently too.
type Catalog struct {
	defs map[string]*CardDef // by name
}

// NewCatalog returns the catalog of the cards. It returns an error for a card that isn't one the rules know ([model.OracleCard.Check]), two cards with the same name,
// or a card with a triggered ability that functions in a hand or library, which the engine doesn't look through (603.2f).
func NewCatalog(cards ...*model.OracleCard) (*Catalog, error) {
	c := &Catalog{defs: make(map[string]*CardDef, len(cards))}
	for _, card := range cards {
		if err := card.Check(); err != nil {
			return nil, fmt.Errorf("building a catalog: %w", err)
		}
		def := definition(card.Front())
		for _, f := range card.Forms() {
			def.forms = append(def.forms, form{name: f.Name, def: definition(f.Values), fromHand: f.FromHand, transformed: f.Transformed})
		}
		def.formsOnly = !card.CastAsItself()
		if _, ok := c.defs[def.Name]; ok {
			return nil, fmt.Errorf("building a catalog: two cards named %s", def.Name)
		}
		for i := range def.Abilities {
			if zones := def.Abilities[i].zones; zones.Has(zoneLibrary) || zones.Has(zoneHand) {
				return nil, fmt.Errorf("building a catalog: card %s: triggered ability %d functions in a hand or library", def.Name, i)
			}
		}
		c.defs[def.Name] = def
	}
	return c, nil
}

// lookup returns the definition of the named card; ok is false for a card neither the catalog nor the engine's own cards hold. A nil catalog holds the engine's own cards only.
func (c *Catalog) lookup(name string) (def *CardDef, ok bool) {
	if c != nil {
		if def, ok := c.defs[name]; ok {
			return def, true
		}
	}
	def, ok = ownCards[name]
	return def, ok
}

// definition returns the engine's definition of what the copiable values describe.
// It lasts until the engine reads the copiable values themselves, once none of its own cards is left.
func definition(v model.CopiableValues) *CardDef {
	def := &CardDef{
		Name: v.Name, Cost: v.ManaCost, Supertypes: v.Supertypes, Types: v.Types, Subtypes: v.Subtypes,
		Keywords: v.Keywords, Toxic: v.Toxic, Restrictions: v.Restrictions, Power: v.Power, Toughness: v.Toughness,
		ColorIndicator: v.ColorIndicator,
	}
	def.AlternativeCosts, def.Own, def.Statics, def.Cast, def.OptionalCosts = v.AlternativeCosts, v.Own, v.Statics, v.Cast, v.OptionalCosts
	def.SelfGrants = v.SelfGrants
	def.Replacements = v.Replacements
	def.Enchant = v.Enchant
	def.SacrificeCost, def.ChooseCost = v.AdditionalCost.Sacrifice, v.AdditionalCost.Choose
	def.AdditionalCost = Cost{Mana: v.AdditionalCost.Mana, Life: Fixed(v.AdditionalCost.Life)}
	if v.AdditionalCost.XLife {
		def.AdditionalCost.Life = ValueOfX()
	}
	usual := model.NewZoneSet(zoneBattlefield) // 113.6
	if !v.Types.IsPermanent() {
		usual = model.NewZoneSet(zoneStack)
	}
	if v.ManaAbility.Exists() {
		def.Abilities = append(def.Abilities, Ability{Mana: v.ManaAbility})
	}
	for i := range v.Activated {
		a, effect := &v.Activated[i], v.Activated[i].Effect
		cost := Cost{Mana: a.Cost.Mana, Tap: a.Cost.Tap, SacrificeSelf: a.Cost.SacrificeSelf, Life: Fixed(a.Cost.Life), TapUntapped: a.Cost.TapUntapped}
		def.Abilities = append(def.Abilities, Ability{Activated: true, Cost: cost, SorcerySpeed: a.SorcerySpeed, effect: &effect})
	}
	for i := range v.Triggered {
		a := &v.Triggered[i]
		def.Abilities = append(def.Abilities, Ability{triggered: a, zones: cmp.Or(a.Zones(), usual)})
	}
	if s, ok := v.Spell(); ok {
		def.Abilities = append(def.Abilities, Ability{effect: &s})
	}
	return def
}
