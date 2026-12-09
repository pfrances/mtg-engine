package model

import (
	"cmp"
	"errors"
	"fmt"
	"slices"
)

// Check returns why the card isn't one the rules know, if it isn't; the zero value isn't one. A catalog checks each of its cards once, as it is built,
// so that a game trusts them.
func (c *OracleCard) Check() error {
	if c == nil || len(c.faces) == 0 {
		return errors.New("a card without a face")
	}
	if c.err != nil {
		return fmt.Errorf("card %q: %w", c.faces[0].Name, c.err)
	}
	for i := range c.forms {
		if err := c.forms[i].Values.check(); err != nil {
			return fmt.Errorf("card %q, cast as %s: %w", c.faces[0].Name, c.forms[i].Name, err)
		}
	}
	nonmodal := slices.ContainsFunc(c.forms, func(f CastForm) bool { return f.Kind == FormKindTransformedBack })
	for i := range c.faces {
		if err := c.faces[i].check(); err != nil {
			return fmt.Errorf("card %q: %w", c.faces[i].Name, err)
		}
		if slices.ContainsFunc(c.faces[i].Own.Permissions, func(p CastPermission) bool { return p.Transformed }) && (i != 0 || !nonmodal) {
			return fmt.Errorf("card %q: a permission to cast it transformed not on the front face of a nonmodal double-faced card", c.faces[i].Name) // 712.8a, 712.8d
		}
	}
	return nil
}

func (v *CopiableValues) check() error {
	if err := v.Characteristics.check(); err != nil {
		return err
	}
	if isSpell := v.Types.Has(CardTypeInstant) || v.Types.Has(CardTypeSorcery); isSpell != v.isSpell || isSpell == v.Types.IsPermanent() {
		return errors.New("the card types don't fit: an instant or sorcery can't be a permanent, and any other card is one") // 110.4, 308.1
	}
	if v.Types.Has(CardTypeInstant) && v.Types.Has(CardTypeSorcery) {
		return errors.New("both an instant and a sorcery")
	}
	if v.Types&^allTypes != 0 || v.Supertypes&^allSupertypes != 0 {
		return errors.New("a card type or supertype that isn't one")
	}
	if v.AdditionalCost.actsOnItsPermanent() {
		return errors.New("an additional cost that taps, sacrifices or removes counters from the permanent whose ability it would be, or from among permanents, which a spell isn't") // 118.8
	}
	if err := v.checkAura(); err != nil {
		return err
	}
	for _, a := range v.AlternativeCosts {
		if a.Name == "" || a.Of == nil {
			return errors.New("an alternative cost without a name or a cost") // 118.9
		}
		if slices.ContainsFunc(a.Becomes, isGainControl) {
			return errors.New("an alternative cost that makes the spell gain control, which the layers don't apply to it yet") // TODO(#188): 613.1b
		}
	}
	for _, p := range v.Own.Permissions {
		// Only this face's costs count, on purpose: a cost another object applies is never "its" ability (118.9, 712.8c).
		if _, ok := v.costUsing(p.Using); p.Using != "" && !ok {
			return errors.New("a permission using an alternative cost its face doesn't have") // 118.9, 712.8c
		}
	}
	costs := v.costNames()
	if err := v.Own.Check(costs...); err != nil {
		return fmt.Errorf("a rule about casting it: %w", err)
	}
	return v.checkAbilities(costs)
}

// costNames returns the names of the alternative costs the card has, or one of its rules about casting gives (118.9).
func (v *CopiableValues) costNames() []string {
	names := v.Own.CostNames()
	for _, a := range v.AlternativeCosts {
		names = append(names, a.Name)
	}
	for _, a := range v.Abilities {
		if s, ok := a.(Static); ok {
			rules := castRulesOf(s.Effect.Rules)
			names = append(names, rules.CostNames()...)
		}
	}
	return names
}

// checkAbilities returns why the abilities of the face aren't some the engine can play, if they aren't: an instant or sorcery has exactly one spell ability
// and another card none (113.3a), the triggered abilities say their paragraphs in order (113.2c), and a keyword each instance of which is an ability ([Keyword.Listed]) is
// one of them, not a bit of a [KeywordSet] (702.1). costs are the names of the alternative costs the card has (118.9), which a static ability's rules about casting may name.
func (v *CopiableValues) checkAbilities(costs []string) error {
	spells := 0
	paragraph := 0
	for i, a := range v.Abilities {
		switch a := a.(type) {
		case SpellAbility:
			spells++
		case TriggeredAbility:
			if v.Oracle != "" && a.paragraph == 0 {
				return fmt.Errorf("ability %d: not said which paragraph of the Oracle text it is", i) // 113.2c
			}
			if a.paragraph < paragraph {
				return fmt.Errorf("ability %d: paragraph %d after paragraph %d", i, a.paragraph, paragraph) // 113.2c; one paragraph may hold several (702.72a, 607.2h)
			}
			paragraph = a.paragraph
		case Static:
			if err := a.checkCasting(costs); err != nil {
				return fmt.Errorf("ability %d: %w", i, err)
			}
		case ManaAbility, ActivatedAbility, ParameterizedKeyword, nil:
		}
		if err := checkAbility(a, v.UsualZones()); err != nil {
			return fmt.Errorf("ability %d: %w", i, err)
		}
	}
	if isSpell := v.Types.Has(CardTypeInstant) || v.Types.Has(CardTypeSorcery); spells > 1 || isSpell != (spells == 1) {
		return errors.New("an instant or sorcery without exactly one spell ability, or another card with one") // 113.3a
	}
	if listed(v.Keywords) {
		return errors.New("a keyword each instance of which is an ability of its own in a set of keywords") // 702.1, 113.2c
	}
	return nil
}

// checkAbility returns why the ability isn't one the engine can play, if it isn't, an ability of an object whose abilities usually function in the zones (113.6).
// A static ability's rules about casting are checked with the card's cost names ([Static.checkCasting]).
func checkAbility(a Ability, usual ZoneSet) error {
	switch a := a.(type) {
	case nil:
		return errors.New("no ability")
	case ManaAbility:
		return a.check()
	case ActivatedAbility:
		if err := a.check(); err != nil {
			return err
		}
		if a.Keyword != 0 && !a.Keyword.Listed() {
			return errors.New("an activated ability that says it is a keyword that isn't one") // 702.1
		}
	case TriggeredAbility:
		return a.check()
	case Static:
		if err := a.Effect.checkStatic(); err != nil {
			return err
		}
		if a.CharacteristicDefining {
			return a.checkDefining()
		}
		return a.checkZones(usual)
	case SpellAbility:
		return a.Effect.check()
	case ParameterizedKeyword:
		return a.check()
	}
	return nil
}

// check returns why the mana ability can't be played, if it can't: it adds no mana, or its cost is more than {T} and sacrificing its permanent,
// the only parts the engine pays for a mana ability yet.
// TODO(#108): Ashnod's Altar's "Sacrifice a creature", a choice made while paying the cost (601.2g).
func (a ManaAbility) check() error {
	if a.Kind == 0 {
		return errors.New("a mana ability that adds no mana") // 605.1a
	}
	rest := a.Cost
	rest.Tap, rest.SacrificeSelf = false, false
	if rest != (Cost{}) || !a.Cost.Tap && !a.Cost.SacrificeSelf {
		return errors.New("a mana ability whose cost isn't {T} or sacrificing its permanent, or both")
	}
	return nil
}

// checkCasting returns why the static ability's rules about casting can't be applied, if they can't: see [CastRules.Check].
// costs are the names of the alternative costs the card that has it has (118.9).
func (s Static) checkCasting(costs []string) error {
	rules := castRulesOf(s.Effect.Rules)
	if err := rules.Check(costs...); err != nil {
		return fmt.Errorf("a static ability about casting spells: %w", err)
	}
	return nil
}

// castRulesOf returns the rules about casting among the modifications of the rules, by kind.
func castRulesOf(mods []ScopedRulesMod) CastRules {
	var rs CastRules
	for _, m := range mods {
		switch m := m.Mod.(type) {
		case CastPermission:
			rs.Permissions = append(rs.Permissions, m)
		case CastProhibition:
			rs.Prohibitions = append(rs.Prohibitions, m)
		case AsThoughFlash:
			rs.AsThoughFlash = append(rs.AsThoughFlash, m)
		case LandPermission:
			rs.PlayLands = append(rs.PlayLands, m)
		case CantBeBlockedBy, SpellCostEffect, TotalCostEffect, NoMaximumHandSize:
		}
	}
	return rs
}

// listed reports whether the set holds a keyword each instance of which is an ability of its own ([Keyword.Listed]).
func listed(s KeywordSet) bool { return s&listedKeywords != 0 }

// CostNames returns the names of the alternative costs the permissions give (118.9), which a filter may name: "using its warp ability".
func (rs *CastRules) CostNames() []string {
	var names []string
	for _, p := range rs.Permissions {
		if p.Instead.Name != "" {
			names = append(names, p.Instead.Name)
		}
	}
	return names
}

// isGainControl reports whether the modification is a [GainControl].
func isGainControl(m Mod) bool {
	_, ok := m.(GainControl)
	return ok
}

// checkStatic returns why the continuous effect can't be a static ability's, if it can't: a static ability's scope is a [Matching] (611.3a), which it has whenever it has
// modifications; a modification of control gives control to its permanent's controller as the layers read it each time (613.1b, 109.5),
// but a rules modification with a scope isn't applied yet, nor one about blocking. What it grants is checked as [checkMod] says, and its replacement effects as a card's are.
// TODO(#127): the rules modifications of a static ability with a scope.
func (c *Continuous) checkStatic() error {
	m, ok := c.Objects.(Matching)
	if !ok && (len(c.Mods) > 0 || c.Objects != nil) {
		return errors.New("a scope that isn't a Matching") // 611.3a
	}
	if m.Filter.This && m.Zones != 0 {
		return errors.New("a scope that is its source with zones, which it is in whatever zone the ability functions") // 113.6
	}
	for _, m := range c.Mods {
		if err := checkMod(m); err != nil {
			return err
		}
	}
	for _, r := range c.Rules {
		if err := checkStaticRule(r); err != nil {
			return err
		}
	}
	for _, r := range c.Replacements {
		if err := checkReplacementEffect(r); err != nil {
			return err
		}
	}
	return nil
}

// checkDefining returns why the static ability can't be a characteristic-defining ability, if it can't (604.3a): it defines its own object's characteristics alone,
// unconditionally, so its scope is This with no condition; it defines subtypes, power or toughness only, so its modifications are [SetCreatureTypes] or [SetPT];
// it functions everywhere (113.6a), so it says no zones. No modification sets colors yet, nor does any engine part read a CDA's rules or replacement effects.
func (s Static) checkDefining() error {
	m, _ := s.Effect.Objects.(Matching) // a scope that isn't one is rejected by [Continuous.checkStatic]
	only := m.Filter
	only.This = false
	if !m.Filter.This || !only.IsZero() || len(s.Effect.Mods) == 0 || s.Zones != 0 || len(s.Effect.Rules) > 0 || len(s.Effect.Replacements) > 0 {
		return errors.New("a characteristic-defining ability that isn't about its own object alone, unconditionally, in every zone, or does something else") // 604.3a(3), 604.3a(5), 113.6a
	}
	for _, mod := range s.Effect.Mods {
		switch mod.(type) {
		case SetCreatureTypes, SetPT:
		case SetTypes, AddTypes, AddSubtypes, GainControl, LoseAll, AddKeywords, LoseKeywords, GrantAbility, AddEnchant, ModifyPT:
			return errors.New("a characteristic-defining ability that defines what isn't subtypes, power or toughness") // 604.3a(1)
		}
	}
	return nil
}

// checkZones returns why the static ability can't function in the zones it says, or in the usual ones if it says none (113.6), if it can't (113.6b-f):
// off the battlefield, the engine applies what it does to its own object only: in the layers, as it computes that object's characteristics, and through its replacement effects
// that watch for that object's zone changes ([Replacement].This). It doesn't compute another object's from it, nor read its rules or its other replacement effects there.
// TODO(#187): Anger's "As long as this card is in your graveyard and you control a Mountain, creatures you control have haste" (113.6b).
func (s Static) checkZones(usual ZoneSet) error {
	if s.Zones&^EveryZone != 0 {
		return errors.New("a static ability that functions in a zone that isn't one")
	}
	if cmp.Or(s.Zones, usual) == NewZoneSet(ZoneBattlefield) {
		return nil
	}
	if m, ok := s.Effect.Objects.(Matching); len(s.Effect.Mods) > 0 && (!ok || !m.Filter.This) {
		return errors.New("a static ability that functions off the battlefield and modifies other objects than its own") // 113.6b
	}
	if len(s.Effect.Rules) > 0 || slices.ContainsFunc(s.Effect.Replacements, watchesOthers) {
		return errors.New("a static ability that functions off the battlefield with rules modifications, or replacement effects that watch other objects than its own") // 113.6b
	}
	return nil
}

// watchesItself reports whether the replacement effect watches for its source's own zone changes only: a [Replacement] with This.
func watchesItself(r ReplacementEffect) bool {
	own, ok := r.(Replacement)
	return ok && own.This
}

// watchesOthers reports whether the replacement effect watches for events of other objects than its source.
func watchesOthers(r ReplacementEffect) bool { return !watchesItself(r) }

// checkStaticRule returns why a static ability can't have the rules modification, if it can't.
func checkStaticRule(r ScopedRulesMod) error {
	if r.Scope != nil {
		return errors.New("a static ability's rules modification with a scope, which the engine doesn't read yet") // 611.3a
	}
	switch m := r.Mod.(type) {
	case nil:
		return errors.New("a rules modification that is none")
	case SpellCostEffect:
		if m.Spells == nil {
			return errors.New("a static ability that changes what spells cost without the spells it covers") // 601.2f
		}
	case TotalCostEffect:
		if m.Spells == nil {
			return errors.New("a static ability that applies to the total cost of spells without the spells it covers") // 601.2f
		}
	case CantBeBlockedBy:
		return errors.New("a static ability's rule about blocking, which the engine doesn't read yet") // 509.1b
	case CastPermission, CastProhibition, AsThoughFlash, LandPermission, NoMaximumHandSize:
	}
	return nil
}

// checkReplacementEffect returns why a static ability's replacement effect can't be applied, if it can't: see [checkReplacement].
func checkReplacementEffect(r ReplacementEffect) error {
	switch r := r.(type) {
	case nil:
		return errors.New("a replacement effect that is none")
	case Replacement:
		return checkReplacement(r)
	case CounterReplacement:
		return checkEventReplacements([]EventReplacement[ProposedCounters]{EventReplacement[ProposedCounters](r)})
	case ProliferateReplacement:
		return checkEventReplacements([]EventReplacement[ProposedProliferate]{EventReplacement[ProposedProliferate](r)})
	}
	return nil
}

// checkMod returns why a static ability can't have the modification, if it can't: a keyword each instance of which is an ability of its own isn't given as a bit (702.1),
// and the ability a [GrantAbility] grants is one the engine can play there: not a spell ability (113.3a), nor yet a triggered ability that functions off the battlefield,
// where the engine looks for the triggered abilities printed on cards only. A static ability granted is generated in layer 6, where it is gained (613.1f),
// so it may modify characteristics in layers 6 and 7 only, and for now in 6 and 7c only (see [checkGrantedStatic]); it may not grant an ability in turn,
// which the key of an instance can't name (607.5), nor have a replacement effect that watches its own object ([Replacement].This), which the engine looks for on the card only.
// TODO(#131): a granted static ability's parts in layers 2-5, which the CR doesn't say how an ability gained in layer 6 applies in.
func checkMod(m Mod) error {
	switch m := m.(type) {
	case AddKeywords:
		if listed(m.Keywords) {
			return errors.New("a keyword each instance of which is an ability of its own given in a set of keywords") // 702.1, 113.2c
		}
	case GrantAbility:
		switch a := m.Ability.(type) {
		case SpellAbility:
			return errors.New("a grant of a spell ability") // 113.3a
		case Static:
			if err := checkGrantedStatic(a); err != nil {
				return err
			}
		case TriggeredAbility:
			if z := a.Zones(); z != 0 && z != NewZoneSet(ZoneBattlefield) {
				return errors.New("a grant of a triggered ability that functions off the battlefield, where the engine doesn't look for those granted") // 113.6
			}
		case ManaAbility, ActivatedAbility, ParameterizedKeyword, nil:
		}
		return checkAbility(m.Ability, NewZoneSet(ZoneBattlefield))
	case SetTypes, SetCreatureTypes, AddTypes, AddSubtypes, GainControl, LoseAll, LoseKeywords, AddEnchant, SetPT, ModifyPT:
	}
	return nil
}

// checkGrantedStatic returns why the static ability can't be granted, if it can't: see [checkMod].
func checkGrantedStatic(s Static) error {
	if s.CharacteristicDefining {
		return errors.New("a grant of a characteristic-defining ability, which only one printed on the card is") // 604.3a(2), 604.3a(4)
	}
	for _, m := range s.Effect.Mods {
		switch m.(type) {
		case SetTypes, SetCreatureTypes, AddTypes, AddSubtypes, GainControl:
			return errors.New("a grant of a static ability that changes control or types, which the layers apply before the ability is gained") // 613.1b, 613.1d, 613.1f
		case GrantAbility:
			return errors.New("a grant of a static ability that grants an ability in turn") // 607.5
		case SetPT:
			// TODO(#186): the layers generate a granted static ability's effect in layer 6 and append it, so its parts after layer 6 apply where it was appended;
			// lifting this needs the effects sorted again by timestamp once layer 6 has applied (613.7a), for its parts in layers 7a, 7b and 7d.
			return errors.New("a grant of a static ability that sets power and toughness, which the layers don't put in its timestamp order yet") // 613.4b, 613.7a
		case LoseAll, AddKeywords, LoseKeywords, AddEnchant, ModifyPT:
		}
	}
	if slices.ContainsFunc(s.Effect.Replacements, watchesItself) {
		// TODO(#154): the engine's summary of each generation would count a granted replacement that watches its own object, so that it finds one without reading the object's characteristics on every zone change.
		return errors.New("a grant of a replacement effect that watches its own object's zone changes, which the engine looks for among its card's abilities only") // 113.6h, 614.12
	}
	return s.checkCasting(nil)
}

// checkReplacement returns why a replacement effect of a card's abilities can't be applied, if it can't: it lacks its text, what it applies to or what it does,
// or it is a self-replacement effect, which is a resolving spell's or ability's own (614.15), not an ability's continuous effect.
func checkReplacement(r Replacement) error {
	switch {
	case r.Text == "" || r.Applies == nil || r.Modify == nil:
		return errors.New("a replacement effect without its text, what it applies to or what it does") // 614.1
	case r.Kind == ReplacementKindSelf:
		return errors.New("a self-replacement effect as an ability's") // 614.15
	}
	return nil
}

// Check returns why the rules can't be applied, if they can't (601.3): a part lacks, or a filter reads X ([CastFilter]).
// A catalog checks the rules its cards hold; the engine checks, if the game verifies, those a resolving spell or ability creates.
// costs are the names of the alternative costs the card that has them has (118.9), which a filter may name besides those the permissions give.
func (rs *CastRules) Check(costs ...string) error {
	costs = append(rs.CostNames(), costs...)
	for _, p := range rs.Permissions {
		if p.Spells == nil {
			return errors.New("a permission without the spells it covers")
		}
		if (p.Instead.Name == "") != (p.Instead.Of == nil) {
			return errors.New("a permission whose cost lacks its name or the cost itself") // 118.9
		}
		if err := blindToRules(p.Spells, p.ManaValue, costs); err != nil {
			return fmt.Errorf("a permission: %w", err)
		}
	}
	for _, p := range rs.PlayLands {
		if p.Lands == nil {
			return errors.New("a permission to play lands without the cards it covers") // 116.2a
		}
		if err := blindToRules(p.Lands, nil, costs); err != nil {
			return fmt.Errorf("a permission to play lands: %w", err)
		}
	}
	for _, p := range rs.Prohibitions {
		if p.Spells == nil || p.Text == "" {
			return errors.New("a prohibition without the spells it covers or its text")
		}
		if err := blindToRules(p.Spells, p.ManaValue, costs); err != nil {
			return fmt.Errorf("prohibition %q: %w", p.Text, err)
		}
	}
	for _, a := range rs.AsThoughFlash {
		f := a.Spells
		if f == nil {
			return errors.New("an \"as though it had flash\" without the spells it covers") // 601.3b
		}
		if err := blindToX(f, costs); err != nil {
			return fmt.Errorf("an \"as though it had flash\": %w", err)
		}
	}
	return nil
}

// blindToRules returns why the filter of a rule about casting, or the mana values it names, reads X.
func blindToRules(spells CastFilter, mv ManaValues, costs []string) error {
	if err := blindToX(spells, costs); err != nil {
		return err
	}
	return blindToX(mv, costs)
}

func (c *Characteristics) check() error {
	if c.Name == "" {
		return errors.New("no name") // 201.1
	}
	for s := range c.Subtypes.All {
		if s == "" {
			return errors.New("an empty subtype")
		}
	}
	for _, n := range append(slices.Concat(c.ManaCost.Symbols[:], c.ManaCost.Phyrexian[:]), c.ManaCost.Generic, c.ManaCost.X) {
		if n < 0 {
			return errors.New("a negative number in the mana cost") // 107.1b
		}
	}
	return nil
}

func (e Effect) check() error {
	if e.err != nil {
		return e.err
	}
	if len(e.resolve) == 0 {
		return errNoInstructions // 113.3a, 603.1
	}
	if a := e.announcement; (count{fixed: len(a.Modes)}).isLess(a.least) && !a.MoreThanOnce {
		return fmt.Errorf("a choice of %d modes among %d", a.least.fixed, len(a.Modes)) // 700.2d
	}
	for _, m := range e.announcement.Modes {
		for i, t := range m.Targets {
			if err := t.check(); err != nil {
				return fmt.Errorf("target %d: %w", i, err)
			}
		}
	}
	for _, r := range e.reflexive {
		if err := r.check(); err != nil {
			return fmt.Errorf("a reflexive triggered ability: %w", err)
		}
	}
	return nil
}

// Check returns why the ability can't be one (603.2): it lacks its trigger event or its effect, or is built wrongly.
// A catalog checks the abilities its cards hold; the engine checks, if the game verifies, the delayed triggered abilities a resolving spell or ability creates (603.7).
func (a TriggeredAbility) Check() error { return a.check() }

func (a TriggeredAbility) check() error {
	if a.err != nil {
		return a.err
	}
	if a.triggers == nil {
		return errors.New("none")
	}
	return a.sample.check()
}

// checkZones returns why an ability can't function in the zones (113.6), if it can't.
func checkZones(zones []Zone) error {
	if len(zones) == 0 {
		return errors.New("an ability that functions in no zone")
	}
	for _, z := range zones {
		if z < ZoneLibrary || z > ZoneCommand {
			return fmt.Errorf("an ability that functions in zone %d, which isn't one", z)
		}
	}
	return nil
}
