package cardtext

import (
	"cmp"

	"mtg-engine/model"
)

// Layer is a layer in which continuous effects apply to an object's characteristics or control (613.1), in the order the layers apply.
// Layer 7, power and toughness, has sublayers of its own (613.4). Which layer a modification is in is the compiled modification's to say, not the card's: see [Mod].
type Layer int

const (
	LayerCopy       Layer = iota + 1 // 1: copy effects (613.2)
	LayerControl                     // 2: control-changing effects (613.1b)
	LayerText                        // 3: text-changing effects (613.1c)
	LayerType                        // 4: type-changing effects (613.1d)
	LayerColor                       // 5: color-changing effects (613.1e)
	LayerAbility                     // 6: ability-adding and ability-removing effects (613.1f)
	LayerPTDefining                  // 7a: characteristic-defining abilities that define power and toughness (613.4a)
	LayerPTSet                       // 7b: effects that set power and toughness to a value (613.4b)
	LayerPTModify                    // 7c: effects and counters that modify power and toughness without setting it (613.4c)
	LayerPTSwitch                    // 7d: effects that switch power and toughness (613.4d)
)

// LayerSet is a set of layers.
type LayerSet uint16

// Has reports whether the set holds the layer.
func (s LayerSet) Has(l Layer) bool { return s&(1<<l) != 0 }

// Mod is a modification of the characteristics of an object, or of who controls it, as the layers apply it, in the one layer it is in (613.1-613.4): a [model.Mod] once compiled,
// or one only the engine makes, as a copy effect's, whose copiable values are a face (613.2a), or the control of a permanent a resolution gives (613.1b).
//
//sumtype:decl
type Mod interface {
	Layer() Layer
	isMod()
}

// CopyOf gives the copiable values of the face, which replace those the object had (613.2a, 707.2).
type CopyOf struct{ Values *Face }

func (CopyOf) Layer() Layer { return LayerCopy }

func (CopyOf) isMod() {}

// ControlMod is a modification that gives control of the object to a player (613.1b): [Control] or [ControlOf].
type ControlMod interface {
	Mod
	// Gainer returns the player given control, you being the player the effect that applies it calls "you".
	Gainer(you model.PlayerID) model.PlayerID
}

// Control gives control of the object to the player its effect's text calls "you" (613.1b, 109.5), which the effect that applies it says.
type Control struct{}

func (Control) Layer() Layer { return LayerControl }

func (Control) isMod() {}

func (Control) Gainer(you model.PlayerID) model.PlayerID { return you }

// ControlOf is [model.PlayerGainsControl]: it gives control of the object to the player its effect's text names.
type ControlOf struct{ Player model.PlayerID }

func (ControlOf) Layer() Layer { return LayerControl }

func (ControlOf) isMod() {}

func (c ControlOf) Gainer(model.PlayerID) model.PlayerID { return c.Player }

// SetTypes is [model.SetTypes].
type SetTypes struct{ Types model.TypeLine }

func (SetTypes) Layer() Layer { return LayerType }

func (SetTypes) isMod() {}

// SetCreatureTypes is [model.SetCreatureTypes].
type SetCreatureTypes struct {
	Types model.Value[model.List[string]]
	Reads bool
}

func (SetCreatureTypes) Layer() Layer { return LayerType }

func (SetCreatureTypes) isMod() {}

// AddTypes is [model.AddTypes].
type AddTypes struct{ Types model.TypeSet }

func (AddTypes) Layer() Layer { return LayerType }

func (AddTypes) isMod() {}

// NotACreature is [model.NotACreature].
type NotACreature struct{}

func (NotACreature) Layer() Layer { return LayerType }

func (NotACreature) isMod() {}

// AddSubtypes is [model.AddSubtypes].
type AddSubtypes struct{ Subtypes model.List[string] }

func (AddSubtypes) Layer() Layer { return LayerType }

func (AddSubtypes) isMod() {}

// AddChosenType is [model.AddChosenType].
type AddChosenType struct{}

// Layer returns the type layer (613.1d).
func (AddChosenType) Layer() Layer { return LayerType }

func (AddChosenType) isMod() {}

// ProtectionFromChosenCardType is [model.ProtectionFromChosenCardType]: it adds the protection ability of the card type chosen, which Of tells.
type ProtectionFromChosenCardType struct {
	// byType is "protection from [type]" (702.16a) of each card type, by the type.
	byType []AbilityDef
	// Index is its place among the modifications of the effect, as [Grant]'s.
	Index int
}

// Layer returns the ability layer (613.1f).
func (ProtectionFromChosenCardType) Layer() Layer { return LayerAbility }

func (ProtectionFromChosenCardType) isMod() {}

// Of returns the grant of the protection from the card type; ok is false for none.
func (m ProtectionFromChosenCardType) Of(t model.CardType) (Grant, bool) {
	if t == 0 {
		return Grant{}, false
	}
	return Grant{Def: m.byType[t], Index: m.Index}, true
}

// SetColors is [model.SetColors].
type SetColors struct{ Colors model.Colors }

// Layer returns the color layer (613.1e).
func (SetColors) Layer() Layer { return LayerColor }

func (SetColors) isMod() {}

// AddColors is [model.AddColors].
type AddColors struct{ Colors model.Colors }

// Layer returns the color layer (613.1e).
func (AddColors) Layer() Layer { return LayerColor }

func (AddColors) isMod() {}

// LoseAll is [model.LoseAll].
type LoseAll struct{}

func (LoseAll) Layer() Layer { return LayerAbility }

func (LoseAll) isMod() {}

// AddKeywords is [model.AddKeywords].
type AddKeywords struct{ Keywords model.KeywordSet }

func (AddKeywords) Layer() Layer { return LayerAbility }

func (AddKeywords) isMod() {}

// LoseKeywords is [model.LoseKeywords].
type LoseKeywords struct{ Keywords model.KeywordSet }

func (LoseKeywords) Layer() Layer { return LayerAbility }

func (LoseKeywords) isMod() {}

// Grant is [model.GrantAbility]: it adds the ability to the object's, keyed on who grants it and on Index, its place among
// the modifications of the effect (607.5).
type Grant struct {
	Def   AbilityDef
	Index int
}

func (Grant) Layer() Layer { return LayerAbility }

func (Grant) isMod() {}

// SpellText is [model.OverloadedText]: the spell ability the spell has instead of its own, whose key it keeps.
type SpellText struct{ Def AbilityDef }

// Layer returns the text layer (613.1c).
func (SpellText) Layer() Layer { return LayerText }

func (SpellText) isMod() {}

// AddEnchant is [model.AddEnchant], whose filter is the same one in every table of the layers.
type AddEnchant struct{ Enchants *model.ObjectFilter }

func (AddEnchant) Layer() Layer { return LayerAbility }

func (AddEnchant) isMod() {}

// SetPT is [model.SetPT]. Reads is whether its value is [model.Dynamic]: it reads the game for each object it applies to (613.8a), which is the one thing that lets an effect
// depend on another once it has started. A SetPT that reads is applied once bound ([Bind]), to the value read for the object.
// Defining is whether a characteristic-defining ability sets them, which it does in layer 7a (613.4a), before the others set them in 7b (613.4b).
type SetPT struct {
	PT              model.Value[model.PT]
	Reads, Defining bool
}

func (s SetPT) Layer() Layer {
	if s.Defining {
		return LayerPTDefining
	}
	return LayerPTSet
}

func (SetPT) isMod() {}

// ModifyPT is [model.ModifyPT]. Reads is as [SetPT]'s.
type ModifyPT struct {
	PT    model.Value[model.PT]
	Reads bool
}

func (ModifyPT) Layer() Layer { return LayerPTModify }

func (ModifyPT) isMod() {}

// compile returns the modification the layers apply, once for the ability or the resolution it is of; ok is false for none.
// index is its place among the modifications of its effect.
func compile(m model.Mod, index int) (compiled Mod, ok bool) {
	switch m := m.(type) {
	case model.GainControl:
		return Control{}, true
	case model.PlayerGainsControl:
		return ControlOf{m.Player}, true
	case model.SetTypes:
		return SetTypes{m.Types}, true
	case model.SetCreatureTypes:
		_, fixed := m.Types.Fixed()
		return SetCreatureTypes{Types: m.Types, Reads: !fixed}, true
	case model.AddTypes:
		return AddTypes{m.Types}, true
	case model.NotACreature:
		return NotACreature{}, true
	case model.AddSubtypes:
		return AddSubtypes{m.Subtypes}, true
	case model.AddChosenType:
		return AddChosenType{}, true
	case model.ProtectionFromChosenCardType:
		byType := make([]AbilityDef, model.CardTypeSorcery+1)
		for t := model.CardTypeArtifact; t <= model.CardTypeSorcery; t++ {
			byType[t] = protection(model.ObjectFilter{Types: model.NewTypeSet(t)}, model.NewZoneSet(model.ZoneBattlefield))
		}
		return ProtectionFromChosenCardType{byType: byType, Index: index}, true
	case model.SetColors:
		return SetColors{m.Colors}, true
	case model.AddColors:
		return AddColors{m.Colors}, true
	case model.LoseAll:
		return LoseAll{}, true
	case model.AddKeywords:
		return AddKeywords{m.Keywords}, true
	case model.LoseKeywords:
		return LoseKeywords{m.Keywords.WithVariants()}, true // 702.11e
	case model.GrantAbility:
		return Grant{Def: compileAbility(m.Ability, model.NewZoneSet(model.ZoneBattlefield)), Index: index}, true
	case model.OverloadedText:
		return SpellText{Def: compileAbility(model.SpellAbility{Effect: m.Each()}, model.NewZoneSet(model.ZoneStack))}, true
	case model.AddEnchant:
		return AddEnchant{&m.Enchants}, true
	case model.SetPT:
		_, fixed := m.PT.Fixed()
		return SetPT{PT: m.PT, Reads: !fixed}, true
	case model.ModifyPT:
		_, fixed := m.PT.Fixed()
		return ModifyPT{PT: m.PT, Reads: !fixed}, true
	}
	return nil, false
}

// Reads reports whether the modification reads the game for each object it applies to: a [SetPT]'s, a [ModifyPT]'s or a [SetCreatureTypes]'s value that is [model.Dynamic].
func Reads(m Mod) bool {
	switch m := m.(type) {
	case SetPT:
		return m.Reads
	case ModifyPT:
		return m.Reads
	case SetCreatureTypes:
		return m.Reads
	case CopyOf, Control, ControlOf, SetTypes, AddTypes, NotACreature, AddSubtypes, AddChosenType, SetColors, AddColors, LoseAll, AddKeywords, LoseKeywords, Grant, ProtectionFromChosenCardType, AddEnchant, SpellText:
	}
	return false
}

// Bind returns the modification with what it reads for the object fixed, as the view sees the game, before any object changed (611.3a, 613.8a).
// A modification that reads nothing is its own.
func Bind(m Mod, v model.View, o model.Object) Mod {
	if !Reads(m) {
		return m
	}
	switch s := m.(type) {
	case SetPT:
		return SetPT{PT: model.Fixed(s.PT.At(v, o)), Defining: s.Defining}
	case ModifyPT:
		return ModifyPT{PT: model.Fixed(s.PT.At(v, o))}
	case SetCreatureTypes:
		return SetCreatureTypes{Types: model.Fixed(s.Types.At(v, o))}
	case CopyOf, Control, ControlOf, SetTypes, AddTypes, NotACreature, AddSubtypes, AddChosenType, SetColors, AddColors, LoseAll, AddKeywords, LoseKeywords, Grant, ProtectionFromChosenCardType, AddEnchant, SpellText:
	}
	return m
}

// SameRead reports whether two bindings ([Bind]) of one modification read the same.
func SameRead(a, b Mod) bool {
	switch a := a.(type) {
	case SetPT:
		b, same := b.(SetPT)
		return same && read(a.PT) == read(b.PT)
	case ModifyPT:
		b, same := b.(ModifyPT)
		return same && read(a.PT) == read(b.PT)
	case SetCreatureTypes:
		b, same := b.(SetCreatureTypes)
		return same && read(a.Types).Equal(read(b.Types))
	case CopyOf, Control, ControlOf, SetTypes, AddTypes, NotACreature, AddSubtypes, AddChosenType, SetColors, AddColors, LoseAll, AddKeywords, LoseKeywords, Grant, ProtectionFromChosenCardType, AddEnchant, SpellText:
	}
	return true
}

// read is what a bound modification read, which [Bind] made a fixed value.
func read[T any](value model.Value[T]) T {
	v, _ := value.Fixed()
	return v
}

// Parts are the modifications of one continuous effect, in the order they apply in each layer (613.6).
// Nothing changes them once built: they are shared by every table of the layers, and by clones of the game.
type Parts struct {
	Mods []Mod
	// Layers are the layers some modification is in: the effect has a part in each.
	Layers LayerSet
	// Reads are the layers in which a modification reads the game (see [Reads]), where the effect may depend on another one once it has started (613.8a).
	Reads LayerSet
	// GrantsStatics are the zones of the objects the effects of the static abilities it grants that apply in a layer may affect (613.1f): those their scopes indicate of
	// objects other than their own, and those they function in (113.6, 113.6b), where each affects the object that has it; none if it grants none.
	GrantsStatics model.ZoneSet
	// GrantsTriggers are the kinds of events the triggered abilities it grants can trigger on.
	GrantsTriggers model.EventKinds
	// GrantsActivations are the zones in which the activated abilities it grants function (113.6). A static ability it grants grants none in turn (607.5, [model.OracleCard.Check]).
	GrantsActivations model.ZoneSet
}

// NewParts returns the modifications as the parts of an effect.
func NewParts(mods ...Mod) Parts {
	p := Parts{Mods: mods}
	for _, m := range mods {
		p.Layers |= 1 << m.Layer()
		if Reads(m) {
			p.Reads |= 1 << m.Layer()
		}
		g, grants := m.(Grant)
		if s, ok := g.Def.(*StaticDef); grants && ok && len(s.Effect.Parts.Mods) > 0 {
			p.GrantsStatics |= s.Effect.reaches | s.Zones
		}
		if a, ok := g.Def.(*ActivatedDef); grants && ok {
			p.GrantsActivations |= a.Zones
		}
		if t, ok := g.Def.(*TriggeredDef); grants && ok {
			p.GrantsTriggers |= t.Ability.Kinds()
		}
	}
	return p
}

// CompileMods returns the parts of an effect the modifications are.
func CompileMods(mods []model.Mod) Parts {
	compiled := make([]Mod, 0, len(mods))
	for i, m := range mods {
		if c, ok := compile(m, i); ok {
			compiled = append(compiled, c)
		}
	}
	return NewParts(compiled...)
}

// In reports whether the effect has a part in the layer (613.6).
func (p *Parts) In(l Layer) bool { return p.Layers.Has(l) }

// Gainer returns the player given control of the objects, you being the player the effect of these parts calls "you" (613.1b), if one is:
// the last such modification wins.
func (p *Parts) Gainer(you model.PlayerID) (to model.PlayerID, gives bool) {
	for _, m := range p.Mods {
		if c, ok := m.(ControlMod); ok {
			to, gives = c.Gainer(you), true
		}
	}
	return to, gives
}

// StaticEffect is what a static ability does to the characteristics of objects (611.3a), compiled once for the ability: its [model.Continuous].
type StaticEffect struct {
	// Objects reports whether the ability's scope includes the object (611.3a).
	Objects func(v model.View, o model.Object) bool
	// reaches are the zones of the objects other than its own that Objects may report ([objectsOf]).
	reaches model.ZoneSet
	Parts   Parts
}

// compileStatic returns the static ability that applies the modifications to the objects its scope reports, a characteristic-defining one if defining (604.3),
// whose power and toughness are set in layer 7a (613.4a).
func compileStatic(scope model.Scope, mods []model.Mod, defining bool) StaticEffect {
	p := CompileMods(mods)
	if defining {
		for i, m := range p.Mods {
			if s, ok := m.(SetPT); ok {
				s.Defining = true
				p.Mods[i] = s
			}
		}
		p = NewParts(p.Mods...)
	}
	objects, reaches := objectsOf(scope)
	return StaticEffect{Objects: objects, reaches: reaches, Parts: p}
}

// objectsOf returns what a static ability's scope reports of an object (611.3a): the zones a [model.Matching] has, and its filter;
// and the zones of the objects other than the ability's own it may report, which the one check of the zones decides: none for a filter that is This, its object alone.
// A static ability's scope is one whenever it has modifications: [model.OracleCard.Check] rejects any other.
func objectsOf(scope model.Scope) (objects func(v model.View, o model.Object) bool, reaches model.ZoneSet) {
	if s, ok := scope.(model.Matching); ok {
		zones := ZonesOf(s)
		if !s.Filter.This {
			reaches = zones
		}
		return func(v model.View, o model.Object) bool { return zones.Has(o.Zone) && s.Filter.Matches(v, o) }, reaches
	}
	return func(model.View, model.Object) bool { return false }, 0
}

// ZonesOf returns the zones a [model.Matching] is about: the battlefield if it has none (611.3a), and every zone if it is the source itself,
// which it is in whatever zone the ability functions (113.6).
func ZonesOf(m model.Matching) model.ZoneSet {
	if m.Filter.This {
		return model.EveryZone
	}
	return cmp.Or(m.Zones, model.NewZoneSet(model.ZoneBattlefield))
}
