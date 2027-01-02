package engine

import (
	"bytes"
	"errors"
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
	"mtg-engine/engine/internal/objects"
	"mtg-engine/internal/cardtext"
	"mtg-engine/model"
)

// The fingerprint is written by hand, field by field ([writer.game]): these tests keep it in step with the game's state. They are white-box (package engine),
// as the claim is about the game's own structs, the unexported ones included: that every field of them changes it, but those listed in leftOut.

// leftOut lists the fields of the game the fingerprint doesn't write, as "type.field", under why it leaves them out (see [writer.game]); every other field of the structs it writes,
// it writes. A generic type is named without its type arguments, so that a field is listed once for all its instantiations.
var leftOut = map[string][]string{ //nolint:gochecknoglobals // a read-only table of the test
	"what the game is made of, not what it has come to: its catalog, and a card's definition of it": {
		"engine.Game.catalog", "cardtext.Entry.Forms", "cardtext.Entry.Layout", "cardtext.Entry.ColorIdentity", "layers.Object.Entry",
	},
	"how the game is being played":         {"engine.Game.driver", "engine.Game.checks", "engine.Game.tellingGoaded", "world.State.Checks", "world.State.viewer"},
	"room kept for last known information": {"objects.Table.lastKnownFree"},
	"computed again from the rest, but for what writtenInPart says": {
		"layers.Layers.changes", "layers.Layers.read", "layers.Layers.derived", "layers.Layers.underWay",
	},
	"follows from the rest": {
		"engine.Game.rng", // over pcg
		"cardtext.Face.Abilities", "cardtext.Face.Keywords", "cardtext.Face.LayeredIn", "cardtext.Face.LayeredReach", "cardtext.Face.ActivatedIn", "cardtext.Face.GrantsActivations",
		"cardtext.Face.ReachesFromGraveyard", "cardtext.Face.Controls", "cardtext.Face.GrantsTriggers", "cardtext.Face.Becomes", "cardtext.Parts.GrantsActivations",
		"model.CopiableValues.isSpell", "layers.Object.IsAbility", "objects.Object.ability", "layers.Characteristics.Abilities", "layers.Characteristics.LostAll",
		"triggering.pendingTrigger.ability", "triggering.permanentBefore.abilities", "model.Triggering.sample", "model.TriggeredAbility.paragraph", "model.Static.anchor",
	},
	"code, or what it works out, but for whether there is any where writtenInPart says so": {
		"model.ManaTerms.Only", "model.ManaTerms.Spent", "model.ManaTerms.Grant", "model.ManaAbility.Terms", "model.ManaAbility.Amount", "model.ManaAbility.Condition",
		"model.ActivatedAbility.CostChange", "model.ActivatedAbility.Condition", "model.Effect.resolve", "model.Effect.once", "model.Effect.counting", "model.count.of", "model.Value.of",
		"model.Announcement.randomUnless", "model.Replacement.Applies", "model.Replacement.Modify", "model.Replacement.PreventsAll", "model.Replacement.additional", "model.Triggering.onlyIf", "model.TriggeredAbility.triggers",
		"model.ObjectFilter.Where", "model.Static.Condition", "continuous.duration.asLongAs",
		"model.CastPermission.Spells", "model.CastPermission.ManaValue", "model.CastProhibition.Spells", "model.CastProhibition.ManaValue", "model.AsThoughFlash.Spells",
		"model.LandPermission.Lands", "model.SpellCostEffect.Spells", "model.SpellCostEffect.ForEach", "model.TotalCostEffect.Spells", "model.ActivationProhibition.Activations",
	},
	"nil in every state an object is in: only that of a permanent that would enter, which is no part of the game, has it": {"layers.ObjectState.Entering"},
	"why a definition isn't one": {"model.Effect.err", "model.TriggeredAbility.err"},
	"costs and rules of casting": {
		"model.ManaAbility.Cost", "model.ActivatedAbility.Cost", "model.AlternativeCost.of", "model.AlternativeCost.onlyIf",
		"model.CopiableValues.Partners", "model.CopiableValues.StationPTBox", "model.CopiableValues.MayBeCommander", "model.CopiableValues.MayBeginOnBattlefield",
		"model.CopiableValues.Own", "model.CopiableValues.Cast", "model.CopiableValues.OptionalCosts", "model.CopiableValues.AdditionalCost",
		"model.CopiableValues.AdditionalCostChoice", "model.CopiableValues.Escalate", "model.CastPermission.Additional",
	},
	"reflexive abilities, a static ability's replacement effects, and a granted ability, written as what grants it": {
		"model.Effect.reflexive", "model.Continuous.Replacements", "model.GrantAbility.Ability", "cardtext.Grant.Def", "cardtext.SpellText.Def", "cardtext.ProtectionFromChosenCardType.byType",
	},
	"a choice of the declaration of attackers, which nothing reads once the creature attacks": {"model.Attack.Exert"},
	"what reversing an illegal action takes back, and which ability a waiting one is: they follow from the acts, and show in what is written once used": {
		"triggering.pendingTrigger.usedUp", "triggering.pendingTrigger.limited", "triggering.pendingTrigger.remembered",
		"triggering.delayedTriggeredAbility.place", "triggering.Abilities.created",
	},
}

// writtenInPart are the fields of leftOut of which the fingerprint still writes a part: each entry sets v to another value the fingerprint writes the same, so that two in a row
// are told apart only if more than that part is written.
var writtenInPart = map[string]func(c *changer, v reflect.Value){ //nolint:gochecknoglobals // a read-only table of the test
	// whether there is one: a value or a count that reads the game, what spending the mana triggers or grants, an effect done only once each turn or that counts its resolutions
	"model.count.of":        another,
	"model.Value.of":        another,
	"model.ManaTerms.Spent": another,
	"model.ManaTerms.Grant": another,
	"model.Effect.once":     another,
	"model.Effect.counting": another,
	// whether the mode is chosen at random as the game is
	"model.Announcement.randomUnless": another,
	// whether the layers were told of changes since the batch settled
	"layers.Layers.changes": func(c *changer, v reflect.Value) {
		settled := reflect.ValueOf(c.g).Elem().FieldByName("world").FieldByName("Batch").FieldByName("settledAt").Int()
		v.SetInt(max(v.Int(), settled) + 1)
	},
}

// another sets v, a pointer or a func, to another one that isn't nil.
func another(_ *changer, v reflect.Value) {
	if !v.IsNil() {
		perturb(v) // to none
	}
	perturb(v)
}

// standIns are the values [perturb] gives a nil interface of a field left out, by the interface.
var standIns = map[reflect.Type]any{ //nolint:gochecknoglobals // a read-only table of the test
	reflect.TypeFor[error]():               errors.New("a stand-in"),
	reflect.TypeFor[model.Ability]():       model.ManaAbility{},
	reflect.TypeFor[cardtext.AbilityDef](): &cardtext.ManaDef{},
	reflect.TypeFor[objects.OnStack]():     cardtext.NoAbility{},
}

// fieldName returns the name of the struct type's field as leftOut and writtenWhen have it.
func fieldName(typ reflect.Type, field string) string {
	name, _, _ := strings.Cut(typ.String(), "[")
	return name + "." + field
}

// isLeftOut reports whether leftOut lists the field.
func isLeftOut(field string) bool {
	for _, fields := range leftOut {
		if slices.Contains(fields, field) {
			return true
		}
	}
	return false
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
		reflect.TypeFor[model.CardPlayed](), reflect.TypeFor[model.Proliferated](), reflect.TypeFor[model.Connived](), reflect.TypeFor[model.Scried](), reflect.TypeFor[model.Surveilled](), reflect.TypeFor[model.PlayerLost](), reflect.TypeFor[model.AttackerDeclared](),
		reflect.TypeFor[model.TappedForMana](), reflect.TypeFor[model.CountersPut](), reflect.TypeFor[model.CountersRemoved](), reflect.TypeFor[model.Discarded](), reflect.TypeFor[model.Drawn](), reflect.TypeFor[model.GainedLife](),
		reflect.TypeFor[model.Sacrificed](), reflect.TypeFor[model.Exerted](), reflect.TypeFor[model.LostLife](), reflect.TypeFor[model.Cycled](), reflect.TypeFor[model.TokenCreated](),
		reflect.TypeFor[model.BlockerDeclared](),
		reflect.TypeFor[model.BecameUnblocked](), reflect.TypeFor[model.Resolved](), reflect.TypeFor[model.Countered](), reflect.TypeFor[model.ManaSpent](),
	},
	reflect.TypeFor[cardtext.Mod](): {
		reflect.TypeFor[cardtext.CopyOf](), reflect.TypeFor[cardtext.Control](), reflect.TypeFor[cardtext.ControlOf](), reflect.TypeFor[cardtext.SetTypes](), reflect.TypeFor[cardtext.SetCreatureTypes](), reflect.TypeFor[cardtext.AddTypes](), reflect.TypeFor[cardtext.NotACreature](), reflect.TypeFor[cardtext.AddSubtypes](), reflect.TypeFor[cardtext.AddChosenType](), reflect.TypeFor[cardtext.LoseKeywords](),
		reflect.TypeFor[cardtext.SetColors](), reflect.TypeFor[cardtext.AddColors](), reflect.TypeFor[cardtext.LoseAll](), reflect.TypeFor[cardtext.AddKeywords](), reflect.TypeFor[cardtext.Grant](), reflect.TypeFor[cardtext.ProtectionFromChosenCardType](),
		reflect.TypeFor[cardtext.AddEnchant](), reflect.TypeFor[cardtext.SpellText](), reflect.TypeFor[cardtext.SetPT](), reflect.TypeFor[cardtext.ModifyPT](),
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
		reflect.TypeFor[model.AddEnchant](), reflect.TypeFor[model.OverloadedText](), reflect.TypeFor[model.SetPT](), reflect.TypeFor[model.ModifyPT](), reflect.TypeFor[model.GrantAbility](),
	},
	reflect.TypeFor[model.RulesMod](): {
		reflect.TypeFor[model.CastPermission](), reflect.TypeFor[model.CastProhibition](), reflect.TypeFor[model.AsThoughFlash](), reflect.TypeFor[model.LandPermission](), reflect.TypeFor[model.AdditionalTriggerOnEntering](), reflect.TypeFor[model.AdditionalTriggerOnAttacking](), reflect.TypeFor[model.AdditionalTriggerOfAny](),
		reflect.TypeFor[model.CantBeBlocked](), reflect.TypeFor[model.CantBlock](), reflect.TypeFor[model.CantAttack](), reflect.TypeFor[model.CantAttackYou](), reflect.TypeFor[model.CantAttackYouUnlessPaid](), reflect.TypeFor[model.AttacksIfAble](), reflect.TypeFor[model.Goaded](), reflect.TypeFor[model.AttacksPlayerIfAble](), reflect.TypeFor[model.MinimumBlockers](), reflect.TypeFor[model.MaximumBlockers](), reflect.TypeFor[model.SpellCostEffect](), reflect.TypeFor[model.TotalCostEffect](), reflect.TypeFor[model.NoMaximumHandSize](), reflect.TypeFor[model.SetMaximumHandSize](), reflect.TypeFor[model.ModifyMaximumHandSize](), reflect.TypeFor[model.CantGainLife](), reflect.TypeFor[model.CantLoseLife](), reflect.TypeFor[model.CantLoseGame](), reflect.TypeFor[model.CantWinGame](), reflect.TypeFor[model.CantGetCounters](), reflect.TypeFor[model.CantHaveCountersPut](), reflect.TypeFor[model.PlayerKeywords](), reflect.TypeFor[model.PlayerProtection](), reflect.TypeFor[model.SpendMana](), reflect.TypeFor[model.KeepUnspentMana](), reflect.TypeFor[model.UnspentManaBecomesColorless](), reflect.TypeFor[model.CantBeCountered](), reflect.TypeFor[model.DamageCantBePrevented](), reflect.TypeFor[model.CantBeSacrificed](), reflect.TypeFor[model.LegendRuleDoesntApply](), reflect.TypeFor[model.AdditionalLandPlays](), reflect.TypeFor[model.MayLookAtTopCard](), reflect.TypeFor[model.TopCardRevealed](),
		reflect.TypeFor[model.ActivationCostEffect](), reflect.TypeFor[model.ActivationProhibition](), reflect.TypeFor[model.DoesntUntap](), reflect.TypeFor[model.UntapsInOtherUntapSteps](), reflect.TypeFor[model.MayExert](),
		reflect.TypeFor[model.CantBlockUnlessPaid](),
		reflect.TypeFor[model.CantAttackPlaneswalkers](), reflect.TypeFor[model.AttacksOpponentWithMostLifeIfAble](),
	},
}

// TestFingerprintLeavesOutOnlyFieldsThereAre checks that each entry of leftOut names, once, a field of a struct a game's fingerprint writes, that each key of writtenInPart is one of them,
// and that the fields of code among them and the types of the interfaces the fingerprint writes are all listed (#140).
func TestFingerprintLeavesOutOnlyFieldsThereAre(t *testing.T) {
	t.Parallel()

	there := map[string]bool{}
	for _, typ := range writtenStructs(t) {
		for f := range typ.Fields() {
			name := fieldName(typ, f.Name)
			there[name] = true
			if f.Type.Kind() == reflect.Func && !isLeftOut(name) {
				t.Errorf("field %s is code, which no fingerprint writes: list it in leftOut", name)
			}
		}
	}
	listed := map[string]bool{}
	for _, fields := range leftOut {
		for _, f := range fields {
			if !there[f] || listed[f] {
				t.Errorf("leftOut lists %s, want each entry a field of a struct the fingerprint writes, listed once", f)
			}
			listed[f] = true
		}
	}
	for f := range writtenInPart {
		if !listed[f] {
			t.Errorf("writtenInPart has %s, want each key an entry of leftOut", f)
		}
	}
}

// writtenStructs returns the struct types a game's fingerprint writes, starting from the game and from the types of the interfaces it writes, but not through the fields it leaves out.
func writtenStructs(t *testing.T) []reflect.Type {
	t.Helper()

	var structs []reflect.Type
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
			structs = append(structs, typ)
			for f := range typ.Fields() {
				if !isLeftOut(fieldName(typ, f.Name)) {
					walk(f.Type)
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
	return structs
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

// TestFingerprintChangesWithEveryField checks that changing any field of the game but those of leftOut changes the fingerprint (#140), so that a field added to the game's state
// is written too, and that changing one of those doesn't. A field or a type of an interface whose case is missing is told. A part the game doesn't have, a pending trigger say,
// is given to it, as the zero value of its type with its parts in turn, and each type of an interface in turn, so that every field is changed somewhere.
func TestFingerprintChangesWithEveryField(t *testing.T) {
	t.Parallel()

	g := mustFingerprintedGame(t)
	c := changer{t: t, g: g, changed: map[string]bool{}, probed: map[string]bool{}, given: map[string]bool{}, seen: map[seenPointer]bool{}}
	c.rebase()
	c.walk(reflect.ValueOf(g).Elem(), "g")
	var missed []string
	for _, typ := range writtenStructs(t) {
		for f := range typ.Fields() {
			if name := fieldName(typ, f.Name); !isLeftOut(name) && !c.changed[name] {
				missed = append(missed, name)
			}
		}
	}
	slices.Sort(missed)
	if len(missed) > 0 {
		t.Errorf("fields of the game changed = all but %v, want every field written", missed)
	}
	for _, fields := range leftOut {
		for _, f := range fields {
			if !c.probed[f] {
				t.Errorf("field %s of leftOut was in no struct walked, want it changed there", f)
			}
		}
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

// TestFingerprintTellsAFiltersManaValuesApart checks that two filters saying other mana values with the same number are told apart (#140).
func TestFingerprintTellsAFiltersManaValuesApart(t *testing.T) {
	t.Parallel()

	written := func(values model.Numbers) string {
		w := writer{}
		w.filter(&model.ObjectFilter{ManaValue: values})
		return string(w.b)
	}
	if atMost := written(model.AtMost(3)); written(model.AtLeast(3)) == atMost {
		t.Errorf("filter with mana value 3 or greater written = %q, want it unlike the one with 3 or less", atMost)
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
	PutTokenCopyOntoBattlefield(g, 0, "Hill Giant")
	Create(g, bears, 0, model.UntilEndOfTurn, model.Continuous{Objects: model.TheseObjects{bears}, Mods: []model.Mod{model.ModifyPT{PT: model.Fixed(model.PT{Power: 1, Toughness: 1})}}})
	PutIntoGraveyard(g, PutOntoBattlefield(g, 1, "Grizzly Bears"))
	return g
}

// changer changes each field of the game, one at a time and back, and tells when the fingerprint doesn't change with it.
type changer struct {
	t    *testing.T
	g    *Game
	base []byte // the fingerprint of the game as it is
	// fields are the fields, as "type.field", the value being changed is in, the innermost last; changed those a change was told by the fingerprint in.
	fields  []string
	changed map[string]bool
	probed  map[string]bool // the fields left out that were changed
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
	switch v.Kind() { //nolint:exhaustive // no field the fingerprint writes is of the others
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
		for f, field := range v.Fields() {
			name := fieldName(v.Type(), f.Name)
			switch when := writtenWhen[name]; {
			case isLeftOut(name):
				c.probe(settable(field), path+"."+f.Name, name)
			case when == nil || when(v):
				c.fields = append(c.fields, name)
				c.walk(settable(field), path+"."+f.Name)
				c.fields = c.fields[:len(c.fields)-1]
			}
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

// probe changes v, a field left out, and back, and tells if the fingerprint changed with it, or if v didn't, which tries nothing: of a field written in part, only what isn't written is changed.
func (c *changer) probe(v reflect.Value, path, name string) {
	c.probed[name] = true
	was := reflect.New(v.Type()).Elem()
	was.Set(v)
	change := func() { perturb(v) }
	if alike := writtenInPart[name]; alike != nil {
		change = func() { alike(c, v) }
		change()
	}
	before := c.fingerprint()
	change()
	if !bytes.Equal(c.fingerprint(), before) {
		c.t.Errorf("Fingerprint() with %s changed = another, want the same, or %s out of leftOut", path, name)
	}
	if reflect.DeepEqual(was.Interface(), v.Interface()) {
		c.t.Errorf("%s = %v after its probe, want another value, so that %s is tried: see standIns", path, v, name)
	}
	v.Set(was)
}

// perturb changes all v holds so that a writer of it would show it. It writes through no pointer, slice or map, which it replaces, so that setting v back undoes it.
func perturb(v reflect.Value) {
	switch v.Kind() { //nolint:exhaustive // no field of the game is of the other kinds
	case reflect.Bool:
		v.SetBool(!v.Bool())
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		v.SetInt(v.Int() + 1)
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		v.SetUint(v.Uint() + 1)
	case reflect.String:
		v.SetString(v.String() + "x")
	case reflect.Array:
		for i := range v.Len() {
			perturb(settable(v.Index(i)))
		}
	case reflect.Struct:
		for _, field := range v.Fields() {
			perturb(settable(field))
		}
	case reflect.Interface:
		switch standIn, ok := standIns[v.Type()]; {
		case !v.IsNil():
			v.SetZero()
		case ok:
			v.Set(reflect.ValueOf(standIn))
		}
	case reflect.Pointer, reflect.Slice, reflect.Map, reflect.Func:
		switch {
		case !v.IsNil():
			v.SetZero()
		case v.Kind() == reflect.Pointer:
			v.Set(reflect.New(v.Type().Elem()))
		case v.Kind() == reflect.Slice:
			v.Set(reflect.MakeSlice(v.Type(), 1, 1))
		case v.Kind() == reflect.Map:
			v.Set(reflect.MakeMap(v.Type()))
		default:
			v.Set(reflect.MakeFunc(v.Type(), func([]reflect.Value) []reflect.Value {
				out := make([]reflect.Value, v.Type().NumOut())
				for i := range out {
					out[i] = reflect.Zero(v.Type().Out(i))
				}
				return out
			}))
		}
	}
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
		for f, field := range v.Fields() {
			if !isLeftOut(fieldName(v.Type(), f.Name)) {
				fill(settable(field), depth+1)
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
