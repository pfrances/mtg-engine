package cardtext

import (
	"cmp"

	"mtg-engine/model"
)

// AbilityDef is what an ability does (113.3), as the engine plays it: compiled once, for a face as the catalog is built, for a static ability's grant,
// or for a resolution's effect as it is created. Nothing changes it afterward, so every object that has the ability shares it. Its variants are pointers.
//
//sumtype:decl
type AbilityDef interface {
	isAbilityDef()
}

// ManaDef is a mana ability (605.1a).
type ManaDef struct {
	// Cost is its activation cost (602.1a): {T}, sacrificing its permanent, mana without {X} or Phyrexian symbols, and life are the only parts it may have yet.
	Cost model.Cost
	// Kind is how the mana it adds is chosen, and Mana the mana a [model.ManaAbilityKindFixed] one adds.
	Kind model.ManaAbilityKind
	Mana model.Mana
	// Among are the permanents it takes its colors from ([model.ManaAbility.Among]); nil for another kind.
	Among *model.ObjectFilter
	// Damage is the damage it deals to its controller as it adds the mana.
	Damage int
	// Amount is how many times it adds that mana ([model.ManaAbility.Amount]); nil for once.
	Amount func(model.View) int
	// Terms are what the mana it adds carries besides its type ([model.ManaAbility.Terms], 106.6).
	Terms model.ManaTerms
	// Condition is what it takes to activate it ([model.ManaAbility.Condition], 602.5b); nil for no condition.
	Condition func(model.View) bool
}

// TriggeredManaDef is a triggered mana ability (605.1b).
type TriggeredManaDef struct{ model.TriggeredManaAbility }

// ActivatedDef is an activated ability that isn't a mana ability (602.1).
type ActivatedDef struct {
	// Cost is its activation cost (602.1a), which may be {0}, its zero value.
	Cost model.Cost
	// CostChange is what it says it costs more or less to activate ([model.ActivatedAbility.CostChange]); nil for nothing.
	CostChange func(model.View) model.CostChange
	// SorcerySpeed reports whether it reads "Activate only as a sorcery" (602.5d); Loyalty whether it is a loyalty ability (606.2), which its controller activates as a sorcery
	// and only if none of its permanent's loyalty abilities has been activated this turn (606.3).
	SorcerySpeed, Loyalty bool
	// Condition is what it takes to activate it ([model.ActivatedAbility.Condition]); nil for no condition.
	Condition func(model.View) bool
	// OncePerTurn reports whether it reads "Activate only once each turn" ([model.ActivatedAbility.OncePerTurn]).
	OncePerTurn bool
	// Zones are the zones it functions in (113.6): the object whose ability it is must be in one of them for a player to activate it.
	Zones model.ZoneSet
	// keyword is the keyword ability it is (702.1); 0 for none.
	keyword model.Keyword
	// does is what it does as it resolves.
	does *model.Effect
}

// Announcement and Effect make an activated ability what the engine puts on the stack (113.1c): what is chosen of it as it is activated (602.2b),
// and what it does as it resolves (608.2).
func (a *ActivatedDef) Announcement(*model.Triggering) model.Announcement {
	return a.does.Announcement()
}

func (a *ActivatedDef) Effect() *model.Effect { return a.does }

// TriggeredDef is a triggered ability (603) and the zones it functions in (113.6).
type TriggeredDef struct {
	Ability *model.TriggeredAbility
	Zones   model.ZoneSet
}

// Announcement and Effect make a triggered ability what the engine puts on the stack (113.1c): what is chosen of it as it is put there (603.3c-d),
// read from the triggering t, the time it triggered. Its effect is its triggering's too, so Effect returns nil.
func (*TriggeredDef) Announcement(t *model.Triggering) model.Announcement {
	return t.Effect().Announcement()
}

func (*TriggeredDef) Effect() *model.Effect { return nil }

// StaticDef is a static ability (604): what the continuous effect it generates does, and the zones it functions in (113.6).
type StaticDef struct {
	// Effect is what it does to the characteristics of objects in the layers; its parts are empty for one that does nothing there.
	Effect StaticEffect
	// Rules are its modifications of the rules of the game (613.11), every one without a scope; Replacements are its replacement effects (614.1).
	Rules        []model.ScopedRulesMod
	Replacements []model.ReplacementEffect
	Zones        model.ZoneSet
	// Protection is the quality of the "protection from [quality]" keyword ability it is (702.16a); nil for another ability.
	Protection *model.ObjectFilter
	// Landwalk is the land of the "[type]walk" keyword ability it is (702.14a); nil for another ability.
	Landwalk *model.ObjectFilter
	// CharacteristicDefining reports whether it is a characteristic-defining ability (604.3): its effect applies first in its layer (613.3), and depends on no other effect but such a one's (613.8a(c)).
	CharacteristicDefining bool
	// Condition is the ability's [model.Static].Condition, nil for none: its Rules are in force only while it holds (611.3a), as Effect's Objects reports nothing otherwise.
	Condition func(model.View) bool
}

// SpellDef is the spell ability of an instant or sorcery (113.3a).
type SpellDef struct{ does *model.Effect }

// Announcement and Effect make a spell ability what the engine casts (113.3a): what is chosen of it as it is cast (601.2b-c), and what it does as it resolves (608.2).
func (a *SpellDef) Announcement(*model.Triggering) model.Announcement { return a.does.Announcement() }

func (a *SpellDef) Effect() *model.Effect { return a.does }

// ParameterizedDef is a static keyword ability with a parameter (702.1): toxic N, hexproof from [quality], suspend N—[cost]. Rules read it where it functions, on the battlefield, or in a hand for suspend and miracle; no layer applies it.
// Protection and landwalk are a [StaticDef] instead, which names what they are about ([StaticDef.Protection], [StaticDef.Landwalk]).
type ParameterizedDef struct{ model.ParameterizedKeyword }

func (*ManaDef) isAbilityDef()          {}
func (*TriggeredManaDef) isAbilityDef() {}
func (*ActivatedDef) isAbilityDef()     {}
func (*TriggeredDef) isAbilityDef()     {}
func (*StaticDef) isAbilityDef()        {}
func (*SpellDef) isAbilityDef()         {}
func (*ParameterizedDef) isAbilityDef() {}

// EffectID names a continuous effect a resolution created (611.2), for what refers to it: an ability it grants ([AbilityKey].Effect), or a permission it holds.
type EffectID int

// AbilityKey identifies an instance of an ability (113.2c, 607.5): an object may have the same ability twice, printed and granted, or granted by two sources, each an ability of its own.
// It is comparable, and the same for the same instance in every table of the layers; an index in an object's list of abilities isn't, as the list changes with the face
// that is up (607.1b) and with what grants abilities (613.7e).
type AbilityKey struct {
	// Face is the face it is printed on; nil for one granted.
	Face *Face
	// Grantor is the permanent whose static ability grants it, and Effect the resolution's effect that grants it, or grants it that static ability; 0 otherwise.
	Grantor model.ObjectID
	Effect  EffectID
	// Part is its place in the face's list of abilities, or that of the grantor's static ability in the grantor's face, or among the grants of the effect that grants it that; 0 for an effect's.
	Part int
	// Mod is the place of the grant among the modifications of the effect that grants it (607.5); 0 for one printed.
	Mod int
}

// ID returns the name the public API gives the ability of the key, granted at grantedAt, 0 if it is printed: the face by its name, which a game played again compiles anew.
// It tells apart the abilities an object has one after the other too, but for two printed on faces of one name, which what is kept over time,
// as what was done once each turn, keeps the key for.
func (k AbilityKey) ID(grantedAt Timestamp) model.AbilityID {
	id := model.AbilityID{Grantor: k.Grantor, Effect: int(k.Effect), Part: k.Part + 1, Mod: k.Mod, GrantedAt: int(grantedAt)} // from 1: the zero id names nothing
	if k.Face != nil {
		id.Face = k.Face.Name
	}
	return id
}

// Timestamp is a place in the game's one order of timestamps (613.7). 0 is earlier than every timestamp given: that of a printed ability ([Ability].GrantedAt).
type Timestamp int

// Ability is an ability an object has: what it does, and which instance it is. Every reader of an object's abilities iterates a list of them, the characteristics' (113.1a).
type Ability struct {
	Def AbilityDef
	Key AbilityKey
	// GrantedAt is the timestamp of the effect that grants it, or of the resolution's copy effect that gives it (613.7a); 0 for one printed.
	GrantedAt Timestamp
}

// ID returns the name the public API gives the ability ([AbilityKey.ID]).
func (a Ability) ID() model.AbilityID { return a.Key.ID(a.GrantedAt) }

// compileAbility returns what the ability does, an ability of a face whose abilities usually function in the zones (113.6).
func compileAbility(a model.Ability, usual model.ZoneSet) AbilityDef {
	switch a := a.(type) {
	case model.ManaAbility:
		return &ManaDef{Cost: a.Cost, Kind: a.Kind, Mana: a.Mana, Among: a.Among, Damage: a.Damage, Amount: a.Amount, Terms: a.Terms, Condition: a.Condition}
	case model.TriggeredManaAbility:
		return &TriggeredManaDef{a}
	case model.ActivatedAbility:
		return &ActivatedDef{Cost: a.Cost, CostChange: a.CostChange, Zones: cmp.Or(a.Zones(), usual), SorcerySpeed: a.SorcerySpeed, Loyalty: a.Loyalty, Condition: a.Condition, OncePerTurn: a.OncePerTurn, keyword: a.Keyword, does: &a.Effect}
	case model.TriggeredAbility:
		return &TriggeredDef{Ability: &a, Zones: cmp.Or(a.Zones(), usual)}
	case model.Static:
		return compileStaticAbility(a, usual)
	case model.SpellAbility:
		return &SpellDef{does: &a.Effect}
	case model.ParameterizedKeyword:
		if a.Keyword == model.KeywordProtection {
			return protection(*a.Quality, usual)
		}
		if a.Keyword == model.KeywordLandwalk {
			return landwalk(*a.Quality, usual)
		}
		return &ParameterizedDef{a}
	}
	return nil
}

// KeywordsOf returns the keyword ability the ability is (702.1), as a set: what it adds to the index of its object's keywords, in its characteristics.
// It is empty for an ability that is no keyword.
func KeywordsOf(def AbilityDef) model.KeywordSet {
	switch d := def.(type) {
	case *ActivatedDef:
		if d.keyword != 0 {
			return model.NewKeywordSet(d.keyword)
		}
	case *TriggeredDef:
		if k := d.Ability.Keyword(); k != 0 {
			return model.NewKeywordSet(k)
		}
	case *ParameterizedDef:
		return model.NewKeywordSet(d.Keyword)
	case *StaticDef:
		if d.Protection != nil {
			return model.NewKeywordSet(model.KeywordProtection)
		}
		if d.Landwalk != nil {
			return model.NewKeywordSet(model.KeywordLandwalk)
		}
	case *ManaDef, *TriggeredManaDef, *SpellDef:
	}
	return 0
}

// protection returns "protection from [quality]" (702.16a), a static ability of an object whose abilities usually function in the zones.
func protection(quality model.ObjectFilter, usual model.ZoneSet) *StaticDef {
	prevent := model.PreventDamage("Prevent all damage that would be dealt to this by sources it has protection from.",
		func(v model.View, d model.ProposedDamage) bool { return quality.Matches(v, v.Object(d.Source)) })
	prevent.This = true // the damage dealt to its permanent alone
	return &StaticDef{
		Zones: usual, Protection: &quality,
		Rules: []model.ScopedRulesMod{{Scope: model.Matching{Filter: model.ObjectFilter{This: true}}, Mod: model.CantBeBlocked{By: quality}}}, // 702.16f

		Replacements: []model.ReplacementEffect{prevent}, // 702.16e
	}
}

// landwalk returns "[type]walk" (702.14a) for the land, a static ability of an object whose abilities usually function in the zones: it can't be blocked
// as long as the defending player controls such a land (702.14c).
func landwalk(land model.ObjectFilter, usual model.ZoneSet) *StaticDef {
	return &StaticDef{
		Zones: usual, Landwalk: &land,
		Rules: []model.ScopedRulesMod{{Scope: model.Matching{Filter: model.ObjectFilter{This: true}}, Mod: model.CantBeBlocked{WhileDefendingPlayerControls: &land}}},
	}
}

// compileStaticAbility returns the static ability, which functions in the zones it says, or the usual ones (113.6), or everywhere if it is characteristic-defining (113.6a).
func compileStaticAbility(a model.Static, usual model.ZoneSet) *StaticDef {
	c := a.Effect
	s := &StaticDef{Rules: c.Rules, Zones: cmp.Or(a.Zones, usual), CharacteristicDefining: a.CharacteristicDefining, Condition: a.Condition}
	for _, r := range c.Replacements {
		s.Replacements = append(s.Replacements, r.Effect)
	}
	if s.CharacteristicDefining {
		s.Zones = model.EveryZone
	}
	if len(c.Mods) > 0 {
		s.Effect = compileStatic(c.Objects, c.Mods, s.CharacteristicDefining)
		if a.Condition != nil {
			s.Effect.Objects = onlyWhile(a.Condition, s.Effect.Objects)
		}
	}
	return s
}

// onlyWhile returns what a static ability with a condition reports of an object: nothing while the condition doesn't hold (611.3a).
func onlyWhile(condition func(model.View) bool, objects func(model.View, model.Object) bool) func(model.View, model.Object) bool {
	return func(v model.View, o model.Object) bool { return objects(v, o) && condition(v) }
}
