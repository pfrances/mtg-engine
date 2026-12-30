package engine_test

// #368: a spell cast as another spell or ability resolves is paid with the mana abilities the game can't undo too, its caster having no priority to activate them first (605.3a, 608.2g).

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/engine/choices"
	"mtg-engine/model"
)

// resolvingCast is a game in player 0's main phase, in which player 0 is about to have a spell cast as another resolves, and controls the permanents, in the order given;
// its players choose with the chooser, nil being DefaultChooser, and its catalog holds the Treasure token and the test's own cards.
func resolvingCast(t *testing.T, chooser engine.Chooser, own []*model.OracleCard, permanents ...string) *engine.Game {
	t.Helper()

	g := newPlayerGame(t, 0, chooser, append([]*model.OracleCard{model.TreasureToken()}, own...)...)
	for _, name := range permanents {
		if name == treasureName {
			engine.PutTokenOntoBattlefield(g, 0, name)
		} else {
			engine.PutOntoBattlefield(g, 0, name)
		}
	}
	return g
}

// cascadeInto has player 0 cast Bloodbraid Elf, with the card on top of their library, and everyone pass until its cascade trigger resolved.
func cascadeInto(t *testing.T, g *engine.Game, card string) {
	t.Helper()

	engine.PutOnTopOfLibrary(g, 0, card)
	mustCastWith(t, g, 0, bloodbraid, engine.CastChoices{}, model.ColorRed, model.ColorGreen, model.ColorColorless, model.ColorColorless)
	passAll(g)
}

// taxedByThalia puts Thalia, Guardian of Thraben, onto the battlefield under player 1's control: a noncreature spell cast without paying its mana cost then costs {1} (118.9d).
func taxedByThalia(g *engine.Game) { engine.PutOntoBattlefield(g, 1, thalia) }

// stopsAfter returns a chooser that activates n mana abilities while a spell is cast as another resolves, those of the permanents named first, then stops.
func stopsAfter(n int, names ...string) engine.Chooser {
	activated := 0
	return picker{pick: func(v engine.PlayerView, c choices.Choice) []int {
		if c.Purpose.Action != model.ActionActivateMana || v.Name(c.Object) != lightUp {
			return nil
		}
		if activated == n {
			return []int{}
		}
		name := names[activated]
		activated++
		return []int{slices.IndexFunc(c.Options, func(o choices.Option) bool { return v.Name(o.Object) == name })}
	}}
}

// treasures returns how many Treasures player 0 controls.
func treasures(g *engine.Game) int {
	n := 0
	for _, got := range permanentNames(g, 0) {
		if got == treasureName {
			n++
		}
	}
	return n
}

// TestRule605_3a_ASpellCastAsAnotherResolvesIsPaidBySacrificingATreasure checks 605.3a, 608.2g: cascade has player 0 cast Light Up the Stage, which costs {1} under Thalia,
// and their only mana is a Treasure's.
func TestRule605_3a_ASpellCastAsAnotherResolvesIsPaidBySacrificingATreasure(t *testing.T) {
	t.Parallel()

	g := resolvingCast(t, nil, nil, treasureName)
	taxedByThalia(g)
	cascadeInto(t, g, lightUp)

	if got := names(g, g.Stack()); !slices.Equal(got, []string{bloodbraid, lightUp}) {
		t.Errorf("Stack() = %q, want Light Up the Stage cast above Bloodbraid Elf", got)
	}
	if got := treasures(g); got != 0 {
		t.Errorf("player 0 controls %d Treasures, want 0: it was sacrificed for the {1}", got)
	}
}

// TestRule605_3a_ASpellCastAsAnotherResolvesIsPaidWithAManaAbilityThatDealsDamage checks 605.3a, 608.2g: as above, with Ancient Tomb, which deals player 0 2 damage.
func TestRule605_3a_ASpellCastAsAnotherResolvesIsPaidWithAManaAbilityThatDealsDamage(t *testing.T) {
	t.Parallel()

	g := resolvingCast(t, nil, nil, "Ancient Tomb")
	taxedByThalia(g)
	life := g.Life(0)
	cascadeInto(t, g, lightUp)

	if got := names(g, g.Stack()); !slices.Equal(got, []string{bloodbraid, lightUp}) {
		t.Errorf("Stack() = %q, want Light Up the Stage cast above Bloodbraid Elf", got)
	}
	if got := g.Life(0); got != life-2 {
		t.Errorf("Life(0) = %d, want %d", got, life-2)
	}
}

// TestRule608_2d_AnOptionalCostOfASpellCastAsAnotherResolvesIsOfferedForTreasures checks 608.2d, 605.3a: discover 5 (Trumpeting Carnosaur's) has player 0 cast Rout,
// whose optional {2} only two Treasures can pay.
func TestRule608_2d_AnOptionalCostOfASpellCastAsAnotherResolvesIsOfferedForTreasures(t *testing.T) {
	t.Parallel()

	g := resolvingCast(t, nil, nil, treasureName, treasureName)
	engine.PutOnTopOfLibrary(g, 0, "Rout")
	mustCastWith(t, g, 0, "Trumpeting Carnosaur", engine.CastChoices{},
		model.ColorRed, model.ColorRed, model.ColorColorless, model.ColorColorless, model.ColorColorless, model.ColorColorless)
	passAll(g) // Trumpeting Carnosaur resolves
	passAll(g) // its discover trigger resolves

	if got := names(g, g.Stack()); !slices.Equal(got, []string{"Rout"}) {
		t.Fatalf("Stack() = %q, want Rout", got)
	}
	if got := treasures(g); got != 0 {
		t.Errorf("player 0 controls %d Treasures, want 0: they paid Rout's optional {2}", got)
	}
}

// TestRule601_2h_ATreasureTheCostSacrificesAddsNoManaForIt checks 601.2h, 118.3: Embrace Oblivion, cast by cascade, sacrifices an artifact or creature and costs {1} under Thalia.
// With a Treasure alone, sacrificing it for mana would leave nothing to sacrifice, so the spell can't be cast, and the Treasure is kept.
func TestRule601_2h_ATreasureTheCostSacrificesAddsNoManaForIt(t *testing.T) {
	t.Parallel()

	g := resolvingCast(t, nil, nil, treasureName)
	taxedByThalia(g)
	cascadeInto(t, g, "Embrace Oblivion")

	if got := names(g, g.Stack()); !slices.Equal(got, []string{bloodbraid}) {
		t.Errorf("Stack() = %q, want only Bloodbraid Elf: Embrace Oblivion can't be paid for", got)
	}
	if got := treasures(g); got != 1 {
		t.Errorf("player 0 controls %d Treasures, want 1", got)
	}
}

// TestRule605_3a_ATreasurePaysForASpellThatSacrificesSomethingElse checks 605.3a, 601.2h: as above, with Grizzly Bears to sacrifice.
func TestRule605_3a_ATreasurePaysForASpellThatSacrificesSomethingElse(t *testing.T) {
	t.Parallel()

	g := resolvingCast(t, nil, nil, bears, treasureName)
	taxedByThalia(g)
	cascadeInto(t, g, "Embrace Oblivion")

	if got := names(g, g.Stack()); !slices.Equal(got, []string{bloodbraid, "Embrace Oblivion"}) {
		t.Errorf("Stack() = %q, want Embrace Oblivion cast above Bloodbraid Elf", got)
	}
	if got := permanentNames(g, 0); len(got) != 0 {
		t.Errorf("Permanents(0) = %q, want none: Grizzly Bears and the Treasure were sacrificed", got)
	}
}

// sacrificing returns a sorcery of the test, as no card in print does what these tests need: it sacrifices a permanent of one of the types, and may have an optional cost of generic mana.
func sacrificing(optional int, types ...model.CardType) *model.OracleCard {
	sacrificed := model.ObjectFilter{Types: model.NewTypeSet(types...)}
	values := model.CopiableValues{
		Name:           "Offering",
		AdditionalCost: model.Cost{SacrificeN: model.NamedCost{N: 1, Filter: &sacrificed}},
		Abilities:      []model.Ability{model.SpellAbility{Effect: model.Do(func(model.Ctx) {})}},
	}
	if optional > 0 {
		values.OptionalCosts = []model.OptionalCost{{Extra: model.ManaCost{Generic: optional}}}
	}
	return model.Sorcery(values)
}

// sacrifices returns a chooser that sacrifices the named permanent, and chooses everything else as DefaultChooser does.
func sacrifices(name string) engine.Chooser {
	return picker{pick: func(v engine.PlayerView, c choices.Choice) []int {
		if c.Purpose.Action != model.ActionSacrifice {
			return nil
		}
		return []int{slices.IndexFunc(c.Options, func(o choices.Option) bool { return v.Name(o.Object) == name })}
	}}
}

// TestRule608_2d_AnOptionalCostIsOfferedWhateverTheSpellCouldSacrifice checks 608.2d, 601.2g-h: the optional {3} of a spell that sacrifices an artifact is paid with Sol Ring,
// which is then sacrificed, and the Treasure, though the Treasure could be sacrificed too.
func TestRule608_2d_AnOptionalCostIsOfferedWhateverTheSpellCouldSacrifice(t *testing.T) {
	t.Parallel()

	g := resolvingCast(t, sacrifices("Sol Ring"), []*model.OracleCard{sacrificing(3, model.CardTypeArtifact)}, treasureName, "Sol Ring")
	cascadeInto(t, g, "Offering")

	if got := permanentNames(g, 0); len(got) != 0 {
		t.Errorf("Permanents(0) = %q, want none: Sol Ring was sacrificed, and the Treasure for the optional {3}", got)
	}
}

// TestRule601_2g_APermanentTheCostSacrificesIsTappedForItsManaFirst checks 601.2g-h, 605.3a: a spell that sacrifices a land costs {1} under Thalia,
// which Ancient Tomb pays before it is sacrificed.
func TestRule601_2g_APermanentTheCostSacrificesIsTappedForItsManaFirst(t *testing.T) {
	t.Parallel()

	g := resolvingCast(t, nil, []*model.OracleCard{sacrificing(0, model.CardTypeLand)}, "Ancient Tomb")
	taxedByThalia(g)
	cascadeInto(t, g, "Offering")

	if got := names(g, g.Stack()); !slices.Equal(got, []string{bloodbraid, "Offering"}) {
		t.Errorf("Stack() = %q, want Offering cast above Bloodbraid Elf", got)
	}
}

// TestRule601_2h_ASacrificedTreasureLeavesTheOtherManaAbilitiesToPay checks 601.2h: Embrace Oblivion sacrifices the Treasure, and a Forest pays the {1} it costs under Thalia.
func TestRule601_2h_ASacrificedTreasureLeavesTheOtherManaAbilitiesToPay(t *testing.T) {
	t.Parallel()

	g := resolvingCast(t, nil, nil, treasureName, "Forest")
	taxedByThalia(g)
	cascadeInto(t, g, "Embrace Oblivion")

	if got := names(g, g.Stack()); !slices.Equal(got, []string{bloodbraid, "Embrace Oblivion"}) {
		t.Errorf("Stack() = %q, want Embrace Oblivion cast above Bloodbraid Elf", got)
	}
	if got := treasures(g); got != 0 {
		t.Errorf("player 0 controls %d Treasures, want 0", got)
	}
}

// TestRule601_2h_ATreasureTheCostReturnsAddsNoManaForIt checks 601.2h, 118.3: an instant cast as another resolves costs {1} and an artifact its caster controls, returned to its owner's hand (400.3).
// A Treasure sacrificed for that mana isn't left to return, so the spell is cast only with another artifact to return.
func TestRule601_2h_ATreasureTheCostReturnsAddsNoManaForIt(t *testing.T) {
	t.Parallel()

	// A spell of the test: the catalog has none that returns a permanent as a cost.
	recall := model.Instant(model.CopiableValues{
		Name: "Recall to the Workshop",
		AdditionalCost: model.Cost{
			Mana:   model.Generic(1),
			Return: model.NamedCost{N: 1, Filter: &model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeArtifact)}},
		},
		Abilities: []model.Ability{model.SpellAbility{Effect: model.Do(func(model.Ctx) {})}},
	})
	for _, tc := range []struct {
		name             string
		artifacts        []string
		permanents, hand []string // once the spell was cast, or not; the Island is their draw for the turn
		asked            int      // how many artifacts they are asked to return
	}{
		{name: "the Treasure alone", artifacts: []string{treasureName}, permanents: []string{treasureName}, hand: []string{"Island", "Recall to the Workshop"}},
		{name: "another artifact", artifacts: []string{"Lightning Greaves", treasureName}, hand: []string{"Island", "Lightning Greaves"}, asked: 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			rec := &asked{}
			g := resolvingCast(t, rec, []*model.OracleCard{recall, recast()}, tc.artifacts...)
			engine.PutInHand(g, 0, "Recall to the Workshop")

			mustCastWith(t, g, 0, "Recast", engine.CastChoices{})
			resolveStack(t, g)

			if got := permanentNames(g, 0); !slices.Equal(got, tc.permanents) {
				t.Errorf("Permanents(0) = %q, want %q", got, tc.permanents)
			}
			if got := rec.about(model.ActionReturnToHand).Least; got != tc.asked {
				t.Errorf("asked for %d artifacts to return, want %d", got, tc.asked)
			}
			if got := names(g, g.Hand(0)); !slices.Equal(got, tc.hand) {
				t.Errorf("Hand(0) = %q, want %q", got, tc.hand)
			}
		})
	}
}

// TestRule734_1_ACastLeftUnpaidAsAnotherResolvesKeepsTheManaOnceATreasureWasSacrificed checks 734.1, 106.4: under Trinisphere, Light Up the Stage costs {3}.
// Player 0 sacrifices their Treasure and taps a Forest, then stops. The sacrifice can't be reversed, so they reverse no mana ability.
func TestRule734_1_ACastLeftUnpaidAsAnotherResolvesKeepsTheManaOnceATreasureWasSacrificed(t *testing.T) {
	t.Parallel()

	g := resolvingCast(t, stopsAfter(2, treasureName, "Forest"), nil, "Forest", treasureName, "Forest")
	engine.PutOntoBattlefield(g, 1, "Trinisphere")
	cascadeInto(t, g, lightUp)

	if got := names(g, g.Stack()); !slices.Equal(got, []string{bloodbraid}) {
		t.Fatalf("Stack() = %q, want only Bloodbraid Elf", got)
	}
	if got := treasures(g); got != 0 {
		t.Errorf("player 0 controls %d Treasures, want 0: it stays sacrificed", got)
	}
	if got, want := manaInPool(g), (model.Mana{model.ColorWhite: 1, model.ColorGreen: 1}); got != want {
		t.Errorf("player 0's mana pool = %v, want %v", got, want)
	}
	tapped := 0
	for _, id := range g.Permanents(0) {
		if g.Name(id) == "Forest" && isTapped(g, id) {
			tapped++
		}
	}
	if tapped != 1 {
		t.Errorf("%d Forests tapped, want 1", tapped)
	}
}

// TestRule734_1_ACastLeftUnpaidAsAnotherResolvesReversesItsManaAbilities checks 734.1: as above, but player 0 taps only a Forest before stopping, which is reversed.
func TestRule734_1_ACastLeftUnpaidAsAnotherResolvesReversesItsManaAbilities(t *testing.T) {
	t.Parallel()

	g := resolvingCast(t, stopsAfter(1, "Forest"), nil, "Forest", "Forest", "Forest")
	engine.PutOntoBattlefield(g, 1, "Trinisphere")
	cascadeInto(t, g, lightUp)

	if got := names(g, g.Stack()); !slices.Equal(got, []string{bloodbraid}) {
		t.Fatalf("Stack() = %q, want only Bloodbraid Elf", got)
	}
	if got := manaInPool(g); got != (model.Mana{}) {
		t.Errorf("player 0's mana pool = %v, want empty", got)
	}
	for _, id := range g.Permanents(0) {
		if isTapped(g, id) {
			t.Errorf("%s is tapped, want untapped", g.Name(id))
		}
	}
}
