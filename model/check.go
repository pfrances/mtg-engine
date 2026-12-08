package model

import (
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
	if v.isSpell {
		if err := v.spell.check(); err != nil {
			return err
		}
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
	for i := range v.Triggered {
		if err := v.Triggered[i].check(); err != nil {
			return fmt.Errorf("triggered ability %d: %w", i, err)
		}
		if v.Oracle != "" && v.Triggered[i].paragraph == 0 {
			return fmt.Errorf("triggered ability %d: not said which paragraph of the Oracle text it is", i) // 113.2c
		}
	}
	for i := range v.Activated {
		if err := v.Activated[i].check(); err != nil {
			return fmt.Errorf("activated ability %d: %w", i, err)
		}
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
			return errors.New("an alternative cost that makes the spell gain control, which the layers don't apply to it yet") // TODO(#121): 613.1b
		}
	}
	for _, g := range v.SelfGrants {
		if g.Keywords == 0 || g.AsLongAs == nil {
			return errors.New("a grant to itself without keywords or its condition") // 113.6e
		}
	}
	if err := checkReplacements(v.Replacements); err != nil {
		return err
	}
	costs := v.costNames()
	if err := v.Own.Check(costs...); err != nil {
		return fmt.Errorf("a rule about casting it: %w", err)
	}
	if err := v.checkAbilities(costs); err != nil {
		return err
	}
	return v.Statics.Check(costs...)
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
	return append(names, v.Statics.Cast.CostNames()...)
}

// checkAbilities returns why the abilities of the face aren't some the engine can play, if they aren't: an instant or sorcery has exactly one spell ability
// and another card none (113.3a), the triggered abilities say their paragraphs in order (113.2c), and a keyword that is an activated or triggered ability is
// one of them, not a bit of a [KeywordSet] (702.1). costs are the names of the alternative costs the card has (118.9), which a static ability's rules about casting may name.
func (v *CopiableValues) checkAbilities(costs []string) error {
	spells := 0
	if v.isSpell {
		spells++
	}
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
		case ManaAbility, ActivatedAbility, nil:
		}
		if err := checkAbility(a); err != nil {
			return fmt.Errorf("ability %d: %w", i, err)
		}
	}
	if isSpell := v.Types.Has(CardTypeInstant) || v.Types.Has(CardTypeSorcery); spells > 1 || isSpell != (spells == 1) {
		return errors.New("an instant or sorcery without exactly one spell ability, or another card with one") // 113.3a
	}
	if listed(v.Keywords) {
		return errors.New("a keyword that is an activated or triggered ability in a set of keywords") // 702.1
	}
	return nil
}

// checkAbility returns why the ability isn't one the engine can play, if it isn't. A static ability's rules about casting are checked with the card's cost names
// ([Static.checkCasting]).
func checkAbility(a Ability) error {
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
		return a.Effect.checkStatic()
	case SpellAbility:
		return a.Effect.check()
	}
	return nil
}

// check returns why the mana ability, written with its cost, can't be played, if it can't: it adds no mana, or its cost is more than {T} and sacrificing its permanent,
// the only parts the engine pays for a mana ability yet.
// TODO: Ashnod's Altar's "Sacrifice a creature", a choice made while paying the cost (601.2g).
func (a ManaAbility) check() error {
	if !a.Exists() {
		return errors.New("a mana ability that adds no mana") // 605.1a
	}
	rest := a.Cost
	rest.Tap, rest.SacrificeSelf = false, false
	if rest != (Cost{}) || a.SacrificeSelf || !a.Cost.Tap && !a.Cost.SacrificeSelf {
		return errors.New("a mana ability whose cost isn't {T} or sacrificing its permanent, or both, or that says sacrificing it outside its cost")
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

// listed reports whether the set holds a keyword that is an activated or triggered ability ([Keyword.Listed]).
func listed(s KeywordSet) bool { return s.Has(KeywordEquip) || s.Has(KeywordStation) }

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

// Check returns why the static abilities that are about casting spells can't be applied, if they can't: see [CastRules.Check];
// the filter of one that changes what spells cost is a [CostFilter], which applies once X is chosen (601.2f) and may read it.
// costs are the names of the alternative costs the card that has them has (118.9), which a filter may name.
func (s *Statics) Check(costs ...string) error {
	costs = append(s.Cast.CostNames(), costs...)
	if err := s.Cast.Check(costs...); err != nil {
		return fmt.Errorf("a static ability about casting spells: %w", err)
	}
	for i := range s.Layered {
		if err := s.Layered[i].checkStatic(); err != nil {
			return fmt.Errorf("static ability %d that modifies characteristics: %w", i, err)
		}
	}
	for _, e := range s.Costs {
		if e.Spells == nil {
			return errors.New("a static ability that changes what spells cost without the spells it covers") // 601.2f
		}
	}
	for _, e := range s.TotalCosts {
		if e.Spells == nil {
			return errors.New("a static ability that applies to the total cost of spells without the spells it covers") // 601.2f
		}
	}
	if err := checkEventReplacements(s.CounterReplacements); err != nil {
		return err
	}
	if err := checkEventReplacements(s.ProliferateReplacements); err != nil {
		return err
	}
	return checkReplacements(s.Replacements)
}

// isGainControl reports whether the modification is a [GainControl].
func isGainControl(m Mod) bool {
	_, ok := m.(GainControl)
	return ok
}

// checkStatic returns why the continuous effect can't be a static ability's, if it can't: a static ability's scope is a [Matching] (611.3a), which it has whenever it has
// modifications; a modification of control, which it would give to its permanent's controller as the layers read it each time (613.8a(b)), isn't applied yet,
// and neither is a rules modification with a scope, nor one about blocking. What it grants is checked as [checkMod] says, and its replacement effects as a card's are.
// TODO(#121): the control of a static ability, and its rules modifications with a scope.
func (c *Continuous) checkStatic() error {
	if _, ok := c.Objects.(Matching); !ok && (len(c.Mods) > 0 || c.Objects != nil) {
		return errors.New("a scope that isn't a Matching") // 611.3a
	}
	if slices.ContainsFunc(c.Mods, isGainControl) {
		return errors.New("a modification of control, which the layers don't apply to a static ability yet") // 613.1b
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

// checkReplacementEffect returns why a static ability's replacement effect can't be applied, if it can't: see [checkReplacements].
func checkReplacementEffect(r ReplacementEffect) error {
	switch r := r.(type) {
	case nil:
		return errors.New("a replacement effect that is none")
	case Replacement:
		return checkReplacements([]Replacement{r})
	case CounterReplacement:
		return checkEventReplacements([]EventReplacement[ProposedCounters]{EventReplacement[ProposedCounters](r)})
	case ProliferateReplacement:
		return checkEventReplacements([]EventReplacement[ProposedProliferate]{EventReplacement[ProposedProliferate](r)})
	}
	return nil
}

// checkMod returns why a static ability can't have the modification, if it can't: a keyword that is an activated or triggered ability isn't given as a bit (702.1),
// and the ability a [GrantAbility] grants is one the engine can play there: not a spell ability (113.3a), and, until the engine generates the effects of the abilities
// an object has in each layer and looks for triggered abilities among them, neither a static ability that modifies characteristics nor a triggered ability.
// TODO(#121): grant those two.
func checkMod(m Mod) error {
	switch m := m.(type) {
	case AddKeywords:
		if listed(m.Keywords) {
			return errors.New("a keyword that is an activated or triggered ability given in a set of keywords") // 702.1
		}
	case GrantAbility:
		switch a := m.Ability.(type) {
		case SpellAbility:
			return errors.New("a grant of a spell ability") // 113.3a
		case Static:
			if len(a.Effect.Mods) > 0 {
				return errors.New("a grant of a static ability that modifies characteristics, which the layers don't apply yet")
			}
			if err := a.checkCasting(nil); err != nil {
				return err
			}
		case TriggeredAbility:
			return errors.New("a grant of a triggered ability, which the engine doesn't look for yet")
		case ManaAbility, ActivatedAbility, nil:
		}
		return checkAbility(m.Ability)
	case SetTypes, SetCreatureTypes, AddTypes, GainControl, LoseAll, AddToxic, AddHexproofFrom, AddManaAbility, AddEnchant, SetPT, ModifyPT:
	}
	return nil
}

// checkReplacements returns why a replacement effect of a card's abilities can't be applied, if one can't: it lacks its text, what it applies to or what it does,
// or it is a self-replacement effect, which is a resolving spell's or ability's own (614.15), not an ability's continuous effect.
func checkReplacements(rs []Replacement) error {
	for _, r := range rs {
		switch {
		case r.Text == "" || r.Applies == nil || r.Modify == nil:
			return errors.New("a replacement effect without its text, what it applies to or what it does") // 614.1
		case r.Kind == ReplacementKindSelf:
			return errors.New("a self-replacement effect as an ability's") // 614.15
		}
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
	for _, n := range append(slices.Concat(c.ManaCost.Symbols[:], c.ManaCost.Phyrexian[:]), c.ManaCost.Generic, c.ManaCost.X, c.Toxic) {
		if n < 0 {
			return errors.New("a negative number in the mana cost or the toxic value") // 107.1b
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
