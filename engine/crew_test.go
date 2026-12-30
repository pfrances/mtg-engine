package engine_test

// Crew (702.122).

import (
	"errors"
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/engine/choices"
	"mtg-engine/model"
)

const (
	caravan = "Cultivator's Caravan"
	rats    = "Typhoid Rats"
	giant   = "Hill Giant"
	// caravanCrew is the index of the Caravan's crew ability, after its mana ability.
	caravanCrew = 1
)

// sensoryDeprivation is Sensory Deprivation: "Enchant creature. Enchanted creature gets -3/-0.".
func sensoryDeprivation() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name: "Sensory Deprivation", ManaCost: model.ManaCost{Symbols: model.Mana{model.ColorBlue: 1}},
		Types: model.NewTypeSet(model.CardTypeEnchantment), Subtypes: model.ListOf(model.SubtypeAura),
		Enchant:   &model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeCreature)},
		Abilities: []model.Ability{model.Static{Effect: model.Continuous{Objects: model.Matching{Filter: model.ObjectFilter{AttachedToSource: true}}, Mods: []model.Mod{model.ModifyPT{PT: model.Fixed(model.PT{Power: -3})}}}}},
	})
}

// paradiseDruid is Paradise Druid: "This creature has hexproof as long as it's untapped. {T}: Add one mana of any color.".
func paradiseDruid() *model.OracleCard {
	untapped := model.ObjectFilter{This: true, Where: func(_ model.View, o model.Object) bool { return !o.Tapped }}
	return model.Permanent(model.CopiableValues{
		Name: "Paradise Druid", ManaCost: model.ManaCost{Generic: 1, Symbols: model.Mana{model.ColorGreen: 1}},
		Types: model.NewTypeSet(model.CardTypeCreature), Subtypes: model.ListOf("Elf", "Druid"), Power: 2, Toughness: 1,
		Abilities: []model.Ability{
			model.Static{Effect: model.Continuous{Objects: model.Matching{Filter: untapped}, Mods: []model.Mod{model.AddKeywords{Keywords: model.NewKeywordSet(model.KeywordHexproof)}}}},
			model.ManaAbility{Cost: model.Cost{Tap: true}, Kind: model.ManaAbilityKindAnyColor},
		},
	})
}

// isCreature reports whether the object is a creature now.
func isCreature(g *engine.Game, id model.ObjectID) bool {
	return engine.HasType(g, id, model.CardTypeCreature)
}

// crewing returns the choices of a crew ability crewed by the creatures.
func crewing(ids ...model.ObjectID) engine.CastChoices { return engine.CastChoices{Paid: ids} }

// TestRule702_122a_CrewTapsCreaturesWithTotalPowerNOrGreater checks 702.122a, 107.1c: crew 3 is paid by creatures of total power 3 or more, more of them than needed too, and by none of less.
func TestRule702_122a_CrewTapsCreaturesWithTotalPowerNOrGreater(t *testing.T) {
	t.Parallel()

	for _, c := range []struct {
		name      string
		creatures []string
		want      error
	}{
		{name: "a power of 3", creatures: []string{giant}},
		{name: "powers adding up to 3", creatures: []string{"Grizzly Bears", rats}},
		{name: "more than needed", creatures: []string{giant, "Grizzly Bears", rats}},
		{name: "a power of 2", creatures: []string{"Grizzly Bears"}, want: engine.ErrIllegalPaid},
		{name: "none", want: engine.ErrIllegalPaid},
	} {
		g, ids := newNamedCostGame(t, nil, append([]string{caravan}, c.creatures...)...)
		vehicle, crew := ids[0], ids[1:]

		err := g.ActivateAbility(0, vehicle, caravanCrew, crewing(crew...))

		if !errors.Is(err, c.want) {
			t.Errorf("%s: ActivateAbility(0, Cultivator's Caravan) = %v, want %v", c.name, err, c.want)
		}
		if c.want != nil {
			continue
		}
		resolveStack(t, g)
		for _, id := range crew {
			if tapped, _ := g.IsTapped(id); !tapped {
				t.Errorf("%s: IsTapped(%s) = false, want true", c.name, g.Name(id))
			}
		}
		if !isCreature(g, vehicle) || !engine.HasType(g, vehicle, model.CardTypeArtifact) {
			t.Errorf("%s: the Caravan is no artifact creature once crewed", c.name)
		}
		wantPT(t, g, vehicle, 5, 5)
		mustPassUntil(t, g, 1+g.PlayerCount()+1, model.StepUpkeep)
		if isCreature(g, vehicle) {
			t.Errorf("%s: the Caravan is still a creature on the next turn, want until end of turn", c.name)
		}
	}
}

// TestRule702_122a_AVehicleIsCrewedByOtherUntappedCreaturesItsControllerControls checks 702.122a, 118.3: a crewed Vehicle doesn't crew itself again, and neither a tapped creature
// nor an opponent's crews it.
func TestRule702_122a_AVehicleIsCrewedByOtherUntappedCreaturesItsControllerControls(t *testing.T) {
	t.Parallel()

	g, ids := newNamedCostGame(t, nil, caravan, giant, giant)
	vehicle, first, second := ids[0], ids[1], ids[2]
	theirs := engine.PutOntoBattlefield(g, 1, giant)
	if err := g.ActivateAbility(0, vehicle, caravanCrew, crewing(first)); err != nil {
		t.Fatalf("ActivateAbility(0, Cultivator's Caravan) returned unexpected error: %v", err)
	}
	resolveStack(t, g)

	for name, named := range map[string]model.ObjectID{"itself": vehicle, "a tapped creature": first, "an opponent's creature": theirs} {
		if err := g.ActivateAbility(0, vehicle, caravanCrew, crewing(named)); !errors.Is(err, engine.ErrIllegalPaid) {
			t.Errorf("ActivateAbility(0, Cultivator's Caravan) crewed by %s = %v, want %v", name, err, engine.ErrIllegalPaid)
		}
	}
	if got := g.ActivationOptions(0, vehicle, engine.AbilityAt(g, vehicle, caravanCrew), engine.CastChoices{}).Paid; !slices.Equal(got, []model.ObjectID{second}) {
		t.Errorf("Paid = %v, want the untapped Hill Giant %d alone", got, second)
	}
}

// TestRule107_1b_ACreatureOfNegativePowerLowersTheTotal checks 107.1b, 107.1c, 702.122a: Grizzly Bears with -3/-0 has a power of -1, which counts against the total of those that crew,
// and may be tapped with them.
func TestRule107_1b_ACreatureOfNegativePowerLowersTheTotal(t *testing.T) {
	t.Parallel()

	g, ids := newNamedCostGame(t, []*model.OracleCard{sensoryDeprivation()}, caravan, giant, "Grizzly Bears", rats)
	vehicle, hill, bear, rat := ids[0], ids[1], ids[2], ids[3]
	aura := engine.PutInHand(g, 0, "Sensory Deprivation")[0]
	engine.AddMana(g, 0, model.ColorBlue)
	if err := g.CastSpell(0, aura, engine.CastChoices{Targets: oneEach(model.TargetObject(bear))}); err != nil {
		t.Fatalf("CastSpell(0, Sensory Deprivation) returned unexpected error: %v", err)
	}
	resolveStack(t, g)

	if err := g.ActivateAbility(0, vehicle, caravanCrew, crewing(hill, bear)); !errors.Is(err, engine.ErrIllegalPaid) {
		t.Errorf("crewed by a 3 and a -1 = %v, want %v", err, engine.ErrIllegalPaid)
	}
	if got := g.ActivationOptions(0, vehicle, engine.AbilityAt(g, vehicle, caravanCrew), engine.CastChoices{}).Paid; !slices.Contains(got, bear) {
		t.Errorf("Paid = %v, want Grizzly Bears among them: any number of creatures may be tapped", got)
	}
	if err := g.ActivateAbility(0, vehicle, caravanCrew, crewing(hill, bear, rat)); err != nil {
		t.Errorf("crewed by a 3, a -1 and a 1 returned unexpected error: %v", err)
	}
}

// TestRule302_6_SummoningSickCreaturesCrewAndACrewedVehicleThatJustEnteredCantAttack checks 302.6: a creature that came under its controller's control this turn crews,
// and a Vehicle that did is crewed, but can't attack.
func TestRule302_6_SummoningSickCreaturesCrewAndACrewedVehicleThatJustEnteredCantAttack(t *testing.T) {
	t.Parallel()

	g, _ := newNamedCostGame(t, nil)
	cards := engine.PutInHand(g, 0, caravan, giant)
	for _, card := range []model.ObjectID{cards[1], cards[0]} {
		for range 3 {
			engine.AddMana(g, 0, model.ColorColorless)
		}
		engine.AddMana(g, 0, model.ColorRed)
		if err := g.CastSpell(0, card, engine.CastChoices{}); err != nil {
			t.Fatalf("CastSpell(0, %s) returned unexpected error: %v", g.Name(card), err)
		}
		resolveStack(t, g)
	}
	hill, vehicle := g.Permanents(0)[0], g.Permanents(0)[1]

	if err := g.ActivateAbility(0, vehicle, caravanCrew, crewing(hill)); err != nil {
		t.Fatalf("ActivateAbility(0, Cultivator's Caravan) returned unexpected error: %v", err)
	}
	resolveStack(t, g)

	if !isCreature(g, vehicle) {
		t.Fatalf("the Caravan is no creature once crewed")
	}
	mustPassUntil(t, g, 1+g.PlayerCount(), model.StepDeclareAttackers)
	if got := g.AttackOptions(0); slices.ContainsFunc(got, func(a model.Attack) bool { return a.Attacker == vehicle }) {
		t.Errorf("AttackOptions(0) = %v, want none of the Caravan, which entered this turn", got)
	}
}

// TestRule301_7b_AVehicleHasItsPrintedPowerAndToughnessOnlyAsACreature checks 208.3, 301.7a-b, 208.3a: Cultivator's Caravan, printed 5/5, has it as a card but no power or toughness
// as an uncrewed permanent, and crewed has 5/5 with the +1/+1 counter put on it before.
func TestRule301_7b_AVehicleHasItsPrintedPowerAndToughnessOnlyAsACreature(t *testing.T) {
	t.Parallel()

	g, ids := newNamedCostGame(t, nil, caravan, giant)
	vehicle := ids[0]
	engine.PutCounters(g, vehicle, model.CounterKindPlusOnePlusOne, 1)
	wantPT(t, g, vehicle, 0, 0)
	wantPT(t, g, engine.PutInHand(g, 0, caravan)[0], 5, 5)

	if err := g.ActivateAbility(0, vehicle, caravanCrew, crewing(ids[1])); err != nil {
		t.Fatalf("ActivateAbility(0, Cultivator's Caravan) returned unexpected error: %v", err)
	}
	resolveStack(t, g)

	wantPT(t, g, vehicle, 6, 6)
}

// TestRule707_2_ACopyOfAVehicleHasItsPrintedPowerAndToughnessOnceCrewed checks 707.2: Chameleon enters as a copy of a crewed Caravan, a Vehicle that isn't a creature,
// and is a 5/5 once crewed.
func TestRule707_2_ACopyOfAVehicleHasItsPrintedPowerAndToughnessOnceCrewed(t *testing.T) {
	t.Parallel()

	g, ids := newNamedCostGame(t, nil, caravan, giant, giant)
	if err := g.ActivateAbility(0, ids[0], caravanCrew, crewing(ids[1])); err != nil {
		t.Fatalf("ActivateAbility(0, Cultivator's Caravan) returned unexpected error: %v", err)
	}
	resolveStack(t, g)
	g.SetChooser(picker{pick: func(_ engine.PlayerView, c choices.Choice) []int {
		if i := slices.IndexFunc(c.Options, func(o choices.Option) bool { return o.Object == ids[0] }); i >= 0 {
			return []int{i}
		}
		return nil
	}})
	mustCastWithManaInPool(t, g, 0, chameleon, model.ColorBlue, model.ColorBlue, model.ColorBlue, model.ColorBlue)
	resolveStack(t, g)
	cp := g.Permanents(0)[len(g.Permanents(0))-1]

	if isCreature(g, cp) {
		t.Fatalf("the copy, %s of %v, is a creature before it is crewed", g.Name(cp), g.Permanents(0))
	}
	wantPT(t, g, cp, 0, 0)
	if err := g.ActivateAbility(0, cp, caravanCrew, crewing(ids[2])); err != nil {
		t.Fatalf("ActivateAbility(0, the copy) returned unexpected error: %v", err)
	}
	resolveStack(t, g)
	wantPT(t, g, cp, 5, 5)
}

// TestRule601_2g_ACreatureTappedForTheManaDoesntCrew checks 601.2g-h, 118.3, 302.6: under Suppression Field crew costs {2} more. A creature tapped for that mana isn't counted for the power,
// so the game offers none that the power needs, and one that isn't needed for the mana is counted; a summoning-sick one, which can't be tapped for mana, crews.
func TestRule601_2g_ACreatureTappedForTheManaDoesntCrew(t *testing.T) {
	t.Parallel()

	for _, c := range []struct {
		name  string
		board []string
		want  bool
		mana  []int // of the board, the permanents offered to be tapped for the mana
		crew  []int // of the board, the creatures that then crew
	}{
		{name: "the only crewer is needed for the mana", board: []string{"Paradise Druid", "Forest", giant}, want: true, mana: []int{0, 1}, crew: []int{2}},
		{name: "the crewer alone can give mana", board: []string{"Paradise Druid", "Paradise Druid", "Forest"}},
		{name: "a mana creature not needed for the mana crews", board: []string{"Paradise Druid", "Forest", "Forest", rats}, want: true, mana: []int{1, 2}, crew: []int{0, 3}},
	} {
		var offered []model.ObjectID
		chooser := picker{pick: func(_ engine.PlayerView, choice choices.Choice) []int {
			if choice.Purpose.Action == model.ActionActivateMana && offered == nil {
				for _, o := range choice.Options {
					offered = append(offered, o.Object)
				}
			}
			return nil
		}}
		g, ids := newNamedCostGame(t, []*model.OracleCard{paradiseDruid()}, append([]string{caravan, suppressionField}, c.board...)...)
		g.SetChooser(chooser)
		vehicle, board := ids[0], ids[2:]
		engine.Tap(g, vehicle) // crew doesn't tap it, but it would pay the {2} with its mana ability

		if got := payableAbility(g, 0, vehicle, caravanCrew); got != c.want {
			t.Errorf("%s: Payable = %t, want %t", c.name, got, c.want)
		}
		if !c.want {
			continue
		}
		paid := g.ActivationOptions(0, vehicle, engine.AbilityAt(g, vehicle, caravanCrew), engine.CastChoices{}).Paid
		if len(paid) == 0 {
			t.Fatalf("%s: Paid = none", c.name)
		}
		var crewers []model.ObjectID
		for _, i := range c.crew {
			crewers = append(crewers, board[i])
		}
		if err := g.ActivateAbility(0, vehicle, caravanCrew, crewing(crewers...)); err != nil {
			t.Errorf("%s: ActivateAbility returned unexpected error: %v", c.name, err)
		}
		var want []model.ObjectID
		for _, i := range c.mana {
			want = append(want, board[i])
		}
		slices.Sort(offered)
		if offered = slices.Compact(offered); !slices.Equal(offered, want) {
			t.Errorf("%s: mana sources offered = %v, want %v", c.name, offered, want)
		}
	}
}

// TestRule601_2g_ASummoningSickManaCreatureCrewsWithoutGivingItsMana checks 302.6, 601.2g: Paradise Druid that just arrived can't be tapped for mana, so it crews, two Forests paying the {2}.
func TestRule601_2g_ASummoningSickManaCreatureCrewsWithoutGivingItsMana(t *testing.T) {
	t.Parallel()

	g, ids := newNamedCostGame(t, []*model.OracleCard{paradiseDruid()}, caravan, suppressionField, "Grizzly Bears", "Forest", "Forest")
	card := engine.PutInHand(g, 0, "Paradise Druid")[0]
	engine.AddMana(g, 0, model.ColorGreen)
	engine.AddMana(g, 0, model.ColorColorless)
	if err := g.CastSpell(0, card, engine.CastChoices{}); err != nil {
		t.Fatalf("CastSpell(0, Paradise Druid) returned unexpected error: %v", err)
	}
	resolveStack(t, g)
	druid := g.Permanents(0)[len(g.Permanents(0))-1]

	if err := g.ActivateAbility(0, ids[0], caravanCrew, crewing(druid, ids[2])); err != nil {
		t.Errorf("crewed by the Druid and the Bears returned unexpected error: %v", err)
	}
}

// TestRule601_2g_APowerThatTappingForTheManaLowersIsCountedLower checks 601.2g-h: Juniper Order Advocate gives Grizzly Bears +1/+1 only while untapped. Under Suppression Field, with one Forest,
// the Advocate or the Bears must give mana: the Bears is then 2/2 or tapped, so crew 3 isn't payable. A second Forest leaves both untapped, and the Bears crews.
func TestRule601_2g_APowerThatTappingForTheManaLowersIsCountedLower(t *testing.T) {
	t.Parallel()

	for _, c := range []struct {
		forests int
		want    bool
	}{{forests: 1}, {forests: 2, want: true}} {
		board := append([]string{caravan, suppressionField, "Juniper Order Advocate", "Grizzly Bears", "Cryptolith Rite"}, slices.Repeat([]string{"Forest"}, c.forests)...)
		g, ids := newNamedCostGame(t, []*model.OracleCard{juniperOrderAdvocate(), cryptolithRiteCard()}, board...)
		vehicle, bear := ids[0], ids[3]
		engine.Tap(g, vehicle)

		paid := g.ActivationOptions(0, vehicle, engine.AbilityAt(g, vehicle, caravanCrew), engine.CastChoices{}).Paid
		if got := payableAbility(g, 0, vehicle, caravanCrew); got != c.want || slices.Contains(paid, bear) != c.want {
			t.Errorf("%d Forests: Payable = %t, Paid = %v, want payable %t", c.forests, got, paid, c.want)
		}
	}
}

// TestRule602_2b_CreaturesThatLeaveTheManaUnpayableAreRefusedAndNothingIsDone checks 602.2b, 601.2, 734.1: a player may name creatures that leave the mana unpayable, the activation then being refused,
// with nothing tapped and the ability not on the stack.
func TestRule602_2b_CreaturesThatLeaveTheManaUnpayableAreRefusedAndNothingIsDone(t *testing.T) {
	t.Parallel()

	g, ids := newNamedCostGame(t, []*model.OracleCard{paradiseDruid()}, caravan, suppressionField, "Paradise Druid", "Paradise Druid", "Forest", rats)
	vehicle, first, second, forest := ids[0], ids[2], ids[3], ids[4]
	engine.Tap(g, vehicle) // or it would pay one of the {2}

	err := g.ActivateAbility(0, vehicle, caravanCrew, crewing(first, second))

	if !errors.Is(err, engine.ErrNotEnoughMana) {
		t.Errorf("crewed by both Druids = %v, want %v", err, engine.ErrNotEnoughMana)
	}
	for _, id := range []model.ObjectID{first, second, forest} {
		if tapped, _ := g.IsTapped(id); tapped {
			t.Errorf("IsTapped(%s) = true, want nothing tapped", g.Name(id))
		}
	}
	if len(g.Stack()) != 0 {
		t.Errorf("Stack() = %v, want empty", g.Stack())
	}
}

// TestRule702_122a_DefaultChooserCrewsWithCreaturesThatLeaveTheManaPayable checks 702.122a, 601.2g: under Suppression Field, the two Paradise Druids, the first options by power, would leave one mana for the {2};
// the options put first a set that leaves it payable, a Druid and the Rats, which the default chooser takes.
func TestRule702_122a_DefaultChooserCrewsWithCreaturesThatLeaveTheManaPayable(t *testing.T) {
	t.Parallel()

	var asked choices.Choice
	g, ids := newNamedCostGame(t, []*model.OracleCard{paradiseDruid()}, caravan, suppressionField, "Forest", "Paradise Druid", "Paradise Druid", rats)
	g.SetChooser(picker{pick: func(_ engine.PlayerView, c choices.Choice) []int {
		if c.LeastTotal > 0 {
			asked = c
		}
		return nil
	}})
	engine.Tap(g, ids[0]) // or it would pay one of the {2}
	i := slices.IndexFunc(g.Actions(0), func(a engine.Action) bool { return a.Kind == engine.ActionKindActivate && a.Object == ids[0] })

	if err := g.Perform(0, g.Actions(0)[i]); err != nil {
		t.Fatalf("Perform(0, crew) returned unexpected error: %v", err)
	}

	var numbers []int
	for _, o := range asked.Options {
		numbers = append(numbers, o.Number)
	}
	if asked.LeastTotal != 3 || asked.Least != 2 || asked.Most != 3 || !slices.Equal(numbers, []int{2, 1, 2}) {
		t.Errorf("asked LeastTotal %d, Least %d, Most %d, Numbers %v, want 3, 2, 3 and [2 1 2]", asked.LeastTotal, asked.Least, asked.Most, numbers)
	}
	if len(g.Stack()) != 1 {
		t.Errorf("Stack() = %v, want the crew ability", g.Stack())
	}
}

// TestRule702_122a_DefaultChooserCrewsWithCreaturesWhosePowerTappingForTheManaLowers checks 702.122a, 601.2g-h: Juniper Order Advocate gives two summoning-sick Grizzly Bears +1/+1 only while untapped.
// Under Suppression Field the {2} is the Forest's and the Advocate's mana, the Advocate given it by Cryptolith Rite, so each Bears counts for 2, and the default chooser takes both.
func TestRule702_122a_DefaultChooserCrewsWithCreaturesWhosePowerTappingForTheManaLowers(t *testing.T) {
	t.Parallel()

	g, ids := newNamedCostGame(t, []*model.OracleCard{juniperOrderAdvocate(), cryptolithRiteCard()}, caravan, suppressionField, "Juniper Order Advocate", "Cryptolith Rite", "Forest")
	engine.Tap(g, ids[0]) // or it would pay one of the {2}
	for range 2 {
		mustCastWithManaInPool(t, g, 0, "Grizzly Bears", model.ColorGreen, model.ColorColorless)
		resolveStack(t, g)
	}
	i := slices.IndexFunc(g.Actions(0), func(a engine.Action) bool {
		return a.Kind == engine.ActionKindActivate && a.Object == ids[0] && a.Payable
	})
	if i < 0 {
		t.Fatalf("Actions(0) = %+v, want a payable crew", g.Actions(0))
	}

	if err := g.Perform(0, g.Actions(0)[i]); err != nil {
		t.Errorf("Perform(0, crew) returned unexpected error: %v", err)
	}
}

// poweredByForests returns a 1/1 creature that has +2/+0 while some Forest is tapped, or while none is.
func poweredByForests(name string, whileTapped bool) *model.OracleCard {
	tappedForest := model.ObjectFilter{Subtypes: model.ListOf("Forest"), Where: func(_ model.View, o model.Object) bool { return o.Tapped }}
	itself := model.ObjectFilter{This: true, Where: func(v model.View, _ model.Object) bool { return (len(v.Permanents(tappedForest)) > 0) == whileTapped }}
	return model.Permanent(model.CopiableValues{
		Name: name, Types: model.NewTypeSet(model.CardTypeCreature), Power: 1, Toughness: 1,
		Abilities: []model.Ability{model.Static{Effect: model.Continuous{Objects: model.Matching{Filter: itself}, Mods: []model.Mod{model.ModifyPT{PT: model.Fixed(model.PT{Power: 2})}}}}},
	})
}

// TestRule601_2h_PowersThatRiseAndFallAsTheManaIsPaidAreEachCountedLower checks 601.2g-h: of two 1/1 creatures, one has +2/+0 while a Forest is tapped and the other while none is. Under Suppression Field
// they add up to 4 before and after the Forests are tapped, but each counts for its lower power, 1: the game lists crew 3 as not payable, and refuses it. 601.2h would let them pay, their total being 4
// as they are tapped: the engine leaves such a set out, which no known card makes.
func TestRule601_2h_PowersThatRiseAndFallAsTheManaIsPaidAreEachCountedLower(t *testing.T) {
	t.Parallel()

	const riser, faller = "Riser", "Faller"
	g, ids := newNamedCostGame(t, []*model.OracleCard{poweredByForests(riser, true), poweredByForests(faller, false)}, caravan, suppressionField, riser, faller, "Forest", "Forest")
	vehicle := ids[0]
	engine.Tap(g, vehicle)

	if slices.ContainsFunc(g.Actions(0), func(a engine.Action) bool {
		return a.Kind == engine.ActionKindActivate && a.Object == vehicle && a.Payable
	}) {
		t.Errorf("Actions(0) = %+v, want no payable crew", g.Actions(0))
	}
	if err := g.ActivateAbility(0, vehicle, caravanCrew, crewing(ids[2], ids[3])); !errors.Is(err, engine.ErrIllegalPaid) {
		t.Errorf("ActivateAbility(0, crew) = %v, want %v", err, engine.ErrIllegalPaid)
	}
}
