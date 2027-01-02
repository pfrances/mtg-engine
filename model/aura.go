package model

import "errors"

// EnchantCreature returns "Enchant creature" (702.5a): what an Aura with it can target and enchant.
func EnchantCreature() *ObjectFilter { return &ObjectFilter{Types: NewTypeSet(CardTypeCreature)} }

// EnchantOpponent returns "Enchant opponent" (702.5d): an Aura with it targets and enchants a player other than its controller.
func EnchantOpponent() *PlayerFilter {
	f := AnOpponent()
	return &f
}

// Equip returns "Equip [cost]" (702.6a): "[Cost]: Attach this permanent to target creature you control. Activate only as a sorcery."
// Whose creature it is matters only as the ability is activated and as it resolves (301.5b).
func Equip(cost Cost) ActivatedAbility { return EquipQuality(cost, ObjectFilter{}) }

// EquipQuality returns "Equip [quality] [cost]" (702.6c), such as "Equip Hero {3}": [Equip], which can target only a creature with the quality.
// The quality restricts what the ability targets, not what the Equipment may be attached to (702.6c). It is what the filter says of a creature besides
// its being one you control, which is set here: it says no card type and no controller.
func EquipQuality(cost Cost, quality ObjectFilter) ActivatedAbility {
	quality.Types, quality.Controller = NewTypeSet(CardTypeCreature), You()
	return ActivatedAbility{
		Cost:         cost,
		Keyword:      KeywordEquip,
		SorcerySpeed: true,
		Effect: On(TargetPermanent(quality), func(ctx Ctx, targets []ObjectID) {
			ctx.Attach(ctx.Source(), targets[0])
		}),
	}
}

// Bestow returns "Bestow [cost]" (702.103a): the card may be cast bestowed, for that cost rather than its mana cost. The spell cast so becomes an Aura
// enchantment with enchant creature (702.103b), and the engine ends that effect once it is no longer bestowed (702.103e-f).
func Bestow(cost Cost) AlternativeCost {
	a := alternative(AlternativeCostKindBestow, cost)
	aura := TypeLine{Types: NewTypeSet(CardTypeEnchantment), Subtypes: ListOf(SubtypeAura)}
	a.becomes = []Mod{SetTypes{aura}, AddEnchant{*EnchantCreature()}}
	return a
}

// checkAura returns why the card isn't an Aura the rules know, if it isn't: an Aura has one enchant ability, of permanents or of players (303.4a, 702.5d), and only
// an Aura has one.
func (v *CopiableValues) checkAura() error {
	if v.Enchant != nil && v.EnchantPlayer != nil {
		return errors.New("an Aura that enchants both permanents and players") // 702.5c: it can enchant only what matches all of its enchant abilities
	}
	if v.Subtypes.Has(SubtypeAura) != (v.Enchant != nil || v.EnchantPlayer != nil) {
		return errors.New("an Aura without an enchant ability, or an enchant ability on what isn't an Aura") // 303.4a, 702.5a
	}
	return nil
}
