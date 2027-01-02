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
			return fmt.Errorf("card %q, cast as %s: %w", c.faces[0].Name, c.forms[i].Form, err)
		}
	}
	for i := range c.faces {
		if err := c.faces[i].check(); err != nil {
			return fmt.Errorf("card %q: %w", c.faces[i].Name, err)
		}
		if slices.ContainsFunc(c.faces[i].Own.Permissions, func(p CastPermission) bool { return p.Transformed }) && (i != 0 || !c.layout.BackFaceTransformedOnly()) {
			return fmt.Errorf("card %q: a permission to cast it transformed not on the front face of a nonmodal double-faced card", c.faces[i].Name) // 712.8a, 712.8d
		}
	}
	return nil
}

func (v *CopiableValues) check() error {
	if err := checkCharacteristics(&v.Characteristics); err != nil {
		return err
	}
	if isSpell := v.Types.Has(CardTypeInstant) || v.Types.Has(CardTypeSorcery); isSpell != v.isSpell || isSpell == v.Types.IsPermanent() {
		return errors.New("the card types don't fit: an instant or sorcery can't be a permanent, and any other card is one") // 110.4, 308.1
	}
	if v.Types.Has(CardTypeInstant) && v.Types.Has(CardTypeSorcery) {
		return errors.New("both an instant and a sorcery (#704)")
	}
	if v.isSpell && v.MayBeginOnBattlefield {
		return errors.New("an instant or sorcery that begins the game on the battlefield") // 103.6a, 110.4
	}
	if v.Types&^allTypes != 0 || v.Supertypes&^allSupertypes != 0 {
		return errors.New("a card type or supertype that isn't one")
	}
	if err := v.checkSpellCosts(); err != nil {
		return err
	}
	if err := v.checkAura(); err != nil {
		return err
	}
	if err := v.checkOptionalCosts(); err != nil {
		return err
	}
	if err := v.checkEscalate(); err != nil {
		return err
	}
	if err := v.checkAlternativeCosts(); err != nil {
		return err
	}
	for _, p := range v.Own.Permissions {
		// Only this face's costs count, on purpose: a cost another object applies is never "its" ability (118.9, 712.8c).
		if p.Using == 0 {
			continue
		}
		if _, ok := v.costUsing(p.Using); !ok {
			return errors.New("a permission using an alternative cost its face doesn't have") // 118.9, 712.8c
		}
	}
	if err := v.Own.Check(); err != nil {
		return fmt.Errorf("a rule about casting it: %w", err)
	}
	return v.checkAbilities()
}

// checkCharacteristics returns why no object can have the characteristics, if none can: a name, no empty subtype, and a mana cost with no negative number.
func checkCharacteristics(c *Characteristics) error {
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

// checkSpellCosts returns why the costs of a spell of the face aren't ones it can pay, if they aren't: each additional cost, alone and with each constant alternative cost
// of the card's own text ([CopiableValues].AlternativeCosts and its own permissions' costs), is one [Cost.Plus] puts together, as is each with the additional cost of each own permission. [CastRules.Check] checks a permission's cost alone,
// and a cost another effect computes is the engine's to check, as the spell is cast.
func (v *CopiableValues) checkSpellCosts() error {
	if len(v.AdditionalCostChoice) == 1 || len(v.AdditionalCostChoice) > 1 && v.AdditionalCost != (Cost{}) {
		return errors.New("a choice of additional cost with one cost to choose, or besides another additional cost") // 601.2b, 118.8
	}
	listed := []Cost{{}} // the mana cost, which has mana alone
	for _, a := range v.AlternativeCosts {
		if cost, ok := a.constant(); ok {
			listed = append(listed, cost)
		}
	}
	var permitted []Cost
	for _, p := range v.Own.Permissions {
		if cost, ok := p.Instead.constant(); ok {
			permitted = append(permitted, cost)
		}
	}
	additionals := v.AdditionalCostChoice
	if len(additionals) == 0 {
		additionals = []Cost{v.AdditionalCost}
	}
	for _, additional := range additionals {
		for _, p := range v.Own.Permissions {
			if _, err := additional.Plus(p.Additional); err != nil {
				return err
			}
		}
		alternatives := listed
		if additional != (Cost{}) {
			alternatives = slices.Concat(listed, permitted)
		}
		for _, alternative := range alternatives {
			if _, err := alternative.Plus(additional); err != nil {
				return err
			}
		}
	}
	return nil
}

// checkAlternativeCosts returns why the alternative costs the face has aren't ones the engine can tell apart, if they aren't: each is a cost of its card's own text,
// and the engine names a cost by its kind, so no kind comes twice among them and its own permissions' costs.
func (v *CopiableValues) checkAlternativeCosts() error {
	var kinds []AlternativeCostKind
	for _, p := range v.Own.Permissions {
		if p.Instead.kind != 0 {
			kinds = append(kinds, p.Instead.kind)
		}
	}
	for _, a := range v.AlternativeCosts {
		switch a.kind {
		case 0:
			return errors.New("an alternative cost that is none") // 118.9
		case AlternativeCostKindFromAnotherEffect:
			return errors.New("an alternative cost another effect applies, among the card's own") // 118.9
		case AlternativeCostKindWarp, AlternativeCostKindBestow, AlternativeCostKindDisturb, AlternativeCostKindMayhem, AlternativeCostKindMadness, AlternativeCostKindFlashback, AlternativeCostKindImpending,
			AlternativeCostKindWithoutPayingManaCost, AlternativeCostKindRatherThanPayingManaCost, AlternativeCostKindMorph, AlternativeCostKindOverload, AlternativeCostKindMiracle:
			kinds = append(kinds, a.kind)
		}
		if err := a.checkOverload(); err != nil {
			return err
		}
	}
	slices.Sort(kinds)
	if len(slices.Compact(kinds)) != len(kinds) {
		// TODO(#185): castState finds what the spell becomes by the kind of the cost its way names; lifting this limit means naming the cost by more than its kind.
		return errors.New("two alternative costs of one kind on a face, which the engine tells apart by kind (#185)")
	}
	return nil
}

// checkAbilities returns why the abilities of the face aren't some the engine can play, if they aren't: an instant or sorcery has exactly one spell ability
// and another card none (113.3a), the triggered abilities say their paragraphs in order (113.2c), and a keyword each instance of which is an ability ([Keyword.Listed]) is
// one of them, not a bit of a [KeywordSet] (702.1).
func (v *CopiableValues) checkAbilities() error {
	spells := 0
	paragraph := 0
	for i, a := range v.Abilities {
		switch a := a.(type) {
		case SpellAbility:
			spells++
		case TriggeredAbility:
			if err := a.checkParagraph(v.Oracle, paragraph); err != nil {
				return fmt.Errorf("ability %d: %w", i, err)
			}
			paragraph = a.paragraph
		case Static:
			if err := a.checkCasting(); err != nil {
				return fmt.Errorf("ability %d: %w", i, err)
			}
		case ParameterizedKeyword:
			if err := v.checkMorph(a); err != nil {
				return fmt.Errorf("ability %d: %w", i, err)
			}
		case ManaAbility, TriggeredManaAbility, ActivatedAbility, nil:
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

// checkMorph returns why the face can't have the keyword, if it is morph and the engine doesn't play the face with it: a face-down spell is a creature spell (702.37a),
// which the engine doesn't cast a land card as, and it has none of the card's own casting rules, which the engine reads of the card face up.
func (v *CopiableValues) checkMorph(k ParameterizedKeyword) error {
	switch {
	case k.Keyword != KeywordMorph:
		return nil
	case !v.Types.Has(CardTypeCreature) || v.Types.Has(CardTypeLand):
		return errors.New("morph on a face that isn't a nonland creature's, which isn't built (#706)") // 702.37a
	case len(v.Own.Permissions)+len(v.Own.Prohibitions)+len(v.Own.AsThoughFlash)+len(v.Own.PlayLands) > 0:
		return errors.New("morph on a face with casting rules of its own, which isn't built (#706)")
	}
	return nil
}

// checkParagraph returns why the triggered ability can't be the paragraph it says it is of the text, if it can't, previous being that of the triggered ability before it
// (113.2c); one paragraph may hold several (702.72a, 607.2h).
func (a TriggeredAbility) checkParagraph(text string, previous int) error {
	if text != "" && a.paragraph == 0 {
		return errors.New("not said which paragraph of the Oracle text it is") // 113.2c
	}
	if a.paragraph < previous {
		return fmt.Errorf("paragraph %d after paragraph %d", a.paragraph, previous) // 113.2c
	}
	return nil
}

// checkAbility returns why the ability isn't one the engine can play, if it isn't, an ability of an object whose abilities usually function in the zones (113.6).
// A static ability's rules about casting are checked as [Static.checkCasting] says.
func checkAbility(a Ability, usual ZoneSet) error {
	switch a := a.(type) {
	case nil:
		return errors.New("no ability")
	case ManaAbility:
		return a.check()
	case TriggeredManaAbility:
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
		if err := a.checkCondition(); err != nil {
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

// check returns why the mana ability can't be played, if it can't: it adds no mana, or its cost has neither {T} nor sacrificing its permanent,
// or more than those, mana without {X} or Phyrexian symbols and life, the only parts the engine pays for a mana ability yet.
// TODO(#158): Ashnod's Altar's "Sacrifice a creature", a choice made while paying the cost (601.2g).
func (a ManaAbility) check() error {
	if a.Kind == 0 {
		return errors.New("a mana ability that adds no mana") // 605.1a
	}
	if (a.Kind == ManaAbilityKindColorAmong) != (a.Among != nil) {
		return errors.New("a mana ability that takes colors from permanents it doesn't name, or names permanents it doesn't take colors from")
	}
	if r := a.Terms.Spent; r != nil {
		if r.On == nil {
			return errors.New("a mana rider that nothing triggers")
		}
		if err := r.Effect.check(); err != nil {
			return fmt.Errorf("a mana rider: %w", err)
		}
	}
	if gr := a.Terms.Grant; gr != nil && (gr.On == nil || len(gr.Mods) == 0) {
		return errors.New("a mana grant that no spell is given or that gives nothing")
	}
	rest := a.Cost
	rest.Tap, rest.SacrificeSelf, rest.Life = false, false, 0
	rest.Mana.Generic, rest.Mana.Symbols, rest.Mana.Hybrid = 0, Mana{}, HybridMana{}
	if rest != (Cost{}) || !a.Cost.Tap && !a.Cost.SacrificeSelf {
		return errors.New("a mana ability whose cost isn't {T} or sacrificing its permanent, or both, with mana, but no {X} or Phyrexian mana, and life at most besides (#158)")
	}
	return nil
}

// check returns why the triggered mana ability can't be played, if it can't: it adds no mana (605.1b).
func (a TriggeredManaAbility) check() error {
	if a.Adds == (Mana{}) {
		return errors.New("a triggered mana ability that adds no mana") // 605.1b
	}
	return nil
}

// checkCasting returns why the static ability's rules about casting can't be applied, if they can't: see [CastRules.Check].
func (s Static) checkCasting() error {
	mods := s.Effect.Rules
	rules := CastRules{
		Permissions:   rulesOfKind[CastPermission](mods),
		Prohibitions:  rulesOfKind[CastProhibition](mods),
		AsThoughFlash: rulesOfKind[AsThoughFlash](mods),
		PlayLands:     rulesOfKind[LandPermission](mods),
	}
	if err := rules.Check(); err != nil {
		return fmt.Errorf("a static ability about casting spells: %w", err)
	}
	return nil
}

// checkCondition returns why the static ability can't have its condition, if it can't: a replacement effect says when it applies itself, in its Applies (614.1).
func (s Static) checkCondition() error {
	if s.Condition != nil && len(s.Effect.Replacements) > 0 {
		return errors.New("a condition on a replacement effect, which says when it applies itself, in its Applies") // 614.1
	}
	return nil
}

// rulesOfKind returns the modifications of the rules that are of the kind T, in their order: one kind, with no list of the others.
func rulesOfKind[T RulesMod](mods []ScopedRulesMod) []T {
	var rs []T
	for _, m := range mods {
		if r, ok := m.Mod.(T); ok {
			rs = append(rs, r)
		}
	}
	return rs
}

// listed reports whether the set holds a keyword each instance of which is an ability of its own ([Keyword.Listed]).
func listed(s KeywordSet) bool {
	for k := range s.All() {
		if k.Listed() {
			return true
		}
	}
	return false
}

// checkStatic returns why the continuous effect can't be a static ability's, if it can't: a static ability's scope is a [Matching] (611.3a), which it has whenever it has
// modifications; a modification of control gives control to its permanent's controller as the layers read it each time (613.1b, 109.5),
// and a rule about permanents has the scope its text indicates ([checkStaticRule]). Neither its modifications nor a goading of its own is about the goaded creatures,
// which are read from the rules after the layers (613.11). What it grants is checked as [checkMod] says, and its replacement effects as a card's are.
func (c *Continuous) checkStatic() error {
	m, ok := c.Objects.(Matching)
	if !ok && (len(c.Mods) > 0 || c.Objects != nil) {
		return errors.New("a scope that isn't a Matching") // 611.3a
	}
	if m.Filter.This && m.Zones != 0 {
		return errors.New("a scope that is its source with zones, which it is in whatever zone the ability functions") // 113.6
	}
	if m.Filter.Goaded {
		return errors.New("a modification in the layers of goaded creatures, which the layers can't tell (#707)") // 613.11
	}
	for _, m := range c.Mods {
		if err := checkMod(m); err != nil {
			return err
		}
	}
	for _, r := range c.Rules {
		if _, goads := r.Mod.(Goaded); goads {
			if m, ok := r.Scope.(Matching); ok && m.Filter.Goaded {
				return errors.New("a goading of the goaded creatures, which would tell which creatures are goaded by itself (#707)")
			}
		}
		if err := checkStaticRule(r); err != nil {
			return err
		}
	}
	for _, r := range c.Replacements {
		if r.Affected != nil || r.Players != nil {
			return errors.New("a static ability's replacement effect that names the objects or players it is about, which it says itself through what it applies to") // 604.2
		}
		if r.Shield != 0 {
			return errors.New("a static ability's prevention effect with a shield, which only a resolution's is") // 615.7, 615.10
		}
		if err := checkReplacementEffect(r.Effect); err != nil {
			return err
		}
	}
	return nil
}

// checkDefining returns why the static ability can't be a characteristic-defining ability, if it can't (604.3a): it defines its own object's characteristics alone,
// unconditionally, so it has no condition and its scope is This alone; it defines colors, subtypes, power or toughness only, so its modifications are [SetColors], [SetCreatureTypes] or [SetPT];
// it functions everywhere (113.6a), so it says no zones. One that adds subtypes or colors ([AddSubtypes], [AddColors]) is refused: a card such as Planar Nexus is written with its land types on its type line,
// which gives the same characteristics in every zone (604.3). Nor does any engine part read a characteristic-defining ability's rules or replacement effects.
func (s Static) checkDefining() error {
	m, _ := s.Effect.Objects.(Matching) // a scope that isn't one is rejected by [Continuous.checkStatic]
	only := m.Filter
	only.This = false
	if s.Condition != nil || !m.Filter.This || !only.IsZero() || len(s.Effect.Mods) == 0 || s.Zones != 0 || len(s.Effect.Rules) > 0 || len(s.Effect.Replacements) > 0 {
		return errors.New("a characteristic-defining ability that isn't about its own object alone, unconditionally, in every zone, or does something else") // 604.3a(3), 604.3a(5), 113.6a
	}
	for _, mod := range s.Effect.Mods {
		switch mod.(type) {
		case SetColors, SetCreatureTypes, SetPT:
		case SetTypes, AddTypes, NotACreature, AddSubtypes, AddChosenType, AddColors, GainControl, PlayerGainsControl, LoseAll, AddKeywords, LoseKeywords, GrantAbility, ProtectionFromChosenCardType, AddEnchant, ModifyPT, OverloadedText:
			return errors.New("a characteristic-defining ability that defines what isn't colors, subtypes, power or toughness") // 604.3a(1)
		}
	}
	return nil
}

// checkZones returns why the static ability can't function in the zones it says, or in the usual ones if it says none (113.6), if it can't (113.6b-f):
// off the battlefield, the engine applies what it does to its own object only: in the layers, as it computes that object's characteristics, and through its replacement effects
// that watch for that object's zone changes ([Replacement].This). From a graveyard it also computes other objects' characteristics from it, and from the command zone it reads
// its rules, as eminence does ("in the command zone or on the battlefield"), but it reads no rules from another zone, no other replacement effects from any,
// and computes nothing of another object from a hand, a library or exile.
// An emblem's static ability, which applies all it does from the command zone (114.4), is checked by [Emblem.Check] instead.
func (s Static) checkZones(usual ZoneSet) error {
	if s.Zones&^EveryZone != 0 {
		return errors.New("a static ability that functions in a zone that isn't one")
	}
	zones := cmp.Or(s.Zones, usual)
	if zones == NewZoneSet(ZoneBattlefield) {
		return nil
	}
	if m, ok := s.Effect.Objects.(Matching); len(s.Effect.Mods) > 0 && (!ok || !m.Filter.This) && zones&^NewZoneSet(ZoneBattlefield, ZoneGraveyard) != 0 {
		return errors.New("a static ability that functions in a zone other than the battlefield and graveyards and modifies other objects than its own (#708)") // 113.6b
	}
	rulesElsewhere := len(s.Effect.Rules) > 0 && zones&^NewZoneSet(ZoneBattlefield, ZoneCommand) != 0
	if rulesElsewhere || slices.ContainsFunc(s.Effect.Replacements, func(r ScopedReplacement) bool { return watchesOthers(r.Effect) }) {
		return errors.New("a static ability that functions off the battlefield and the command zone with rules modifications, or off the battlefield with replacement effects that watch other objects than its own (#708)") // 113.6b
	}
	return nil
}

// watchesItself reports whether the replacement effect watches for the events of its source only: a [Replacement] with This.
func watchesItself(r ReplacementEffect) bool { return r != nil && r.WatchesItself() }

// watchesOthers reports whether the replacement effect watches for events of other objects than its source.
func watchesOthers(r ReplacementEffect) bool { return !watchesItself(r) }

// checkStaticRule returns why a static ability can't have the rules modification, if it can't.
func checkStaticRule(r ScopedRulesMod) error {
	switch m := r.Mod.(type) {
	case nil:
		return errors.New("a rules modification that is none")
	case SpellCostEffect:
		if m.Spells == nil {
			return errors.New("a static ability that changes what spells cost without the spells it covers") // 601.2f
		}
		if err := checkCostChange(m.CostChange); err != nil {
			return err
		}
		if m.LeastMana != 0 {
			return errors.New("a static ability that changes what spells cost with a least mana, which no spell card has yet (#709)") // 601.2f
		}
		return checkSaysWhatItCovers(r.Scope)
	case ActivationCostEffect:
		if err := checkCostChange(m.CostChange); err != nil {
			return err
		}
		return checkPermanentScope(r.Scope)
	case DoesntUntap, UntapsInOtherUntapSteps:
		return checkPermanentScope(r.Scope)
	case CantHaveCountersPut:
		if m.Kind == 0 {
			return errors.New("a rule about counters put without their kind (#713)") // 122.6
		}
		return checkPermanentScope(r.Scope)
	case CantBeCountered:
		return checkSpellScope(r.Scope)
	case ActivationProhibition:
		if m.Text == "" {
			return errors.New("a prohibition of activating abilities without its text") // 602.5
		}
		return checkPermanentScope(r.Scope)
	case TotalCostEffect:
		if m.Spells == nil {
			return errors.New("a static ability that applies to the total cost of spells without the spells it covers") // 601.2f
		}
		return checkSaysWhatItCovers(r.Scope)
	case CantBeBlocked, CantBlock, CantAttack, CantAttackYou, CantAttackPlaneswalkers, AttacksIfAble, AttacksOpponentWithMostLifeIfAble, Goaded, MayExert:
		return checkPermanentScope(r.Scope)
	case CantAttackYouUnlessPaid:
		if m.Mana == (ManaCost{}) {
			return errors.New("a cost to attack without the mana it asks for") // 508.1h
		}
		return checkPermanentScope(r.Scope)
	case CantBlockUnlessPaid:
		if m.Mana == (ManaCost{}) {
			return errors.New("a cost to block without the mana it asks for") // 509.1d
		}
		return checkPermanentScope(r.Scope)
	case AttacksPlayerIfAble:
		return errors.New("a static ability's requirement to attack that names a player, which a card can't know") // 508.1d, 611.3a
	case DamageCantBePrevented:
		if r.Scope != nil {
			return errors.New("a rule that the damage of some sources can't be prevented, which the engine reads of all damage only (#710)") // 615.12, 609.7c
		}
	case MinimumBlockers:
		if m.N < 2 {
			return errors.New("a rule about blocking that needs fewer than two blockers, which is none") // 702.111b
		}
		return checkPermanentScope(r.Scope)
	case MaximumBlockers:
		if m.N < 1 {
			return errors.New("a rule about blocking that allows fewer than one blocker, which is a rule that it can't be blocked") // 509.1b
		}
		return checkPermanentScope(r.Scope)
	case AdditionalTriggerOnEntering, AdditionalTriggerOnAttacking, AdditionalTriggerOfAny, CantBeSacrificed, LegendRuleDoesntApply:
		return checkPermanentScope(r.Scope)
	case CastPermission, CastProhibition, AsThoughFlash, LandPermission, NoMaximumHandSize, SetMaximumHandSize, ModifyMaximumHandSize, CantGainLife, CantLoseLife,
		CantLoseGame, CantWinGame, PlayerKeywords, PlayerProtection, SpendMana, KeepUnspentMana, UnspentManaBecomesColorless, CantGetCounters, AdditionalLandPlays,
		MayLookAtTopCard, TopCardRevealed:
		return checkRuleThatSaysWhatItCovers(r)
	}
	return nil
}

// checkRuleThatSaysWhatItCovers returns why a static ability can't have the rule, which says itself which players or spells it is about, if it can't:
// its parameters don't make it a rule, or it has a scope.
func checkRuleThatSaysWhatItCovers(r ScopedRulesMod) error {
	if m, ok := r.Mod.(interface{ check() error }); ok {
		if err := m.check(); err != nil {
			return err
		}
	}
	return checkSaysWhatItCovers(r.Scope)
}

// checkPermanentScope returns why a static ability's rule about permanents (blocking, what activating costs, counters put on them) can't have the scope, if it can't: it is the permanents the rule is about,
// as the text of the ability indicates them (611.3a), so none (the rule is about every permanent) or a [Matching], which is its source with no zones if it is This (113.6).
// TODO(#434): accept a scope about the abilities of cards in another zone, with the first card that has one.
func checkPermanentScope(scope Scope) error {
	switch s := scope.(type) {
	case nil:
	case Matching:
		if s.Filter.This && s.Zones != 0 {
			return errors.New("a rule about permanents whose scope is its source with zones, which it is in whatever zone the ability functions") // 113.6
		}
		if s.Zones != 0 && s.Zones != NewZoneSet(ZoneBattlefield) {
			return errors.New("a rule about permanents whose scope is in a zone other than the battlefield, which a static ability's scope is about (#434)") // 611.3a, 113.6
		}
	case TheseObjects:
		return errors.New("a static ability's rule about permanents with a set of objects, which only a resolution names (611.2c, 611.3a)")
	}
	return nil
}

// checkSpellScope returns why a static ability's rule about spells (whether they can be countered) can't have the scope, if it can't: it is the spells the rule is about,
// as the text of the ability indicates them (611.3a), so a [Matching] in the stack alone, which isn't its source: a static ability of a permanent functions on the battlefield (113.6),
// and one that says it of its own spell is that spell's restriction ([RestrictionCantBeCountered], 113.6g).
func checkSpellScope(scope Scope) error {
	if s, ok := scope.(Matching); !ok || s.Zones != NewZoneSet(ZoneStack) || s.Filter.This {
		return errors.New("a static ability's rule about spells whose scope isn't the spells on the stack its filter matches") // 611.3a, 113.6
	}
	return nil
}

// checkSaysWhatItCovers returns why a static ability's rule that says itself what it covers has a scope, if it does: a rule about casting says it with its filter of the spells, the cards
// or the lands, and a rule about players with its players (613.10). A static ability's scope is about the objects of its zones (611.3a), the battlefield's if it names none, so it covers no card as it is
// cast or played (601.3, 601.2f, 305.1) and no player, and a card that wrote one would silently do nothing.
func checkSaysWhatItCovers(scope Scope) error {
	if scope != nil {
		return errors.New("a static ability's rule about casting or about players with a scope: it says itself what it covers") // 611.3a, 601.3, 613.10
	}
	return nil
}

// checkReplacementEffect returns why a static ability's replacement effect can't be applied, if it can't: see [Replacement.check].
func checkReplacementEffect(r ReplacementEffect) error {
	if r == nil {
		return errors.New("a replacement effect that is none")
	}
	return r.check()
}

// checkMod returns why a static ability can't have the modification, if it can't: a keyword each instance of which is an ability of its own isn't given as a bit (702.1),
// and the ability a [GrantAbility] grants is one the engine can play there: not a spell ability (113.3a), nor yet a triggered ability that functions elsewhere than on the battlefield
// or the stack, the zones where the engine looks for granted ones. A static ability granted is generated in layer 6, where it is gained (613.1f),
// so it may modify characteristics in layers 6 and 7 only, and for now in 6 and 7c only (see [checkGrantedStatic]); it may not grant an ability in turn,
// which the key of an instance can't name (607.5), nor have a replacement effect that watches its own object ([Replacement].This), which the engine looks for on the card only, nor function off the battlefield and
// modify other objects than its own, as the engine reads such an ability on the card alone too (113.6b).
// Control of a named player ([PlayerGainsControl]) is a resolution's to give alone, as a static ability names no player (611.3a).
// TODO(#186): a granted static ability's parts in layers 2-5, which the CR doesn't say how an ability gained in layer 6 applies in.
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
			if z := a.Zones(); z != 0 && z != NewZoneSet(ZoneBattlefield) && z != NewZoneSet(ZoneStack) {
				return errors.New("a grant of a triggered ability that functions elsewhere than on the battlefield or the stack, where the engine doesn't look for those granted (#708)") // 113.6
			}
		case ManaAbility, TriggeredManaAbility, ActivatedAbility, ParameterizedKeyword, nil:
		}
		return checkAbility(m.Ability, NewZoneSet(ZoneBattlefield))
	case OverloadedText:
		return errors.New("a text change of overload that is no part of its cost") // 702.96a
	case PlayerGainsControl:
		return errors.New("a static ability that gives a player it names control, which only a resolution's effect can name") // 611.3a
	case SetTypes, SetCreatureTypes, AddTypes, NotACreature, AddSubtypes, AddChosenType, SetColors, AddColors, GainControl, LoseAll, LoseKeywords, ProtectionFromChosenCardType, AddEnchant, SetPT, ModifyPT:
	}
	return nil
}

// checkGrantedStatic returns why the static ability can't be granted, if it can't: see [checkMod].
func checkGrantedStatic(s Static) error {
	if s.CharacteristicDefining {
		return errors.New("a grant of a characteristic-defining ability, which only one printed on the card is") // 604.3a(2), 604.3a(4)
	}
	if m, ok := s.Effect.Objects.(Matching); len(s.Effect.Mods) > 0 && (!ok || !m.Filter.This) && s.Zones&^NewZoneSet(ZoneBattlefield) != 0 {
		return errors.New("a grant of a static ability that functions off the battlefield and modifies other objects than its own, which the engine reads on the card only (#708)") // 113.6b
	}
	for _, m := range s.Effect.Mods {
		switch m.(type) {
		case SetTypes, SetCreatureTypes, AddTypes, NotACreature, AddSubtypes, AddChosenType, GainControl, PlayerGainsControl:
			return errors.New("a grant of a static ability that changes control or types, which the layers apply before the ability is gained (#186)") // 613.1b, 613.1d, 613.1f
		case SetColors, AddColors:
			return errors.New("a grant of a static ability that changes colors, which the layers apply before the ability is gained (#186)") // 613.1e, 613.1f
		case GrantAbility, ProtectionFromChosenCardType:
			return errors.New("a grant of a static ability that grants an ability in turn (#186)") // 607.5
		case SetPT:
			// TODO(#186): the layers generate a granted static ability's effect in layer 6 and append it, so its parts after layer 6 apply where it was appended;
			// lifting this needs the effects sorted again by timestamp once layer 6 has applied (613.7a), for its parts in layers 7a, 7b and 7d.
			return errors.New("a grant of a static ability that sets power and toughness, which the layers don't put in its timestamp order yet (#186)") // 613.4b, 613.7a
		case LoseAll, AddKeywords, LoseKeywords, AddEnchant, ModifyPT, OverloadedText:
		}
	}
	if slices.ContainsFunc(s.Effect.Replacements, func(r ScopedReplacement) bool { return watchesItself(r.Effect) }) {
		// TODO(#154): the engine's summary of each generation would count a granted replacement that watches its own object, so that it finds one without reading the object's characteristics on every zone change.
		return errors.New("a grant of a replacement effect that watches its own object's zone changes, which the engine looks for among its card's abilities only (#154)") // 113.6h, 614.12
	}
	return s.checkCasting()
}

// check returns why a replacement effect of a card's abilities can't be applied, if it can't: it lacks its text, what it applies to or what it does,
// or it is a self-replacement effect, which is a resolving spell's or ability's own (614.15), not an ability's continuous effect.
// Only a zone change's may be of a kind of 616.1b-d, which modify how an object enters the battlefield, only damage's may be a prevention effect (615.1),
// and one of an event that affects a player only, proliferating, a step beginning, gaining or losing life or drawing, can't watch its own object's events.
func (r Replacement[E]) check() error {
	var e E
	_, zoneChange := any(e).(ProposedZoneChange)
	_, damage := any(e).(ProposedDamage)
	_, proliferating := any(e).(ProposedProliferate)
	_, step := any(e).(ProposedStep)
	_, lifeGain := any(e).(ProposedLifeGain)
	_, lifeLoss := any(e).(ProposedLifeLoss)
	_, draw := any(e).(ProposedDraw)
	switch {
	case r.Text == "" || r.Applies == nil || r.Modify == nil:
		return errors.New("a replacement effect without its text, what it applies to or what it does") // 614.1
	case r.Kind == ReplacementKindSelf:
		return errors.New("a self-replacement effect as an ability's") // 614.15
	case r.Kind == ReplacementKindPrevention && !damage:
		return errors.New("a prevention effect of an event other than damage") // 615.1
	case !zoneChange && r.Kind != ReplacementKindOther && r.Kind != ReplacementKindPrevention:
		return errors.New("a replacement effect of an event other than a zone change that modifies how an object enters the battlefield") // 616.1b-d
	case (proliferating || step || lifeGain || lifeLoss || draw) && r.This:
		return errors.New("a replacement effect of an event that affects a player that watches its own object's events") // 616.1
	}
	return nil
}

// Check returns why the rules can't be applied, if they can't (601.3): a part lacks.
// A catalog checks the rules its cards hold; the engine checks those a resolving spell or ability creates.
func (rs *CastRules) Check() error {
	for _, p := range rs.Permissions {
		if p.Spells == nil {
			return errors.New("a permission without the spells it covers")
		}
		if err := p.checkCost(); err != nil {
			return err
		}
	}
	for _, p := range rs.PlayLands {
		if p.Lands == nil {
			return errors.New("a permission to play lands without the cards it covers") // 116.2a
		}
	}
	for _, p := range rs.Prohibitions {
		if p.Spells == nil || p.Text == "" {
			return errors.New("a prohibition without the spells it covers or its text")
		}
	}
	for _, a := range rs.AsThoughFlash {
		if a.Spells == nil {
			return errors.New("an \"as though it had flash\" without the spells it covers") // 601.3b
		}
	}
	return nil
}

// checkCost returns why the cost the permission names or applies can't be used, if it can't (118.9): it names a cost by "using its [keyword] ability",
// which only the keywords the engine can use apart from the rest of their ability give, and applies none that makes the spell become something.
func (p CastPermission) checkCost() error {
	if p.Instead.kind != 0 && p.Instead.of == nil {
		return errors.New("a permission applying a cost without its amount") // 118.9: it would cast the spell for nothing
	}
	if cost, ok := p.Instead.constant(); ok {
		if _, err := cost.Plus(Cost{}); err != nil {
			return fmt.Errorf("a permission applying a cost: %w", err)
		}
	}
	if _, err := p.Additional.Plus(Cost{}); err != nil {
		return fmt.Errorf("a permission with an additional cost: %w", err)
	}
	if p.Instead.onlyIf != nil {
		return errors.New("a permission applying a cost with a condition, which only a card's own alternative cost has") // 118.9
	}
	if p.Instead.becomes != nil {
		return errors.New("a permission whose cost makes the spell become something, which only a card's own cost does") // 702.103b
	}
	if p.Using == 0 {
		return nil
	}
	switch {
	case !isKeywordCost(p.Using):
		return errors.New("a permission using an alternative cost no keyword names") // 702.185a, 702.146b
	case !isCastableUsing(p.Using):
		// TODO(#185): casting a card using the cost of its disturb ability, which also casts it transformed. Nor is its mayhem ability's used, which also asks that it was discarded.
		return fmt.Errorf("a permission using a %s cost, whose ability does more than set it, which the engine can't use apart from it (#185)", p.Using) // 702.146a, 702.187b, 712.8d
	case p.Transformed:
		// TODO(#185): casting a card transformed using an alternative cost it names.
		return errors.New("a permission to cast the card transformed using an alternative cost, which the engine can't (#185)") // 712.8a, 712.8d
	}
	return nil
}

// isKeywordCost reports whether a keyword gives the cost (702), which is what "using its [keyword] ability" can name in the rules' words.
func isKeywordCost(k AlternativeCostKind) bool {
	switch k {
	case AlternativeCostKindWarp, AlternativeCostKindBestow, AlternativeCostKindDisturb, AlternativeCostKindMayhem, AlternativeCostKindMadness, AlternativeCostKindFlashback,
		AlternativeCostKindImpending, AlternativeCostKindMorph, AlternativeCostKindOverload, AlternativeCostKindMiracle:
		return true
	case AlternativeCostKindWithoutPayingManaCost, AlternativeCostKindFromAnotherEffect, AlternativeCostKindRatherThanPayingManaCost:
	}
	return false
}

// isCastableUsing reports whether the engine can cast a spell "using" the cost: warp and bestow, whose cost is all their ability does as the spell is cast.
// Disturb isn't: its ability also casts the card transformed (702.146a, 712.8d), which [CastPermission.checkCost] says is the engine's limit.
// Nor is mayhem: its ability also asks that the card was discarded this turn (702.187b). Nor madness, whose cost only its triggered ability lets a card be cast for (702.35a).
// Nor miracle, whose cost only its triggered ability lets a card be cast for (702.94a). Nor flashback: its ability also asks that the spell is an instant or sorcery (702.34a). Nor morph, which no permission names.
func isCastableUsing(k AlternativeCostKind) bool {
	switch k {
	case AlternativeCostKindWarp, AlternativeCostKindBestow:
		return true
	case AlternativeCostKindDisturb, AlternativeCostKindMayhem, AlternativeCostKindMadness, AlternativeCostKindFlashback, AlternativeCostKindImpending, AlternativeCostKindWithoutPayingManaCost,
		AlternativeCostKindFromAnotherEffect, AlternativeCostKindRatherThanPayingManaCost, AlternativeCostKindMorph, AlternativeCostKindOverload, AlternativeCostKindMiracle:
	}
	return false
}

func (e Effect) check() error {
	if e.once != nil {
		return errors.New("\"Do this only once each turn\" on what isn't a triggered ability of an object") // 603.2h
	}
	if e.remembersEarlierUses() {
		return errors.New("an effect that remembers what it did earlier on what isn't a triggered ability of an object (#711)")
	}
	if e.announcement.randomUnless != nil {
		return errors.New("modes chosen at random by what isn't a triggered ability, which the engine has its player choose (#743)")
	}
	for _, m := range e.announcement.Modes {
		if slices.ContainsFunc(m.Targets, TargetInstance.AtRandom) {
			return errors.New("a target chosen at random by what isn't a triggered ability, which the engine has its player choose (#743)")
		}
	}
	return e.checkTriggered()
}

// checkTriggered is [Effect.check] for the effect of a triggered ability, which may depend on what that ability of its object did earlier in the turn.
func (e Effect) checkTriggered() error {
	if e.err != nil {
		return e.err
	}
	if e.once != nil && e.counting != nil {
		return errors.New("an action done once each turn and resolutions counted, which the engine doesn't do together (#711)")
	}
	if len(e.resolve) == 0 {
		return errNoInstructions // 113.3a, 603.1
	}
	if a := e.announcement; (count{fixed: len(a.Modes)}).isLess(a.least) && !a.MoreThanOnce {
		return fmt.Errorf("a choice of %d modes among %d", a.least.fixed, len(a.Modes)) // 700.2d
	}
	if a := e.announcement; a.randomUnless != nil && (!a.least.isFixed(1) || !a.most.isFixed(1) || a.MoreThanOnce) {
		return errors.New("a number of modes chosen at random other than one (#743)") // no card says it, and the pick is of one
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
// A catalog checks the abilities its cards hold; the engine checks the delayed triggered abilities a resolving spell or ability creates (603.7).
func (a TriggeredAbility) Check() error { return a.check() }

func (a TriggeredAbility) check() error {
	if a.err != nil {
		return a.err
	}
	if a.triggers == nil {
		return errors.New("none")
	}
	if a.IsStateTrigger() && a.sample.announcement.choosesAsPut() {
		// It would be removed from the stack and trigger again, for ever, with nothing to choose (603.3c-d, 603.8), a loop the engine doesn't end in a draw (104.4b).
		return errors.New("a state trigger with targets or modes (#712)")
	}
	if a.IsStateTrigger() && a.onceEachTurn {
		return errors.New("a state trigger that triggers only once each turn, which the engine doesn't limit (#712)") // 603.8
	}
	if a.IsStateTrigger() && a.IsDoneOnceEachTurn() {
		return errors.New("a state trigger done once each turn, which the engine doesn't limit (#712)") // 603.8
	}
	if a.IsStateTrigger() && a.CountsResolutions() {
		return errors.New("a state trigger that counts its resolutions, which the engine doesn't (#712)") // 603.8
	}
	return a.sample.checkTriggered()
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

// allTypes is the set of every card type.
const allTypes TypeSet = 1<<(CardTypeSorcery+1) - 1<<CardTypeArtifact

// allSupertypes is the set of every supertype.
const allSupertypes SupertypeSet = 1<<(SupertypeWorld+1) - 1<<SupertypeBasic
