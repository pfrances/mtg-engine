package engine_test

import (
	"reflect"
	"strings"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestFingerprintTellsGamesApart checks that two games that differ in one part of what they have come to have different fingerprints,
// and that a game made the same way again has the same one: the fingerprint is what verifying a game compares (#140).
func TestFingerprintTellsGamesApart(t *testing.T) {
	t.Parallel()

	// board is a four-player game in player 0's first precombat main phase, in which player 0 and player 1 each control a Grizzly Bears and a Hill Giant.
	type board struct {
		g                                *engine.Game
		bears, giant, theirs, theirGiant engine.ObjectID
		copied                           engine.ObjectID // what Chameleon copies as it enters
	}
	creature := func(id engine.ObjectID) model.TheseObjects { return model.TheseObjects{id} }
	tests := []struct {
		name string
		a, b func(t *testing.T, b *board)
	}{
		{
			name: "life",
			a:    func(_ *testing.T, b *board) { engine.SetLife(b.g, 1, 30) },
			b:    func(_ *testing.T, b *board) { engine.SetLife(b.g, 1, 31) },
		},
		{
			name: "poison_counters",
			a:    func(_ *testing.T, b *board) { engine.GivePoisonCounters(b.g, 1, 1) },
			b:    func(_ *testing.T, b *board) { engine.GivePoisonCounters(b.g, 1, 2) },
		},
		{
			name: "mana_pool",
			a:    func(_ *testing.T, b *board) { engine.AddMana(b.g, 0, engine.ColorGreen) },
			b:    func(_ *testing.T, b *board) { engine.AddMana(b.g, 0, engine.ColorBlue) },
		},
		{
			name: "tapped",
			a:    func(_ *testing.T, b *board) { engine.Tap(b.g, b.bears) },
			b:    func(*testing.T, *board) {},
		},
		{
			name: "counters",
			a:    func(_ *testing.T, b *board) { engine.PutCounters(b.g, b.bears, engine.CounterKindPlusOnePlusOne, 1) },
			b:    func(_ *testing.T, b *board) { engine.PutCounters(b.g, b.bears, engine.CounterKindPlusOnePlusOne, 2) },
		},
		{
			name: "zone",
			a:    func(_ *testing.T, b *board) { engine.PutIntoGraveyard(b.g, b.bears) },
			b:    func(_ *testing.T, b *board) { engine.ExilePermanent(b.g, b.bears) },
		},
		{
			name: "order_in_hand",
			a:    func(_ *testing.T, b *board) { engine.PutInHand(b.g, 0, "Forest", "Swamp") },
			b:    func(_ *testing.T, b *board) { engine.PutInHand(b.g, 0, "Swamp", "Forest") },
		},
		{
			name: "modification_of_an_effect",
			a: func(_ *testing.T, b *board) {
				engine.Create(b.g, b.bears, 0, model.UntilEndOfTurn, model.Continuous{Objects: creature(b.bears), Mods: []model.Mod{model.ModifyPT{PT: model.PT{Power: 1, Toughness: 1}}}})
			},
			b: func(_ *testing.T, b *board) {
				engine.Create(b.g, b.bears, 0, model.UntilEndOfTurn, model.Continuous{Objects: creature(b.bears), Mods: []model.Mod{model.ModifyPT{PT: model.PT{Power: 2, Toughness: 2}}}})
			},
		},
		{
			name: "duration_of_an_effect",
			a: func(_ *testing.T, b *board) {
				engine.Create(b.g, b.bears, 0, model.UntilEndOfTurn, model.Continuous{Objects: creature(b.bears), Mods: []model.Mod{model.LoseAll{}}})
			},
			b: func(_ *testing.T, b *board) {
				engine.Create(b.g, b.bears, 0, model.UntilEndOfYourNextTurn, model.Continuous{Objects: creature(b.bears), Mods: []model.Mod{model.LoseAll{}}})
			},
		},
		{
			name: "rule_of_an_effect",
			a: func(_ *testing.T, b *board) {
				engine.Create(b.g, b.bears, 0, model.UntilEndOfTurn, model.Continuous{Rules: []model.ScopedRulesMod{{Scope: creature(b.bears), Mod: model.CantBeBlockedBy{Colors: model.NewColors(model.ColorWhite)}}}})
			},
			b: func(_ *testing.T, b *board) {
				engine.Create(b.g, b.bears, 0, model.UntilEndOfTurn, model.Continuous{Rules: []model.ScopedRulesMod{{Scope: creature(b.bears), Mod: model.CantBeBlockedBy{Colors: model.NewColors(model.ColorBlue)}}}})
			},
		},
		{
			name: "target_of_a_spell",
			a: func(t *testing.T, b *board) {
				t.Helper()
				mustCastActOfTreason(t, b.g, b.theirs)
			},
			b: func(t *testing.T, b *board) {
				t.Helper()
				mustCastActOfTreason(t, b.g, b.theirGiant)
			},
		},
		{
			name: "control",
			a: func(t *testing.T, b *board) {
				t.Helper()
				mustCastActOfTreason(t, b.g, b.theirs)
				mustResolveStack(t, b.g)
			},
			b: func(t *testing.T, b *board) {
				t.Helper()
				mustCastActOfTreason(t, b.g, b.theirGiant)
				mustResolveStack(t, b.g)
			},
		},
		{
			name: "copied_face",
			a: func(t *testing.T, b *board) {
				t.Helper()
				b.copied = b.bears
				mustEnterChameleon(t, b.g)
			},
			b: func(t *testing.T, b *board) {
				t.Helper()
				b.copied = b.giant
				mustEnterChameleon(t, b.g)
			},
		},
		{
			name: "attack",
			a: func(t *testing.T, b *board) {
				t.Helper()
				mustReachDeclareAttackers(t, b.g)
				mustDeclareAttackers(t, b.g, engine.Attack{Attacker: b.bears, Defender: 1})
			},
			b: func(t *testing.T, b *board) {
				t.Helper()
				mustReachDeclareAttackers(t, b.g)
				mustDeclareAttackers(t, b.g, engine.Attack{Attacker: b.bears, Defender: 2})
			},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			fingerprint := func(do func(*testing.T, *board)) string {
				b := &board{}
				b.g = mustNewGameInMainPhaseWith(t, copyChooser(&b.copied))
				b.bears = engine.PutOntoBattlefield(b.g, 0, "Grizzly Bears")
				b.theirs = engine.PutOntoBattlefield(b.g, 1, "Grizzly Bears")
				b.giant = engine.PutOntoBattlefield(b.g, 0, "Hill Giant")
				b.theirGiant = engine.PutOntoBattlefield(b.g, 1, "Hill Giant")
				do(t, b)
				return engine.Fingerprint(b.g)
			}
			a, again, b := fingerprint(tc.a), fingerprint(tc.a), fingerprint(tc.b)

			if a != again {
				t.Errorf("Fingerprint() of a game made the same way again =\n%s\nwant\n%s", again, a)
			}
			if a == b {
				t.Errorf("Fingerprint() of both games =\n%s\nwant them different", a)
			}
		})
	}
}

// mustCastActOfTreason has player 0 cast Act of Treason on the creature, with floating mana.
func mustCastActOfTreason(t *testing.T, g *engine.Game, creature engine.ObjectID) {
	t.Helper()

	mustCastWith(t, g, 0, "Act of Treason", engine.CastChoices{Targets: [][]engine.Target{{{Object: creature}}}}, engine.ColorRed, engine.ColorRed, engine.ColorRed)
}

// fingerprinted names, for each struct type the fingerprint of a game writes, all its fields, in order: a field it leaves out is marked "-",
// with the reason in the fingerprint's code. Funcs are code, which it never writes.
var fingerprinted = map[string]string{ //nolint:gochecknoglobals // a read-only table of the test
	"engine.Game": "format players active priority passes step turn over winner cards objects battlefield stack exile combat events simultaneousDepth before leftHosts " +
		"pending delayed triggerKinds triggerings -catalog effects effectsMade clock -layerSourcesAt -hasLayerSources -conditionalAt -hasConditional -generation -layerCache " +
		"castThisTurn -chooser pcg -rng -unreplayable -actsKept -journal -check waiting -acting -stopping -diverged resolving",
	"engine.player":          "library hand graveyard commandZone landsPlayed pool life counters commanderDamage turnBegan drewFromEmpty left",
	"engine.commanderDamage": "commander amount",
	"engine.card":            "entry owner commander token copy triggerZones triggerKinds commandZoneCasts",
	"engine.entry":           "-face -forms -castAsItself", // as the card's name, which tells the catalog's entries apart
	"engine.face":            "CopiableValues -abilities -additional -layeredIn -becomes",
	"model.CopiableValues": "Characteristics Oracle -Partners -Abilities -AlternativeCosts -Own -Cast -OptionalCosts -Enchant -AdditionalCost " +
		"-Replacements -isSpell",
	"model.Characteristics": "Name ManaCost Supertypes Types Subtypes Keywords Toxic Restrictions Power Toughness Loyalty ColorIndicator",
	"model.ManaCost":        "Symbols Phyrexian Generic X",
	"model.List[string]":    "elems",
	"engine.object": "objectState castRecord card source -ability triggering warped gone tapped loyaltyActivatedTurn damage deathtouched counters counterStamps " +
		"goadedBy stayedOutOfCommandZone enteredTurn timestamp lastKnown attachedTo turnedOver sourceTurnedOver",
	"engine.objectState":     "zone form controller becomes copiedFace",
	"engine.parts":           "mods layers reads loses grants grantsStatics",
	"engine.castRecord":      "modes targets x altCost paid lifeSymbols replacements",
	"model.Target":           "Object Player",
	"engine.replacementOf":   "r source you",
	"model.Replacement":      "Text Kind -Applies -Modify May",
	"model.Triggering":       "first causes -onlyIf -effect -sample",
	"engine.characteristics": "values mv name cost supertypes types subtypes keywords toxic hexproofFrom restrictions -abilities power toughness colorIndicator enchant",
	"model.ObjectFilter": "Types ExcludedTypes Supertypes ExcludedSupertypes Subtypes ExcludedSubtypes Keywords ExcludedKeywords Token Nontoken This Another " +
		"AttachedToSource Controller -Where",
	"engine.combat":                  "declaring attacks blocks removed damageStep struckFirst",
	"engine.Attack":                  "Attacker Defender Planeswalker",
	"engine.Block":                   "Blocker Attacker",
	"engine.beforeEvent":             "statics own battlefield",
	"engine.pendingTrigger":          "TriggeredAbility controller -ability",
	"engine.TriggeredAbility":        "Source Ability ID Condition triggering",
	"engine.delayedTriggeredAbility": "source controller ability",
	"model.TriggeredAbility":         "text -paragraph kinds zones -triggers -sample stated -err", // zones and stated as Zones: the stated ones, if there are
	"engine.effect":                  "id timestamp source you turn objects parts rules until",
	"engine.duration":                "point player -asLongAs",
	"model.ScopedRulesMod":           "Scope Mod",
	"engine.spellCast":               "player spell via",
	"model.Object": "Characteristics ID Kind Token Zone Owner Controller Counters Tapped Commander Warped AlternativeCost X Form Transformed FrontCost " +
		"AttachedTo",
	"engine.ruleRef":          "origin source effect key index form",
	"engine.abilityKey":       "face grantor effect part mod",
	"rand.PCG":                "hi lo",
	"engine.Choice":           "Player Object Purpose Text Options Least Most MoreThanOnce Ordered",
	"model.Purpose":           "Action Counter",
	"engine.Option":           "Kind Object Player Number Color Counter Text",
	"model.StepBegan":         "Step Active",
	"model.LeftZone":          "Object Became From To",
	"model.EnteredZone":       "Object Was From To",
	"model.Transformed":       "Object",
	"model.DamageDealt":       "Source Amount To Combat",
	"model.CombatDamage":      "DamageDealt Controller",
	"model.Recipient":         "object player isPlayer",
	"model.BecameTarget":      "Object Of",
	"model.SpellCast":         "Spell",
	"model.Proliferated":      "Player",
	"model.Scried":            "Player",
	"model.Surveilled":        "Player",
	"model.AttackerDeclared":  "Attacker Player Attacked Defending",
	"model.TappedForMana":     "Permanent Player",
	"model.Matching":          "Zones Filter",
	"model.CastPermission":    "From -Spells -ManaValue Using Instead PerTurn OnYourTurn AnyMana ExileInstead Tax AfterTurn Transformed",
	"model.AlternativeCost":   "Name -Of -Becomes",
	"model.CastProhibition":   "-Spells -ManaValue Text",
	"model.AsThoughFlash":     "-Spells",
	"model.LandPermission":    "From -Lands",
	"model.CantBeBlockedBy":   "Colors",
	"model.SpellCostEffect":   "-Spells Generic",
	"model.TotalCostEffect":   "-Spells Minimum",
	"model.NoMaximumHandSize": "",
}

// TestFingerprintKnowsEveryField checks that every field of the structs a game's fingerprint writes is written or left out on purpose,
// starting from the game and from the concrete types of the interfaces it writes, so that a field added to the game's state is fingerprinted too (#140).
func TestFingerprintKnowsEveryField(t *testing.T) {
	t.Parallel()

	roots := []reflect.Type{
		reflect.TypeFor[engine.Game](),
		// the events (model.Event)
		reflect.TypeFor[model.StepBegan](), reflect.TypeFor[model.LeftZone](), reflect.TypeFor[model.EnteredZone](), reflect.TypeFor[model.Transformed](),
		reflect.TypeFor[model.DamageDealt](), reflect.TypeFor[model.CombatDamage](), reflect.TypeFor[model.BecameTarget](), reflect.TypeFor[model.SpellCast](), reflect.TypeFor[model.Proliferated](),
		reflect.TypeFor[model.Scried](), reflect.TypeFor[model.Surveilled](), reflect.TypeFor[model.AttackerDeclared](), reflect.TypeFor[model.TappedForMana](),
		// the scopes (model.Scope) and the modifications of the rules (model.RulesMod)
		reflect.TypeFor[model.TheseObjects](), reflect.TypeFor[model.Matching](),
		reflect.TypeFor[model.CastPermission](), reflect.TypeFor[model.CastProhibition](), reflect.TypeFor[model.AsThoughFlash](), reflect.TypeFor[model.LandPermission](),
		reflect.TypeFor[model.CantBeBlockedBy](), reflect.TypeFor[model.SpellCostEffect](), reflect.TypeFor[model.TotalCostEffect](), reflect.TypeFor[model.NoMaximumHandSize](),
	}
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
	for _, root := range roots {
		walk(root)
	}
}

// unmarked returns the names without the mark of those left out.
func unmarked(names []string) []string {
	out := make([]string, len(names))
	for i, n := range names {
		out[i] = strings.TrimPrefix(n, "-")
	}
	return out
}
