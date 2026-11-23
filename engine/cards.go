package engine

import (
	"errors"
	"fmt"
)

// CardType is a card type (300.1).
type CardType int

const (
	CardTypeArtifact CardType = iota + 1
	CardTypeBattle
	CardTypeCreature
	CardTypeEnchantment
	CardTypeInstant
	CardTypeKindred
	CardTypeLand
	CardTypePlaneswalker
	CardTypeSorcery
)

// TypeSet is a set of card types: an object can have several, such as an artifact creature (205.2a). Its zero value is the empty set.
type TypeSet uint16

// NewTypeSet returns the set of the card types.
func NewTypeSet(types ...CardType) TypeSet {
	var s TypeSet
	for _, t := range types {
		s |= 1 << t
	}
	return s
}

// Has reports whether the set holds the card type.
func (s TypeSet) Has(t CardType) bool { return s&(1<<t) != 0 }

// isPermanent reports whether an object with these card types becomes a permanent when it resolves (110.4).
func (s TypeSet) isPermanent() bool {
	return s&NewTypeSet(CardTypeArtifact, CardTypeBattle, CardTypeCreature, CardTypeEnchantment, CardTypeLand, CardTypePlaneswalker) != 0
}

// Supertype is a supertype (205.4a).
type Supertype int

const (
	SupertypeBasic Supertype = iota + 1
	SupertypeLegendary
	SupertypeSnow
	SupertypeWorld
)

// SupertypeSet is a set of supertypes; its zero value is the empty set.
type SupertypeSet uint8

// NewSupertypeSet returns the set of the supertypes.
func NewSupertypeSet(supertypes ...Supertype) SupertypeSet {
	var s SupertypeSet
	for _, t := range supertypes {
		s |= 1 << t
	}
	return s
}

// Has reports whether the set holds the supertype.
func (s SupertypeSet) Has(t Supertype) bool { return s&(1<<t) != 0 }

// Keyword is a keyword ability (702); the catalog holds only the ones the engine applies.
type Keyword int

const (
	// KeywordInfect has the object deal its damage as poison counters to players and as -1/-1 counters to creatures (702.90).
	KeywordInfect Keyword = iota + 1
	// KeywordFlying has the creature blocked only by creatures with flying or reach (702.9).
	KeywordFlying
	// KeywordReach lets the creature block creatures with flying (702.17).
	KeywordReach
	// KeywordVigilance has the creature attack without tapping (702.20).
	KeywordVigilance
	// KeywordDeathtouch makes any damage the object deals to a creature destroy it (702.2).
	KeywordDeathtouch
	// KeywordLifelink has its controller gain as much life as the damage the object deals (702.15).
	KeywordLifelink
	// KeywordHaste lets the creature attack and pay {T} costs even if its controller hasn't controlled it since their most recent turn began (702.10).
	KeywordHaste
	// KeywordFirstStrike has the creature deal its combat damage in a combat damage step of its own, before creatures without first strike (702.7).
	KeywordFirstStrike
	// KeywordDoubleStrike has the creature deal its combat damage both in the combat damage step of creatures with first strike and in the regular one (702.4).
	KeywordDoubleStrike
	// KeywordTrample lets the blocked creature assign the combat damage beyond what is lethal to its blockers to the player it attacks (702.19).
	KeywordTrample
	// KeywordMenace has the creature blocked only by two or more creatures (702.111).
	KeywordMenace
	// KeywordHexproof keeps the permanent from being the target of spells or abilities its controller's opponents control (702.11).
	KeywordHexproof
	// KeywordShroud keeps the permanent from being the target of any spell or ability (702.18).
	KeywordShroud
	// KeywordIndestructible keeps the permanent from being destroyed (702.12).
	KeywordIndestructible
)

// KeywordSet is a set of keyword abilities; its zero value is the empty set.
type KeywordSet uint64

// NewKeywordSet returns the set of the keywords.
func NewKeywordSet(keywords ...Keyword) KeywordSet {
	var s KeywordSet
	for _, k := range keywords {
		s |= 1 << k
	}
	return s
}

// Has reports whether the set holds the keyword.
func (s KeywordSet) Has(k Keyword) bool { return s&(1<<k) != 0 }

// Restriction is a static ability that restricts how a creature blocks or is blocked (509.1b), other than a keyword's; the catalog holds only the ones the engine applies.
type Restriction int

const (
	// RestrictionCantBeBlocked is "[this] can't be blocked".
	RestrictionCantBeBlocked Restriction = iota + 1
	// RestrictionCantBlock is "[this] can't block".
	RestrictionCantBlock
)

// RestrictionSet is a set of restrictions; its zero value is the empty set.
type RestrictionSet uint16

// NewRestrictionSet returns the set of the restrictions.
func NewRestrictionSet(restrictions ...Restriction) RestrictionSet {
	var s RestrictionSet
	for _, r := range restrictions {
		s |= 1 << r
	}
	return s
}

// Has reports whether the set holds the restriction.
func (s RestrictionSet) Has(r Restriction) bool { return s&(1<<r) != 0 }

// ErrUnknownCard is returned when a card the engine's catalog doesn't hold enters the game, so whose characteristics it doesn't know (109.3).
var ErrUnknownCard = errors.New("card not in the catalog")

// CardDef holds the characteristics printed on a card (109.3), the same for every copy of it.
// A CardDef is built once, with the catalog, and shared by pointer: nothing modifies it afterward.
type CardDef struct {
	Name       string
	Cost       ManaCost
	Supertypes SupertypeSet
	Types      TypeSet
	Subtypes   []string
	Keywords   KeywordSet
	// Toxic is the card's total toxic value, the sum of the N of its toxic N abilities (702.164b); 0 for a card without toxic.
	Toxic int
	// Restrictions are its static abilities that restrict how it blocks or is blocked (509.1b), such as "[this] can't be blocked".
	Restrictions RestrictionSet
	Abilities    []Ability // in the order printed; a basic land's intrinsic mana ability counts (305.6)
	// AdditionalCost is the spell's additional cost (118.8), which its caster pays with its mana cost as part of its total cost (601.2f-h):
	// "As an additional cost to cast this spell, pay X life" is Cost{Life: ValueOfX()}. A spell isn't a permanent with an ability,
	// so [checkDefinition] rejects the parts of a cost that act on one: tapping it, sacrificing it, removing counters from it.
	AdditionalCost Cost
	Power          int // a creature's power (208.1)
	Toughness      int // a creature's toughness (208.1)
}

// inColorIdentity reports whether the color is in the card's color identity: the colors of the mana symbols in its mana cost (903.4).
// TODO(#18): the mana symbols in its rules text, its characteristic-defining abilities and its color indicator count too.
func (c *CardDef) inColorIdentity(color Color) bool {
	return color != ColorColorless && c.Cost.Symbols[color] > 0 // 105.2c: colorless mana has no color
}

// Ability is an ability a card has (113.1).
type Ability struct {
	Mana ManaAbility // the "{T}: Add ..." mana ability (605.1a) the ability is; the zero value if it isn't a mana ability
	// Trigger is the trigger condition of the triggered ability the ability is (113.3c, 603.1); the zero value if it isn't a triggered ability.
	Trigger Trigger
	// Activated reports whether the ability is an activated ability (113.3b, 602.1), one with a cost and an effect, written "[Cost]: [Effect.]".
	// It is false for a "{T}: Add ..." mana ability whose cost Mana describes, though it is an activated ability too (605.1a).
	Activated bool
	// Cost is the activation cost of the activated ability the ability is (602.1a), which may be {0}, its zero value; the zero value if it isn't an activated ability.
	Cost Cost
	// SorcerySpeed reports whether the activated ability reads "Activate only as a sorcery" (602.5d).
	SorcerySpeed bool
	// Targets describe what the ability targets, one spec for each instance of the word "target" in its text, in order (115.1).
	Targets []TargetSpec
	// Effects are the instructions the ability follows as it resolves, in order (608.2c): a triggered or activated ability,
	// or the spell ability of an instant or sorcery (113.3a), which is its ability that is neither a mana ability, nor a triggered ability, nor an activated ability.
	Effects []Effect
}

// TriggerKind is what a triggered ability triggers on (603.1).
type TriggerKind int

const (
	// TriggerKindCreatureYouControlDies triggers whenever a creature its controller controls dies (700.4), the ability's source included:
	// "Whenever [this creature] or another creature you control dies". It looks back in time (603.10a).
	TriggerKindCreatureYouControlDies TriggerKind = iota + 1
	// TriggerKindBeginningOfYourStep triggers as the trigger's step of its controller's turn begins (603.2b): "At the beginning of your [step]".
	TriggerKindBeginningOfYourStep
	// TriggerKindDealsCombatDamageToAPlayer triggers whenever its source deals combat damage to a player (510.2): "Whenever [this creature] deals combat damage to a player".
	TriggerKindDealsCombatDamageToAPlayer
	// TriggerKindBecomesTargetOfSpell triggers whenever a permanent matching the trigger's filter becomes the target of a spell (601.2c, 603.2e):
	// "Whenever a creature you control becomes the target of a spell".
	TriggerKindBecomesTargetOfSpell
	// TriggerKindEnters triggers whenever a permanent enters the battlefield (603.6a): the ability's source itself if the trigger says so, "When [this] enters",
	// or else one matching the trigger's filter, "Whenever a land you control enters".
	TriggerKindEnters
	// TriggerKindYouCastSpell triggers whenever its controller casts a spell matching the trigger's filter (601.2i): "Whenever you cast a noncreature spell".
	TriggerKindYouCastSpell
	// TriggerKindYouProliferate triggers whenever its controller proliferates (701.34a), whatever they choose: "Whenever you proliferate".
	TriggerKindYouProliferate
)

// Trigger is the trigger condition of a triggered ability (603.1); its zero value is no trigger condition.
type Trigger struct {
	Kind TriggerKind
	Step Step // the step a TriggerKindBeginningOfYourStep ability triggers at
	// Filter is what the object of the trigger event must be, relative to the ability's controller, for a kind that says so.
	Filter ObjectFilter
	// Self reports whether the object of the trigger event must be the ability's source, for a kind that says so.
	Self bool
}

// ManaAbilityKind is what a "{T}: Add ..." mana ability adds (106.3, 605.1a).
type ManaAbilityKind int

const (
	// ManaAbilityKindFixed adds the same mana each time it resolves, such as a basic land's (305.6).
	ManaAbilityKindFixed ManaAbilityKind = iota + 1
	// ManaAbilityKindCommanderIdentity adds one mana of any color in its controller's commander's color identity, which they choose (903.4).
	ManaAbilityKindCommanderIdentity
	// ManaAbilityKindAnyColor adds one mana of any color, which its controller chooses (106.1a).
	ManaAbilityKindAnyColor
	// ManaAbilityKindOpponentLandColor adds one mana of any color that a land an opponent of its controller controls could produce, which its controller chooses (106.7).
	ManaAbilityKindOpponentLandColor
)

// ManaAbility is a card's "{T}: Add ..." mana ability (605.1a); its zero value is no mana ability.
type ManaAbility struct {
	Kind   ManaAbilityKind
	Mana   Mana // the mana a ManaAbilityKindFixed ability adds
	Damage int  // the damage it deals to its controller as it adds the mana
}

// AddsMana returns the mana ability "{T}: Add [mana]", which adds the same mana each time.
func AddsMana(mana Mana) ManaAbility { return ManaAbility{Kind: ManaAbilityKindFixed, Mana: mana} }

// exists reports whether the card has the mana ability, that is whether it isn't the zero value.
func (a ManaAbility) exists() bool { return a.Kind != 0 }

// catalog holds every card the engine knows, by name.
// It is a read-only lookup table built once, so it stays at package level (docs/go-style-guide/type-design.md#injecting-a-dependency).
var catalog = mustIndexByName(catalogCards()) //nolint:gochecknoglobals // a read-only lookup table, never written after it is built

// lookupCard returns the definition of the named card; ok is false for a card the catalog doesn't hold.
func lookupCard(name string) (def *CardDef, ok bool) {
	def, ok = catalog[name]
	return def, ok
}

// mustIndexByName indexes the card definitions by name, checking each one once there, so that the engine trusts them afterwards.
// It panics on a malformed definition: the catalog's definitions are literals, so a malformed one fails every build, and every test, the same way.
func mustIndexByName(defs []*CardDef) map[string]*CardDef {
	byName := make(map[string]*CardDef, len(defs))
	for _, def := range defs {
		if err := checkDefinition(def); err != nil {
			panic("malformed card definition in the catalog: " + err.Error()) //nolint:forbidigo // a static-arg Must helper: the catalog's definitions are literals
		}
		byName[def.Name] = def
	}
	return byName
}

// checkDefinition returns why the card definition is malformed, if it is: an effect of one of its abilities uses a target the ability doesn't have,
// or one of a kind that doesn't fit what the effect does with it, or has an amount that reads the permanent it modifies while it modifies none,
// or modifies power and toughness with a fixed amount other than 1 (see [Effect.PT]);
// or a cost has life to pay other than a fixed number or X, or the spell's additional cost acts on the permanent whose ability it would be.
func checkDefinition(def *CardDef) error {
	if err := checkCostLife(def.AdditionalCost); err != nil {
		return fmt.Errorf("card %s: its additional cost: %w", def.Name, err)
	}
	if c := def.AdditionalCost; c.Tap || c.SacrificeSelf || c.RemoveCounters.N != 0 {
		return fmt.Errorf("card %s: its additional cost acts on the permanent whose ability it would be, and a spell is none", def.Name)
	}
	for i := range def.Abilities {
		a := &def.Abilities[i]
		if err := checkCostLife(a.Cost); err != nil {
			return fmt.Errorf("card %s: ability %d: its cost: %w", def.Name, i, err)
		}
		for j, e := range a.Effects {
			if err := checkEffectTargets(e, a.Targets); err != nil {
				return fmt.Errorf("card %s: ability %d: effect %d: %w", def.Name, i, j, err)
			}
			if e.Amount.readsIt() && !e.modifiesPermanents() {
				return fmt.Errorf("card %s: ability %d: effect %d: its amount reads the permanent it modifies, and it modifies none", def.Name, i, j)
			}
			if e.modifiesPT() && e.Amount.kind == amountFixed && e.Amount.n != 1 {
				return fmt.Errorf("card %s: ability %d: effect %d: a change to power and toughness of fixed amount %d, not 1 with the whole change", def.Name, i, j, e.Amount.n)
			}
		}
	}
	return nil
}

// checkCostLife returns why the life the cost has its controller pay isn't a fixed number or X, the only amounts known as a cost is determined (601.2f), if it isn't.
func checkCostLife(c Cost) error {
	if k := c.Life.kind; k != amountFixed && k != amountX {
		return fmt.Errorf("life to pay of amount kind %d, neither a fixed number nor X", k)
	}
	return nil
}

// checkEffectTargets returns why the effect doesn't fit the target specs of its ability, if it doesn't: each target it uses, by its Target field or by its amount,
// must be one of the ability's, and of the kind it uses: an object or a player.
func checkEffectTargets(e Effect, specs []TargetSpec) error {
	if e.Amount.kind == amountPowerOfTarget {
		if err := checkTargetUse(specs, e.Amount.target, targetUseObject); err != nil {
			return fmt.Errorf("its amount: %w", err)
		}
	}
	if use := e.targetUse(); use != targetUseNone {
		return checkTargetUse(specs, e.Target, use)
	}
	return nil
}

// checkTargetUse returns why the target of the index, among the specs, can't be used as an object or a player, as the use says, if it can't.
func checkTargetUse(specs []TargetSpec, i int, use targetUse) error {
	if i < 0 || i >= len(specs) {
		return fmt.Errorf("target %d of an ability with %d targets", i, len(specs))
	}
	if isPlayer := specs[i].Kind == TargetKindPlayer; isPlayer != (use == targetUsePlayer) {
		return fmt.Errorf("target %d, of kind %d, used as the wrong kind of target", i, specs[i].Kind)
	}
	return nil
}

// catalogCards returns the definition of every card the engine knows.
// It uses only exported names, so that the definitions can move to a package of their own.
func catalogCards() []*CardDef {
	basicLand := NewSupertypeSet(SupertypeBasic)
	land := NewTypeSet(CardTypeLand)
	creature := NewTypeSet(CardTypeCreature)
	artifact := NewTypeSet(CardTypeArtifact)
	instant := NewTypeSet(CardTypeInstant)
	sorcery := NewTypeSet(CardTypeSorcery)
	legendary := NewSupertypeSet(SupertypeLegendary)
	const phyrexian, elf, druid, human, warrior = "Phyrexian", "Elf", "Druid", "Human", "Warrior" // creature types (205.3m) several cards of the catalog share
	// The basic land types (205.3i), each the name of the basic land that has it too.
	const plains, island, swamp, mountain, forest = "Plains", "Island", "Swamp", "Mountain", "Forest"
	return []*CardDef{
		// 305.6: a basic land has the intrinsic ability "{T}: Add [its mana symbol]".
		{Name: plains, Supertypes: basicLand, Types: land, Subtypes: []string{plains}, Abilities: []Ability{{Mana: AddsMana(Mana{ColorWhite: 1})}}},
		{Name: island, Supertypes: basicLand, Types: land, Subtypes: []string{island}, Abilities: []Ability{{Mana: AddsMana(Mana{ColorBlue: 1})}}},
		{Name: swamp, Supertypes: basicLand, Types: land, Subtypes: []string{swamp}, Abilities: []Ability{{Mana: AddsMana(Mana{ColorBlack: 1})}}},
		{Name: mountain, Supertypes: basicLand, Types: land, Subtypes: []string{mountain}, Abilities: []Ability{{Mana: AddsMana(Mana{ColorRed: 1})}}},
		{Name: forest, Supertypes: basicLand, Types: land, Subtypes: []string{forest}, Abilities: []Ability{{Mana: AddsMana(Mana{ColorGreen: 1})}}},
		// {T}: Add {C}{C}. Ancient Tomb deals 2 damage to you.
		{Name: "Ancient Tomb", Types: land, Abilities: []Ability{{Mana: ManaAbility{Kind: ManaAbilityKindFixed, Mana: Mana{ColorColorless: 2}, Damage: 2}}}},
		{Name: "Sol Ring", Cost: ManaCost{Generic: 1}, Types: artifact, Abilities: []Ability{{Mana: AddsMana(Mana{ColorColorless: 2})}}},
		{Name: "Arcane Signet", Cost: ManaCost{Generic: 2}, Types: artifact, Abilities: []Ability{{Mana: ManaAbility{Kind: ManaAbilityKindCommanderIdentity}}}},
		{
			// {T}: Add one mana of any color.
			// TODO(#38): Lands you control have "{T}: Add one mana of any color." It is a continuous effect granting an ability, applied in layer 6 (613.1f).
			Name: "Chromatic Lantern", Cost: ManaCost{Generic: 3}, Types: artifact, Abilities: []Ability{{Mana: ManaAbility{Kind: ManaAbilityKindAnyColor}}},
		},
		{
			Name: "Fellwar Stone", Cost: ManaCost{Generic: 2}, Types: artifact, Abilities: []Ability{{Mana: ManaAbility{Kind: ManaAbilityKindOpponentLandColor}}},
		},
		{
			Name: "Glistener Elf", Cost: ManaCost{Symbols: Mana{ColorGreen: 1}}, Types: creature, Subtypes: []string{phyrexian, elf, warrior},
			Keywords: NewKeywordSet(KeywordInfect), Power: 1, Toughness: 1,
		},
		{
			Name: "Llanowar Elves", Cost: ManaCost{Symbols: Mana{ColorGreen: 1}}, Types: creature, Subtypes: []string{elf, druid},
			Abilities: []Ability{{Mana: AddsMana(Mana{ColorGreen: 1})}}, Power: 1, Toughness: 1,
		},
		{Name: "Grizzly Bears", Cost: ManaCost{Symbols: Mana{ColorGreen: 1}, Generic: 1}, Types: creature, Subtypes: []string{"Bear"}, Power: 2, Toughness: 2},
		{
			Name: "Serra Angel", Cost: ManaCost{Symbols: Mana{ColorWhite: 2}, Generic: 3}, Types: creature, Subtypes: []string{"Angel"},
			Keywords: NewKeywordSet(KeywordFlying, KeywordVigilance), Power: 4, Toughness: 4,
		},
		{
			Name: "Giant Spider", Cost: ManaCost{Symbols: Mana{ColorGreen: 1}, Generic: 3}, Types: creature, Subtypes: []string{"Spider"},
			Keywords: NewKeywordSet(KeywordReach), Power: 2, Toughness: 4,
		},
		{
			Name: "Vampire Nighthawk", Cost: ManaCost{Symbols: Mana{ColorBlack: 2}, Generic: 1}, Types: creature, Subtypes: []string{"Vampire", "Shaman"},
			Keywords: NewKeywordSet(KeywordFlying, KeywordDeathtouch, KeywordLifelink), Power: 2, Toughness: 3,
		},
		{
			Name: "Typhoid Rats", Cost: ManaCost{Symbols: Mana{ColorBlack: 1}}, Types: creature, Subtypes: []string{"Rat"},
			Keywords: NewKeywordSet(KeywordDeathtouch), Power: 1, Toughness: 1,
		},
		{
			Name: "Pestilent Syphoner", Cost: ManaCost{Symbols: Mana{ColorBlack: 1}, Generic: 1}, Types: creature, Subtypes: []string{phyrexian, "Insect"},
			Keywords: NewKeywordSet(KeywordFlying), Toxic: 1, Power: 1, Toughness: 1,
		},
		{
			// Flying. Whenever Thrummingbird deals combat damage to a player, proliferate.
			Name: "Thrummingbird", Cost: ManaCost{Symbols: Mana{ColorBlue: 1}, Generic: 1}, Types: creature, Subtypes: []string{"Bird", "Horror"},
			Keywords: NewKeywordSet(KeywordFlying), Power: 1, Toughness: 1,
			Abilities: []Ability{{Trigger: Trigger{Kind: TriggerKindDealsCombatDamageToAPlayer}, Effects: []Effect{{Kind: EffectKindProliferate}}}},
		},
		{
			Name: "Youthful Knight", Cost: ManaCost{Symbols: Mana{ColorWhite: 1}, Generic: 1}, Types: creature, Subtypes: []string{human, "Knight"},
			Keywords: NewKeywordSet(KeywordFirstStrike), Power: 2, Toughness: 1,
		},
		{
			Name: "Fencing Ace", Cost: ManaCost{Symbols: Mana{ColorWhite: 1}, Generic: 1}, Types: creature, Subtypes: []string{human, "Soldier"},
			Keywords: NewKeywordSet(KeywordDoubleStrike), Power: 1, Toughness: 1,
		},
		{
			Name: "Colossal Dreadmaw", Cost: ManaCost{Symbols: Mana{ColorGreen: 2}, Generic: 4}, Types: creature, Subtypes: []string{"Dinosaur"},
			Keywords: NewKeywordSet(KeywordTrample), Power: 6, Toughness: 6,
		},
		{
			Name: "Boggart Brute", Cost: ManaCost{Symbols: Mana{ColorRed: 1}, Generic: 2}, Types: creature, Subtypes: []string{"Goblin", warrior},
			Keywords: NewKeywordSet(KeywordMenace), Power: 3, Toughness: 2,
		},
		{
			// Infect. Blighted Agent can't be blocked.
			Name: "Blighted Agent", Cost: ManaCost{Symbols: Mana{ColorBlue: 1}, Generic: 1}, Types: creature, Subtypes: []string{phyrexian, human, "Rogue"},
			Keywords: NewKeywordSet(KeywordInfect), Restrictions: NewRestrictionSet(RestrictionCantBeBlocked), Power: 1, Toughness: 1,
		},
		{
			// Toxic 1. Skrelv, Defector Mite can't block.
			// TODO(#38): {W/P}, {T}: Choose a color. Another target creature you control gains toxic 1 and hexproof from that color until end of turn.
			// It can't be blocked by creatures of that color this turn. It needs Phyrexian mana (#31) and effects granting abilities until end of turn, applied in layers (613).
			Name: "Skrelv, Defector Mite", Cost: ManaCost{Symbols: Mana{ColorWhite: 1}}, Supertypes: legendary, Types: NewTypeSet(CardTypeArtifact, CardTypeCreature),
			Subtypes: []string{phyrexian, "Mite"}, Toxic: 1, Restrictions: NewRestrictionSet(RestrictionCantBlock), Power: 1, Toughness: 1,
		},
		{
			Name: "Gladecover Scout", Cost: ManaCost{Symbols: Mana{ColorGreen: 1}}, Types: creature, Subtypes: []string{elf, "Scout"},
			Keywords: NewKeywordSet(KeywordHexproof), Power: 1, Toughness: 1,
		},
		{
			Name: "Simic Sky Swallower", Cost: ManaCost{Symbols: Mana{ColorGreen: 1, ColorBlue: 1}, Generic: 5}, Types: creature, Subtypes: []string{"Leviathan"},
			Keywords: NewKeywordSet(KeywordFlying, KeywordTrample, KeywordShroud), Power: 6, Toughness: 6,
		},
		{
			Name: "Darksteel Myr", Cost: ManaCost{Generic: 3}, Types: NewTypeSet(CardTypeArtifact, CardTypeCreature), Subtypes: []string{"Myr"},
			Keywords: NewKeywordSet(KeywordIndestructible), Power: 0, Toughness: 1,
		},
		{
			// Trample. Toxic 1. Whenever Bloated Contaminator deals combat damage to a player, proliferate.
			Name: "Bloated Contaminator", Cost: ManaCost{Symbols: Mana{ColorGreen: 1}, Generic: 2}, Types: creature, Subtypes: []string{phyrexian, "Rhino"},
			Keywords: NewKeywordSet(KeywordTrample), Toxic: 1, Power: 4, Toughness: 4,
			Abilities: []Ability{{Trigger: Trigger{Kind: TriggerKindDealsCombatDamageToAPlayer}, Effects: []Effect{{Kind: EffectKindProliferate}}}},
		},
		{
			// Flying. {T}: Add one mana of any color.
			Name: "Birds of Paradise", Cost: ManaCost{Symbols: Mana{ColorGreen: 1}}, Types: creature, Subtypes: []string{"Bird"},
			Keywords: NewKeywordSet(KeywordFlying), Abilities: []Ability{{Mana: ManaAbility{Kind: ManaAbilityKindAnyColor}}}, Power: 0, Toughness: 1,
		},
		{Name: "Hill Giant", Cost: ManaCost{Symbols: Mana{ColorRed: 1}, Generic: 3}, Types: creature, Subtypes: []string{"Giant"}, Power: 3, Toughness: 3},
		{
			// Flying, vigilance, deathtouch, lifelink. At the beginning of your end step, proliferate.
			Name: "Atraxa, Praetors' Voice", Cost: ManaCost{Symbols: Mana{ColorWhite: 1, ColorBlue: 1, ColorBlack: 1, ColorGreen: 1}},
			Supertypes: legendary, Types: creature, Subtypes: []string{phyrexian, "Angel", "Horror"}, Power: 4, Toughness: 4,
			Keywords:  NewKeywordSet(KeywordFlying, KeywordVigilance, KeywordDeathtouch, KeywordLifelink),
			Abilities: []Ability{{Trigger: Trigger{Kind: TriggerKindBeginningOfYourStep, Step: StepEnd}, Effects: []Effect{{Kind: EffectKindProliferate}}}},
		},
		{
			// Whenever you proliferate, draw a card.
			// TODO(#25): When Ezuri enters, you may pay {3}. If you do, proliferate twice. It needs a cost paid optionally as a triggered ability resolves.
			Name: "Ezuri, Stalker of Spheres", Cost: ManaCost{Symbols: Mana{ColorGreen: 1, ColorBlue: 1}, Generic: 2},
			Supertypes: legendary, Types: creature, Subtypes: []string{phyrexian, elf, warrior}, Power: 3, Toughness: 3,
			Abilities: []Ability{{Trigger: Trigger{Kind: TriggerKindYouProliferate}, Effects: []Effect{{Kind: EffectKindDraw, Amount: Fixed(1)}}}},
		},
		{
			Name: "Tobias Andrion", Cost: ManaCost{Symbols: Mana{ColorWhite: 1, ColorBlue: 1}, Generic: 3},
			Supertypes: legendary, Types: creature, Subtypes: []string{human, "Advisor"}, Power: 4, Toughness: 4,
		},
		{
			// Whenever Zulaport Cutthroat or another creature you control dies, each opponent loses 1 life and you gain 1 life.
			Name: "Zulaport Cutthroat", Cost: ManaCost{Symbols: Mana{ColorBlack: 1}, Generic: 1}, Types: creature, Subtypes: []string{human, "Rogue", "Ally"},
			Abilities: []Ability{{
				Trigger: Trigger{Kind: TriggerKindCreatureYouControlDies},
				Effects: []Effect{{Kind: EffectKindLoseLife, Players: PlayersEachOpponent, Amount: Fixed(1)}, {Kind: EffectKindGainLife, Amount: Fixed(1)}},
			}},
			Power: 1, Toughness: 1,
		},
		// Proliferate. Draw a card.
		{
			Name: "Steady Progress", Cost: ManaCost{Symbols: Mana{ColorBlue: 1}, Generic: 2}, Types: instant,
			Abilities: []Ability{{Effects: []Effect{{Kind: EffectKindProliferate}, {Kind: EffectKindDraw, Amount: Fixed(1)}}}},
		},
		// Exile target creature. Its controller gains life equal to its power.
		{
			Name: "Swords to Plowshares", Cost: ManaCost{Symbols: Mana{ColorWhite: 1}}, Types: instant,
			Abilities: []Ability{{
				Targets: []TargetSpec{{Kind: TargetKindPermanent, Filter: ObjectFilter{Types: creature}}},
				Effects: []Effect{{Kind: EffectKindExile}, {Kind: EffectKindGainLife, Players: PlayersTargetController, Amount: PowerOfTarget(0)}},
			}},
		},
		// Counter target spell.
		{
			Name: "Counterspell", Cost: ManaCost{Symbols: Mana{ColorBlue: 2}}, Types: instant,
			Abilities: []Ability{{Targets: []TargetSpec{{Kind: TargetKindSpell}}, Effects: []Effect{{Kind: EffectKindCounter}}}},
		},
		// Exile target creature. Its controller may search their library for a basic land card, put that card onto the battlefield tapped, then shuffle.
		{
			Name: "Path to Exile", Cost: ManaCost{Symbols: Mana{ColorWhite: 1}}, Types: instant,
			Abilities: []Ability{{
				Targets: []TargetSpec{{Kind: TargetKindPermanent, Filter: ObjectFilter{Types: creature}}},
				Effects: []Effect{
					{Kind: EffectKindExile},
					{Kind: EffectKindSearchToBattlefield, Players: PlayersTargetController, Filter: ObjectFilter{Types: land, Supertypes: basicLand}, Tapped: true},
				},
			}},
		},
		// Search your library for a Plains, Island, Swamp, or Mountain card, put it onto the battlefield tapped, then shuffle.
		{
			Name: "Farseek", Cost: ManaCost{Symbols: Mana{ColorGreen: 1}, Generic: 1}, Types: sorcery,
			Abilities: []Ability{{Effects: []Effect{{
				Kind: EffectKindSearchToBattlefield, Filter: ObjectFilter{Subtypes: []string{plains, island, swamp, mountain}}, Tapped: true,
			}}}},
		},
		// Search your library for a Forest card, put that card onto the battlefield, then shuffle.
		{
			Name: "Nature's Lore", Cost: ManaCost{Symbols: Mana{ColorGreen: 1}, Generic: 1}, Types: sorcery,
			Abilities: []Ability{{Effects: []Effect{{Kind: EffectKindSearchToBattlefield, Filter: ObjectFilter{Subtypes: []string{forest}}}}}},
		},
		// Search your library for a Forest card, put that card onto the battlefield, then shuffle.
		{
			Name: "Three Visits", Cost: ManaCost{Symbols: Mana{ColorGreen: 1}, Generic: 1}, Types: sorcery,
			Abilities: []Ability{{Effects: []Effect{{Kind: EffectKindSearchToBattlefield, Filter: ObjectFilter{Subtypes: []string{forest}}}}}},
		},
		// Search your library for a card, put that card into your hand, then shuffle.
		{
			Name: "Demonic Tutor", Cost: ManaCost{Symbols: Mana{ColorBlack: 1}, Generic: 1}, Types: sorcery,
			Abilities: []Ability{{Effects: []Effect{{Kind: EffectKindSearchToHand}}}},
		},
		// At the beginning of your upkeep, you draw a card and you lose 1 life.
		{
			Name: "Phyrexian Arena", Cost: ManaCost{Symbols: Mana{ColorBlack: 2}, Generic: 1}, Types: NewTypeSet(CardTypeEnchantment),
			Abilities: []Ability{{
				Trigger: Trigger{Kind: TriggerKindBeginningOfYourStep, Step: StepUpkeep},
				Effects: []Effect{{Kind: EffectKindDraw, Amount: Fixed(1)}, {Kind: EffectKindLoseLife, Amount: Fixed(1)}},
			}},
		},
		// Target creature you control deals damage equal to its power to target creature you don't control. Each opponent gets a poison counter.
		{
			Name: "Infectious Bite", Cost: ManaCost{Symbols: Mana{ColorGreen: 1}, Generic: 1}, Types: instant,
			Abilities: []Ability{{
				Targets: []TargetSpec{
					{Kind: TargetKindPermanent, Filter: ObjectFilter{Types: creature, Controller: ControllerYou}},
					{Kind: TargetKindPermanent, Filter: ObjectFilter{Types: creature, Controller: ControllerOpponent}},
				},
				Effects: []Effect{
					{Kind: EffectKindCustom, Resolve: resolveBite},
					{Kind: EffectKindGetCounters, Players: PlayersEachOpponent, Counter: CounterKindPoison, Amount: Fixed(1)},
				},
			}},
		},
		// Target player draws X cards.
		{
			Name: "Stroke of Genius", Cost: ManaCost{Symbols: Mana{ColorBlue: 1}, Generic: 2, X: 1}, Types: instant,
			Abilities: []Ability{{
				Targets: []TargetSpec{{Kind: TargetKindPlayer}},
				Effects: []Effect{{Kind: EffectKindDraw, Players: PlayersTarget, Amount: ValueOfX()}},
			}},
		},
		// Toxic 1. Whenever a creature you control becomes the target of a spell, target opponent gets a poison counter.
		{
			Name: "Venerated Rotpriest", Cost: ManaCost{Symbols: Mana{ColorGreen: 1}}, Types: creature, Subtypes: []string{phyrexian, druid},
			Toxic: 1, Power: 1, Toughness: 2,
			Abilities: []Ability{{
				Trigger: Trigger{Kind: TriggerKindBecomesTargetOfSpell, Filter: ObjectFilter{Types: creature, Controller: ControllerYou}},
				Targets: []TargetSpec{{Kind: TargetKindPlayer, Filter: ObjectFilter{Controller: ControllerOpponent}}},
				Effects: []Effect{{Kind: EffectKindGetCounters, Players: PlayersTarget, Counter: CounterKindPoison, Amount: Fixed(1)}},
			}},
		},
		// Destroy target permanent an opponent controls. Its controller may search their library for a basic land card, put it onto the battlefield, then shuffle.
		{
			Name: "Assassin's Trophy", Cost: ManaCost{Symbols: Mana{ColorBlack: 1, ColorGreen: 1}}, Types: instant,
			Abilities: []Ability{{
				Targets: []TargetSpec{{Kind: TargetKindPermanent, Filter: ObjectFilter{Controller: ControllerOpponent}}},
				Effects: []Effect{
					{Kind: EffectKindDestroy},
					{Kind: EffectKindSearchToBattlefield, Players: PlayersTargetController, Filter: ObjectFilter{Types: land, Supertypes: basicLand}},
				},
			}},
		},
		// Exile target nonland permanent. You lose 3 life.
		{
			Name: "Anguished Unmaking", Cost: ManaCost{Symbols: Mana{ColorWhite: 1, ColorBlack: 2}}, Types: instant,
			Abilities: []Ability{{
				Targets: []TargetSpec{{Kind: TargetKindPermanent, Filter: ObjectFilter{ExcludedTypes: land}}},
				Effects: []Effect{{Kind: EffectKindExile}, {Kind: EffectKindLoseLife, Amount: Fixed(3)}},
			}},
		},
		// Counter target spell if its controller is poisoned. Proliferate.
		{
			Name: "Corrupted Resolve", Cost: ManaCost{Symbols: Mana{ColorBlue: 1}, Generic: 1}, Types: instant,
			Abilities: []Ability{{
				Targets: []TargetSpec{{Kind: TargetKindSpell}},
				Effects: []Effect{{Kind: EffectKindCustom, Resolve: resolveCounterIfPoisoned}, {Kind: EffectKindProliferate}},
			}},
		},
		// Infect. When Ichor Rats enters, each player gets a poison counter.
		{
			Name: "Ichor Rats", Cost: ManaCost{Symbols: Mana{ColorBlack: 2}, Generic: 1}, Types: creature, Subtypes: []string{phyrexian, "Rat"},
			Keywords: NewKeywordSet(KeywordInfect), Power: 2, Toughness: 1,
			Abilities: []Ability{{
				Trigger: Trigger{Kind: TriggerKindEnters, Self: true},
				Effects: []Effect{{Kind: EffectKindGetCounters, Players: PlayersEachPlayer, Counter: CounterKindPoison, Amount: Fixed(1)}},
			}},
		},
		// Landfall — Whenever a land you control enters, proliferate.
		{
			Name: "Evolution Sage", Cost: ManaCost{Symbols: Mana{ColorGreen: 1}, Generic: 2}, Types: creature, Subtypes: []string{elf, druid},
			Power: 3, Toughness: 2,
			Abilities: []Ability{{
				Trigger: Trigger{Kind: TriggerKindEnters, Filter: ObjectFilter{Types: land, Controller: ControllerYou}},
				Effects: []Effect{{Kind: EffectKindProliferate}},
			}},
		},
		// Whenever you cast a noncreature spell, proliferate.
		{
			Name: "Flux Channeler", Cost: ManaCost{Symbols: Mana{ColorBlue: 1}, Generic: 2}, Types: creature, Subtypes: []string{human, "Wizard"},
			Power: 2, Toughness: 2,
			Abilities: []Ability{{
				Trigger: Trigger{Kind: TriggerKindYouCastSpell, Filter: ObjectFilter{ExcludedTypes: creature}},
				Effects: []Effect{{Kind: EffectKindProliferate}},
			}},
		},
		// Whenever you cast a spell, proliferate.
		{
			Name: "Inexorable Tide", Cost: ManaCost{Symbols: Mana{ColorBlue: 2}, Generic: 3}, Types: NewTypeSet(CardTypeEnchantment),
			Abilities: []Ability{{Trigger: Trigger{Kind: TriggerKindYouCastSpell}, Effects: []Effect{{Kind: EffectKindProliferate}}}},
		},
		// Draw a card for each creature you control.
		{
			Name: "Collective Unconscious", Cost: ManaCost{Symbols: Mana{ColorGreen: 1}, Generic: 4}, Types: sorcery,
			Abilities: []Ability{{Effects: []Effect{{Kind: EffectKindDraw, Amount: CountOf(ObjectFilter{Types: creature, Controller: ControllerYou})}}}},
		},
		// When Contagion Engine enters, put a -1/-1 counter on each creature target player controls. {4}, {T}: Proliferate twice.
		{
			Name: "Contagion Engine", Cost: ManaCost{Generic: 6}, Types: artifact,
			Abilities: []Ability{
				{
					Trigger: Trigger{Kind: TriggerKindEnters, Self: true}, Targets: []TargetSpec{{Kind: TargetKindPlayer}},
					Effects: []Effect{{
						Kind: EffectKindPutCounters, Players: PlayersTarget, Filter: ObjectFilter{Types: creature}, Counter: CounterKindMinusOneMinusOne, Amount: Fixed(1),
					}},
				},
				{Activated: true, Cost: Cost{Mana: ManaCost{Generic: 4}, Tap: true}, Effects: []Effect{{Kind: EffectKindProliferate}, {Kind: EffectKindProliferate}}},
			},
		},
		// Each opponent sacrifices a creature or planeswalker of their choice and gets a poison counter.
		{
			Name: "Vraska's Fall", Cost: ManaCost{Symbols: Mana{ColorBlack: 1}, Generic: 2}, Types: instant,
			Abilities: []Ability{{Effects: []Effect{
				{Kind: EffectKindSacrifice, Players: PlayersEachOpponent, Filter: ObjectFilter{Types: NewTypeSet(CardTypeCreature, CardTypePlaneswalker)}, Amount: Fixed(1)},
				{Kind: EffectKindGetCounters, Players: PlayersEachOpponent, Counter: CounterKindPoison, Amount: Fixed(1)},
			}}},
		},
		// Target creature gets -4/-4 until end of turn. Proliferate.
		{
			Name: "Drown in Ichor", Cost: ManaCost{Symbols: Mana{ColorBlack: 1}, Generic: 1}, Types: sorcery,
			Abilities: []Ability{{
				Targets: []TargetSpec{{Kind: TargetKindPermanent, Filter: ObjectFilter{Types: creature}}},
				Effects: []Effect{{Kind: EffectKindModifyPT, Amount: Fixed(1), PT: PTChange{Power: -4, Toughness: -4}}, {Kind: EffectKindProliferate}},
			}},
		},
		// As an additional cost to cast this spell, pay X life. All creatures get -X/-X until end of turn.
		{
			Name: "Toxic Deluge", Cost: ManaCost{Symbols: Mana{ColorBlack: 1}, Generic: 2}, Types: sorcery, AdditionalCost: Cost{Life: ValueOfX()},
			Abilities: []Ability{{Effects: []Effect{{
				Kind: EffectKindModifyEachPT, Players: PlayersEachPlayer, Filter: ObjectFilter{Types: creature}, Amount: ValueOfX(), PT: PTChange{Power: -1, Toughness: -1},
			}}}},
		},
		// Each opponent gets a poison counter. Then each creature your opponents control gets -1/-1 until end of turn for each poison counter its controller has.
		{
			Name: "Phyresis Outbreak", Cost: ManaCost{Symbols: Mana{ColorBlack: 1}, Generic: 2}, Types: sorcery,
			Abilities: []Ability{{Effects: []Effect{
				{Kind: EffectKindGetCounters, Players: PlayersEachOpponent, Counter: CounterKindPoison, Amount: Fixed(1)},
				{
					Kind: EffectKindModifyEachPT, Players: PlayersEachOpponent, Filter: ObjectFilter{Types: creature},
					Amount: PoisonCountersOfItsController(), PT: PTChange{Power: -1, Toughness: -1},
				},
			}}},
		},
		// TODO(#7): scry 1, then draw a card.
		{Name: "Opt", Cost: ManaCost{Symbols: Mana{ColorBlue: 1}}, Types: instant},
		// TODO(#7): counter target spell unless its controller pays {3}.
		{Name: "Mana Leak", Cost: ManaCost{Symbols: Mana{ColorBlue: 1}, Generic: 1}, Types: instant},
		// TODO(#7): look at the top three cards, then draw a card.
		{Name: "Ponder", Cost: ManaCost{Symbols: Mana{ColorBlue: 1}}, Types: sorcery},
	}
}

// resolveBite has the spell's first target, a creature, deal damage equal to its power to its second target (Infectious Bite):
// nothing happens unless both are still legal, since the damage needs both (608.2b).
func resolveBite(ctx *ResolveCtx) {
	if !ctx.Legal(0) || !ctx.Legal(1) {
		return
	}
	biter := ctx.Target(0).Object
	ctx.DealDamage(biter, ctx.Target(1), ctx.Power(biter))
}

// resolveCounterIfPoisoned counters the spell's target, a spell, if its controller is poisoned, having a poison counter (122.1f) (Corrupted Resolve).
func resolveCounterIfPoisoned(ctx *ResolveCtx) {
	if !ctx.Legal(0) {
		return
	}
	if p, _ := ctx.ControllerOf(ctx.Target(0).Object); ctx.PoisonCounters(p) > 0 {
		ctx.Apply(Effect{Kind: EffectKindCounter})
	}
}
