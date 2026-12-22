package engine_test

// What a player names to pay a cost: permanents to tap or to sacrifice, which are paid with the rest of it (118.3, 601.2h, 602.2b).

import (
	"errors"
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// newNamedCostGame starts player 0's second turn, in their precombat main phase, with the permanents they have controlled since their first, so that the creatures may pay a {T} (302.6),
// with the test's own cards in the catalog, and returns them in order.
func newNamedCostGame(t *testing.T, own []*model.OracleCard, permanents ...string) (*engine.Game, []engine.ObjectID) {
	t.Helper()

	g := newPlayerGame(t, 0, nil, own...)
	var ids []engine.ObjectID
	for _, name := range permanents {
		ids = append(ids, engine.PutOntoBattlefield(g, 0, name))
	}
	mustPassUntil(t, g, 1+g.PlayerCount(), engine.StepPrecombatMain)
	return g, ids
}

// naming returns the choices of an ability without modes or targets whose cost is paid with the permanents.
func naming(ids ...engine.ObjectID) engine.CastChoices { return engine.CastChoices{Paid: ids} }

// priestOfForgottenGods is Priest of Forgotten Gods: "{T}, Sacrifice two other creatures: Any number of target players each lose 2 life and sacrifice a creature of their choice.
// You add {B}{B} and draw a card".
func priestOfForgottenGods() *model.OracleCard {
	return model.PartlyWired(model.Permanent(model.CopiableValues{
		Name: "Priest of Forgotten Gods", ManaCost: model.ManaCost{Generic: 1, Symbols: model.Mana{model.ColorBlack: 1}},
		Types: model.NewTypeSet(model.CardTypeCreature), Subtypes: model.ListOf("Human", "Cleric"), Power: 1, Toughness: 2,
		Abilities: []model.Ability{model.ActivatedAbility{
			Cost: model.Cost{Tap: true, SacrificeN: model.SacrificeCost{N: 2, Filter: &model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeCreature), Another: true}}},
			Effect: model.Do(func(ctx model.Ctx) {
				ctx.Draw(1, ctx.You())
			}),
		}},
	}), "all its ability does but the draw: its target players and its {B}{B}, which the test doesn't read")
}

// TestRule608_2h_PermanentsSacrificedTogetherAsACostAreKnownAsTheyWereTogether checks 608.2h, 603.10a: Coppercoat Vanguard and Youthful Knight, which has +1/+0 from it, are sacrificed
// at once for Priest of Forgotten Gods: the Knight last existed as a 3/1, whichever of the two its controller named first.
func TestRule608_2h_PermanentsSacrificedTogetherAsACostAreKnownAsTheyWereTogether(t *testing.T) {
	t.Parallel()

	g, ids := newNamedCostGame(t, []*model.OracleCard{priestOfForgottenGods()}, "Priest of Forgotten Gods", "Coppercoat Vanguard", "Youthful Knight")
	priest, vanguard, knight := ids[0], ids[1], ids[2]

	if err := g.ActivateAbility(0, priest, 0, naming(vanguard, knight)); err != nil {
		t.Fatalf("ActivateAbility(0, Priest of Forgotten Gods) returned unexpected error: %v", err)
	}

	if controls(g, 0, vanguard) || controls(g, 0, knight) {
		t.Fatalf("Permanents(0) = %q, want both creatures sacrificed", permanentNames(g, 0))
	}
	if got, _ := g.Object(knight); got.Power != 3 {
		t.Errorf("power of Youthful Knight as it last existed = %d, want 3: Coppercoat Vanguard left with it, not before it", got.Power)
	}
}

// TestRule118_3_ACreatureTappedForACostIsNotTappedForItsMana checks 118.3, 601.2g-h: the station ability of Lumen-Class Frigate costs {2} more under Suppression Field. Llanowar Elves, the one creature to tap for it,
// can't also be tapped for the mana a lone Forest lacks: once tapped for mana it is no untapped creature to pay with.
func TestRule118_3_ACreatureTappedForACostIsNotTappedForItsMana(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		other []string // what player 0 controls besides the Frigate, Suppression Field and the Elves named
		want  error
	}{
		{name: "with_one_land", other: []string{"Forest"}, want: engine.ErrNotEnoughMana},
		{name: "with_two_lands", other: []string{"Forest", "Forest"}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			g, ids := newNamedCostGame(t, nil, append([]string{lumenClassFrigate, suppressionField, "Llanowar Elves"}, tc.other...)...)
			frigate, elves := ids[0], ids[2]

			if got, want := offered(g, 0, frigate)[0].Payable, tc.want == nil; got != want {
				t.Errorf("Actions(0) lists the station ability payable = %t, want %t", got, want)
			}
			if err := g.ActivateAbility(0, frigate, 0, naming(elves)); !errors.Is(err, tc.want) {
				t.Fatalf("ActivateAbility(0, Lumen-Class Frigate, station) tapping Llanowar Elves error = %v, want %v", err, tc.want)
			}
			for _, id := range ids[2:] {
				if tapped, _ := g.IsTapped(id); tapped != (tc.want == nil) {
					t.Errorf("IsTapped(%s) = %t, want %t", g.Name(id), tapped, tc.want == nil)
				}
			}
		})
	}
}

// TestRule118_3_NothingIsAnnouncedForACostOnlyItsOwnSourceCouldPayFor checks 118.3, 119.4, 601.2b: Skrelv, Defector Mite's "{W/P}, {T}" at 1 life, with the mana Cryptolith Rite lets Skrelv alone add.
// Skrelv is tapped for the cost, so it can't be paid, and its controller isn't asked how they pay {W/P} first.
func TestRule118_3_NothingIsAnnouncedForACostOnlyItsOwnSourceCouldPayFor(t *testing.T) {
	t.Parallel()

	asked := 0
	g := newPlayerGame(t, 0, picker{pick: func(_ *engine.Game, c engine.Choice) []int {
		if c.Purpose.Action == model.ActionPayPhyrexian {
			asked++
		}
		return nil
	}}, cryptolithRiteCard())
	mite := engine.PutOntoBattlefield(g, 0, skrelv)
	bears := engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
	engine.PutOntoBattlefield(g, 0, "Cryptolith Rite")
	mustPassUntil(t, g, 1+g.PlayerCount(), engine.StepPrecombatMain) // Skrelv can be tapped
	engine.Tap(g, bears)
	engine.SetLife(g, 0, 1)

	err := g.ActivateAbility(0, mite, skrelvsAbility, engine.CastChoices{Targets: oneEach(engine.TargetObject(bears))})
	if err == nil {
		t.Error("ActivateAbility(0, Skrelv, Defector Mite) at 1 life with no mana but its own = nil, want an error")
	}
	if asked != 0 {
		t.Errorf("choices of how to pay {W/P} = %d, want 0: the cost can't be paid", asked)
	}
}

// TestRule118_3_AnotherCreatureTappedForTheCostLeavesTheManaOfTheFirst checks 118.3, 601.2g: with a Forest and Grizzly Bears to tap for the station ability, Llanowar Elves may be tapped for the second mana
// Suppression Field asks for: the ability is listed payable, whichever of the two entered first, and is paid naming the Bears alone.
func TestRule118_3_AnotherCreatureTappedForTheCostLeavesTheManaOfTheFirst(t *testing.T) {
	t.Parallel()

	g, ids := newNamedCostGame(t, nil, lumenClassFrigate, suppressionField, "Llanowar Elves", "Grizzly Bears", "Forest")
	frigate, elves, bears := ids[0], ids[2], ids[3]

	if !offered(g, 0, frigate)[0].Payable {
		t.Errorf("Actions(0) lists the station ability not payable, want payable: Grizzly Bears tapped for it, Llanowar Elves and the Forest for {2}")
	}
	if err := g.ActivateAbility(0, frigate, 0, naming(elves)); !errors.Is(err, engine.ErrNotEnoughMana) {
		t.Errorf("ActivateAbility(0, Lumen-Class Frigate, station) tapping Llanowar Elves error = %v, want %v", err, engine.ErrNotEnoughMana)
	}
	if err := g.ActivateAbility(0, frigate, 0, naming(bears)); err != nil {
		t.Errorf("ActivateAbility(0, Lumen-Class Frigate, station) tapping Grizzly Bears returned unexpected error: %v", err)
	}
}

// TestRule601_2h_APermanentTappedForManaIsStillSacrificedForTheSameCost checks 601.2g-h, 701.21a: Cooking Campsite's "{3}, {T}, Sacrifice an artifact" is paid with the {C}{C} of the Sol Ring it then sacrifices:
// mana abilities are activated before costs are paid, and a tapped permanent can be sacrificed.
func TestRule601_2h_APermanentTappedForManaIsStillSacrificedForTheSameCost(t *testing.T) {
	t.Parallel()

	g, ids := newNamedCostGame(t, nil, "Sidequest: Catch a Fish", "Sol Ring", "Forest")
	campsite, ring := ids[0], ids[1]
	engine.TransformPermanent(g, campsite)

	if err := g.ActivateAbility(0, campsite, 1, naming(ring)); err != nil {
		t.Fatalf("ActivateAbility(0, Cooking Campsite) sacrificing Sol Ring returned unexpected error: %v", err)
	}
	if controls(g, 0, ring) {
		t.Errorf("Permanents(0) = %q, want Sol Ring sacrificed", permanentNames(g, 0))
	}
}

// myPrecious is My Precious // Allure of Power, whose Adventure alone has an additional cost: "As an additional cost to cast this spell, sacrifice a creature. Draw two cards".
func myPrecious() *model.OracleCard {
	return model.PartlyWired(model.Adventurer(
		model.Permanent(model.CopiableValues{
			Name: "My Precious", ManaCost: model.ManaCost{Generic: 3}, Supertypes: model.NewSupertypeSet(model.SupertypeLegendary),
			Types: model.NewTypeSet(model.CardTypeArtifact), Subtypes: model.ListOf("Equipment"),
		}),
		model.Instant(model.CopiableValues{
			Name: "Allure of Power", ManaCost: model.ManaCost{Generic: 1, Symbols: model.Mana{model.ColorBlack: 1}}, Subtypes: model.ListOf(model.SubtypeAdventure),
			AdditionalCost: model.Cost{Sacrifice: &model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeCreature)}},
			Abilities:      []model.Ability{model.SpellAbility{Effect: model.Do(func(ctx model.Ctx) { ctx.Draw(2, ctx.You()) })}},
		}),
	), "My Precious' abilities, which no test uses")
}

// TestRule118_8_AnAdventureCastDuringAResolutionHasItsOwnAdditionalCostPaid checks 118.8, 608.2g, 716.3a: cast by cascade as Allure of Power, My Precious has its controller sacrifice a creature,
// which the artifact wouldn't.
func TestRule118_8_AnAdventureCastDuringAResolutionHasItsOwnAdditionalCostPaid(t *testing.T) {
	t.Parallel()

	g := newPlayerGame(t, 0, picker{pick: func(_ *engine.Game, c engine.Choice) []int {
		if i := slices.IndexFunc(c.Options, func(o engine.Option) bool { return o.Form == model.FormAdventure }); i >= 0 {
			return []int{i}
		}
		return nil
	}}, myPrecious())
	engine.PutOnTopOfLibrary(g, 0, "My Precious")
	mine := engine.PutOntoBattlefield(g, 0, bears)
	mustCastWith(t, g, 0, bloodbraid, engine.CastChoices{}, engine.ColorRed, engine.ColorGreen, engine.ColorColorless, engine.ColorColorless)
	passAll(g) // the cascade trigger resolves

	if got := names(g, g.Stack()); !slices.Equal(got, []string{bloodbraid, "Allure of Power"}) {
		t.Fatalf("Stack() = %q, want Allure of Power above Bloodbraid Elf", got)
	}
	if controls(g, 0, mine) {
		t.Errorf("Permanents(0) = %q, want Grizzly Bears sacrificed for Allure of Power", permanentNames(g, 0))
	}
}

// The engine chooses the order in which it pays the parts of a cost, which 601.2h leaves to the player (#360): the mana, what it taps, the life and the counters, then what it sacrifices, at once.
// The three tests below hold that order.

// TestWhatACostSacrificesLeavesOnceItsManaIsPaid: Sol Ring is still there as its controller chooses the mana that pays the {3} of Cooking Campsite's "{3}, {T}, Sacrifice an artifact".
func TestWhatACostSacrificesLeavesOnceItsManaIsPaid(t *testing.T) {
	t.Parallel()

	var ring engine.ObjectID
	asked := 0
	g := newPlayerGame(t, 0, picker{pick: func(g *engine.Game, c engine.Choice) []int {
		if c.Purpose.Action == model.ActionPayMana {
			asked++
			if !controls(g, 0, ring) {
				t.Errorf("Permanents(0) as the mana is chosen = %q, want Sol Ring among them", permanentNames(g, 0))
			}
		}
		return nil
	}})
	campsite := engine.PutOntoBattlefield(g, 0, "Sidequest: Catch a Fish")
	ring = engine.PutOntoBattlefield(g, 0, "Sol Ring")
	engine.TransformPermanent(g, campsite)
	for _, c := range []engine.Color{engine.ColorGreen, engine.ColorGreen, engine.ColorRed, engine.ColorRed} {
		engine.AddMana(g, 0, c)
	}

	if err := g.ActivateAbility(0, campsite, 1, naming(ring)); err != nil {
		t.Fatalf("ActivateAbility(0, Cooking Campsite) sacrificing Sol Ring returned unexpected error: %v", err)
	}
	if asked != 1 || controls(g, 0, ring) {
		t.Errorf("choices of mana = %d, Permanents(0) = %q, want 1 and Sol Ring sacrificed", asked, permanentNames(g, 0))
	}
}

// ghituFireEater is Ghitu Fire-Eater: "{T}, Sacrifice this creature: It deals damage equal to its power to any target".
func ghituFireEater() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name: "Ghitu Fire-Eater", ManaCost: model.ManaCost{Generic: 2, Symbols: model.Mana{model.ColorRed: 1}},
		Types: model.NewTypeSet(model.CardTypeCreature), Subtypes: model.ListOf("Human", "Nomad"), Power: 2, Toughness: 2,
		Abilities: []model.Ability{model.ActivatedAbility{
			Cost: model.Cost{Tap: true, SacrificeSelf: true},
			Effect: model.On(model.AnyTarget(), func(ctx model.Ctx, targets []model.Recipient) {
				ctx.Damage(ctx.Source(), ctx.Object(ctx.Source()).Power, targets...)
			}),
		}},
	})
}

// swordOfTheParuns is Sword of the Paruns, of which the test uses "As long as equipped creature is tapped, tapped creatures you control get +2/+0".
func swordOfTheParuns() *model.OracleCard {
	return model.PartlyWired(model.Permanent(model.CopiableValues{
		Name: "Sword of the Paruns", ManaCost: model.ManaCost{Generic: 4}, Types: model.NewTypeSet(model.CardTypeArtifact), Subtypes: model.ListOf("Equipment"),
		Abilities: []model.Ability{model.Static{Effect: model.Continuous{
			Objects: model.Matching{Filter: model.ObjectFilter{
				Types: model.NewTypeSet(model.CardTypeCreature), Controller: model.You(),
				Where: func(v model.View, o model.Object) bool {
					return o.Tapped && v.Object(v.Object(v.Source()).AttachedTo).Tapped
				},
			}},
			Mods: []model.Mod{model.ModifyPT{PT: model.PT{Power: 2}}},
		}}},
	}), "what it gives untapped creatures, its {3} ability and its equip ability, which no test uses")
}

// TestWhatACostTapsIsTappedBeforeItSacrifices: Ghitu Fire-Eater, equipped with Sword of the Paruns, is tapped for its "{T}, Sacrifice this creature" before it leaves, so it last had the +2/+0 of tapped creatures (608.2h).
func TestWhatACostTapsIsTappedBeforeItSacrifices(t *testing.T) {
	t.Parallel()

	g, ids := newNamedCostGame(t, []*model.OracleCard{ghituFireEater(), swordOfTheParuns()}, "Ghitu Fire-Eater", "Sword of the Paruns")
	engine.Attach(g, ids[1], ids[0])
	life := g.Life(1)

	if err := g.ActivateAbility(0, ids[0], 0, engine.CastChoices{Targets: oneEach(engine.TargetPlayer(1))}); err != nil {
		t.Fatalf("ActivateAbility(0, Ghitu Fire-Eater) returned unexpected error: %v", err)
	}
	passAll(g)
	if got, want := g.Life(1), life-4; got != want {
		t.Errorf("Life(1) = %d, want %d: Ghitu Fire-Eater's power was 4, tapped", got, want)
	}
}

// filigreeSylex is The Filigree Sylex, of which the test uses "{T}, Remove ten oil counters from among permanents you control and sacrifice The Filigree Sylex: It deals 10 damage to any target".
func filigreeSylex() *model.OracleCard {
	return model.PartlyWired(model.Permanent(model.CopiableValues{
		Name: "The Filigree Sylex", ManaCost: model.ManaCost{Generic: 2}, Supertypes: model.NewSupertypeSet(model.SupertypeLegendary), Types: model.NewTypeSet(model.CardTypeArtifact),
		Abilities: []model.Ability{model.ActivatedAbility{
			Cost:   model.Cost{Tap: true, SacrificeSelf: true, RemoveCountersAmong: model.CountersAmongCost{N: 10, Filter: &model.ObjectFilter{Controller: model.You()}}},
			Effect: model.On(model.AnyTarget(), func(ctx model.Ctx, targets []model.Recipient) { ctx.Damage(ctx.Source(), 10, targets...) }),
		}},
	}), "oil counters, a kind the engine doesn't have: the cost removes counters of any kind", "its two other abilities, which no test uses")
}

// theOzolith is The Ozolith, of which the test uses "Whenever a creature you control leaves the battlefield, if it had counters on it, put those counters on The Ozolith".
func theOzolith() *model.OracleCard {
	withCounters := model.ObjectFilter{
		Types: model.NewTypeSet(model.CardTypeCreature), Controller: model.You(), Where: func(_ model.View, o model.Object) bool { return !o.Counters.IsZero() },
	}
	return model.PartlyWired(model.Permanent(model.CopiableValues{
		Name: "The Ozolith", ManaCost: model.ManaCost{Generic: 1}, Supertypes: model.NewSupertypeSet(model.SupertypeLegendary), Types: model.NewTypeSet(model.CardTypeArtifact),
		Abilities: []model.Ability{model.Whenever(model.LeavesTheBattlefield(model.A(withCounters)), model.Do(func(model.Ctx) {}))},
	}), "what its abilities do: the test looks at whether the first triggers")
}

// TestTheCountersACostRemovesAreRemovedBeforeItSacrifices: The Filigree Sylex, a creature with Ensoul Artifact, pays with its own ten counters before it is sacrificed for the same cost,
// so it leaves with none and The Ozolith doesn't trigger.
func TestTheCountersACostRemovesAreRemovedBeforeItSacrifices(t *testing.T) {
	t.Parallel()

	g, ids := newNamedCostGame(t, []*model.OracleCard{filigreeSylex(), theOzolith(), ensoulArtifact()}, "The Filigree Sylex", "The Ozolith")
	sylex := ids[0]
	if !engine.Attach(g, engine.PutOntoBattlefield(g, 0, "Ensoul Artifact"), sylex) {
		t.Fatal("Attach(Ensoul Artifact, The Filigree Sylex) = false, want true")
	}
	engine.PutCounters(g, sylex, engine.CounterKindCharge, 10)

	if err := g.ActivateAbility(0, sylex, 0, engine.CastChoices{Targets: oneEach(engine.TargetPlayer(1))}); err != nil {
		t.Fatalf("ActivateAbility(0, The Filigree Sylex) returned unexpected error: %v", err)
	}
	if got, want := names(g, g.Stack()), []string{"The Filigree Sylex"}; !slices.Equal(got, want) {
		t.Errorf("Stack() = %q, want %q: the creature that left had no counter", got, want)
	}
}

// TestRule118_3_EachPermanentListedToTapCanPay checks 118.3, 601.2g-h: for the station ability of Lumen-Class Frigate under Suppression Field, ActivationOptions lists Grizzly Bears alone, as the Forest's mana
// and that of Llanowar Elves pay the {2}; without the Forest, neither creature can be tapped and the cost paid, so it lists none and the ability isn't payable. Nor is it with Ancient Tomb, whose {C}{C} the game doesn't add for them
// as it can't undo the damage, which is the game's policy, not a rule.
func TestRule118_3_EachPermanentListedToTapCanPay(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name  string
		lands []string
		pays  bool
	}{{name: "with_a_land", lands: []string{"Forest"}, pays: true}, {name: "without_a_land"}, {name: "with_ancient_tomb", lands: []string{"Ancient Tomb"}}} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			g, ids := newNamedCostGame(t, nil, append([]string{lumenClassFrigate, suppressionField, "Llanowar Elves", "Grizzly Bears"}, tc.lands...)...)
			var want []engine.ObjectID
			if tc.pays {
				want = ids[3:4]
			}

			if got := g.ActivationOptions(0, ids[0], 0, engine.CastChoices{}).Paid; !slices.Equal(got, want) {
				t.Errorf("ActivationOptions(0, Lumen-Class Frigate, station).Paid = %q, want %q", names(g, got), names(g, want))
			}
			if got := offered(g, 0, ids[0])[0].Payable; got != tc.pays {
				t.Errorf("Actions(0) lists the station ability payable = %t, want %t", got, tc.pays)
			}
		})
	}
}

// TestRule118_3_PhyrexianManaIsPaidWithLifeWhenOnlyTheSourceCouldAddIt checks 107.4f, 118.3, 601.2b: Skrelv, Defector Mite's "{W/P}, {T}" with the mana Cryptolith Rite lets Skrelv alone add:
// Skrelv is tapped for the cost, so life is the one way to pay {W/P}, and the one DefaultChooser announces.
func TestRule118_3_PhyrexianManaIsPaidWithLifeWhenOnlyTheSourceCouldAddIt(t *testing.T) {
	t.Parallel()

	g, ids := newNamedCostGame(t, []*model.OracleCard{cryptolithRiteCard()}, skrelv, "Grizzly Bears", "Cryptolith Rite")
	engine.Tap(g, ids[1])
	life := g.Life(0)

	if err := g.ActivateAbility(0, ids[0], skrelvsAbility, engine.CastChoices{Targets: oneEach(engine.TargetObject(ids[1]))}); err != nil {
		t.Fatalf("ActivateAbility(0, Skrelv, Defector Mite) returned unexpected error: %v", err)
	}
	if got, want := g.Life(0), life-2; got != want {
		t.Errorf("Life(0) = %d, want %d: {W/P} paid with life", got, want)
	}
}

// savageOrder is Savage Order, of which the test uses "As an additional cost to cast this spell, sacrifice a creature with power 4 or greater".
func savageOrder() *model.OracleCard {
	return model.PartlyWired(model.Sorcery(model.CopiableValues{
		Name: "Savage Order", ManaCost: model.ManaCost{Generic: 2, Symbols: model.Mana{model.ColorGreen: 2}},
		AdditionalCost: model.Cost{Sacrifice: &model.ObjectFilter{
			Types: model.NewTypeSet(model.CardTypeCreature), Where: func(_ model.View, o model.Object) bool { return o.Power >= 4 },
		}},
		Abilities: []model.Ability{model.SpellAbility{Effect: model.Do(func(model.Ctx) {})}},
	}), "what it does as it resolves, which no test uses")
}

// juniperOrderAdvocate is Juniper Order Advocate: "As long as this creature is untapped, green creatures you control get +1/+1".
func juniperOrderAdvocate() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name: "Juniper Order Advocate", ManaCost: model.ManaCost{Generic: 2, Symbols: model.Mana{model.ColorWhite: 1}},
		Types: model.NewTypeSet(model.CardTypeCreature), Subtypes: model.ListOf("Human", "Knight"), Power: 1, Toughness: 2,
		Abilities: []model.Ability{model.Static{Effect: model.Continuous{
			Objects: model.Matching{Filter: model.ObjectFilter{
				Types: model.NewTypeSet(model.CardTypeCreature), Colors: model.NewColors(model.ColorGreen), Controller: model.You(),
				Where: func(v model.View, _ model.Object) bool { return !v.Object(v.Source()).Tapped },
			}},
			Mods: []model.Mod{model.ModifyPT{PT: model.PT{Power: 1, Toughness: 1}}},
		}}},
	})
}

// centaurCourser is Centaur Courser, a 3/3 green creature.
func centaurCourser() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name: "Centaur Courser", ManaCost: model.ManaCost{Generic: 2, Symbols: model.Mana{model.ColorGreen: 1}},
		Types: model.NewTypeSet(model.CardTypeCreature), Subtypes: model.ListOf("Centaur", "Warrior"), Power: 3, Toughness: 3,
	})
}

// TestRule601_2h_ACreatureThatNoLongerMatchesOnceTheManaIsThereIsNotSacrificed checks 601.2g-h, 118.3, 734.1: Savage Order's "sacrifice a creature with power 4 or greater" names Centaur Courser, a 4/4 while
// Juniper Order Advocate is untapped. Three Forests and the Advocate, which Cryptolith Rite lets be tapped for mana, pay {2}{G}{G}: the Courser's power is then 3, so the cost can't be paid,
// and the spell isn't cast. With the mana already in their pool, it is.
func TestRule601_2h_ACreatureThatNoLongerMatchesOnceTheManaIsThereIsNotSacrificed(t *testing.T) {
	t.Parallel()

	own := []*model.OracleCard{savageOrder(), juniperOrderAdvocate(), centaurCourser(), cryptolithRiteCard()}
	g, ids := newNamedCostGame(t, own, "Centaur Courser", "Juniper Order Advocate", "Cryptolith Rite", "Forest", "Forest", "Forest")
	courser, advocate := ids[0], ids[1]
	engine.Tap(g, courser)
	order := engine.PutInHand(g, 0, "Savage Order")[0]

	if err := g.CastSpell(0, order, naming(courser)); !errors.Is(err, engine.ErrIllegalPaid) {
		t.Errorf("CastSpell(0, Savage Order) sacrificing Centaur Courser = %v, want %v", err, engine.ErrIllegalPaid)
	}
	if tapped, _ := g.IsTapped(advocate); tapped || !controls(g, 0, courser) || len(g.Stack()) != 0 {
		t.Errorf("IsTapped(Juniper Order Advocate) = %t, Permanents(0) = %q, Stack() = %q, want nothing paid or cast", tapped, permanentNames(g, 0), names(g, g.Stack()))
	}
	for range 4 {
		engine.AddMana(g, 0, engine.ColorGreen)
	}
	if err := g.CastSpell(0, order, naming(courser)); err != nil {
		t.Errorf("CastSpell(0, Savage Order) with {G}{G}{G}{G} in the pool, the Advocate untapped, returned unexpected error: %v", err)
	}
}

// bankruptInBlood is Bankrupt in Blood: "As an additional cost to cast this spell, sacrifice two creatures. Draw three cards".
func bankruptInBlood() *model.OracleCard {
	return model.Sorcery(model.CopiableValues{
		Name: "Bankrupt in Blood", ManaCost: model.ManaCost{Generic: 1, Symbols: model.Mana{model.ColorBlack: 1}},
		AdditionalCost: model.Cost{SacrificeN: model.SacrificeCost{N: 2, Filter: &model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeCreature)}}},
		Abilities:      []model.Ability{model.SpellAbility{Effect: model.Do(func(ctx model.Ctx) { ctx.Draw(3, ctx.You()) })}},
	})
}

// TestRule118_8_ASpellCastDuringAResolutionHasItsTwoCreaturesSacrificed checks 118.8, 601.2b, 702.85a: Bankrupt in Blood, cast by cascade, has its controller name two of their creatures, in one choice of what to sacrifice;
// with one creature, its additional cost can't be paid, so it isn't cast and nothing is asked or sacrificed.
func TestRule118_8_ASpellCastDuringAResolutionHasItsTwoCreaturesSacrificed(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name      string
		creatures int
		wantStack []string
		wantLeft  int // of the creatures
		wantAsked int
	}{
		{name: "three_creatures", creatures: 3, wantStack: []string{bloodbraid, "Bankrupt in Blood"}, wantLeft: 1, wantAsked: 1},
		{name: "one_creature", creatures: 1, wantStack: []string{bloodbraid}, wantLeft: 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			asked := 0
			g := newPlayerGame(t, 0, picker{pick: func(_ *engine.Game, c engine.Choice) []int {
				if c.Purpose.Action == model.ActionSacrifice && c.Least == 2 && c.Most == 2 {
					asked++
				}
				return nil
			}}, bankruptInBlood())
			engine.PutOnTopOfLibrary(g, 0, "Bankrupt in Blood")
			for range tc.creatures {
				engine.PutOntoBattlefield(g, 0, bears)
			}
			mustCastWith(t, g, 0, bloodbraid, engine.CastChoices{}, engine.ColorRed, engine.ColorGreen, engine.ColorColorless, engine.ColorColorless)
			passAll(g) // the cascade trigger resolves

			if got := names(g, g.Stack()); !slices.Equal(got, tc.wantStack) {
				t.Errorf("Stack() = %q, want %q", got, tc.wantStack)
			}
			if got := len(g.Permanents(0)); got != tc.wantLeft || asked != tc.wantAsked {
				t.Errorf("Permanents(0) = %q after %d choices of two creatures to sacrifice, want %d left after %d", permanentNames(g, 0), asked, tc.wantLeft, tc.wantAsked)
			}
		})
	}
}

// TestRule601_2h_APermanentTappedForItsOwnAbilityMayBeTheOneSacrificed checks 601.2h, 701.21a: Kavaron, Memorial World's "{1}{R}, {T}, Sacrifice a land" may sacrifice Kavaron itself, as it is tapped before it is sacrificed:
// the two parts ask different things of it, unlike two that would both tap it.
func TestRule601_2h_APermanentTappedForItsOwnAbilityMayBeTheOneSacrificed(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	kavaron := engine.PutOntoBattlefield(g, 0, "Kavaron, Memorial World")
	engine.PutCounters(g, kavaron, engine.CounterKindCharge, 12)
	abilities := activations(g, kavaron)
	engine.AddMana(g, 0, engine.ColorRed)
	engine.AddMana(g, 0, engine.ColorRed)

	if err := g.ActivateAbility(0, kavaron, abilities[len(abilities)-1], naming(kavaron)); err != nil {
		t.Fatalf("ActivateAbility(0, Kavaron, Memorial World) sacrificing itself returned unexpected error: %v", err)
	}
	if controls(g, 0, kavaron) {
		t.Errorf("Permanents(0) = %q, want Kavaron sacrificed", permanentNames(g, 0))
	}
	if got, _ := g.Object(kavaron); !got.Tapped {
		t.Errorf("Kavaron as it last existed is untapped, want tapped for the {T} of its cost")
	}
}

// isNamed is the part of a filter that says "named [name]" (201.2).
func isNamed(name string) func(model.View, model.Object) bool {
	return func(_ model.View, o model.Object) bool { return o.Name == name }
}

// kyscuDrake is Kyscu Drake: "Sacrifice this creature and a creature named Spitting Drake: Search your library for a card named Viashivan Dragon, put that card onto the battlefield, then shuffle".
func kyscuDrake() *model.OracleCard {
	return model.PartlyWired(model.Permanent(model.CopiableValues{
		Name: "Kyscu Drake", ManaCost: model.ManaCost{Generic: 3, Symbols: model.Mana{model.ColorGreen: 1}},
		Types: model.NewTypeSet(model.CardTypeCreature), Subtypes: model.ListOf("Drake"), Power: 2, Toughness: 2, Keywords: model.NewKeywordSet(model.KeywordFlying),
		Abilities: []model.Ability{model.ActivatedAbility{
			Cost:   model.Cost{SacrificeSelf: true, SacrificeN: model.SacrificeCost{N: 1, Filter: &model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeCreature), Where: isNamed("Spitting Drake")}}},
			Effect: model.Do(func(ctx model.Ctx) { ctx.Shuffle(ctx.You()) }),
		}},
	}), "the search for Viashivan Dragon and its {G} ability, which the tests don't read")
}

// spittingDrake is Spitting Drake, a 2/2 with flying.
func spittingDrake() *model.OracleCard {
	return model.PartlyWired(model.Permanent(model.CopiableValues{
		Name: "Spitting Drake", ManaCost: model.ManaCost{Generic: 3, Symbols: model.Mana{model.ColorRed: 1}},
		Types: model.NewTypeSet(model.CardTypeCreature), Subtypes: model.ListOf("Drake"), Power: 2, Toughness: 2, Keywords: model.NewKeywordSet(model.KeywordFlying),
	}), "its {R} ability, which the tests don't read")
}

// TestRule603_2c_ASourceSacrificedWithAnotherCreatureDiesWithIt checks 603.2c, 701.21a: "Sacrifice this creature and a creature named Spitting Drake" is one instruction, so that the two creatures die at once
// and Vengeful Townsfolk's "Whenever one or more other creatures you control die" triggers once.
func TestRule603_2c_ASourceSacrificedWithAnotherCreatureDiesWithIt(t *testing.T) {
	t.Parallel()

	g, ids := newNamedCostGame(t, []*model.OracleCard{kyscuDrake(), spittingDrake()}, "Kyscu Drake", "Spitting Drake", "Vengeful Townsfolk")
	kyscu, spitting, townsfolk := ids[0], ids[1], ids[2]

	if err := g.ActivateAbility(0, kyscu, 0, naming(spitting)); err != nil {
		t.Fatalf("ActivateAbility(0, Kyscu Drake) returned unexpected error: %v", err)
	}
	if controls(g, 0, kyscu) || controls(g, 0, spitting) {
		t.Fatalf("Permanents(0) = %q, want both Drakes sacrificed", permanentNames(g, 0))
	}
	mustResolveStack(t, g)
	if got := g.Counters(townsfolk, engine.CounterKindPlusOnePlusOne); got != 1 {
		t.Errorf("+1/+1 counters on Vengeful Townsfolk = %d, want 1: the two Drakes died at once", got)
	}
}

// TestRule601_2h_ASpellWithAnIllegalPermanentToSacrificeIsRefusedAtThePayment checks 601.2h, 118.3: the creature another player controls can't pay Embrace Oblivion's additional cost (701.21a),
// and the refusal is one of the payment, as for any part of a cost that can't be paid.
func TestRule601_2h_ASpellWithAnIllegalPermanentToSacrificeIsRefusedAtThePayment(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	theirs := engine.PutOntoBattlefield(g, 1, "Grizzly Bears")
	spell := engine.PutInHand(g, 0, "Embrace Oblivion")[0]
	engine.AddMana(g, 0, engine.ColorBlack)

	err := g.CastSpell(0, spell, engine.CastChoices{Targets: oneEach(engine.TargetObject(theirs)), Paid: []engine.ObjectID{theirs}})

	wantStage(t, err, engine.CastStagePayment, engine.ErrIllegalPaid)
}

// TestRule602_2b_ThePermanentsListedToTapAreThoseThatPayWithTheValueOfXAnnounced checks 602.2b, 107.3a: for "{X}, Tap an untapped creature you control", ActivationOptions lists Grizzly Bears
// with X = 0, and none with X = 1 and no mana to pay it, as the cost can't then be paid.
func TestRule602_2b_ThePermanentsListedToTapAreThoseThatPayWithTheValueOfXAnnounced(t *testing.T) {
	t.Parallel()

	banner := model.Permanent(model.CopiableValues{
		Name: "Rallying Banner", Types: model.NewTypeSet(model.CardTypeArtifact),
		Abilities: []model.Ability{model.ActivatedAbility{
			Cost:   model.Cost{Mana: model.ManaCost{X: 1}, TapUntapped: &model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeCreature), Controller: model.You()}},
			Effect: model.Do(func(model.Ctx) {}),
		}},
	})
	g, ids := newNamedCostGame(t, []*model.OracleCard{banner}, "Rallying Banner", "Grizzly Bears")

	for x, want := range [][]engine.ObjectID{ids[1:], nil} {
		if got := g.ActivationOptions(0, ids[0], 0, engine.CastChoices{X: x}).Paid; !slices.Equal(got, want) {
			t.Errorf("ActivationOptions(0, Rallying Banner).Paid with X = %d = %q, want %q", x, names(g, got), names(g, want))
		}
	}
}

// selesnyaEvangel is Selesnya Evangel: "{1}, {T}, Tap an untapped creature you control: Create a 1/1 green Saproling creature token".
func selesnyaEvangel() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name: "Selesnya Evangel", ManaCost: model.ManaCost{Symbols: model.Mana{model.ColorGreen: 1, model.ColorWhite: 1}},
		Types: model.NewTypeSet(model.CardTypeCreature), Subtypes: model.ListOf("Elf", "Shaman"), Power: 1, Toughness: 2,
		Abilities: []model.Ability{model.ActivatedAbility{
			Cost: model.Cost{Mana: model.Generic(1), Tap: true, TapUntapped: &model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeCreature), Controller: model.You()}},
			Effect: model.Do(func(ctx model.Ctx) {
				ctx.CreateTokens(model.Permanent(model.CopiableValues{
					Name: "Saproling Token", Types: model.NewTypeSet(model.CardTypeCreature), Subtypes: model.ListOf("Saproling"), ColorIndicator: model.NewColors(model.ColorGreen), Power: 1, Toughness: 1,
				}), 1)
			}),
		}},
	})
}

// TestRule107_5_APermanentTappedForItsOwnTapSymbolIsNotAlsoTheUntappedCreatureToTap checks 107.5, 118.3: Selesnya Evangel's "{1}, {T}, Tap an untapped creature you control" taps two creatures,
// as the Evangel, tapped for the {T}, can't be tapped again for the rest of the cost, though she is a creature her controller controls.
func TestRule107_5_APermanentTappedForItsOwnTapSymbolIsNotAlsoTheUntappedCreatureToTap(t *testing.T) {
	t.Parallel()

	g, ids := newNamedCostGame(t, []*model.OracleCard{selesnyaEvangel()}, "Selesnya Evangel", "Forest")
	evangel := ids[0]

	if offered(g, 0, evangel)[0].Payable {
		t.Errorf("Actions(0) lists Selesnya Evangel's ability payable without another creature, want not")
	}
	if err := g.ActivateAbility(0, evangel, 0, naming(evangel)); !errors.Is(err, engine.ErrIllegalPaid) {
		t.Fatalf("ActivateAbility(0, Selesnya Evangel) tapping herself twice error = %v, want %v", err, engine.ErrIllegalPaid)
	}
	bears := engine.PutOntoBattlefield(g, 0, "Grizzly Bears") // summoning sick, which doesn't matter for the creature tapped without {T} (302.6)
	if err := g.ActivateAbility(0, evangel, 0, naming(bears)); err != nil {
		t.Fatalf("ActivateAbility(0, Selesnya Evangel) tapping Grizzly Bears returned unexpected error: %v", err)
	}
	for _, id := range []engine.ObjectID{evangel, bears} {
		if tapped, _ := g.IsTapped(id); !tapped {
			t.Errorf("IsTapped(%s) = false, want true", g.Name(id))
		}
	}
}

// drownerOfSecrets is Drowner of Secrets: "Tap an untapped Merfolk you control: Target player mills a card".
func drownerOfSecrets() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name: "Drowner of Secrets", ManaCost: model.ManaCost{Generic: 2, Symbols: model.Mana{model.ColorBlue: 1}},
		Types: model.NewTypeSet(model.CardTypeCreature), Subtypes: model.ListOf("Merfolk", "Wizard"), Power: 1, Toughness: 3,
		Abilities: []model.Ability{model.ActivatedAbility{
			Cost:   model.Cost{TapUntapped: &model.ObjectFilter{Subtypes: model.ListOf("Merfolk")}},
			Effect: model.On(model.TargetAPlayer(), func(ctx model.Ctx, players []model.PlayerID) { ctx.Mill(1, players...) }),
		}},
	})
}

// TestRule302_6_ASourceWithoutATapSymbolMayBeTheCreatureToTap checks 118.3, 302.6: Drowner of Secrets' "Tap an untapped Merfolk you control" has no {T}, so the Drowner is a Merfolk to tap for it,
// summoning sick or not, and another player's Merfolk isn't.
func TestRule302_6_ASourceWithoutATapSymbolMayBeTheCreatureToTap(t *testing.T) {
	t.Parallel()

	g := newPlayerGame(t, 0, nil, drownerOfSecrets())
	drowner := engine.PutOntoBattlefield(g, 0, "Drowner of Secrets")
	theirs := engine.PutOntoBattlefield(g, 1, "Drowner of Secrets")

	if err := g.ActivateAbility(0, drowner, 0, engine.CastChoices{Targets: oneEach(engine.TargetPlayer(1)), Paid: []engine.ObjectID{theirs}}); !errors.Is(err, engine.ErrIllegalPaid) {
		t.Fatalf("ActivateAbility(0, Drowner of Secrets) tapping another player's Merfolk = %v, want %v", err, engine.ErrIllegalPaid)
	}
	if err := g.ActivateAbility(0, drowner, 0, engine.CastChoices{Targets: oneEach(engine.TargetPlayer(1)), Paid: []engine.ObjectID{drowner}}); err != nil {
		t.Fatalf("ActivateAbility(0, Drowner of Secrets) tapping itself returned unexpected error: %v", err)
	}
	if tapped, _ := g.IsTapped(drowner); !tapped {
		t.Errorf("IsTapped(Drowner of Secrets) = false, want true")
	}
}

// greatHallOfStarnheim is Great Hall of Starnheim: "{W}{W}{B}, {T}, Sacrifice this land and a creature you control: Create a 4/4 white Angel Warrior creature token with flying and vigilance.
// Activate only as a sorcery".
func greatHallOfStarnheim() *model.OracleCard {
	return model.PartlyWired(model.Permanent(model.CopiableValues{
		Name: "Great Hall of Starnheim", Types: model.NewTypeSet(model.CardTypeLand),
		Abilities: []model.Ability{
			model.AddsMana(model.Mana{model.ColorBlack: 1}),
			model.ActivatedAbility{
				Cost: model.Cost{
					Mana: model.ManaCost{Symbols: model.Mana{model.ColorWhite: 2, model.ColorBlack: 1}}, Tap: true, SacrificeSelf: true,
					SacrificeN: model.SacrificeCost{N: 1, Filter: &model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeCreature)}},
				},
				SorcerySpeed: true,
				Effect:       model.Do(func(ctx model.Ctx) { ctx.Draw(0, ctx.You()) }),
			},
		},
	}), "that it enters tapped, and the Angel Warrior token, which the test doesn't read")
}

// naturesRevolt is Nature's Revolt: "All lands are 2/2 creatures that are still lands".
func naturesRevolt() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name: "Nature's Revolt", ManaCost: model.ManaCost{Generic: 3, Symbols: model.Mana{model.ColorGreen: 2}}, Types: model.NewTypeSet(model.CardTypeEnchantment),
		Abilities: []model.Ability{model.Static{Effect: model.Continuous{
			Objects: model.Matching{Filter: model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeLand)}},
			Mods:    []model.Mod{model.AddTypes{Types: model.NewTypeSet(model.CardTypeCreature)}, model.SetPT{PT: model.Fixed(model.PT{Power: 2, Toughness: 2})}},
		}}},
	})
}

// TestRule118_3_ASourceSacrificedForACostIsNotAlsoTheCreatureToSacrifice checks 118.3, 701.21a: under Nature's Revolt, Great Hall of Starnheim is a creature its controller controls, but "Sacrifice this land and a creature you control"
// asks for two permanents: sacrificing the Hall for both would pay half of it, and partial payments aren't allowed (601.2h).
func TestRule118_3_ASourceSacrificedForACostIsNotAlsoTheCreatureToSacrifice(t *testing.T) {
	t.Parallel()

	g, ids := newNamedCostGame(t, []*model.OracleCard{greatHallOfStarnheim(), naturesRevolt()}, "Great Hall of Starnheim", "Nature's Revolt")
	hall := ids[0]
	for _, c := range []engine.Color{engine.ColorWhite, engine.ColorWhite, engine.ColorBlack} {
		engine.AddMana(g, 0, c)
	}

	if offered(g, 0, hall)[1].Payable {
		t.Errorf("Actions(0) lists Great Hall of Starnheim's ability payable without another creature, want not")
	}
	if err := g.ActivateAbility(0, hall, 1, naming(hall)); !errors.Is(err, engine.ErrIllegalPaid) {
		t.Fatalf("ActivateAbility(0, Great Hall of Starnheim) sacrificing itself twice error = %v, want %v", err, engine.ErrIllegalPaid)
	}
	bears := engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
	if err := g.ActivateAbility(0, hall, 1, naming(bears)); err != nil {
		t.Fatalf("ActivateAbility(0, Great Hall of Starnheim) sacrificing Grizzly Bears returned unexpected error: %v", err)
	}
	if controls(g, 0, hall) || controls(g, 0, bears) {
		t.Errorf("Permanents(0) = %q, want Great Hall of Starnheim and Grizzly Bears sacrificed", permanentNames(g, 0))
	}
}
