package engine

import (
	"cmp"

	"mtg-engine/model"
)

// Category returns the category of the ability (113.3).
func (a *Ability) Category() model.AbilityCategory {
	switch {
	case a.Trigger.Kind != 0, a.triggered != nil:
		return model.AbilityCategoryTriggered
	case a.Activated, a.Mana.exists(): // 605.1a
		return model.AbilityCategoryActivated
	default:
		return model.AbilityCategorySpell
	}
}

// compileAll returns the abilities as the engine has them, for an object whose abilities usually function in the zones (113.6).
func compileAll(abilities model.Abilities, usual model.ZoneSet) model.Abilities {
	compiled := make([]model.Ability, abilities.Len())
	for i, a := range abilities.All() {
		compiled[i] = compile(a, usual)
	}
	return model.AbilitiesOf(compiled...)
}

// compile returns the ability as the engine has it. What isn't one of the model's, which a check rejects, stays what it is.
func compile(a model.Ability, usual model.ZoneSet) model.Ability {
	switch a := a.(type) {
	case model.TriggeredAbility:
		return &Ability{Targets: a.Targets(), triggered: &a, zones: cmp.Or(a.Zones(), usual)}
	case model.SpellAbility:
		return &Ability{Targets: a.Targets(), resolver: a}
	case model.ActivatedAbility:
		return &Ability{Activated: true, Cost: Cost{Mana: a.Cost()}, Targets: a.Targets(), resolver: a}
	case model.ManaAbility:
		return &Ability{Mana: ManaAbility{Kind: ManaAbilityKindAnyColor, Sacrifice: a.Sacrifice}}
	case model.StaticAbility:
		return &staticAbility{StaticAbility: a, affected: a.Affected(), effect: newEffect(a.Changes()), zones: cmp.Or(a.Zones(), usual)}
	default:
		return a
	}
}

// abilityList returns the abilities the card has: for one of the engine's own, its keywords come last, so that its other abilities keep their indexes.
func (c *CardDef) abilityList() model.Abilities {
	if c.compiled.Len() > 0 {
		return c.compiled
	}
	var abilities []model.Ability
	for i := range c.Abilities {
		abilities = append(abilities, &c.Abilities[i])
	}
	for k := KeywordInfect; k <= KeywordIndestructible; k++ {
		if c.Keywords.Has(k) {
			abilities = append(abilities, k)
		}
	}
	if c.Toxic > 0 {
		abilities = append(abilities, model.Toxic(c.Toxic))
	}
	for _, r := range [...]Restriction{RestrictionCantBeBlocked, RestrictionCantBlock} {
		if c.Restrictions.Has(r) {
			restricted := model.Continuously(ObjectFilter{This: true}, model.Restricted{Restriction: r})
			abilities = append(abilities, compile(restricted, model.NewZoneSet(zoneBattlefield)))
		}
	}
	return model.AbilitiesOf(abilities...)
}

// abilityAt returns the ability of the index as an activated, triggered or spell ability; nil for another, or an index out of range.
func abilityAt(abilities model.Abilities, i int) *Ability {
	if i < 0 || i >= abilities.Len() {
		return nil
	}
	a, _ := abilities.At(i).(*Ability)
	return a
}
