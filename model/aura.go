package model

import "errors"

// SubtypeAura is the enchantment type of an enchantment that is attached to what it enchants (303.4).
const SubtypeAura = "Aura"

// SubtypeEquipment is the artifact type of an artifact that is attached to the creature it equips (301.5).
const SubtypeEquipment = "Equipment"

// EnchantCreature returns "Enchant creature" (702.5a): what an Aura with it can target and enchant.
func EnchantCreature() *ObjectFilter { return &ObjectFilter{Types: NewTypeSet(CardTypeCreature)} }

// Enchanted reports whether the object is the one the source is attached to: "enchanted creature" (303.4m), which the filter of what the source
// enchants says, as the Aura's enchant ability does.
func Enchanted(v View, o Object) bool { return o.ID == v.Object(v.Source()).AttachedTo }

// Equipped reports whether the object is the one the source is attached to: "equipped creature" (301.5a), which the source of any ability refers to this way (301.5f).
func Equipped(v View, o Object) bool { return o.ID == v.Object(v.Source()).AttachedTo }

// Equip returns "Equip [cost]" (702.6a): "[Cost]: Attach this permanent to target creature you control. Activate only as a sorcery."
// Whose creature it is matters only as the ability is activated and as it resolves (301.5b).
func Equip(cost Cost) ActivatedAbility {
	return ActivatedAbility{
		Cost:         cost,
		SorcerySpeed: true,
		Effect: On(TargetPermanent(ObjectFilter{Types: NewTypeSet(CardTypeCreature), Controller: ControllerYou}), func(ctx Ctx, targets []ObjectID) {
			ctx.Attach(ctx.Source(), targets[0])
		}),
	}
}

// BestowCost names the alternative cost of bestow (702.103a).
const BestowCost = "bestow"

// Bestow returns "Bestow [cost]" (702.103a): the card may be cast bestowed, for that cost rather than its mana cost. The spell cast so becomes an Aura
// enchantment with enchant creature (702.103b), and the engine ends that effect once it is no longer bestowed (702.103e-f).
func Bestow(cost Cost) AlternativeCost {
	a := Alternative(BestowCost, cost)
	a.Becomes = &LayeredEffect{Become: &TypeLine{Types: NewTypeSet(CardTypeEnchantment), Subtypes: ListOf(SubtypeAura)}, AddEnchant: EnchantCreature()}
	return a
}

// checkAura returns why the card isn't an Aura the rules know, if it isn't: an Aura has an enchant ability (303.4a), and only an Aura has one.
func (v *CopiableValues) checkAura() error {
	if v.Subtypes.Has(SubtypeAura) != (v.Enchant != nil) {
		return errors.New("an Aura without an enchant ability, or an enchant ability on what isn't an Aura") // 303.4a, 702.5a
	}
	return nil
}
