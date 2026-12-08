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
	return v.Statics.Check(costs...)
}

// costNames returns the names of the alternative costs the card has, or one of its rules about casting gives (118.9).
func (v *CopiableValues) costNames() []string {
	names := v.Own.CostNames()
	for _, a := range v.AlternativeCosts {
		names = append(names, a.Name)
	}
	return append(names, v.Statics.Cast.CostNames()...)
}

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

// checkStatic returns why the continuous effect can't be a static ability's, if it can't: a static ability's scope is a [Matching] (611.3a), it has no rules modifications yet,
// and a modification of control, which it would give to its permanent's controller as the layers read it each time (613.8a(b)), isn't applied yet.
// TODO(#121): the rules modifications and the control of a static ability.
func (c *Continuous) checkStatic() error {
	if _, ok := c.Objects.(Matching); !ok {
		return errors.New("a scope that isn't a Matching") // 611.3a
	}
	if len(c.Rules) > 0 {
		return errors.New("rules modifications, which a static ability doesn't apply yet")
	}
	if slices.ContainsFunc(c.Mods, isGainControl) {
		return errors.New("a modification of control, which the layers don't apply to a static ability yet") // 613.1b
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
