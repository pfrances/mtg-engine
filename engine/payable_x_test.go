package engine_test

import (
	"errors"
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestRule601_2f_TheValuesOfXThatCanBePaidMayHaveGaps checks 601.2b, 601.2f, 601.2h: with two Krosan Drovers, Walking Ballista ({X}{X}) of mana value 6 or greater costs {4} less,
// so with three Forests X may be 3, though not 2.
func TestRule601_2f_TheValuesOfXThatCanBePaidMayHaveGaps(t *testing.T) {
	t.Parallel()

	g := mustXStart(t, mustCatalog(t),
		[]string{"Walking Ballista"}, []string{"Forest", "Forest", "Forest", "Krosan Drover", "Krosan Drover"}, nil)
	ballista := g.Hand(0)[0]

	got := g.CastOptions(0, ballista, engine.CastChoices{}).X
	if want := []int{0, 1, 3}; !slices.Equal(got, want) {
		t.Errorf("CastOptions(0, Walking Ballista).X = %v, want %v", got, want)
	}
	for _, x := range got {
		if total, err := g.CastCost(0, ballista, engine.CastChoices{X: x}); err != nil || !total.Payable {
			t.Errorf("CastCost(X=%d) = %v, %v, want payable", x, total.Payable, err)
		}
	}
}

// TestRule601_3a_TheValuesOfXThatCanBePaidAreThoseAllowed checks 601.3a, 202.3e: against Void Winnower, Stroke of Genius ({X}{2}{U}) has an odd mana value only,
// so six Islands pay X 0 or 2.
func TestRule601_3a_TheValuesOfXThatCanBePaidAreThoseAllowed(t *testing.T) {
	t.Parallel()

	g := mustXStart(t, mustCatalog(t),
		[]string{"Stroke of Genius"}, slices.Repeat([]string{"Island"}, 6), []string{"Void Winnower"})

	got := g.CastOptions(0, g.Hand(0)[0], engine.CastChoices{}).X
	if want := []int{0, 2}; !slices.Equal(got, want) {
		t.Errorf("CastOptions(0, Stroke of Genius).X = %v, want %v", got, want)
	}
}

// TestRule601_2g_TheValuesOfXCountTheManaInThePoolAndOfEachSource checks 601.2g-h: Walking Ballista ({X}{X}) with two artifacts that each add two mana,
// and with two mana already in the pool.
func TestRule601_2g_TheValuesOfXCountTheManaInThePoolAndOfEachSource(t *testing.T) {
	t.Parallel()

	rock := model.Permanent(model.CopiableValues{
		Name: "Two-Mana Rock", Types: model.NewTypeSet(model.CardTypeArtifact),
		Abilities: []model.Ability{model.AddsMana(model.Mana{model.ColorColorless: 2})},
	})
	g := mustXStart(t, mustCatalog(t, rock), []string{"Walking Ballista"}, []string{"Two-Mana Rock", "Two-Mana Rock"}, nil)
	engine.SetLife(g, 0, 1) // the life total bounds X life alone
	got := g.CastOptions(0, g.Hand(0)[0], engine.CastChoices{}).X
	if want := []int{0, 1, 2}; !slices.Equal(got, want) {
		t.Errorf("CastOptions(0, Walking Ballista).X with two rocks = %v, want %v", got, want)
	}

	g = mustXStart(t, mustCatalog(t), []string{"Walking Ballista"}, nil, nil)
	engine.AddMana(g, 0, model.ColorColorless)
	engine.AddMana(g, 0, model.ColorColorless)
	got = g.CastOptions(0, g.Hand(0)[0], engine.CastChoices{}).X
	if want := []int{0, 1}; !slices.Equal(got, want) {
		t.Errorf("CastOptions(0, Walking Ballista).X with mana in the pool = %v, want %v", got, want)
	}
}

// TestRule119_4_TheValuesOfXCountTheDamageOfAManaAbility checks 119.4, 601.2g-h: Toxic Deluge pays X life, and Ancient Tomb, tapped for its {2}, deals 2 damage first,
// so X is at most what is left after it, unless Forests pay the {2}, which are then tapped rather than the Tomb, or for Spire of Industry's 1 life to be left beside X.
func TestRule119_4_TheValuesOfXCountTheDamageOfAManaAbility(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name  string
		life  int
		lands []string
		xs    []int
		left  int // once cast with the greatest of xs
	}{
		{name: "the damage and X take the whole life total", life: 4, lands: []string{"Swamp", "Ancient Tomb"}, xs: []int{0, 1, 2}},
		{name: "one life less", life: 3, lands: []string{"Swamp", "Ancient Tomb"}, xs: []int{0, 1}},
		{name: "beside lands without damage", life: 4, lands: []string{"Swamp", "Ancient Tomb", "Forest", "Forest"}, xs: []int{0, 1, 2, 3, 4}},
		{name: "beside a land that costs life", life: 5, lands: []string{"Ancient Tomb", "Spire of Industry", porcelainLegionnaire, "Forest", "Forest"}, xs: []int{0, 1, 2, 3, 4}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			g := mustXStart(t, mustCatalog(t), []string{"Toxic Deluge"}, tc.lands, nil)
			engine.SetLife(g, 0, tc.life)
			deluge := g.Hand(0)[0]
			most := tc.xs[len(tc.xs)-1]

			if got := g.CastOptions(0, deluge, engine.CastChoices{}).X; !slices.Equal(got, tc.xs) {
				t.Errorf("CastOptions(0, Toxic Deluge).X = %v, want %v", got, tc.xs)
			}
			if err := g.CastSpell(0, deluge, engine.CastChoices{X: most + 1}); !errors.Is(err, engine.ErrNotEnoughLife) {
				t.Errorf("CastSpell(0, Toxic Deluge, X=%d) error = %v, want %v", most+1, err, engine.ErrNotEnoughLife)
			}
			if err := g.CastSpell(0, deluge, engine.CastChoices{X: most}); err != nil {
				t.Fatalf("CastSpell(0, Toxic Deluge, X=%d) returned unexpected error: %v", most, err)
			}
			if got := g.Life(0); got != tc.left {
				t.Errorf("Life(0) = %d, want %d", got, tc.left)
			}
		})
	}
}

// TestRule601_2f_AnIncreaseThatDoesntCoverTheSpellTakesNoValueOfX checks 601.2f: a tax on noncreature spells leaves Walking Ballista's values of X.
func TestRule601_2f_AnIncreaseThatDoesntCoverTheSpellTakesNoValueOfX(t *testing.T) {
	t.Parallel()

	tax := model.Permanent(model.CopiableValues{
		Name: "Test Tax", Types: model.NewTypeSet(model.CardTypeArtifact),
		Abilities: []model.Ability{model.Static{Effect: model.Continuous{Rules: []model.ScopedRulesMod{{Mod: model.CostMore(1, func(_ model.View, c model.AnnouncedCasting) bool {
			return !c.Spell.Types.Has(model.CardTypeCreature)
		})}}}}},
	})
	g := mustXStart(t, mustCatalog(t, tax), []string{"Walking Ballista"}, []string{"Forest", "Forest", "Forest", "Forest", "Test Tax"}, nil)

	got := g.CastOptions(0, g.Hand(0)[0], engine.CastChoices{}).X
	if want := []int{0, 1, 2}; !slices.Equal(got, want) {
		t.Errorf("CastOptions(0, Walking Ballista).X = %v, want %v", got, want)
	}
}

// TestRule601_3_TheValuesOfXAreThoseOfEveryPermissionThatAllowsTheCast checks 601.3, 601.3a: Walking Ballista in the graveyard, which one permission lets its owner cast
// with mana value 2 or greater and another with mana value 2 or less, may be cast with each value of X either allows, and with those of the one named.
func TestRule601_3_TheValuesOfXAreThoseOfEveryPermissionThatAllowsTheCast(t *testing.T) {
	t.Parallel()

	permitting := func(name string, values model.Numbers) *model.OracleCard {
		return model.Permanent(model.CopiableValues{
			Name: name, Types: model.NewTypeSet(model.CardTypeArtifact),
			Abilities: []model.Ability{model.Static{Effect: model.Continuous{Rules: []model.ScopedRulesMod{{Mod: model.CastPermission{
				From: model.ZoneGraveyard, ManaValue: model.Always(values), Spells: func(model.View, model.Casting) bool { return true },
			}}}}}},
		})
	}
	catalog := mustCatalog(t, permitting("At Least Two", model.AtLeast(2)), permitting("At Most Two", model.AtMost(2)))
	s := startAt(model.StepPrecombatMain)
	for _, name := range []string{"Forest", "Forest", "Forest", "Forest", "At Least Two", "At Most Two"} {
		s.Battlefield = append(s.Battlefield, engine.Permanent{Card: name})
	}
	s.Players[0].Graveyard = []string{"Walking Ballista"}
	g := mustStartAt(t, engine.Config{Catalog: catalog}, s)
	ballista := g.Graveyard(0)[0]

	got := g.CastOptions(0, ballista, engine.CastChoices{}).X
	if want := []int{0, 1, 2}; !slices.Equal(got, want) {
		t.Errorf("CastOptions(0, Walking Ballista).X = %v, want %v", got, want)
	}
	named := 0
	for _, a := range g.Actions(0) {
		if a.Object != ballista {
			continue
		}
		if got := g.CastOptions(0, ballista, engine.CastChoices{Proposal: a.Proposal}).X; slices.Contains(got, 0) {
			named++
			if want := []int{0, 1}; !slices.Equal(got, want) {
				t.Errorf("CastOptions(0, Walking Ballista through mana value 2 or less).X = %v, want %v", got, want)
			}
		}
	}
	if named != 1 {
		t.Fatalf("Actions(0) lists %d ways to cast Walking Ballista with X 0, want 1", named)
	}
}

// TestRule118_7_TheCardsOwnReductionRaisesTheValuesOfX checks 118.7, 601.2f: an {X}{G} spell that costs {2} less itself is paid with three Forests up to X 4.
func TestRule118_7_TheCardsOwnReductionRaisesTheValuesOfX(t *testing.T) {
	t.Parallel()

	cheap := model.Permanent(model.CopiableValues{
		Name: "Cheap X", Types: model.NewTypeSet(model.CardTypeCreature), Toughness: 1, ManaCost: model.ManaCost{X: 1, Symbols: model.Mana{model.ColorGreen: 1}},
		Cast: model.CostsLessIf(2, func(model.View, model.AnnouncedCasting) bool { return true }),
	})
	g := mustXStart(t, mustCatalog(t, cheap), []string{"Cheap X"}, []string{"Forest", "Forest", "Forest"}, nil)

	got := g.CastOptions(0, g.Hand(0)[0], engine.CastChoices{}).X
	if want := []int{0, 1, 2, 3, 4}; !slices.Equal(got, want) {
		t.Errorf("CastOptions(0, Cheap X).X = %v, want %v", got, want)
	}
}

// TestRule119_4_TheValuesOfXLifeGoUpToTheLifeTotal checks 119.4, 107.3a: Toxic Deluge's X life, its mana cost aside; none with too little mana for it,
// and 0 alone for a player at less than 0 life.
func TestRule119_4_TheValuesOfXLifeGoUpToTheLifeTotal(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		life   int
		swamps int
		want   []int
	}{
		{name: "five_life", life: 5, swamps: 3, want: []int{0, 1, 2, 3, 4, 5}},
		{name: "too_little_mana", life: 5, swamps: 2, want: nil},
		{name: "less_than_no_life", life: -1, swamps: 3, want: []int{0}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			g := mustXStart(t, mustCatalog(t), []string{"Toxic Deluge"}, slices.Repeat([]string{"Swamp"}, tc.swamps), nil)
			engine.SetLife(g, 0, tc.life)

			if got := g.CastOptions(0, g.Hand(0)[0], engine.CastChoices{}).X; !slices.Equal(got, tc.want) {
				t.Errorf("CastOptions(0, Toxic Deluge).X = %v, want %v", got, tc.want)
			}
		})
	}
}

// TestRule107_3b_AnXSpellCastWithoutPayingItsManaCostHasTheValueZero checks 107.3b: Stroke of Genius cast through Omniscience has X 0 and no other,
// whatever mana could pay more.
func TestRule107_3b_AnXSpellCastWithoutPayingItsManaCostHasTheValueZero(t *testing.T) {
	t.Parallel()

	g := mustXStart(t, mustCatalog(t), []string{"Stroke of Genius"}, []string{"Omniscience", "Island", "Island", "Island", "Island"}, nil)
	stroke := g.Hand(0)[0]
	free := 0
	for _, a := range g.Actions(0) {
		if a.Object == stroke && a.Way.AlternativeCost != 0 {
			free++
			for _, x := range []int{0, 1} { // whatever X the choices have
				got := g.CastOptions(0, stroke, engine.CastChoices{Proposal: a.Proposal, X: x}).X
				if want := []int{0}; !slices.Equal(got, want) {
					t.Errorf("CastOptions(0, Stroke of Genius with Omniscience, X=%d).X = %v, want %v", x, got, want)
				}
			}
		}
	}
	if free != 1 {
		t.Fatalf("Actions(0) lists %d ways to cast Stroke of Genius without paying its mana cost, want 1", free)
	}
}

// TestRule107_3b_AnXSpellPerformedWithoutPayingItsManaCostStillChoosesItsTargets checks 107.3b, 601.2c: a performed cast of Stroke of Genius
// through Omniscience, whose X can only be 0, is put on the stack with a target.
func TestRule107_3b_AnXSpellPerformedWithoutPayingItsManaCostStillChoosesItsTargets(t *testing.T) {
	t.Parallel()

	g := mustXStart(t, mustCatalog(t), []string{"Stroke of Genius"}, []string{"Omniscience"}, nil)
	stroke := g.Hand(0)[0]
	i := slices.IndexFunc(g.Actions(0), func(a engine.Action) bool { return a.Object == stroke && a.Way.AlternativeCost != 0 })
	if i < 0 {
		t.Fatal("Actions(0) lists no way to cast Stroke of Genius without paying its mana cost, want one")
	}

	if err := g.Perform(0, g.Actions(0)[i]); err != nil {
		t.Fatalf("Perform(0, Stroke of Genius without paying its mana cost) returned unexpected error: %v", err)
	}
	if got := len(g.Stack()); got != 1 {
		t.Errorf("len(Stack()) = %d, want 1", got)
	}
}

// TestRule601_2b_OnlyACostWithXHasValuesOfX checks 601.2b: a spell without X has none, whatever can be paid.
func TestRule601_2b_OnlyACostWithXHasValuesOfX(t *testing.T) {
	t.Parallel()

	g := mustXStart(t, mustCatalog(t), []string{"Grizzly Bears"}, []string{"Forest", "Forest"}, nil)

	if got := g.CastOptions(0, g.Hand(0)[0], engine.CastChoices{}).X; got != nil {
		t.Errorf("CastOptions(0, Grizzly Bears).X = %v, want none", got)
	}
}

// TestRule602_2b_TheValuesOfXOfAnActivationAreThoseThatCanBePaid checks 602.2b, 601.2f-h: Drana's {X}{B}{B} with five Swamps, and with Training Grounds,
// which each takes up to two generic mana off it, and with Suppression Field, which adds two.
func TestRule602_2b_TheValuesOfXOfAnActivationAreThoseThatCanBePaid(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		others []string
		want   []int
	}{
		{name: "five_Swamps", others: nil, want: []int{0, 1, 2, 3}},
		{name: "two_Training_Grounds", others: []string{"Training Grounds", "Training Grounds"}, want: []int{0, 1, 2, 3, 4, 5, 6, 7}},
		{name: "Suppression_Field", others: []string{"Suppression Field"}, want: []int{0, 1}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			mine := append(slices.Repeat([]string{"Swamp"}, 5), append(tc.others, "Drana, Kalastria Bloodchief")...)
			g := mustXStart(t, mustCatalog(t), nil, mine, nil)
			drana := lastPermanent(g) // the last of her controller's

			if got := g.ActivationOptions(0, drana, engine.AbilityAt(g, drana, dranasAbility), engine.CastChoices{}).X; !slices.Equal(got, tc.want) {
				t.Errorf("ActivationOptions(0, Drana).X = %v, want %v", got, tc.want)
			}
		})
	}
}

// TestRule602_2b_AnAbilityThatCostsLessTakesALargerX checks 602.2b, 601.2f: the values of X of an ability that itself says it costs less count what it takes off.
// No card of the catalog has both, so an artifact of the test does: "{X}, {1}: …. This ability costs {1} less to activate for each artifact you control.".
func TestRule602_2b_AnAbilityThatCostsLessTakesALargerX(t *testing.T) {
	t.Parallel()

	relic := model.Permanent(model.CopiableValues{
		Name: "Test Relic", Types: model.NewTypeSet(model.CardTypeArtifact),
		Abilities: []model.Ability{model.ActivatedAbility{
			Cost: model.Cost{Mana: model.ManaCost{X: 1, Generic: 1}},
			CostChange: func(v model.View) model.CostChange {
				return model.CostChange{Generic: -len(v.Permanents(model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeArtifact), Controller: model.You()}))}
			},
			Effect: model.Do(func(model.Ctx) {}),
		}},
	})
	g := mustXStart(t, mustCatalog(t, relic), nil, []string{"Swamp", "Lightning Greaves", "Library of Leng", "Test Relic"}, nil)

	got := g.ActivationOptions(0, lastPermanent(g), engine.AbilityAt(g, lastPermanent(g), 0), engine.CastChoices{}).X
	if want := []int{0, 1, 2, 3}; !slices.Equal(got, want) { // {3} and {1}, less {3}, paid with the Swamp
		t.Errorf("ActivationOptions(0, Test Relic).X = %v, want %v", got, want)
	}
}

// TestRule119_4_TheValuesOfXLifeOfAnActivationGoUpToTheLifeTotal checks 107.3a, 119.4: an ability whose cost is "Pay X life".
func TestRule119_4_TheValuesOfXLifeOfAnActivationGoUpToTheLifeTotal(t *testing.T) {
	t.Parallel()

	g := mustXStart(t, mustCatalog(t, artifactWithCost(model.Cost{XLife: 1})), nil, []string{"Test Relic"}, nil)
	engine.SetLife(g, 0, 3)

	got := g.ActivationOptions(0, lastPermanent(g), engine.AbilityAt(g, lastPermanent(g), 0), engine.CastChoices{}).X
	if want := []int{0, 1, 2, 3}; !slices.Equal(got, want) {
		t.Errorf("ActivationOptions(0, Test Relic).X = %v, want %v", got, want)
	}
}

// TestRule602_2b_OnlyAnActivationCostWithXHasValuesOfX checks 602.2b, 601.2b: an ability without X has none.
func TestRule602_2b_OnlyAnActivationCostWithXHasValuesOfX(t *testing.T) {
	t.Parallel()

	g := mustXStart(t, mustCatalog(t, artifactWithCost(model.Cost{Life: 1})), nil, []string{"Test Relic"}, nil)

	if got := g.ActivationOptions(0, lastPermanent(g), engine.AbilityAt(g, lastPermanent(g), 0), engine.CastChoices{}).X; got != nil {
		t.Errorf("ActivationOptions(0, Test Relic).X = %v, want none", got)
	}
}

// TestRule602_2_OnlyAnAbilityThePlayerMayBeginToActivateHasValuesOfX checks 602.2, 602.5, 602.5d: Drana's ability has none for her controller's opponent,
// nor under Linvala, Keeper of Silence, and a sorcery-speed ability none in the upkeep.
func TestRule602_2_OnlyAnAbilityThePlayerMayBeginToActivateHasValuesOfX(t *testing.T) {
	t.Parallel()

	swamps := []string{"Swamp", "Swamp", "Swamp"}
	g := mustXStart(t, mustCatalog(t), nil, []string{"Drana, Kalastria Bloodchief"}, swamps)
	if got := g.ActivationOptions(1, lastPermanent(g), engine.AbilityAt(g, lastPermanent(g), dranasAbility), engine.CastChoices{}).X; got != nil {
		t.Errorf("ActivationOptions(1, player 0's Drana).X = %v, want none", got)
	}

	g = mustXStart(t, mustCatalog(t), nil, append(slices.Clone(swamps), "Drana, Kalastria Bloodchief"), []string{"Linvala, Keeper of Silence"})
	if got := g.ActivationOptions(0, lastPermanent(g), engine.AbilityAt(g, lastPermanent(g), dranasAbility), engine.CastChoices{}).X; got != nil {
		t.Errorf("ActivationOptions(0, Drana under Linvala).X = %v, want none", got)
	}

	slow := model.Permanent(model.CopiableValues{
		Name: "Slow Relic", Types: model.NewTypeSet(model.CardTypeArtifact),
		Abilities: []model.Ability{model.ActivatedAbility{Cost: model.Cost{XLife: 1}, Effect: drawACard(), SorcerySpeed: true}},
	})
	s := startAt(model.StepUpkeep, engine.Permanent{Card: "Slow Relic"})
	g = mustStartAt(t, engine.Config{Catalog: mustCatalog(t, slow)}, s)
	if got := g.ActivationOptions(0, lastPermanent(g), engine.AbilityAt(g, lastPermanent(g), 0), engine.CastChoices{}).X; got != nil {
		t.Errorf("ActivationOptions(0, Slow Relic in the upkeep).X = %v, want none", got)
	}
}

// mustXStart returns a game in player 0's main phase, who has the hand and controls the permanents, against a player who controls theirs.
func mustXStart(t *testing.T, catalog *engine.Catalog, hand, mine, theirs []string) *engine.Game {
	t.Helper()

	var battlefield []engine.Permanent
	for _, name := range mine {
		battlefield = append(battlefield, engine.Permanent{Card: name, Owner: 0, EnteredUnder: 0})
	}
	for _, name := range theirs {
		battlefield = append(battlefield, engine.Permanent{Card: name, Owner: 1, EnteredUnder: 1})
	}
	s := startAt(model.StepPrecombatMain, battlefield...)
	s.Players[0].Hand = hand
	return mustStartAt(t, engine.Config{Catalog: catalog}, s)
}

// lastPermanent returns the permanent of player 0 that entered last, the last [mustXStart] lists.
func lastPermanent(g *engine.Game) model.ObjectID {
	mine := g.Permanents(0)
	return mine[len(mine)-1]
}
