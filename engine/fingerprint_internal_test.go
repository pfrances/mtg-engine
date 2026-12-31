package engine

import (
	"bytes"
	"go/ast"
	"go/parser"
	"go/token"
	"path/filepath"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"testing"
	"unsafe"

	"mtg-engine/cards"
	"mtg-engine/internal/cardtext"
	"mtg-engine/model"
)

// The fingerprint is written by hand, field by field ([writer.game]): these tests keep it in step with the game's state. They are white-box (package engine),
// as the claim is about the game's own structs, the unexported ones included: that every field of them the fingerprint is said to write changes it.

// fingerprinted names, for each struct type the fingerprint of a game writes, all its fields, in order: a field it leaves out is marked "-",
// with the reason in the fingerprint's code. Funcs are code, which it never writes.
var fingerprinted = map[string]string{ //nolint:gochecknoglobals // a read-only table of the test
	"engine.Game": "format world outcome combat monarch knowledge permanents casting stackResolving triggers " +
		"-catalog " +
		"pcg -rng -driver -checks waiting -tellingGoaded",
	"world.State":                "Objects Players Turn Layers Effects Batch -Checks -viewer",
	"casting.Casting":            "castThisTurn",
	"resolving.Resolving":        "resolving",
	"players.Outcome":            "over winner",
	"eventbatch.Batch":           "events simultaneousDepth before settledAt", // settledAt as whether there were changes since.
	"permanents.Permanents":      "controlledByEffects entries departures",
	"layers.Layers":              "clock -changes -read -derived -underWay",
	"turn.Turn":                  "active priority step number coming rest mains toldApart attackersStepBegan combatPhaseEnded",
	"turn.comingTurns":           "seat extra",
	"turn.schedule":              "steps added phases",
	"turn.scheduled":             "phase added",
	"objects.Table":              "cards byID battlefield phasedOut stack exile emblems byOwner triggerKinds -lastKnownFree stacked",
	"objects.ownedZones":         "library hand graveyard commandZone",
	"players.player":             "landsPlayed cardsDrawn lifeGains lifeGained lifeLost damageDealtTo drewInStep pool life counters commanderDamage turnBegan turnsTaken drewFromEmpty left passed",
	"players.commanderDamage":    "commander amount",
	"players.pool":               "plain termed",
	"players.termedMana":         "mana terms source",
	"model.ManaTerms":            "UntilEndOfTurn -Only -Spent",
	"model.Counters":             "s",
	"model.counter":              "kind n",
	"layers.CounterStamp":        "Kind At",
	"objects.Card":               "entry owner commander token copy emblem triggerZones triggerKinds commandZoneCasts", // entry as its name, and a token's or an emblem's as its face too: see writtenWhen
	"cardtext.Entry":             "Face -Forms -Layout -ColorIdentity",
	"cardtext.Face":              "CopiableValues -Abilities -Keywords WatchesItself -LayeredIn -LayeredReach -ActivatedIn -GrantsActivations -ReachesFromGraveyard -Controls -GrantsTriggers -Becomes",
	"model.CopiableValues":       "Characteristics Oracle -Partners -StationPTBox -MayBeCommander -MayBeginOnBattlefield Abilities AlternativeCosts -Own -Cast -OptionalCosts Enchant -AdditionalCost -AdditionalCostChoice -Escalate -isSpell",
	"model.TriggeredManaAbility": "TapsFor Adds",
	"model.ManaAbility":          "-Cost Kind Mana Damage -Amount -Terms -Condition",
	"model.ActivatedAbility":     "-Cost -CostChange SorcerySpeed Loyalty -Condition OncePerTurn Effect FromGraveyard Keyword",
	"model.Static":               "Effect Zones CharacteristicDefining -anchor",
	"model.Continuous":           "Objects Mods Rules -Replacements",
	"model.SpellAbility":         "Effect",
	"model.ParameterizedKeyword": "Keyword N Cost From Quality",
	"model.Effect":               "announcement -resolve -reflexive -once -err",
	"model.Announcement":         "Modal MoreThanOnce Modes least most",
	"model.count":                "fixed -of", // as Number: see writtenWhen
	"model.AnnouncedMode":        "Text Targets",
	"model.TargetInstance":       "AnyOf ForEachOpponent least most amount ifGiftPromised other",
	"model.TargetSpec":           "Kind Filter Zone Player",
	"model.Characteristics":      "Name ManaCost Supertypes Types Subtypes Keywords Restrictions Power Toughness Loyalty ColorIndicator",
	"model.ManaCost":             "Symbols Phyrexian Hybrid Generic X",
	"model.Chosen":               "CreatureType Color Word CardType",
	"model.OptionalPaid":         "Kicked Squad Gift GiftTo",
	"model.List[string]":         "elems",
	"objects.Object": "Object cast card -ability triggering triggeredAt warped tapped loyaltyActivatedTurn uses exertedTurn discardedTurn damage deathtouched " +
		"stayedOutOfCommandZone controlledSinceTurn enteredTurn died became turnedOver sourceTurnedOver linkedTo until phased",
	"layers.Object":            "ObjectState -Entry -IsAbility Source CeasedToExist LastKnown LastKnownController LastKnownGoaded Timestamp KeywordStamps Counters AttachedTo",
	"objects.PhasedOutStatus":  "Under InUntapStepOf Indirectly",
	"objects.Until":            "From Source Since Opponents",
	"layers.ObjectState":       "Zone Form Controller Becomes CopiedFace Chosen Facing",
	"objects.Controlled":       "id by",
	"cardtext.Parts":           "Mods Layers Reads GrantsStatics GrantsTriggers -GrantsActivations",
	"objects.CastRecord":       "From Modes Targets Division X AlternativeCost OptionalPaid Replicates Paid LifeSymbols ColorsSpent Replacements",
	"objects.abilityUses":      "turn keys",
	"objects.stackedAbility":   "id ability",
	"objects.ReplicatePayment": "Instance Times",
	"objects.SourceAbility":    "source key",
	"objects.abilityUse":       "key taker",
	"model.Target":             "Object Player",
	"replacement.Of[mtg-engine/model.ProposedZoneChange]":     "Replacement Source You From",
	"model.Replacement[mtg-engine/model.ProposedZoneChange]":  "Text Kind -Applies -Modify May This -PreventsAll",
	"model.Replacement[mtg-engine/model.ProposedCounters]":    "Text Kind -Applies -Modify May This -PreventsAll",
	"model.Replacement[mtg-engine/model.ProposedProliferate]": "Text Kind -Applies -Modify May This -PreventsAll",
	"model.Replacement[mtg-engine/model.ProposedStep]":        "Text Kind -Applies -Modify May This -PreventsAll",
	"model.Replacement[mtg-engine/model.ProposedDamage]":      "Text Kind -Applies -Modify May This -PreventsAll",
	"model.Replacement[mtg-engine/model.ProposedLifeGain]":    "Text Kind -Applies -Modify May This -PreventsAll",
	"model.Replacement[mtg-engine/model.ProposedLifeLoss]":    "Text Kind -Applies -Modify May This -PreventsAll",
	"model.Replacement[mtg-engine/model.ProposedDraw]":        "Text Kind -Applies -Modify May This -PreventsAll",
	"model.Replacement[mtg-engine/model.ProposedTokens]":      "Text Kind -Applies -Modify May This -PreventsAll",
	"replacement.InForce":    "Effect Source You From",
	"model.Triggering":       "first causes -onlyIf effect -sample",
	"layers.Characteristics": "Values MV Name Cost Supertypes Types Subtypes Keywords Restrictions -Abilities -LostAll Power Toughness Colors ColorIndicator Enchant",
	"model.ObjectFilter": "Types ExcludedTypes Supertypes ExcludedSupertypes Subtypes ExcludedSubtypes Colors ExcludedColors Keywords ExcludedKeywords Token Nontoken This Another " +
		"AttachedToSource Attacking Goaded Controller -Where",
	"combat.Combat":                      "declaring attacks removedAttacks blocks removedBlockers attackingNothing damageStep attackersDeclared assignedInFirstStep assigned history",
	"combat.removedAttack":               "Attack asItLeft",
	"combat.history":                     "declarations combatStart damaged",
	"combat.combatDamage":                "to source",
	"combat.declaration":                 "by as attacked",
	"model.Attack":                       "Attacker Defender Planeswalker -Exert",
	"model.Block":                        "Blocker Attacker",
	"monarch.Monarch":                    "player held since otherSince",
	"knowing.Knowledge":                  "revealed known tops",
	"knowing.revealedTop":                "card lapsed",
	"knowing.known":                      "card player",
	"model.ProposedDamage":               "Source To Amount Combat",
	"replacement.Before":                 "Statics Own Resolutions Battlefield Graveyards",
	"triggering.pendingTrigger":          "Triggered controller at -ability turnedOverAtCreation -usedUp -limited -doneKey",
	"triggering.Triggered":               "Source Ability ID Condition triggering",
	"triggering.delayedTriggeredAbility": "source controller ability turnedOverAtCreation -place thisTurn",
	"model.TriggeredAbility":             "text -paragraph kinds zones -triggers sample stated keyword replicate chapter onceEachTurn -err", // zones and stated as Zones: the stated ones, if there are; see writtenWhen
	"triggering.Abilities":               "pending delayed -created triggerings lookBack",
	"triggering.lookBack":                "permanents exiled",
	"triggering.permanentBefore":         "id controller -abilities",
	"continuous.Effects":                 "effects unstarted effectsMade",
	"continuous.unstarted":               "effect scope",
	"continuous.effect":                  "Effect rules replacements shield until",
	"layers.Effect":                      "ID Timestamp Source You Objects Parts",
	"continuous.duration":                "point player turn -asLongAs next",
	"model.ScopedRulesMod":               "Scope Mod",
	"model.ScopedReplacement":            "Affected Players Effect Shield",
	"replacement.Scoped":                 "Affected Players InForce",
	"casting.spellCast":                  "spell via",
	"permanents.entry":                   "as",
	"permanents.departure":               "as",
	"model.Object": "Characteristics Colors ID Kind Token Zone Owner Controller Counters Tapped Commander Warped DiscardedTurn AlternativeCost OptionalPaid ColorsSpent X Form Transformed FrontCost " +
		"AttachedTo Chosen",
	"rules.Ref":                                  "Origin Source Effect Key Index Form",
	"cardtext.AbilityKey":                        "Face Grantor Effect Part Mod",
	"rand.PCG":                                   "hi lo",
	"choices.Choice":                             "Player Object Purpose Text Cost Options Least Most MoreThanOnce Opponents LeastTotal Ordered",
	"model.Purpose":                              "Action Counter",
	"model.OptionalCost":                         "Extra AsThoughFlash Kind AnyNumber Gift",
	"choices.Option":                             "Kind Object Player Number Color Counter Form Text",
	"model.StepBegan":                            "Step Active Added",
	"model.LeftZone":                             "Object Became From To",
	"model.EnteredZone":                          "Object Was From To",
	"model.Transformed":                          "Object",
	"model.Tapped":                               "Object",
	"model.Untapped":                             "Object Step Active",
	"model.DamageDealt":                          "Source Amount To Combat",
	"model.CombatDamage":                         "DamageDealt Controller",
	"model.Recipient":                            "object player isPlayer",
	"model.BecameTarget":                         "Object Of",
	"model.SpellCast":                            "Spell",
	"model.Proliferated":                         "Player",
	"model.Connived":                             "Object",
	"model.Scried":                               "Player",
	"model.Surveilled":                           "Player",
	"model.PlayerLost":                           "Player",
	"model.AttackerDeclared":                     "Attacker Player Attacked Defending Nth",
	"model.TappedForMana":                        "Permanent Player",
	"model.CountersPut":                          "Object Putter Kind Had Has EnteredThisTurn",
	"model.CountersRemoved":                      "Object Kind Had Has",
	"model.Cycled":                               "Player Card X",
	"model.TokenCreated":                         "Player Token",
	"model.Discarded":                            "Player Object To ExiledThisWay",
	"model.Drawn":                                "Player Nth Card",
	"model.GainedLife":                           "Player Amount Nth",
	"model.LostLife":                             "Player Amount",
	"model.Sacrificed":                           "Player Object",
	"model.BlockerDeclared":                      "Blocker Attacker Attacked Defending",
	"model.BecameUnblocked":                      "Attacker Defending",
	"cardtext.CopyOf":                            "Values",
	"cardtext.Control":                           "",
	"cardtext.ControlOf":                         "Player",
	"cardtext.SetTypes":                          "Types",
	"model.TypeLine":                             "Types Subtypes",
	"cardtext.SetCreatureTypes":                  "Types Reads",
	"cardtext.AddTypes":                          "Types",
	"cardtext.NotACreature":                      "",
	"cardtext.AddSubtypes":                       "Subtypes",
	"cardtext.AddChosenType":                     "",
	"cardtext.SetColors":                         "Colors",
	"cardtext.AddColors":                         "Colors",
	"cardtext.LoseAll":                           "",
	"cardtext.AddKeywords":                       "Keywords",
	"cardtext.LoseKeywords":                      "Keywords",
	"cardtext.Grant":                             "-Def Index",
	"cardtext.ProtectionFromChosenCardType":      "-byType Index",
	"cardtext.AddEnchant":                        "Enchants",
	"cardtext.SetPT":                             "PT Reads Defining",
	"model.Value[mtg-engine/model.PT]":           "fixed -of",
	"model.Value[mtg-engine/model.List[string]]": "fixed -of",
	"model.PT":                                   "Power Toughness",
	"cardtext.ModifyPT":                          "PT Reads",
	"model.Matching":                             "Zones Filter",
	"model.CastPermission":                       "From -Spells -ManaValue Using Instead PerTurn Gains OnYourTurn Spend ExileInstead Tax AfterTurn Transformed",
	"model.AlternativeCost":                      "kind -of becomes replaces -onlyIf",
	"model.SetTypes":                             "Types",
	"model.SetCreatureTypes":                     "Types",
	"model.AddTypes":                             "Types",
	"model.NotACreature":                         "",
	"model.AddSubtypes":                          "Subtypes",
	"model.AddChosenType":                        "",
	"model.ProtectionFromChosenCardType":         "",
	"model.LoseKeywords":                         "Keywords",
	"model.GainControl":                          "",
	"model.PlayerGainsControl":                   "Player",
	"model.LoseAll":                              "",
	"model.SetColors":                            "Colors",
	"model.AddColors":                            "Colors",
	"model.AddKeywords":                          "Keywords",
	"model.AddEnchant":                           "Enchants",
	"model.SetPT":                                "PT",
	"model.ModifyPT":                             "PT",
	"model.GrantAbility":                         "-Ability",
	"model.CastProhibition":                      "-Spells -ManaValue Text",
	"model.AsThoughFlash":                        "-Spells",
	"model.AdditionalTriggerOnEntering":          "Entering",
	"model.AdditionalTriggerOnAttacking":         "",
	"model.LandPermission":                       "From -Lands",
	"model.CantBeBlocked":                        "By WhileDefendingPlayerControls",
	"model.CantAttack":                           "",
	"model.CantAttackYou":                        "OnlyPlayer",
	"model.CantAttackYouUnlessPaid":              "Mana",
	"model.AttacksIfAble":                        "",
	"model.Goaded":                               "",
	"model.AttacksPlayerIfAble":                  "Player",
	"model.CantBlock":                            "Attackers",
	"model.MinimumBlockers":                      "N",
	"model.MaximumBlockers":                      "N",
	"model.SpellCostEffect":                      "CostChange -Spells -ForEach",
	"model.CostChange":                           "Generic LeastMana",
	"model.ActivationCostEffect":                 "CostChange",
	"model.ActivationProhibition":                "-Activations LoyaltyAbilities Text",
	"model.DoesntUntap":                          "InYourUntapStep",
	"model.MayExert":                             "UnlessExerted",
	"model.Exerted":                              "Object Player",
	"model.UntapsInOtherUntapSteps":              "",
	"model.TotalCostEffect":                      "-Spells Minimum",
	"model.NoMaximumHandSize":                    "Players",
	"model.SetMaximumHandSize":                   "Players N",
	"model.ModifyMaximumHandSize":                "Players By",
	"model.CantGainLife":                         "Players",
	"model.AdditionalLandPlays":                  "Players N",
	"model.CantLoseLife":                         "Players",
	"model.MayLookAtTopCard":                     "Players",
	"model.TopCardRevealed":                      "Players",
	"model.CantLoseGame":                         "Players",
	"model.CantWinGame":                          "Players",
	"model.CantGetCounters":                      "Players Kind",
	"model.CantHaveCountersPut":                  "Kind",
	"model.PlayerKeywords":                       "Players Keywords",
	"model.PlayerProtection":                     "Players Quality",
	"model.SpendMana":                            "Players AsThough",
	"model.KeepUnspentMana":                      "Players Color",
	"model.CantBeCountered":                      "",
	"model.DamageCantBePrevented":                "",
}

// writtenWhen tells, for the fields the fingerprint writes only in some states of the struct they are of, whether it writes them in this one.
var writtenWhen = map[string]func(of reflect.Value) bool{ //nolint:gochecknoglobals // a read-only table of the test
	// a card's entry is written as its name, which tells the catalog's apart, and a token's or an emblem's as its face, which the card's code makes (111.3, 114.2)
	"objects.Card.entry": func(c reflect.Value) bool { return c.FieldByName("token").Bool() || c.FieldByName("emblem").Bool() },
	// a count is written as the number it is ([model.TargetInstance.Number]), which is its fixed one only if it has no code to work it out by
	"model.count.fixed": func(c reflect.Value) bool { return c.FieldByName("of").IsNil() },
	// [model.TriggeredAbility.Zones] is its stated zones, if there are
	"model.TriggeredAbility.zones": func(a reflect.Value) bool { return a.FieldByName("stated").Uint() == 0 },
}

// variants lists, for each interface the fingerprint writes, the types that implement it, each written as a value of its own.
var variants = map[reflect.Type][]reflect.Type{ //nolint:gochecknoglobals // a read-only table of the test
	reflect.TypeFor[model.Event](): {
		reflect.TypeFor[model.StepBegan](), reflect.TypeFor[model.LeftZone](), reflect.TypeFor[model.EnteredZone](), reflect.TypeFor[model.Transformed](), reflect.TypeFor[model.Untapped](), reflect.TypeFor[model.Tapped](),
		reflect.TypeFor[model.DamageDealt](), reflect.TypeFor[model.CombatDamage](), reflect.TypeFor[model.BecameTarget](), reflect.TypeFor[model.SpellCast](),
		reflect.TypeFor[model.Proliferated](), reflect.TypeFor[model.Connived](), reflect.TypeFor[model.Scried](), reflect.TypeFor[model.Surveilled](), reflect.TypeFor[model.PlayerLost](), reflect.TypeFor[model.AttackerDeclared](),
		reflect.TypeFor[model.TappedForMana](), reflect.TypeFor[model.CountersPut](), reflect.TypeFor[model.CountersRemoved](), reflect.TypeFor[model.Discarded](), reflect.TypeFor[model.Drawn](), reflect.TypeFor[model.GainedLife](),
		reflect.TypeFor[model.Sacrificed](), reflect.TypeFor[model.Exerted](), reflect.TypeFor[model.LostLife](), reflect.TypeFor[model.Cycled](), reflect.TypeFor[model.TokenCreated](),
		reflect.TypeFor[model.BlockerDeclared](),
		reflect.TypeFor[model.BecameUnblocked](),
	},
	reflect.TypeFor[cardtext.Mod](): {
		reflect.TypeFor[cardtext.CopyOf](), reflect.TypeFor[cardtext.Control](), reflect.TypeFor[cardtext.ControlOf](), reflect.TypeFor[cardtext.SetTypes](), reflect.TypeFor[cardtext.SetCreatureTypes](), reflect.TypeFor[cardtext.AddTypes](), reflect.TypeFor[cardtext.NotACreature](), reflect.TypeFor[cardtext.AddSubtypes](), reflect.TypeFor[cardtext.AddChosenType](), reflect.TypeFor[cardtext.LoseKeywords](),
		reflect.TypeFor[cardtext.SetColors](), reflect.TypeFor[cardtext.AddColors](), reflect.TypeFor[cardtext.LoseAll](), reflect.TypeFor[cardtext.AddKeywords](), reflect.TypeFor[cardtext.Grant](), reflect.TypeFor[cardtext.ProtectionFromChosenCardType](),
		reflect.TypeFor[cardtext.AddEnchant](), reflect.TypeFor[cardtext.SetPT](), reflect.TypeFor[cardtext.ModifyPT](),
	},
	reflect.TypeFor[model.Scope](): {reflect.TypeFor[model.TheseObjects](), reflect.TypeFor[model.Matching]()},
	// A generic type is listed once for each of its instantiations: [model.Replacement] for each type of event of [model.Proposed].
	reflect.TypeFor[model.ReplacementEffect](): {
		reflect.TypeFor[model.Replacement[model.ProposedZoneChange]](), reflect.TypeFor[model.Replacement[model.ProposedCounters]](), reflect.TypeFor[model.Replacement[model.ProposedProliferate]](), reflect.TypeFor[model.Replacement[model.ProposedStep]](),
		reflect.TypeFor[model.Replacement[model.ProposedDamage]](), reflect.TypeFor[model.Replacement[model.ProposedLifeGain]](), reflect.TypeFor[model.Replacement[model.ProposedDraw]](), reflect.TypeFor[model.Replacement[model.ProposedLifeLoss]](),
		reflect.TypeFor[model.Replacement[model.ProposedTokens]](),
	},
	reflect.TypeFor[model.Ability](): {
		reflect.TypeFor[model.ManaAbility](), reflect.TypeFor[model.TriggeredManaAbility](), reflect.TypeFor[model.ActivatedAbility](), reflect.TypeFor[model.TriggeredAbility](), reflect.TypeFor[model.Static](),
		reflect.TypeFor[model.SpellAbility](), reflect.TypeFor[model.ParameterizedKeyword](),
	},
	reflect.TypeFor[model.Mod](): {
		reflect.TypeFor[model.SetTypes](), reflect.TypeFor[model.SetCreatureTypes](), reflect.TypeFor[model.AddTypes](), reflect.TypeFor[model.NotACreature](), reflect.TypeFor[model.AddSubtypes](), reflect.TypeFor[model.AddChosenType](), reflect.TypeFor[model.ProtectionFromChosenCardType](), reflect.TypeFor[model.LoseKeywords](), reflect.TypeFor[model.GainControl](), reflect.TypeFor[model.PlayerGainsControl](),
		reflect.TypeFor[model.SetColors](), reflect.TypeFor[model.AddColors](), reflect.TypeFor[model.LoseAll](), reflect.TypeFor[model.AddKeywords](),
		reflect.TypeFor[model.AddEnchant](), reflect.TypeFor[model.SetPT](), reflect.TypeFor[model.ModifyPT](), reflect.TypeFor[model.GrantAbility](),
	},
	reflect.TypeFor[model.RulesMod](): {
		reflect.TypeFor[model.CastPermission](), reflect.TypeFor[model.CastProhibition](), reflect.TypeFor[model.AsThoughFlash](), reflect.TypeFor[model.LandPermission](), reflect.TypeFor[model.AdditionalTriggerOnEntering](), reflect.TypeFor[model.AdditionalTriggerOnAttacking](),
		reflect.TypeFor[model.CantBeBlocked](), reflect.TypeFor[model.CantBlock](), reflect.TypeFor[model.CantAttack](), reflect.TypeFor[model.CantAttackYou](), reflect.TypeFor[model.CantAttackYouUnlessPaid](), reflect.TypeFor[model.AttacksIfAble](), reflect.TypeFor[model.Goaded](), reflect.TypeFor[model.AttacksPlayerIfAble](), reflect.TypeFor[model.MinimumBlockers](), reflect.TypeFor[model.MaximumBlockers](), reflect.TypeFor[model.SpellCostEffect](), reflect.TypeFor[model.TotalCostEffect](), reflect.TypeFor[model.NoMaximumHandSize](), reflect.TypeFor[model.SetMaximumHandSize](), reflect.TypeFor[model.ModifyMaximumHandSize](), reflect.TypeFor[model.CantGainLife](), reflect.TypeFor[model.CantLoseLife](), reflect.TypeFor[model.CantLoseGame](), reflect.TypeFor[model.CantWinGame](), reflect.TypeFor[model.CantGetCounters](), reflect.TypeFor[model.CantHaveCountersPut](), reflect.TypeFor[model.PlayerKeywords](), reflect.TypeFor[model.PlayerProtection](), reflect.TypeFor[model.SpendMana](), reflect.TypeFor[model.KeepUnspentMana](), reflect.TypeFor[model.CantBeCountered](), reflect.TypeFor[model.DamageCantBePrevented](), reflect.TypeFor[model.AdditionalLandPlays](), reflect.TypeFor[model.MayLookAtTopCard](), reflect.TypeFor[model.TopCardRevealed](),
		reflect.TypeFor[model.ActivationCostEffect](), reflect.TypeFor[model.ActivationProhibition](), reflect.TypeFor[model.DoesntUntap](), reflect.TypeFor[model.UntapsInOtherUntapSteps](), reflect.TypeFor[model.MayExert](),
	},
}

// TestFingerprintKnowsEveryField checks that every field of the structs a game's fingerprint writes is written or left out on purpose,
// starting from the game and from the types of the interfaces it writes, so that a field added to the game's state is fingerprinted too (#140).
func TestFingerprintKnowsEveryField(t *testing.T) {
	t.Parallel()

	seen := map[reflect.Type]bool{}
	var walk func(reflect.Type)
	walk = func(typ reflect.Type) {
		if seen[typ] {
			return
		}
		seen[typ] = true
		switch typ.Kind() { //nolint:exhaustive // the other kinds hold no fields
		case reflect.Pointer, reflect.Slice, reflect.Array:
			walk(typ.Elem())
		case reflect.Interface:
			if _, ok := variants[typ]; !ok {
				t.Errorf("interface %s isn't in variants: write each of its types in the fingerprint, then list them", typ)
			}
		case reflect.Struct:
			listed, ok := fingerprinted[typ.String()]
			if !ok {
				t.Errorf("struct %s isn't in fingerprinted: write it in the fingerprint, then list its fields", typ)
				return
			}
			var fields []string
			for f := range typ.Fields() {
				fields = append(fields, f.Name)
			}
			marked := strings.Fields(listed)
			if got, want := strings.Join(fields, " "), strings.Join(unmarked(marked), " "); got != want {
				t.Errorf("fields of %s = %q, fingerprinted lists %q: write a field added in the fingerprint, then list it", typ, got, want)
				return
			}
			for i, f := range marked {
				switch field := typ.Field(i); {
				case strings.HasPrefix(f, "-"):
				case field.Type.Kind() == reflect.Func:
					t.Errorf("field %s of %s is code, which no fingerprint writes: list it as -%s", f, typ, f)
				default:
					walk(field.Type)
				}
			}
		}
	}
	walk(reflect.TypeFor[Game]())
	for _, types := range variants {
		for _, typ := range types {
			walk(typ)
		}
	}
}

// TestFingerprintKnowsEveryVariant checks that variants lists every type of the package that implements each interface, by the method that seals it,
// so that a type added, an event say, is written and its fields checked too (#140).
func TestFingerprintKnowsEveryVariant(t *testing.T) {
	t.Parallel()

	// of is, for a generic type that implements an interface, the method of the types it is instantiated with: [model.Replacement] is listed once for each type of event,
	// each implementing [model.Proposed]'s Affected. It replaces the exhaustiveness linter, which doesn't see a generic type's instantiations, for the fingerprint's switch over them.
	sealed := map[reflect.Type]struct{ dir, method, of string }{
		reflect.TypeFor[model.Event]():             {dir: "../model", method: "kind"},
		reflect.TypeFor[cardtext.Mod]():            {dir: "../internal/cardtext", method: "isMod"},
		reflect.TypeFor[model.Scope]():             {dir: "../model", method: "isScope"},
		reflect.TypeFor[model.RulesMod]():          {dir: "../model", method: "isRulesMod"},
		reflect.TypeFor[model.ReplacementEffect](): {dir: "../model", method: "isReplacementEffect", of: "Affected"},
		reflect.TypeFor[model.Ability]():           {dir: "../model", method: "isAbility"},
		reflect.TypeFor[model.Mod]():               {dir: "../model", method: "isMod"},
	}
	for iface, by := range sealed {
		want := mustImplementers(t, by.dir, by.method)
		if by.of != "" {
			var instances []string
			for _, generic := range want {
				for _, arg := range mustImplementers(t, by.dir, by.of) {
					instances = append(instances, generic+"[mtg-engine/model."+arg+"]")
				}
			}
			want = instances
		}
		var got []string
		for _, typ := range variants[iface] {
			got = append(got, typ.Name())
		}
		slices.Sort(got)
		if !slices.Equal(got, want) {
			t.Errorf("variants of %s = %v, want the types with method %s in %s: %v", iface, got, by.method, by.dir, want)
		}
	}
}

// mustImplementers returns, sorted, the types declared in the package in the directory that have the method, or embed a type that has it.
func mustImplementers(t *testing.T, dir, method string) []string {
	t.Helper()

	files, err := filepath.Glob(filepath.Join(dir, "*.go"))
	if err != nil {
		t.Fatalf("Glob(%s) returned unexpected error: %v", dir, err)
	}
	has := map[string]bool{}
	embeds := map[string][]string{} // the types each struct embeds
	fset := token.NewFileSet()
	for _, name := range files {
		if strings.HasSuffix(name, "_test.go") {
			continue
		}
		f, err := parser.ParseFile(fset, name, nil, parser.SkipObjectResolution)
		if err != nil {
			t.Fatalf("ParseFile(%s) returned unexpected error: %v", name, err)
		}
		for _, decl := range f.Decls {
			switch d := decl.(type) {
			case *ast.FuncDecl:
				if d.Recv != nil && d.Name.Name == method {
					has[typeName(d.Recv.List[0].Type)] = true
				}
			case *ast.GenDecl:
				for _, spec := range d.Specs {
					if ts, ok := spec.(*ast.TypeSpec); ok {
						if st, ok := ts.Type.(*ast.StructType); ok {
							for _, field := range st.Fields.List {
								if len(field.Names) == 0 {
									embeds[ts.Name.Name] = append(embeds[ts.Name.Name], typeName(field.Type))
								}
							}
						}
					}
				}
			}
		}
	}
	for grown := true; grown; {
		grown = false
		for typ, embedded := range embeds {
			if !has[typ] && slices.ContainsFunc(embedded, func(e string) bool { return has[e] }) {
				has[typ], grown = true, true
			}
		}
	}
	var names []string
	for name := range has {
		names = append(names, name)
	}
	slices.Sort(names)
	return names
}

// typeName returns the name of the type a receiver or an embedded field is of.
func typeName(e ast.Expr) string {
	switch e := e.(type) {
	case *ast.StarExpr:
		return typeName(e.X)
	case *ast.IndexExpr:
		return typeName(e.X)
	case *ast.SelectorExpr:
		return e.Sel.Name
	case *ast.Ident:
		return e.Name
	}
	return ""
}

// unmarked returns the names without the mark of those left out.
func unmarked(names []string) []string {
	out := make([]string, len(names))
	for i, n := range names {
		out[i] = strings.TrimPrefix(n, "-")
	}
	return out
}

// TestFingerprintChangesWithEveryField checks that changing any field the fingerprint is said to write, in a game, changes the fingerprint (#140):
// a field listed in fingerprinted but not written, or a type of an interface whose case is missing, is told. A part the game doesn't have, a pending trigger say,
// is given to it, as the zero value of its type with its parts in turn, and each type of an interface in turn, so that every field is changed somewhere.
func TestFingerprintChangesWithEveryField(t *testing.T) {
	t.Parallel()

	g := mustFingerprintedGame(t)
	c := changer{t: t, g: g, changed: map[string]bool{}, given: map[string]bool{}, seen: map[seenPointer]bool{}}
	c.rebase()
	c.walk(reflect.ValueOf(g).Elem(), "g")
	var missed []string
	for typ, listed := range fingerprinted {
		for f := range strings.FieldsSeq(listed) {
			if key := typ + "." + f; !strings.HasPrefix(f, "-") && !c.changed[key] {
				missed = append(missed, key)
			}
		}
	}
	slices.Sort(missed)
	if len(missed) > 0 {
		t.Errorf("fields of the game changed = all but %v, want every field written", missed)
	}
}

// TestFingerprintTellsAModificationThatReadsFromAFixedOne checks that two modifications of power and toughness that differ in reading the game are told apart, though the code is left out.
func TestFingerprintTellsAModificationThatReadsFromAFixedOne(t *testing.T) {
	t.Parallel()

	written := func(pt model.Value[model.PT]) string {
		w := writer{}
		w.modelMods([]model.Mod{model.ModifyPT{PT: pt}})
		return string(w.b)
	}
	reads := model.Dynamic(func(model.View, model.Object) model.PT { return model.PT{} })
	if fixed := written(model.Fixed(model.PT{})); written(reads) == fixed {
		t.Errorf("modification that reads the game written = %q, want it unlike the fixed one", fixed)
	}
}

// mustFingerprintedGame returns a two-player game of its own catalog, which the test may change, in which player 0 controls a Grizzly Bears and a Hill Giant token
// that got +1/+1 until end of turn, and player 1's Grizzly Bears died. Its caches and fast paths are checked at each read, and what the checks tell fails the test.
func mustFingerprintedGame(t *testing.T) *Game {
	t.Helper()

	return mustFingerprintedGameChecked(t, Checks{RecomputeEvery: 1, Report: func(err error) { t.Errorf("a check of the game: %v", err) }})
}

// mustFingerprintedGameChecked is [mustFingerprintedGame]'s game, checked as given.
func mustFingerprintedGameChecked(t *testing.T, checks Checks) *Game {
	t.Helper()

	catalog, err := NewCatalog(cards.All()...)
	if err != nil {
		t.Fatalf("NewCatalog() returned unexpected error: %v", err)
	}
	cfg := Config{Format: model.FormatNoCommander, Catalog: catalog, Checks: checks}
	g, err := NewGameWithoutOpeningHands(cfg, []Deck{{Library: []string{"Forest", "Island"}}, {Library: []string{"Swamp", "Grizzly Bears"}}})
	if err != nil {
		t.Fatalf("NewGameWithoutOpeningHands() returned unexpected error: %v", err)
	}
	bears := PutOntoBattlefield(g, 0, "Grizzly Bears")
	PutTokenOntoBattlefield(g, 0, "Hill Giant")
	Create(g, bears, 0, model.UntilEndOfTurn, model.Continuous{Objects: model.TheseObjects{bears}, Mods: []model.Mod{model.ModifyPT{PT: model.Fixed(model.PT{Power: 1, Toughness: 1})}}})
	PutIntoGraveyard(g, PutOntoBattlefield(g, 1, "Grizzly Bears"))
	return g
}

// changer changes each field of the game the fingerprint is said to write, one at a time and back, and tells when the fingerprint doesn't change with it.
type changer struct {
	t    *testing.T
	g    *Game
	base []byte // the fingerprint of the game as it is
	// fields are the fields, as "type.field", the value being changed is in, the innermost last; changed those a change was told by the fingerprint in.
	fields  []string
	changed map[string]bool
	// given are the routes a value was given at, so that it is given once at each.
	given map[string]bool
	// commits put the values taken out of interfaces, which are copies, back, the innermost last.
	commits []func()
	seen    map[seenPointer]bool
}

// seenPointer is a value walked through a pointer, which is walked once: the pointer keeps it, so that no value given later is at the same address.
type seenPointer struct {
	at  unsafe.Pointer
	typ reflect.Type
}

// fingerprint returns the fingerprint of the game with the values changed in it.
func (c *changer) fingerprint() []byte {
	for _, commit := range slices.Backward(c.commits) {
		commit()
	}
	return appendFingerprint(nil, c.g)
}

func (c *changer) rebase() { c.base = c.fingerprint() }

// walk changes each value the fingerprint writes in v, whose path in the game is path.
func (c *changer) walk(v reflect.Value, path string) {
	switch v.Kind() { //nolint:exhaustive // a fingerprinted field is none of the others, as TestFingerprintKnowsEveryField checks
	case reflect.Bool:
		c.change(v, path, reflect.ValueOf(!v.Bool()).Convert(v.Type()))
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		c.change(v, path, reflect.ValueOf(v.Int()+1).Convert(v.Type()))
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		c.change(v, path, reflect.ValueOf(v.Uint()+1).Convert(v.Type()))
	case reflect.String:
		c.change(v, path, reflect.ValueOf(v.String()+"x").Convert(v.Type()))
	case reflect.Pointer:
		if v.IsNil() {
			n := reflect.New(v.Type().Elem())
			fill(n.Elem(), 0)
			c.give(v, n, func() { c.walk(n.Elem(), path) })
			return
		}
		if at := (seenPointer{v.UnsafePointer(), v.Type()}); !c.seen[at] {
			c.seen[at] = true
			c.walk(v.Elem(), path)
		}
	case reflect.Slice:
		if v.Len() == 0 {
			n := reflect.MakeSlice(v.Type(), 1, 1)
			fill(n.Index(0), 0)
			c.give(v, n, func() { c.walk(n.Index(0), path+"[0]") })
			return
		}
		for i := range v.Len() {
			c.walk(settable(v.Index(i)), path+"["+strconv.Itoa(i)+"]")
		}
	case reflect.Array:
		for i := range v.Len() {
			c.walk(settable(v.Index(i)), path+"["+strconv.Itoa(i)+"]")
		}
	case reflect.Struct:
		if v.Type() == reflect.TypeFor[model.OptionalPaid]() && v.IsZero() { // written only when something was paid: each count is changed from a paid one
			paid := reflect.New(v.Type()).Elem()
			for _, count := range paid.Fields() {
				count.SetInt(1)
			}
			c.give(v, paid, func() { c.walk(v, path) })
			return
		}
		marked := strings.Fields(fingerprinted[v.Type().String()])
		for i, f := range marked {
			key := v.Type().String() + "." + f
			if strings.HasPrefix(f, "-") || writtenWhen[key] != nil && !writtenWhen[key](v) {
				continue
			}
			c.fields = append(c.fields, key)
			c.walk(settable(v.Field(i)), path+"."+f)
			c.fields = c.fields[:len(c.fields)-1]
		}
	case reflect.Interface:
		c.walkInterface(v, path)
	default:
		c.t.Errorf("%s is a %s, which the fingerprint doesn't write", path, v.Kind())
	}
}

// walkInterface walks the value in the interface, then, once for the field it is of, the zero value of each of its types.
func (c *changer) walkInterface(v reflect.Value, path string) {
	was := reflect.New(v.Type()).Elem()
	was.Set(v)
	defer func() { v.Set(was); c.rebase() }()
	in := func(n reflect.Value, walk func()) {
		c.commits = append(c.commits, func() { v.Set(n) })
		c.rebase()
		walk()
		c.commits = c.commits[:len(c.commits)-1]
	}
	if !v.IsNil() {
		n := reflect.New(v.Elem().Type()).Elem()
		n.Set(v.Elem())
		in(n, func() { c.walk(n, path) })
	}
	key := c.route() + " types"
	if c.given[key] {
		return
	}
	c.given[key] = true
	types, ok := variants[v.Type()]
	if !ok {
		c.t.Errorf("%s is a %s, which isn't in variants", path, v.Type())
		return
	}
	var fingerprints [][]byte
	for _, typ := range types {
		n := reflect.New(typ).Elem()
		fill(n, 0)
		in(n, func() {
			if i := slices.IndexFunc(fingerprints, func(f []byte) bool { return bytes.Equal(f, c.base) }); i >= 0 {
				c.t.Errorf("Fingerprint() with a %s at %s = that with a %s, want another", typ, path, types[i])
			} else {
				c.told()
			}
			fingerprints = append(fingerprints, c.base)
			c.walk(n, path+".("+typ.String()+")")
		})
	}
}

// give gives the value to v, which hasn't one, for as long as walk walks it, once for the field v is: the fingerprint then changes with what v holds, as a part of the game would.
func (c *changer) give(v, value reflect.Value, walk func()) {
	if c.given[c.route()] {
		return
	}
	c.given[c.route()] = true
	was := reflect.New(v.Type()).Elem()
	was.Set(v)
	v.Set(value)
	c.rebase()
	walk()
	v.Set(was)
	c.rebase()
}

// route returns the fields the value being changed is in, which tell where it is but for the indexes.
func (c *changer) route() string { return strings.Join(c.fields, "/") }

// change changes v to the value and back, and tells if the fingerprint didn't change.
func (c *changer) change(v reflect.Value, path string, value reflect.Value) {
	was := reflect.New(v.Type()).Elem()
	was.Set(v)
	v.Set(value)
	if bytes.Equal(c.fingerprint(), c.base) {
		c.t.Errorf("Fingerprint() with %s changed = the same, want another", path)
	} else {
		c.told()
	}
	v.Set(was)
}

// told notes that the fields the value changed is in changed the fingerprint.
func (c *changer) told() {
	for _, f := range c.fields {
		c.changed[f] = true
	}
}

// fill gives the fields of v the fingerprint writes that hold nothing a value, recursively: a pointer the zero value it points to, a slice one element;
// an interface stays nil, as walkInterface gives it each of its types.
func fill(v reflect.Value, depth int) {
	if depth > 16 {
		return
	}
	switch v.Kind() { //nolint:exhaustive // the other kinds hold nothing to give a value to
	case reflect.Pointer:
		if v.IsNil() {
			v.Set(reflect.New(v.Type().Elem()))
		}
		fill(v.Elem(), depth+1)
	case reflect.Slice:
		if v.Len() == 0 {
			v.Set(reflect.MakeSlice(v.Type(), 1, 1))
		}
		fill(settable(v.Index(0)), depth+1)
	case reflect.Array:
		for i := range v.Len() {
			fill(settable(v.Index(i)), depth+1)
		}
	case reflect.Struct:
		for i, f := range strings.Fields(fingerprinted[v.Type().String()]) {
			if !strings.HasPrefix(f, "-") {
				fill(settable(v.Field(i)), depth+1)
			}
		}
	}
}

// settable returns v, which is addressable, as a value that can be set, an unexported field's too.
func settable(v reflect.Value) reflect.Value {
	return reflect.NewAt(v.Type(), unsafe.Pointer(v.UnsafeAddr())).Elem()
}

// TestRule303_4g_AnAuraThatStaysKeepsNoLastKnownController checks 303.4g: Control Magic, player 1's, which Open the Vaults would return with nothing to enchant,
// stays in their graveyard as the object it was, with nothing left of what was kept of it as it might have left, which the fingerprint writes.
func TestRule303_4g_AnAuraThatStaysKeepsNoLastKnownController(t *testing.T) {
	t.Parallel()

	var told reports
	g := mustFingerprintedGameChecked(t, Checks{RecomputeEvery: 1, Report: told.add})
	PutInGraveyard(g, 1, "Control Magic")
	aura := g.Graveyard(1)[len(g.Graveyard(1))-1] // the one just put there, on top
	for _, id := range g.Permanents(0) {
		ExilePermanent(g, id)
	}
	vaults := PutInHand(g, 0, "Open the Vaults")[0]
	for g.world.Turn.Step() != model.StepPrecombatMain {
		g.PassPriority()
	}
	for range 6 {
		AddMana(g, 0, model.ColorWhite)
	}
	if err := g.CastSpell(0, vaults, CastChoices{}); err != nil {
		t.Fatalf("CastSpell(Open the Vaults) returned unexpected error: %v", err)
	}
	for range g.PlayerCount() {
		g.PassPriority()
	}

	if in := g.Graveyard(1); !slices.Contains(in, aura) {
		t.Fatalf("Graveyard(1) = %v, want Control Magic (%d) still there", in, aura)
	}
	if got := g.world.Objects.Object(aura).LastKnownController; got != 0 {
		t.Errorf("LastKnownController of Control Magic = %d, want 0", got)
	}
}
