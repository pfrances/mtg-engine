package engine_test

// Every part of an alternative cost is paid, with every additional cost's (118.8, 118.9, 118.9d, 601.2f).

import (
	"errors"
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/engine/spellcast"
	"mtg-engine/model"
)

// altarOf returns an artifact of the test, "You may cast spells from the top of your library by paying [cost] rather than pay their mana costs": no card in print
// grants the costs these tests put on it.
func altarOf(cost model.Cost) *model.OracleCard {
	return altarFor(model.AnySpell, cost)
}

// altarFor is [altarOf] for the spells the filter covers alone.
func altarFor(spells model.CastFilter, cost model.Cost) *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name:  "Altar",
		Types: model.NewTypeSet(model.CardTypeArtifact),
		Abilities: []model.Ability{model.Static{Effect: model.Continuous{Rules: []model.ScopedRulesMod{{Mod: model.CastPermission{
			From: model.ZoneLibrary, Spells: spells,
			Instead: model.CostFromAnotherEffect(func(model.Object) model.Cost { return cost }),
		}}}}}},
	})
}

func sacrificeACreature() model.Cost {
	return model.Cost{SacrificeN: model.NamedCost{N: 1, Filter: &model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeCreature), Controller: model.You()}}}
}

// throughAltar is the way of casting a card from the top of one's library through [altarOf].
func throughAltar() engine.CastChoices {
	return engine.CastChoices{Way: spellcast.Way{From: model.ZoneLibrary, AlternativeCost: model.AlternativeCostKindFromAnotherEffect}}
}

// altarGame has player 0, in their main phase, control an Altar of the cost and the permanents, with the card on top of their library; it returns the card and the permanents.
func altarGame(t *testing.T, cost model.Cost, card string, permanents ...string) (*engine.Game, model.ObjectID, []model.ObjectID) {
	t.Helper()

	g := newPlayerGame(t, 0, nil, altarOf(cost))
	engine.PutOntoBattlefield(g, 0, "Altar")
	ids := make([]model.ObjectID, len(permanents))
	for i, name := range permanents {
		ids[i] = engine.PutOntoBattlefield(g, 0, name)
	}
	engine.PutOnTopOfLibrary(g, 0, card)
	library := g.Library(0)
	return g, library[len(library)-1], ids
}

// TestRule118_9_AnAlternativeCostsSacrificeIsPaid checks 118.9, 601.2b, 601.2h: a spell cast for "sacrifice a creature" rather than its mana cost has a creature its
// caster controls sacrificed for it, one they name among theirs.
func TestRule118_9_AnAlternativeCostsSacrificeIsPaid(t *testing.T) {
	t.Parallel()

	g, spell, ids := altarGame(t, sacrificeACreature(), "Grizzly Bears", "Grizzly Bears")
	theirs := engine.PutOntoBattlefield(g, 1, "Grizzly Bears")

	chosen := throughAltar()
	if got := g.CastOptions(0, spell, chosen).Paid; !slices.Equal(got, ids) {
		t.Fatalf("CastOptions(0, Grizzly Bears).Paid = %v, want %v, the creature of its caster alone", got, ids)
	}
	chosen.Paid = []model.ObjectID{theirs}
	if err := g.CastSpell(0, spell, chosen); !errors.Is(err, engine.ErrIllegalPaid) {
		t.Errorf("CastSpell(0, Grizzly Bears, another's creature) error = %v, want %v", err, engine.ErrIllegalPaid)
	}
	chosen.Paid = ids
	if err := g.CastSpell(0, spell, chosen); err != nil {
		t.Fatalf("CastSpell(0, Grizzly Bears) returned unexpected error: %v", err)
	}
	if controls(g, 0, ids[0]) {
		t.Errorf("Permanents(0) = %q, want the creature named sacrificed", permanentNames(g, 0))
	}
}

// TestRule118_3_AnAlternativeCostWithNothingToSacrificeCantBePaid checks 118.3: with no creature to sacrifice, the spell is listed as one its caster can't pay for, and isn't cast.
func TestRule118_3_AnAlternativeCostWithNothingToSacrificeCantBePaid(t *testing.T) {
	t.Parallel()

	g, spell, _ := altarGame(t, sacrificeACreature(), "Grizzly Bears")

	if got := payableCasts(g, 0, spell); len(got) != 0 {
		t.Errorf("Actions(0) lists %v payable, want none", got)
	}
	if err := g.CastSpell(0, spell, throughAltar()); !errors.Is(err, engine.ErrIllegalPaid) {
		t.Errorf("CastSpell(0, Grizzly Bears) error = %v, want %v", err, engine.ErrIllegalPaid)
	}
}

// TestRule118_9d_TheAdditionalCostIsPaidWithTheAlternativeCost checks 118.9d, 601.2f: Toxic Deluge ("pay X life") cast for "sacrifice a creature" has both paid.
func TestRule118_9d_TheAdditionalCostIsPaidWithTheAlternativeCost(t *testing.T) {
	t.Parallel()

	g, deluge, ids := altarGame(t, sacrificeACreature(), "Toxic Deluge", "Grizzly Bears")
	life := g.Life(0)
	chosen := throughAltar()
	chosen.X, chosen.Paid = 2, ids

	if err := g.CastSpell(0, deluge, chosen); err != nil {
		t.Fatalf("CastSpell(0, Toxic Deluge) returned unexpected error: %v", err)
	}

	if got := g.Life(0); got != life-2 {
		t.Errorf("Life(0) = %d, want %d: the additional cost's X life", got, life-2)
	}
	if controls(g, 0, ids[0]) {
		t.Errorf("Permanents(0) = %q, want the creature sacrificed", permanentNames(g, 0))
	}
}

// TestACombinationOfCostsTheEngineCantPayIsRefusedAndTold checks #562, a limit of the engine: it neither drops nor merges a part of a cost it can't pay. A spell with an additional cost
// that names objects, as Embrace Oblivion's "sacrifice an artifact or creature", can't be cast for an alternative cost that names some too; nor can any spell for a cost that taps the permanent
// whose ability it would be. A game that checks cards tells why. A spell without such an additional cost is cast for that alternative cost.
func TestACombinationOfCostsTheEngineCantPayIsRefusedAndTold(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name    string
		cost    model.Cost
		card    string
		targets func(bears model.ObjectID) [][]model.Target
	}{
		{name: "two parts to name", cost: sacrificeACreature(), card: "Embrace Oblivion", targets: func(bears model.ObjectID) [][]model.Target { return oneEach(model.TargetObject(bears)) }},
		{name: "a part of an ability", cost: model.Cost{Tap: true}, card: "Grizzly Bears", targets: func(model.ObjectID) [][]model.Target { return nil }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			var told []error
			cfg := engine.Config{Catalog: mustCatalog(t, altarOf(tc.cost)), Unreplayable: true}
			cfg.Checks = engine.Checks{Cards: true, Report: func(err error) { told = append(told, err) }}
			s := startAt(model.StepPrecombatMain)
			s.Players[0].Library = engine.NewLibrary("Island", tc.card)
			s.Players[0].Hand = []string{"Island"}
			g := mustStartAt(t, cfg, s)
			engine.PutOntoBattlefield(g, 0, "Altar")
			engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
			bears := engine.PutOntoBattlefield(g, 1, "Grizzly Bears")
			library := g.Library(0)
			spell := library[len(library)-1]

			if got := payableCasts(g, 0, spell); len(got) != 0 {
				t.Errorf("Actions(0) lists %v, want no way to cast %s", got, tc.card)
			}
			if got := g.CastOptions(0, spell, throughAltar()).Paid; len(got) != 0 {
				t.Errorf("CastOptions(%s).Paid = %v, want none", tc.card, got)
			}
			chosen := throughAltar()
			chosen.Targets = tc.targets(bears)
			if err := g.CastSpell(0, spell, chosen); err == nil {
				t.Errorf("CastSpell(0, %s) returned no error, want a refusal", tc.card)
			}
			if len(told) == 0 {
				t.Error("the game told of nothing, want the cost it can't pay")
			}
		})
	}
}

// TestRule601_3_ASpellThePermissionDoesntCoverIsRefusedForThat checks 601.3: the permission to cast creature spells by sacrificing a creature doesn't cover Embrace Oblivion,
// whose own sacrifice the engine couldn't pay with it, so it is refused for want of a permission and nothing is told.
func TestRule601_3_ASpellThePermissionDoesntCoverIsRefusedForThat(t *testing.T) {
	t.Parallel()

	var told []error
	creatures := func(_ model.View, c model.Casting) bool { return c.Spell.Types.Has(model.CardTypeCreature) }
	cfg := engine.Config{Catalog: mustCatalog(t, altarFor(creatures, sacrificeACreature())), Unreplayable: true}
	cfg.Checks = engine.Checks{Cards: true, Report: func(err error) { told = append(told, err) }}
	s := startAt(model.StepPrecombatMain)
	s.Players[0].Library = engine.NewLibrary("Island", "Embrace Oblivion")
	g := mustStartAt(t, cfg, s)
	engine.PutOntoBattlefield(g, 0, "Altar")
	bears := engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
	library := g.Library(0)
	chosen := throughAltar()
	chosen.Targets = oneEach(model.TargetObject(bears))

	err := g.CastSpell(0, library[len(library)-1], chosen)

	if !errors.Is(err, engine.ErrNoPermission) {
		t.Errorf("CastSpell(0, Embrace Oblivion) error = %v, want %v", err, engine.ErrNoPermission)
	}
	if len(told) != 0 {
		t.Errorf("the game told %v, want nothing", told)
	}
}

// TestRule601_2b_WhatIsOfferedToTapLeavesThePayerOfTheOptionalCostPaid checks 601.2b, 601.2g: a spell cast by tapping a creature, kicked for {G} once or any number of times,
// has Birds of Paradise make the {G}, so they aren't offered to tap; unkicked, both creatures are.
func TestRule601_2b_WhatIsOfferedToTapLeavesThePayerOfTheOptionalCostPaid(t *testing.T) {
	t.Parallel()

	green := model.ManaCost{Symbols: model.Mana{model.ColorGreen: 1}}
	tapACreature := model.Cost{TapUntapped: model.NamedCost{N: 1, Filter: &model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeCreature), Controller: model.You()}}}
	const birds, bears = 0, 1
	tests := []struct {
		name     string
		kicker   model.OptionalCost
		optional []int
		times    []int
		want     []int
	}{
		{name: "unkicked", kicker: model.Kicker(green), want: []int{birds, bears}},
		{name: "kicked", kicker: model.Kicker(green), optional: []int{0}, want: []int{bears}},
		{name: "kicked once of any number", kicker: model.Multikicker(green), times: []int{1}, want: []int{bears}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			offering := model.Sorcery(model.CopiableValues{
				Name: "Offering", OptionalCosts: []model.OptionalCost{tc.kicker},
				Abilities: []model.Ability{model.SpellAbility{Effect: model.Do(func(model.Ctx) {})}},
			})
			s := startAt(model.StepPrecombatMain, engine.Permanent{Card: "Altar"}, engine.Permanent{Card: "Birds of Paradise"}, engine.Permanent{Card: "Grizzly Bears"})
			s.Players[0].Library = engine.NewLibrary("Island", "Offering")
			g := mustStartAt(t, engine.Config{Catalog: mustCatalog(t, altarOf(tapACreature), offering), Unreplayable: true}, s)
			library := g.Library(0)
			creatures := g.Permanents(0)[1:]
			chosen := throughAltar()
			chosen.Optional, chosen.Times = tc.optional, tc.times

			got := g.CastOptions(0, library[len(library)-1], chosen).Paid

			want := make([]model.ObjectID, len(tc.want))
			for i, c := range tc.want {
				want[i] = creatures[c]
			}
			if !slices.Equal(got, want) {
				t.Errorf("CastOptions(Offering).Paid = %v, want %v", got, want)
			}
		})
	}
}

// payableCasts returns the casts of the object that the player's actions list as payable.
func payableCasts(g *engine.Game, p model.PlayerID, id model.ObjectID) []engine.Action {
	return slices.DeleteFunc(g.Actions(p), func(a engine.Action) bool { return a.Kind != engine.ActionKindCast || a.Object != id || !a.Payable })
}

// TestEachAdditionalCostOfAChoiceIsPutWithTheAlternativeCostAlone checks #562, a limit of the engine: of Bitter Triumph's "discard a card or pay 3 life", only the second
// goes with an alternative cost that names objects.
func TestEachAdditionalCostOfAChoiceIsPutWithTheAlternativeCostAlone(t *testing.T) {
	t.Parallel()

	var told []error
	cfg := engine.Config{Catalog: mustCatalog(t, altarOf(sacrificeACreature())), Unreplayable: true}
	cfg.Checks = engine.Checks{Cards: true, Report: func(err error) { told = append(told, err) }}
	s := startAt(model.StepPrecombatMain)
	s.Players[0].Library = engine.NewLibrary("Island", "Bitter Triumph")
	g := mustStartAt(t, cfg, s)
	engine.PutOntoBattlefield(g, 0, "Altar")
	engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
	engine.PutOntoBattlefield(g, 1, "Grizzly Bears")
	library := g.Library(0)

	casts := payableCasts(g, 0, library[len(library)-1])

	if len(casts) != 1 || casts[0].Proposal.AdditionalChoice != pay3Life {
		t.Errorf("Actions(0) lists %d casts of Bitter Triumph, want the one paying 3 life", len(casts))
	}
	if len(told) == 0 {
		t.Error("the game told of nothing, want the choice it can't pay")
	}
}

// TestRule608_2g_ASpellCastWhileResolvingPaysEveryPartOfItsCost checks 608.2g, 118.9, 601.2b: a spell a resolving spell has its controller cast for "sacrifice a creature" rather than
// its mana cost has the creature they name sacrificed, the choice being about the resolving spell.
func TestRule608_2g_ASpellCastWhileResolvingPaysEveryPartOfItsCost(t *testing.T) {
	t.Parallel()

	var card model.ObjectID
	var cast bool
	caster := instant("Test Caster", model.Do(func(ctx model.Ctx) {
		cast = ctx.MayCastFor(card, model.CostFromAnotherEffect(func(model.Object) model.Cost { return sacrificeACreature() }))
	}))
	rec := &asked{}
	g := newPlayerGame(t, 0, rec, caster)
	bears := engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
	engine.PutOntoBattlefield(g, 0, "Grizzly Bears") // two, so that there is something to ask
	engine.PutInGraveyard(g, 0, "Grizzly Bears")
	card = g.Graveyard(0)[0]

	spell := mustCastWith(t, g, 0, "Test Caster", engine.CastChoices{})
	resolveStack(t, g)

	if !cast || controls(g, 0, bears) {
		t.Errorf("MayCastFor = %t, Permanents(0) = %q, want the spell cast and the creature sacrificed", cast, permanentNames(g, 0))
	}
	if got := rec.about(model.ActionSacrifice).Object; got != spell {
		t.Errorf("the sacrifice asked about object %d, want the resolving spell %d", got, spell)
	}
}
