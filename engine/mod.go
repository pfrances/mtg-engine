package engine

import (
	"slices"

	"mtg-engine/model"
)

// mod is a modification of the characteristics of an object, or of who controls it, as [applyMod] applies it, in the one layer it is in (613.1-613.4): a [model.Mod] once compiled,
// or one only the engine makes, as a copy effect's, whose copiable values are a face (613.2a), or the control of a permanent a resolution gives (613.1b).
//
//sumtype:decl
type mod interface {
	layer() model.Layer
}

type (
	// copyOf gives the copiable values of the face, which replace those the object had (613.2a, 707.2).
	copyOf struct{ values *face }
	// control gives control of the object to the player (613.1b). It is the one place layer 2 sets a controller.
	control struct{ by PlayerID }
	// setTypes is [model.SetTypes]; addTypes is [model.AddTypes]; loseAll is [model.LoseAll]; addKeywords is [model.AddKeywords]; addToxic is [model.AddToxic].
	setTypes        struct{ types model.TypeLine }
	addTypes        struct{ types TypeSet }
	loseAll         struct{}
	addKeywords     struct{ keywords KeywordSet }
	addToxic        struct{ n int }
	addHexproofFrom struct{ colors model.Colors }
	addManaAbility  struct{ ability model.ManaAbility }
	// addEnchant is [model.AddEnchant], whose filter is the same one in every table of the layers.
	addEnchant struct{ enchants *ObjectFilter }
	// setPT is [model.SetPT]; modifyPT is [model.ModifyPT].
	setPT    struct{ pt model.Value[model.PT] }
	modifyPT struct{ pt model.PT }
)

func (copyOf) layer() model.Layer          { return model.LayerCopy }
func (control) layer() model.Layer         { return model.LayerControl }
func (setTypes) layer() model.Layer        { return model.LayerType }
func (addTypes) layer() model.Layer        { return model.LayerType }
func (loseAll) layer() model.Layer         { return model.LayerAbility }
func (addKeywords) layer() model.Layer     { return model.LayerAbility }
func (addToxic) layer() model.Layer        { return model.LayerAbility }
func (addHexproofFrom) layer() model.Layer { return model.LayerAbility }
func (addManaAbility) layer() model.Layer  { return model.LayerAbility }
func (addEnchant) layer() model.Layer      { return model.LayerAbility }
func (setPT) layer() model.Layer           { return model.LayerPTSet }
func (modifyPT) layer() model.Layer        { return model.LayerPTModify }

// compile returns the modification the layers apply, once for the ability or the resolution it is of. A resolution's effect applies without a game to read (611.2d),
// so resolving is true for it, and ok is false for a modification with a [model.Dynamic] value, which it doesn't apply.
func compile(m model.Mod, resolving bool) (compiled mod, ok bool) {
	switch m := m.(type) {
	case model.SetTypes:
		return setTypes{m.Types}, true
	case model.AddTypes:
		return addTypes{m.Types}, true
	case model.LoseAll:
		return loseAll{}, true
	case model.AddKeywords:
		return addKeywords{m.Keywords}, true
	case model.AddToxic:
		return addToxic{m.N}, true
	case model.AddHexproofFrom:
		return addHexproofFrom{m.Colors}, true
	case model.AddManaAbility:
		return addManaAbility{m.Ability}, true
	case model.AddEnchant:
		return addEnchant{&m.Enchants}, true
	case model.SetPT:
		_, fixed := m.PT.Fixed()
		return setPT{m.PT}, fixed || !resolving
	case model.ModifyPT:
		return modifyPT{m.PT}, true
	}
	return nil, false
}

// layerSet is a set of layers.
type layerSet uint16

// parts are the modifications of one continuous effect, in the order they apply in each layer (613.6).
// Nothing changes them once built: they are shared by every table of the layers, and by clones of the game.
type parts struct {
	mods []mod
	// layers are the layers some modification is in: the effect has a part in each.
	layers layerSet
	// reads reports whether a modification reads the game for each object (613.8a): [model.Dynamic], which is the one that may depend on another effect once the effect has started.
	reads bool
	// loses reports whether a modification has the objects lose all abilities (613.1f).
	loses bool
}

// newParts returns the modifications as the parts of an effect.
func newParts(mods ...mod) parts {
	p := parts{mods: mods}
	for _, m := range mods {
		p.layers |= 1 << m.layer()
		p.reads = p.reads || readsGame(m)
		_, loses := m.(loseAll)
		p.loses = p.loses || loses
	}
	return p
}

// compileAll returns the parts of an effect the modifications are, those a resolution applies if resolving ([compile]).
func compileAll(mods []model.Mod, resolving bool) parts {
	compiled := make([]mod, 0, len(mods))
	for _, m := range mods {
		if c, ok := compile(m, resolving); ok {
			compiled = append(compiled, c)
		}
	}
	return newParts(compiled...)
}

// in reports whether the effect has a part in the layer (613.6).
func (p *parts) in(l model.Layer) bool { return p.layers&(1<<l) != 0 }

// controller returns the player the parts give control of the objects to (613.1b); ok is false if they give none.
func (p *parts) controller() (by PlayerID, ok bool) {
	for _, m := range p.mods {
		if c, is := m.(control); is {
			return c.by, true
		}
	}
	return 0, false
}

// readsGame reports whether the modification reads the game for each object it applies to.
func readsGame(m mod) bool {
	_, reads := dynamicPT(m)
	return reads
}

// dynamicPT returns the power and toughness the modification sets if it is a [model.Dynamic] one; ok is false for any other modification.
func dynamicPT(m mod) (value model.Value[model.PT], ok bool) {
	s, isSet := m.(setPT)
	if !isSet {
		return model.Value[model.PT]{}, false
	}
	_, fixed := s.pt.Fixed()
	return s.pt, !fixed
}

// applyMod applies the modification to the state and characteristics of an object it affects: the one place a modification does anything to them.
// A power and toughness that is [model.Dynamic] is the one read for the object, at, which the caller read before any object changed (611.3a, 613.8a).
func applyMod(m mod, st *objectState, c *characteristics, at model.PT) {
	switch m := m.(type) {
	case copyOf:
		*c = valuesAs(m.values, mvOwn)
	case control:
		st.controller = m.by
	case setTypes:
		c.types, c.subtypes = m.types.Types, m.types.Subtypes
	case addTypes:
		c.types |= m.types
	case loseAll:
		c.loseAll()
	case addKeywords:
		c.keywords |= m.keywords
	case addToxic:
		c.toxic += m.n // 702.164b
	case addHexproofFrom:
		c.hexproofFrom |= m.colors
	case addManaAbility:
		c.abilities = append(slices.Clip(c.abilities), Ability{Mana: m.ability}) // the face's own slice isn't ours to write in
	case addEnchant:
		c.enchant = m.enchants
	case setPT:
		if fixed, ok := m.pt.Fixed(); ok {
			at = fixed
		}
		c.power, c.toughness = at.Power, at.Toughness
	case modifyPT:
		c.power += m.pt.Power
		c.toughness += m.pt.Toughness
	}
}

// loseAll has the object lose all its abilities (613.1f).
func (c *characteristics) loseAll() {
	c.keywords, c.toxic, c.hexproofFrom, c.restrictions, c.abilities, c.lostAbilities = 0, 0, 0, 0, nil, true
}

// staticEffect is a static ability of a face that modifies the characteristics of objects (611.3a), compiled once for the face: [model.LayeredEffect], or a grant to itself.
type staticEffect struct {
	objects func(v model.View, o model.Object) bool
	parts   parts
}

// compileStatic returns the static ability that applies the modifications to the objects it reports.
func compileStatic(objects func(v model.View, o model.Object) bool, mods []model.Mod) staticEffect {
	return staticEffect{objects: objects, parts: compileAll(mods, false)}
}
