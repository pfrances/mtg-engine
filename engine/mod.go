package engine

import (
	"cmp"
	"slices"

	"mtg-engine/model"
)

// layer is a layer in which continuous effects apply to an object's characteristics or control (613.1), in the order the layers apply.
// Layer 7, power and toughness, has sublayers of its own (613.4). Which layer a modification is in is the engine's to decide: see [mod].
type layer int

const (
	layerCopy       layer = iota + 1 // 1: copy effects (613.2)
	layerControl                     // 2: control-changing effects (613.1b)
	layerText                        // 3: text-changing effects (613.1c)
	layerType                        // 4: type-changing effects (613.1d)
	layerColor                       // 5: color-changing effects (613.1e)
	layerAbility                     // 6: ability-adding and ability-removing effects (613.1f)
	layerPTDefining                  // 7a: characteristic-defining abilities that define power and toughness (613.4a)
	layerPTSet                       // 7b: effects that set power and toughness to a value (613.4b)
	layerPTModify                    // 7c: effects and counters that modify power and toughness without setting it (613.4c)
	layerPTSwitch                    // 7d: effects that switch power and toughness (613.4d)
)

// layerSet is a set of layers.
type layerSet uint16

// mod is a modification of the characteristics of an object, or of who controls it, as [applyMod] applies it, in the one layer it is in (613.1-613.4): a [model.Mod] once compiled,
// or one only the engine makes, as a copy effect's, whose copiable values are a face (613.2a), or the control of a permanent a resolution gives (613.1b).
//
//sumtype:decl
type mod interface {
	Layer() layer
	isMod()
}

// copyOf gives the copiable values of the face, which replace those the object had (613.2a, 707.2).
type copyOf struct{ values *face }

func (copyOf) Layer() layer { return layerCopy }

func (copyOf) isMod() {}

// control gives control of the object to the player its effect's text calls "you" (613.1b, 109.5), which [appliedBy] says. It is the one place layer 2 sets a controller.
type control struct{}

func (control) Layer() layer { return layerControl }

func (control) isMod() {}

// setTypes is [model.SetTypes].
type setTypes struct{ types model.TypeLine }

func (setTypes) Layer() layer { return layerType }

func (setTypes) isMod() {}

// setCreatureTypes is [model.SetCreatureTypes].
type setCreatureTypes struct{ types model.List[string] }

func (setCreatureTypes) Layer() layer { return layerType }

func (setCreatureTypes) isMod() {}

// addTypes is [model.AddTypes].
type addTypes struct{ types model.TypeSet }

func (addTypes) Layer() layer { return layerType }

func (addTypes) isMod() {}

// addSubtypes is [model.AddSubtypes].
type addSubtypes struct{ subtypes model.List[string] }

func (addSubtypes) Layer() layer { return layerType }

func (addSubtypes) isMod() {}

// loseAll is [model.LoseAll].
type loseAll struct{}

func (loseAll) Layer() layer { return layerAbility }

func (loseAll) isMod() {}

// addKeywords is [model.AddKeywords].
type addKeywords struct{ keywords model.KeywordSet }

func (addKeywords) Layer() layer { return layerAbility }

func (addKeywords) isMod() {}

// loseKeywords is [model.LoseKeywords].
type loseKeywords struct{ keywords model.KeywordSet }

func (loseKeywords) Layer() layer { return layerAbility }

func (loseKeywords) isMod() {}

// grant is [model.GrantAbility]: it adds the ability to the object's, keyed on who grants it and on index, its place among
// the modifications of the effect (607.5).
type grant struct {
	def   abilityDef
	index int
}

func (grant) Layer() layer { return layerAbility }

func (grant) isMod() {}

// addEnchant is [model.AddEnchant], whose filter is the same one in every table of the layers.
type addEnchant struct{ enchants *model.ObjectFilter }

func (addEnchant) Layer() layer { return layerAbility }

func (addEnchant) isMod() {}

// setPT is [model.SetPT]. reads is whether its value is [model.Dynamic]: it reads the game for each object it applies to (613.8a), which is the one thing that lets an effect
// depend on another once it has started. A setPT that reads is applied once bound ([bound]), to the value read for the object.
// defining is whether a characteristic-defining ability sets them, which it does in layer 7a (613.4a), before the others set them in 7b (613.4b).
type setPT struct {
	pt              model.Value[model.PT]
	reads, defining bool
}

func (s setPT) Layer() layer {
	if s.defining {
		return layerPTDefining
	}
	return layerPTSet
}

func (setPT) isMod() {}

// modifyPT is [model.ModifyPT].
type modifyPT struct{ pt model.PT }

func (modifyPT) Layer() layer { return layerPTModify }

func (modifyPT) isMod() {}

// compile returns the modification the layers apply, once for the ability or the resolution it is of; ok is false for none.
// index is its place among the modifications of its effect.
func compile(m model.Mod, index int) (compiled mod, ok bool) {
	switch m := m.(type) {
	case model.GainControl:
		return control{}, true
	case model.SetTypes:
		return setTypes{m.Types}, true
	case model.SetCreatureTypes:
		return setCreatureTypes{m.Types}, true
	case model.AddTypes:
		return addTypes{m.Types}, true
	case model.AddSubtypes:
		return addSubtypes{m.Subtypes}, true
	case model.LoseAll:
		return loseAll{}, true
	case model.AddKeywords:
		return addKeywords{m.Keywords}, true
	case model.LoseKeywords:
		return loseKeywords{m.Keywords.WithVariants()}, true // 702.11e
	case model.GrantAbility:
		return grant{def: compileAbility(m.Ability, model.NewZoneSet(model.ZoneBattlefield)), index: index}, true
	case model.AddEnchant:
		return addEnchant{&m.Enchants}, true
	case model.SetPT:
		_, fixed := m.PT.Fixed()
		return setPT{pt: m.PT, reads: !fixed}, true
	case model.ModifyPT:
		return modifyPT{m.PT}, true
	}
	return nil, false
}

// bound returns the modification with what it reads fixed: the value read for the object, as the caller read it before any object changed (611.3a, 613.8a).
// A modification that reads nothing is its own.
func bound(m mod, read model.PT) mod {
	if s, ok := m.(setPT); ok && s.reads {
		return setPT{pt: model.Fixed(read), defining: s.defining}
	}
	return m
}

// parts are the modifications of one continuous effect, in the order they apply in each layer (613.6).
// Nothing changes them once built: they are shared by every table of the layers, and by clones of the game.
type parts struct {
	mods []mod
	// layers are the layers some modification is in: the effect has a part in each.
	layers layerSet
	// reads are the layers in which a modification reads the game (see [setPT]), where the effect may depend on another one once it has started (613.8a).
	reads layerSet
	// loses reports whether a modification has the objects lose all abilities (613.1f), and grants whether one grants them an ability.
	loses, grants bool
	// grantsStatics reports whether one grants them a static ability that applies in a layer, whose effect is generated as it is gained ([Game.applyLayer]).
	grantsStatics bool
	// grantsTriggers are the kinds of events the triggered abilities it grants can trigger on.
	grantsTriggers model.EventKinds
}

// newParts returns the modifications as the parts of an effect.
func newParts(mods ...mod) parts {
	p := parts{mods: mods}
	for _, m := range mods {
		p.layers |= 1 << m.Layer()
		if s, ok := m.(setPT); ok && s.reads {
			p.reads |= 1 << m.Layer()
		}
		_, loses := m.(loseAll)
		g, grants := m.(grant)
		p.loses, p.grants = p.loses || loses, p.grants || grants
		if s, ok := g.def.(*staticDef); grants && ok && len(s.effect.parts.mods) > 0 {
			p.grantsStatics = true
		}
		if t, ok := g.def.(*triggeredDef); grants && ok {
			p.grantsTriggers |= t.t.Kinds()
		}
	}
	return p
}

// compileAll returns the parts of an effect the modifications are.
func compileAll(mods []model.Mod) parts {
	compiled := make([]mod, 0, len(mods))
	for i, m := range mods {
		if c, ok := compile(m, i); ok {
			compiled = append(compiled, c)
		}
	}
	return newParts(compiled...)
}

// in reports whether the effect has a part in the layer (613.6).
func (p *parts) in(l layer) bool { return p.layers.Has(l) }

// Has reports whether the set holds the layer.
func (s layerSet) Has(l layer) bool { return s&(1<<l) != 0 }

// applyMod applies the modification to the state and characteristics of an object it affects: the one place a modification does anything to them.
// A [setPT] that reads must be [bound] first. by is the effect that applies it, which an ability it grants is keyed on and has the timestamp of.
func applyMod(m mod, st *objectState, c *characteristics, by appliedBy) {
	switch m := m.(type) {
	case copyOf:
		*c = valuesAs(m.values, mvOwn)
	case control:
		st.controller = by.you
	case setTypes:
		c.types, c.subtypes = m.types.Types, m.types.Subtypes
	case setCreatureTypes:
		c.subtypes = creatureTypesAs(c.subtypes, m.types)
	case addTypes:
		c.types |= m.types
	case addSubtypes:
		c.subtypes = subtypesWith(c.subtypes, m.subtypes)
	case loseAll:
		c.loseAll()
	case addKeywords:
		c.keywords |= m.keywords
	case loseKeywords:
		c.loseKeywords(m.keywords)
	case grant:
		key := by.key
		key.mod = m.index
		c.abilities = append(slices.Clip(c.abilities), held{def: m.def, key: key, grantedAt: by.at}) // the face's own slice isn't ours to write in
		c.keywords |= keywordsOf(m.def)
	case addEnchant:
		c.enchant = m.enchants
	case setPT:
		fixed, _ := m.pt.Fixed()
		c.power, c.toughness = fixed.Power, fixed.Toughness
	case modifyPT:
		c.power += m.pt.Power
		c.toughness += m.pt.Toughness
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
	lost := func(h held) bool { return keywordsOf(h.def)&keywords != 0 }
	if slices.ContainsFunc(c.abilities, lost) {
		c.abilities = slices.DeleteFunc(slices.Clone(c.abilities), lost) // the face's own slice, which every object of the card shares, isn't ours to write in
	}
}

// appliedBy is the effect that applies a modification: the key an ability it grants is an instance of (607.5), the effect's timestamp, which a static ability it grants
// has if it is later than its object's (613.7a), and you, the player its text calls "you" (109.5), whom a modification of control gives control to (613.1b).
type appliedBy struct {
	key abilityKey
	at  timestamp
	you PlayerID
}

// staticEffect is what a static ability does to the characteristics of objects (611.3a), compiled once for the ability: its [model.Continuous].
type staticEffect struct {
	objects func(v model.View, o model.Object) bool
	// reaches are the zones of the objects other than its own that objects may report ([objectsOf]).
	reaches model.ZoneSet
	parts   parts
}

// compileStatic returns the static ability that applies the modifications to the objects its scope reports, a characteristic-defining one if defining (604.3),
// whose power and toughness are set in layer 7a (613.4a).
func compileStatic(scope model.Scope, mods []model.Mod, defining bool) staticEffect {
	p := compileAll(mods)
	if defining {
		for i, m := range p.mods {
			if s, ok := m.(setPT); ok {
				s.defining = true
				p.mods[i] = s
			}
		}
		p = newParts(p.mods...)
	}
	objects, reaches := objectsOf(scope)
	return staticEffect{objects: objects, reaches: reaches, parts: p}
}

// objectsOf returns what a static ability's scope reports of an object (611.3a): the zones a [model.Matching] has, and its filter;
// and the zones of the objects other than the ability's own it may report, which the one check of the zones decides: none for a filter that is This, its object alone.
// A static ability's scope is one whenever it has modifications: [model.OracleCard.Check] rejects any other.
func objectsOf(scope model.Scope) (objects func(v model.View, o model.Object) bool, reaches model.ZoneSet) {
	if s, ok := scope.(model.Matching); ok {
		zones := zonesOf(s)
		if !s.Filter.This {
			reaches = zones
		}
		return func(v model.View, o model.Object) bool { return zones.Has(o.Zone) && s.Filter.Matches(v, o) }, reaches
	}
	return func(model.View, model.Object) bool { return false }, 0
}

// zonesOf returns the zones a [model.Matching] is about: the battlefield if it has none (611.3a), and every zone if it is the source itself,
// which it is in whatever zone the ability functions (113.6).
func zonesOf(m model.Matching) model.ZoneSet {
	if m.Filter.This {
		return model.EveryZone
	}
	return cmp.Or(m.Zones, model.NewZoneSet(model.ZoneBattlefield))
}
