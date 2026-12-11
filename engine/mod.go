package engine

import (
	"slices"

	"mtg-engine/internal/cardtext"
	"mtg-engine/model"
)

// applyMod applies the modification to the state and characteristics of an object it affects: the one place a modification does anything to them.
// A [cardtext.SetPT] that reads must be [cardtext.Bound] first. by is the effect that applies it, which an ability it grants is keyed on and has the timestamp of.
func applyMod(m cardtext.Mod, st *objectState, c *characteristics, by appliedBy) {
	switch m := m.(type) {
	case cardtext.CopyOf:
		*c = valuesAs(m.Values, mvOwn)
	case cardtext.Control:
		st.controller = by.you
	case cardtext.SetTypes:
		c.types, c.subtypes = m.Types.Types, m.Types.Subtypes
	case cardtext.SetCreatureTypes:
		c.subtypes = creatureTypesAs(c.subtypes, m.Types)
	case cardtext.AddTypes:
		c.types |= m.Types
	case cardtext.AddSubtypes:
		c.subtypes = subtypesWith(c.subtypes, m.Subtypes)
	case cardtext.LoseAll:
		c.loseAll()
	case cardtext.AddKeywords:
		c.keywords |= m.Keywords
	case cardtext.LoseKeywords:
		c.loseKeywords(m.Keywords)
	case cardtext.Grant:
		key := by.key
		key.Mod = m.Index
		c.abilities = append(slices.Clip(c.abilities), cardtext.Held{Def: m.Def, Key: key, GrantedAt: by.at}) // the face's own slice isn't ours to write in
		c.keywords |= cardtext.KeywordsOf(m.Def)
	case cardtext.AddEnchant:
		c.enchant = m.Enchants
	case cardtext.SetPT:
		fixed, _ := m.PT.Fixed()
		c.power, c.toughness = fixed.Power, fixed.Toughness
	case cardtext.ModifyPT:
		c.power += m.PT.Power
		c.toughness += m.PT.Toughness
	}
}

// creatureTypesAs returns the subtypes with the creature types they have replaced by those of the list, the others kept (205.1a).
func creatureTypesAs(subtypes, creatureTypes model.List[string]) model.List[string] {
	var kept []string
	for s := range subtypes.All {
		if !model.IsCreatureType(s) {
			kept = append(kept, s)
		}
	}
	for s := range creatureTypes.All {
		kept = append(kept, s)
	}
	return model.ListOf(kept...)
}

// subtypesWith returns the subtypes with those of added that they don't have.
func subtypesWith(subtypes, added model.List[string]) model.List[string] {
	all := slices.Collect(subtypes.All)
	for s := range added.All {
		if !subtypes.Has(s) {
			all = append(all, s)
		}
	}
	return model.ListOf(all...)
}

// loseAll has the object lose all its abilities (613.1f).
func (c *characteristics) loseAll() {
	c.keywords, c.restrictions, c.abilities = 0, 0, nil
}

// loseKeywords has the object lose every instance of the keyword abilities (113.10b): those of its set, and those that are abilities of their own, as equip and toxic.
// The index of its keywords loses them all, so it stays the keywords of what is left.
func (c *characteristics) loseKeywords(keywords KeywordSet) {
	c.keywords &^= keywords
	lost := func(h cardtext.Held) bool { return cardtext.KeywordsOf(h.Def)&keywords != 0 }
	if slices.ContainsFunc(c.abilities, lost) {
		c.abilities = slices.DeleteFunc(slices.Clone(c.abilities), lost) // the face's own slice, which every object of the card shares, isn't ours to write in
	}
}

// appliedBy is the effect that applies a modification: the key an ability it grants is an instance of (607.5), the effect's timestamp, which a static ability it grants
// has if it is later than its object's (613.7a), and you, the player its text calls "you" (109.5), whom a modification of control gives control to (613.1b).
type appliedBy struct {
	key cardtext.AbilityKey
	at  cardtext.Timestamp
	you PlayerID
}
