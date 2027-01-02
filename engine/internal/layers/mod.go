package layers

import (
	"slices"

	"mtg-engine/internal/cardtext"
	"mtg-engine/model"
)

// applyMod applies the modification to the state and characteristics of an object it affects: the one place a modification does anything to them.
// A modification that reads ([cardtext.Reads]) must be bound ([cardtext.Bind]) first. by is the effect that applies it, which an ability it grants is keyed on and has the timestamp of, as has one a resolution's copy effect gives.
func applyMod(m cardtext.Mod, st *ObjectState, c *Characteristics, by appliedBy) {
	if modifiesPT(m) && noncreaturePermanent(*st, c) {
		return // 208.3a
	}
	switch m := m.(type) {
	case cardtext.CopyOf:
		*c = ValuesAs(m.Values, MVOwn)
		if by.key.Effect != 0 {
			c.Abilities = createdAt(c.Abilities, by.at) // 613.7a; those of the copy an object entered as are its own
		}
	case cardtext.Control:
		st.Controller = m.Gainer(by.you)
	case cardtext.ControlOf:
		st.Controller = m.Gainer(by.you)
	case cardtext.SetTypes:
		c.Types, c.Subtypes = m.Types.Types, m.Types.Subtypes
	case cardtext.SetCreatureTypes:
		types, _ := m.Types.Fixed()
		c.Subtypes = creatureTypesAs(c.Subtypes, types)
	case cardtext.AddTypes:
		c.Types |= m.Types
	case cardtext.NotACreature:
		c.Types &^= model.NewTypeSet(model.CardTypeCreature)
		if !c.Types.Has(model.CardTypeKindred) {
			c.Subtypes = creatureTypesAs(c.Subtypes, model.List[string]{}) // 205.1a
		}
	case cardtext.AddSubtypes:
		c.Subtypes = subtypesWith(c.Subtypes, m.Subtypes)
	case cardtext.AddChosenType:
		if by.chosen.CreatureType != "" {
			c.Subtypes = subtypesWith(c.Subtypes, model.ListOf(by.chosen.CreatureType))
		}
	case cardtext.SetColors:
		c.Colors = m.Colors
	case cardtext.AddColors:
		c.Colors |= m.Colors
	case cardtext.LoseAll:
		c.loseAll()
	case cardtext.AddKeywords:
		c.Keywords |= m.Keywords
	case cardtext.LoseKeywords:
		c.loseKeywords(m.Keywords)
	case cardtext.Grant:
		c.grant(m, by)
	case cardtext.ProtectionFromChosenCardType:
		if g, ok := m.Of(by.chosen.CardType); ok {
			c.grant(g, by)
		}
	case cardtext.SpellText:
		c.retext(m)
	case cardtext.AddEnchant:
		c.Enchant = m.Enchants
	case cardtext.SetPT:
		fixed, _ := m.PT.Fixed()
		c.Power, c.Toughness = fixed.Power, fixed.Toughness
	case cardtext.ModifyPT:
		fixed, _ := m.PT.Fixed()
		c.Power += fixed.Power
		c.Toughness += fixed.Toughness
	}
}

// grant has the object gain the ability the effect grants (613.1f).
func (c *Characteristics) grant(g cardtext.Grant, by appliedBy) {
	key := by.key
	key.Mod = g.Index
	c.Abilities = append(slices.Clip(c.Abilities), cardtext.Ability{Def: g.Def, Key: key, GrantedAt: by.at}) // the face's own slice isn't ours to write in
	c.Keywords |= cardtext.KeywordsOf(g.Def)
}

// retext has the spell's ability read as the text-changing effect has it (612.1).
func (c *Characteristics) retext(t cardtext.SpellText) {
	c.Abilities = slices.Clone(c.Abilities) // the face's own slice, which every object of the card shares, isn't ours to write in
	for i := range c.Abilities {
		if _, ok := c.Abilities[i].Def.(*cardtext.SpellDef); ok {
			c.Abilities[i].Def = t.Def
		}
	}
}

// createdAt returns the abilities a resolution's copy effect gives, each with the effect's timestamp as that of the effect that created it (613.7a).
func createdAt(abilities []cardtext.Ability, at cardtext.Timestamp) []cardtext.Ability {
	created := slices.Clone(abilities) // the face's own slice, which every object with the face shares, isn't ours to write in
	for i := range created {
		created[i].GrantedAt = at
	}
	return created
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
func (c *Characteristics) loseAll() {
	c.Keywords, c.Restrictions, c.Abilities = 0, 0, nil
	c.LostAll = true
}

// loseKeywords has the object lose every instance of the keyword abilities (113.10b): those of its set, and those that are abilities of their own, as equip and toxic.
// The index of its keywords loses them all, so it stays the keywords of what is left.
func (c *Characteristics) loseKeywords(keywords model.KeywordSet) {
	c.Keywords &^= keywords
	lost := func(ab cardtext.Ability) bool { return cardtext.KeywordsOf(ab.Def)&keywords != 0 }
	if slices.ContainsFunc(c.Abilities, lost) {
		c.Abilities = slices.DeleteFunc(slices.Clone(c.Abilities), lost) // the face's own slice, which every object of the card shares, isn't ours to write in
	}
}

// appliedBy is the effect that applies a modification: the key an ability it grants is an instance of (607.5), the effect's timestamp, which a static ability it grants
// has if it is later than its object's (613.7a), you, the player its text calls "you" (109.5), whom a modification of control gives control to (613.1b), and what was chosen
// for the object whose static ability it is (607.2d).
type appliedBy struct {
	key    cardtext.AbilityKey
	at     cardtext.Timestamp
	you    model.PlayerID
	chosen model.Chosen
}
