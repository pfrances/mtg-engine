package model

// Ability is an ability of an object (113.1a): printed on its face, in [CopiableValues].Abilities, or granted to it by a [GrantAbility] (613.1f).
// Whether an activated ability is a mana ability is its type (605.1a): one that could add mana as it resolves, without a target and not a loyalty ability, is a [ManaAbility],
// so no [ActivatedAbility] of that kind calls [Ctx.AddMana].
//
//sumtype:decl
type Ability interface {
	isAbility()
}

func (ManaAbility) isAbility()          {} // 605.1a
func (TriggeredManaAbility) isAbility() {} // 605.1b
func (ActivatedAbility) isAbility()     {} // 602, not a mana ability
func (TriggeredAbility) isAbility()     {} // 603
func (Static) isAbility()               {} // 604
func (SpellAbility) isAbility()         {} // 113.3a

func (ParameterizedKeyword) isAbility() {} // 702.1, 113.2c

// Static is a static ability (113.3d, 604.1): the continuous effect it generates while it functions (604.2), which applies in the layers its Mods are in,
// modifies the rules of the game with its Rules (613.11), or replaces events with its Replacements (614).
// Its Objects is a [Matching], read as the layers apply it (611.3a). A rule of its Rules about blocking has a scope of its own, a [Matching] (or none for every creature), read as blockers are declared;
// one about casting or about players says itself what it covers, so has none ([checkStaticRule]).
type Static struct {
	Effect Continuous
	// Condition is the "as long as [condition]" or "during your turn" of the ability: it does what it does only while this holds, which nothing locks in (611.3a);
	// nil for an ability without one. v is the game as the ability's source sees it, "you" being its controller (109.5). It reads what a [Continuous]'s Objects does.
	// [OracleCard.Check] and [Emblem.Check] refuse it on a replacement effect, which says when it applies itself (614.1), and on a characteristic-defining ability (604.3a(5)).
	Condition func(v View) bool
	// Zones are the zones it functions in when it says so (113.6b-f), or when a rule says so for what it does, as [ThisSpellHas] (113.6e); zero is the usual ones (113.6):
	// the battlefield for a permanent's, the stack for an instant's or sorcery's.
	Zones ZoneSet
	// CharacteristicDefining reports whether it is a characteristic-defining ability (604.3, 604.3a): printed on the card, it defines the colors, subtypes, power or toughness of
	// its own object alone, unconditionally. It functions everywhere (113.6a), so it has no Zones, and applies before the other effects of its layer (613.3), in 7a for power
	// and toughness (613.4a).
	CharacteristicDefining bool
	// anchor is the anchor word of the ability [Anchored] returns; "" for any other.
	anchor string
}

// PowerAndToughnessEqualTo returns "[This object]'s power and toughness are each equal to [a number]" (Nightmare), a characteristic-defining ability (604.3a)
// whose number is read as the layers apply: the view sees the game from the object, for the player whose "you" it is, its controller, or its owner outside the battlefield
// and the stack (109.5, 108.4a). It reads what a [Continuous]'s Objects does.
func PowerAndToughnessEqualTo(n func(v View) int) Static {
	pt := func(v View, _ Object) PT { return PT{Power: n(v), Toughness: n(v)} }
	return Static{
		Effect:                 Continuous{Objects: Matching{Filter: ObjectFilter{This: true}}, Mods: []Mod{SetPT{PT: Dynamic(pt)}}},
		CharacteristicDefining: true,
	}
}

// PowerEqualTo returns "[This object]'s power is equal to [a number]", a characteristic-defining ability (604.3a) that leaves its toughness as it is,
// whose number is read as [PowerAndToughnessEqualTo]'s is.
func PowerEqualTo(n func(v View) int) Static {
	pt := func(v View, o Object) PT { return PT{Power: n(v), Toughness: o.Toughness} }
	return Static{
		Effect:                 Continuous{Objects: Matching{Filter: ObjectFilter{This: true}}, Mods: []Mod{SetPT{PT: Dynamic(pt)}}},
		CharacteristicDefining: true,
	}
}

// SpellAbility is the spell ability of an instant or sorcery (113.3a): what it does as it resolves (608.2). An instant or sorcery has exactly one, where it is printed.
type SpellAbility struct {
	Effect Effect
}

// GrantAbility gives the object the ability (613.1f), in layer 6, as an ability of its own: "Enchanted creature has '{T}: This creature deals 1 damage to any target.'".
// The object that has it is its source (113.7), and its controller its "you" (109.5): "this creature" is the enchanted creature, not the Aura.
// A static ability granted is generated in layer 6 as it is gained, so its effect applies from then on, with the later of its object's timestamp and the grant's (613.7a):
// Rune of Flight's "Equipped creature has flying". A spell ability can't be granted; nor yet a triggered ability that functions elsewhere than on the battlefield or the stack, a static ability that changes control, types or the base power and toughness
// or grants an ability in turn, or that has a replacement effect watching its own object (see [checkMod]); or one that modifies characteristics and that a resolution grants,
// which creates no effect.
type GrantAbility struct{ Ability Ability }

func (GrantAbility) isMod() {}

func (SpellCostEffect) isRulesMod() {} // 601.2f, 613.11
func (TotalCostEffect) isRulesMod() {} // 601.2f, 613.11

// ReplacementEffect is a replacement effect (614.1), of a static ability or of a resolution ([ScopedReplacement]): a [Replacement] of the events of one type ([Proposed]).
// Code reads one through the type of event it watches for, a type assertion to [Replacement] of that type, rather than by listing the types.
type ReplacementEffect interface {
	isReplacementEffect()
	// check returns why the effect can't be applied, if it can't ([Replacement.check]).
	check() error
	// WatchesItself reports whether it watches for the events of its own object only ([Replacement].This).
	WatchesItself() bool
}
