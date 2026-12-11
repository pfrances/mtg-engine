package engine

import (
	"cmp"
	"iter"

	"mtg-engine/model"
)

// abilityDef is what an ability does (113.3), as the engine plays it: compiled once, for a face as the catalog is built, for a static ability's grant,
// or for a resolution's effect as it is created. Nothing changes it afterward, so every object that has the ability shares it. Its variants are pointers.
//
//sumtype:decl
type abilityDef interface {
	isAbilityDef()
}

// manaDef is a mana ability (605.1a): [model.ManaAbility], whose Cost is all it costs, {T} and sacrificing its permanent the only parts it may have yet.
type manaDef struct{ model.ManaAbility }

// activatedDef is an activated ability that isn't a mana ability (602.1).
type activatedDef struct {
	// cost is its activation cost (602.1a), which may be {0}, its zero value.
	cost Cost
	// sorcerySpeed reports whether it reads "Activate only as a sorcery" (602.5d); loyalty whether it is a loyalty ability (606.2), which its controller activates as a sorcery
	// and only if none of its permanent's loyalty abilities has been activated this turn (606.3).
	sorcerySpeed, loyalty bool
	// keyword is the keyword ability it is (702.1); 0 for none.
	keyword model.Keyword
	// does is what it does as it resolves.
	does *model.Effect
}

// triggeredDef is a triggered ability (603) and the zones it functions in (113.6).
type triggeredDef struct {
	t     *model.TriggeredAbility
	zones model.ZoneSet
}

// staticDef is a static ability (604): what the continuous effect it generates does, and the zones it functions in (113.6).
type staticDef struct {
	// effect is what it does to the characteristics of objects in the layers; its parts are empty for one that does nothing there.
	effect staticEffect
	// rules are its modifications of the rules of the game (613.11), every one without a scope; replacements are its replacement effects (614.1).
	rules        []model.ScopedRulesMod
	replacements []model.ReplacementEffect
	zones        model.ZoneSet
	// cda reports whether it is a characteristic-defining ability (604.3): its effect applies first in its layer (613.3), and depends on no other effect but such a one's (613.8a(c)).
	cda bool
}

// spellDef is the spell ability of an instant or sorcery (113.3a).
type spellDef struct{ does *model.Effect }

// parameterizedDef is a static keyword ability with a parameter (702.1): toxic N, hexproof from [quality]. Rules read it on the battlefield; no layer applies it.
type parameterizedDef struct{ model.ParameterizedKeyword }

func (*manaDef) isAbilityDef()          {}
func (*activatedDef) isAbilityDef()     {}
func (*triggeredDef) isAbilityDef()     {}
func (*staticDef) isAbilityDef()        {}
func (*spellDef) isAbilityDef()         {}
func (*parameterizedDef) isAbilityDef() {}

// effectID names a continuous effect a resolution created (611.2), for what refers to it: an ability it grants ([abilityKey].effect), or a permission it holds.
type effectID int

// abilityKey identifies an instance of an ability (113.2c, 607.5): an object may have the same ability twice, printed and granted, or granted by two sources, each an ability of its own.
// It is comparable, and the same for the same instance in every table of the layers; an index in an object's list of abilities isn't, as the list changes with the face
// that is up (607.1b) and with what grants abilities (613.7e).
type abilityKey struct {
	// face is the face it is printed on; nil for one granted.
	face *face
	// grantor is the permanent whose static ability grants it, and effect the resolution's effect that does; 0 otherwise.
	grantor model.ObjectID
	effect  effectID
	// part is its place in the face's list of abilities, or that of the grantor's static ability in the grantor's face; 0 for an effect's.
	part int
	// mod is the place of the grant among the modifications of the effect that grants it (607.5); 0 for one printed.
	mod int
}

// timestamp is a place in the game's one order of timestamps (613.7). 0 is earlier than every timestamp given: the grant of a printed ability ([held].grantedAt).
type timestamp int

// held is an ability an object has: what it does, and which instance it is. Every reader of an object's abilities iterates a list of them, the characteristics' (113.1a).
type held struct {
	def abilityDef
	key abilityKey
	// grantedAt is the timestamp of the effect that grants it (613.7a); 0 for one printed.
	grantedAt timestamp
}

// compileAbility returns what the ability does, an ability of a face whose abilities usually function in the zones (113.6).
func compileAbility(a model.Ability, usual model.ZoneSet) abilityDef {
	switch a := a.(type) {
	case model.ManaAbility:
		return &manaDef{a}
	case model.ActivatedAbility:
		return &activatedDef{cost: costOf(a.Cost), sorcerySpeed: a.SorcerySpeed, loyalty: a.Loyalty, keyword: a.Keyword, does: &a.Effect}
	case model.TriggeredAbility:
		return &triggeredDef{t: &a, zones: cmp.Or(a.Zones(), usual)}
	case model.Static:
		return compileStaticAbility(a, usual)
	case model.SpellAbility:
		return &spellDef{does: &a.Effect}
	case model.ParameterizedKeyword:
		return &parameterizedDef{a}
	}
	return nil
}

// keywordsOf returns the keyword ability the ability is (702.1), as a set: what it adds to the index of its object's keywords ([characteristics].keywords).
// It is empty for an ability that is no keyword.
func keywordsOf(def abilityDef) model.KeywordSet {
	switch d := def.(type) {
	case *activatedDef:
		if d.keyword != 0 {
			return model.NewKeywordSet(d.keyword)
		}
	case *triggeredDef:
		if k := d.t.Keyword(); k != 0 {
			return model.NewKeywordSet(k)
		}
	case *parameterizedDef:
		return model.NewKeywordSet(d.Keyword)
	case *manaDef, *staticDef, *spellDef:
	}
	return 0
}

// compileStaticAbility returns the static ability, which functions in the zones it says, or the usual ones (113.6), or everywhere if it is characteristic-defining (113.6a).
func compileStaticAbility(a model.Static, usual model.ZoneSet) *staticDef {
	c := a.Effect
	s := &staticDef{rules: c.Rules, zones: cmp.Or(a.Zones, usual), cda: a.CharacteristicDefining}
	for _, r := range c.Replacements {
		s.replacements = append(s.replacements, r.Effect)
	}
	if s.cda {
		s.zones = model.EveryZone
	}
	if len(c.Mods) > 0 {
		s.effect = compileStatic(c.Objects, c.Mods, s.cda)
	}
	return s
}

// staticsIn returns the static abilities an object with the characteristics has that function in the zone (113.6, 604.2).
func staticsIn(c *characteristics, z zone) iter.Seq2[*held, *staticDef] {
	return func(yield func(*held, *staticDef) bool) {
		for i := range c.abilities {
			h := &c.abilities[i]
			if s, ok := h.def.(*staticDef); ok && s.zones.Has(z) && !yield(h, s) {
				return
			}
		}
	}
}

// staticInForce is a static ability in force (604.2) and the permanent that has it, whose controller its "you" is (109.5), granted or not (113.7).
type staticInForce struct {
	holder ObjectID
	key    abilityKey
	s      *staticDef
}

// permanentInForce is a permanent on the battlefield with the abilities and the keyword abilities it has once the layers are applied (613.1f).
type permanentInForce struct {
	id        ObjectID
	abilities []held
	keywords  model.KeywordSet
}

// permanentsInForce returns the permanents on the battlefield in the order they entered, each with what it has once the layers are applied: the one walk over them that what has
// abilities in force reads, the static abilities and the keyword abilities alike (604.2, 113.3d). The characteristics are the table's rows while a permanent has a static ability that applies
// in a layer or an effect adds or removes abilities (see [Game.characteristics]), and are each read alone otherwise.
func (g *Game) permanentsInForce() iter.Seq[permanentInForce] {
	return func(yield func(permanentInForce) bool) {
		if sum := g.summary(); sum.layered.Has(zoneBattlefield) || sum.abilities {
			for _, r := range g.battlefieldLayers() {
				if !yield(permanentInForce{id: r.id, abilities: r.c.abilities, keywords: r.c.keywords}) {
					return
				}
			}
			return
		}
		for _, id := range g.battlefield {
			c := g.characteristics(id)
			if !yield(permanentInForce{id: id, abilities: c.abilities, keywords: c.keywords}) {
				return
			}
		}
	}
}

// staticsInForce returns the static abilities of the permanents on the battlefield that have them once the layers are applied (604.2, 613.1f), in the order the permanents entered,
// each with the permanent that has it: a copy's are what it copied (707.2).
func (g *Game) staticsInForce() iter.Seq[staticInForce] {
	return func(yield func(staticInForce) bool) {
		for p := range g.permanentsInForce() {
			for i := range p.abilities {
				h := &p.abilities[i]
				if s, ok := h.def.(*staticDef); ok && s.zones.Has(zoneBattlefield) && !yield(staticInForce{holder: p.id, key: h.key, s: s}) {
					return
				}
			}
		}
	}
}

// onStack is what an ability on the stack is (113.1c), or what a spell targets as it is cast and resolves: what is chosen of it as it is put on the stack, and what it does
// as it resolves (608.2). An activated, triggered or spell ability is one, as are an Aura spell's enchant ability ([enchantTargets]) and [noAbility].
type onStack interface {
	// Announcement returns what is chosen of it as it is put on the stack (601.2b-c, 603.3c-d), the triggering being the time it triggered, for a triggered ability.
	Announcement(t *model.Triggering) model.Announcement
	// Effect returns what it does as it resolves; nil for what does nothing the engine doesn't do itself, or for a triggered ability, whose triggering has its effect.
	Effect() *model.Effect
}

// noAbility is what a triggered ability that isn't an ability of its source is on the stack, a reflexive (603.12) or a delayed (603.7) one, whose triggering is all of it;
// and what a spell without a spell ability or an enchant ability targets as it is cast: nothing.
type noAbility struct{}

func (noAbility) Announcement(t *model.Triggering) model.Announcement {
	if t != nil {
		return t.Effect().Announcement()
	}
	return model.NotModal()
}

func (noAbility) Effect() *model.Effect { return nil }

func (a *activatedDef) Announcement(*model.Triggering) model.Announcement {
	return a.does.Announcement()
}

func (a *activatedDef) Effect() *model.Effect { return a.does }

func (*triggeredDef) Announcement(t *model.Triggering) model.Announcement {
	return t.Effect().Announcement()
}

func (*triggeredDef) Effect() *model.Effect { return nil }

func (a *spellDef) Announcement(*model.Triggering) model.Announcement { return a.does.Announcement() }

func (a *spellDef) Effect() *model.Effect { return a.does }
