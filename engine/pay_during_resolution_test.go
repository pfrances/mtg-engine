package engine_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/engine/choices"
	"mtg-engine/model"
)

// mustManaLeakOnBears has player 0, who controls the lands, cast Grizzly Bears ({1}{G}), the game tapping two of their lands for it, and player 1 counter it with Mana Leak,
// which resolves. The players choose with the chooser; nil is DefaultChooser. It returns the game and player 0's lands.
func mustManaLeakOnBears(t *testing.T, chooser engine.Chooser, lands ...string) (*engine.Game, []model.ObjectID) {
	t.Helper()

	g := mustNewGameInMainPhaseWith(t, chooser)
	return g, mustManaLeakOnBearsIn(t, g, lands...)
}

// mustManaLeakOnBearsIn is [mustManaLeakOnBears] in the game, in player 0's main phase.
func mustManaLeakOnBearsIn(t *testing.T, g *engine.Game, lands ...string) []model.ObjectID {
	t.Helper()

	var ids []model.ObjectID
	for _, name := range lands {
		ids = append(ids, engine.PutOntoBattlefield(g, 0, name))
	}
	if err := g.CastSpell(0, engine.PutInHand(g, 0, "Grizzly Bears")[0], engine.CastChoices{}); err != nil {
		t.Fatalf("CastSpell(0, Grizzly Bears) returned unexpected error: %v", err)
	}
	bears := g.Stack()[0]
	g.PassPriority() // player 1 receives priority
	mustCastWith(t, g, 1, "Mana Leak", engine.CastChoices{Targets: oneEach(model.TargetObject(bears))}, model.ColorBlue, model.ColorColorless)
	passAll(g) // Mana Leak resolves
	return ids
}

// manaInPool returns the mana in player 0's mana pool.
func manaInPool(g *engine.Game) model.Mana {
	var mana model.Mana
	for c := range mana {
		mana[c] = g.ManaInPool(0, model.Color(c))
	}
	return mana
}

// asksToPayMana returns a chooser that answers whether to pay mana as an effect asks with pays, counting the questions in asked, and chooses everything else as DefaultChooser does.
func asksToPayMana(pays bool, asked *int) engine.Chooser {
	return picker{pick: func(_ engine.PlayerView, c choices.Choice) []int {
		if c.Purpose.Action != model.ActionPayMana || len(c.Options) == 0 || c.Options[0].Kind != choices.OptionKindDo {
			return nil
		}
		*asked++
		if pays {
			return []int{0}
		}
		return []int{}
	}}
}

// TestRule608_2d_ManaLeakCountersWhenItsControllerCantPay checks 118.12a, 608.2d: Mana Leak's target's controller, with no mana and no land untapped, can't pay {3},
// so they aren't asked to, and Grizzly Bears is countered.
func TestRule608_2d_ManaLeakCountersWhenItsControllerCantPay(t *testing.T) {
	t.Parallel()

	asked := 0
	g, _ := mustManaLeakOnBears(t, asksToPayMana(true, &asked), "Forest", "Forest")

	if got, want := names(g, g.Graveyard(0)), []string{"Grizzly Bears"}; !slices.Equal(got, want) {
		t.Errorf("Graveyard(0) = %q, want %q", got, want)
	}
	if asked != 0 {
		t.Errorf("player 0 was asked to pay %d times, want 0: they can't pay {3}", asked)
	}
}

// TestRule117_1d_ManaLeaksCostIsPaidWithManaAbilitiesAsItResolves checks 117.1d, 605.3a, 118.12a: Grizzly Bears' controller pays Mana Leak's {3} as it resolves,
// tapping their three untapped Forests for it and spending the mana they add, and Grizzly Bears isn't countered: it resolves.
func TestRule117_1d_ManaLeaksCostIsPaidWithManaAbilitiesAsItResolves(t *testing.T) {
	t.Parallel()

	asked := 0
	g, forests := mustManaLeakOnBears(t, asksToPayMana(true, &asked), "Forest", "Forest", "Forest", "Forest", "Forest")

	if asked != 1 {
		t.Errorf("player 0 was asked to pay %d times, want 1", asked)
	}
	for _, id := range forests {
		if tapped, _ := g.IsTapped(id); !tapped {
			t.Errorf("IsTapped(Forest %d) = false, want true: two paid for Grizzly Bears, three for Mana Leak", id)
		}
	}
	if got := manaInPool(g); got != (model.Mana{}) {
		t.Errorf("player 0's mana pool = %v, want empty: the {3} the Forests added paid Mana Leak (118.3a)", got)
	}
	if got, want := names(g, g.Stack()), []string{"Grizzly Bears"}; !slices.Equal(got, want) {
		t.Fatalf("Stack() = %q, want %q", got, want)
	}
	passAll(g) // Grizzly Bears resolves
	if !slices.Contains(permanentNames(g, 0), "Grizzly Bears") {
		t.Errorf("Permanents(0) = %q, want Grizzly Bears", permanentNames(g, 0))
	}
}

// TestRule118_12a_ManaLeakCountersWhenItsControllerDeclinesToPay checks 118.12a: Grizzly Bears' controller could pay Mana Leak's {3} with their Forests, but declines,
// so Grizzly Bears is countered and their Forests stay untapped.
func TestRule118_12a_ManaLeakCountersWhenItsControllerDeclinesToPay(t *testing.T) {
	t.Parallel()

	asked := 0
	g, forests := mustManaLeakOnBears(t, asksToPayMana(false, &asked), "Forest", "Forest", "Forest", "Forest", "Forest")

	if asked != 1 {
		t.Errorf("player 0 was asked to pay %d times, want 1", asked)
	}
	if got, want := names(g, g.Graveyard(0)), []string{"Grizzly Bears"}; !slices.Equal(got, want) {
		t.Errorf("Graveyard(0) = %q, want %q", got, want)
	}
	untapped := 0
	for _, id := range forests {
		if tapped, _ := g.IsTapped(id); !tapped {
			untapped++
		}
	}
	if untapped != 3 {
		t.Errorf("%d Forests untapped, want 3: only Grizzly Bears was paid for", untapped)
	}
}

// TestRule605_3a_ManaLeaksCostIsPaidWithAManaAbilityThatDealsDamage checks 605.3a, 117.1d: Grizzly Bears' controller pays Mana Leak's {3} with Ancient Tomb and a Forest,
// which casting the Bears never taps Ancient Tomb for, and Ancient Tomb deals them 2 damage. Grizzly Bears resolves.
func TestRule605_3a_ManaLeaksCostIsPaidWithAManaAbilityThatDealsDamage(t *testing.T) {
	t.Parallel()

	g, lands := mustManaLeakOnBears(t, nil, "Forest", "Forest", "Ancient Tomb", "Forest")

	for i, id := range lands {
		if tapped, _ := g.IsTapped(id); !tapped {
			t.Errorf("IsTapped(%s, land %d) = false, want true", g.Name(id), i)
		}
	}
	if got, want := g.Life(0), g.Life(2)-2; got != want { // player 2 is at the starting life total
		t.Errorf("Life(0) = %d, want %d: Ancient Tomb deals 2 damage", got, want)
	}
	passAll(g) // Grizzly Bears resolves
	if !slices.Contains(permanentNames(g, 0), "Grizzly Bears") {
		t.Errorf("Permanents(0) = %q, want Grizzly Bears", permanentNames(g, 0))
	}
}

// TestRule106_4_ManaLeftAfterPayingManaLeaksCostStaysInThePool checks 106.4, 118.3a, 605.3a: Grizzly Bears' controller pays Mana Leak's {3} with two Ancient Tombs,
// which add {C}{C} each, so {C} is left in their pool once the {3} is paid, and Grizzly Bears isn't countered.
func TestRule106_4_ManaLeftAfterPayingManaLeaksCostStaysInThePool(t *testing.T) {
	t.Parallel()

	g, _ := mustManaLeakOnBears(t, nil, "Forest", "Forest", "Ancient Tomb", "Ancient Tomb")

	if got, want := manaInPool(g), (model.Mana{model.ColorColorless: 1}); got != want {
		t.Errorf("player 0's mana pool = %v, want %v", got, want)
	}
	if got, want := names(g, g.Stack()), []string{"Grizzly Bears"}; !slices.Equal(got, want) {
		t.Errorf("Stack() = %q, want %q", got, want)
	}
}

// TestRule605_3a_ManaLeaksCostIsPaidBySacrificingTreasures checks 605.3a, 117.1d: Grizzly Bears' controller pays Mana Leak's {3} with three Treasures,
// which casting the Bears never sacrifices, and Grizzly Bears isn't countered.
func TestRule605_3a_ManaLeaksCostIsPaidBySacrificingTreasures(t *testing.T) {
	t.Parallel()

	cfg, decks := testConfig(t, model.TreasureToken())
	g := mustNewGameFrom(t, cfg, decks)
	mustPassUntil(t, g, 1, model.StepPrecombatMain)
	for range 3 {
		engine.PutTokenOntoBattlefield(g, 0, treasureName)
	}
	mustManaLeakOnBearsIn(t, g, "Forest", "Forest")

	if slices.Contains(permanentNames(g, 0), treasureName) {
		t.Errorf("Permanents(0) = %q, want no Treasure: the three were sacrificed for {3}", permanentNames(g, 0))
	}
	if got, want := names(g, g.Stack()), []string{"Grizzly Bears"}; !slices.Equal(got, want) {
		t.Errorf("Stack() = %q, want %q", got, want)
	}
}

// TestRule118_3_ManaLeakCountersWhenItsControllerStopsBeforePaying checks 118.3, 118.12a, 106.4: Grizzly Bears' controller chooses to pay Mana Leak's {3},
// then stops after tapping one Forest for it. They haven't paid, so Grizzly Bears is countered, and the Forest stays tapped, its {G} in their pool.
func TestRule118_3_ManaLeakCountersWhenItsControllerStopsBeforePaying(t *testing.T) {
	t.Parallel()

	activated := 0
	stops := picker{pick: func(_ engine.PlayerView, c choices.Choice) []int {
		if c.Purpose.Action == model.ActionPayMana && len(c.Options) > 0 && c.Options[0].Kind == choices.OptionKindDo {
			return []int{0} // pays
		}
		if c.Purpose.Action == model.ActionActivateMana {
			if activated++; activated > 3 { // two Forests for Grizzly Bears, then one for Mana Leak
				return []int{}
			}
		}
		return nil
	}}
	g, forests := mustManaLeakOnBears(t, stops, "Forest", "Forest", "Forest", "Forest", "Forest")

	if got, want := names(g, g.Graveyard(0)), []string{"Grizzly Bears"}; !slices.Equal(got, want) {
		t.Errorf("Graveyard(0) = %q, want %q", got, want)
	}
	tapped := 0
	for _, id := range forests {
		if is, _ := g.IsTapped(id); is {
			tapped++
		}
	}
	if tapped != 3 {
		t.Errorf("%d Forests tapped, want 3: two for Grizzly Bears, one for Mana Leak", tapped)
	}
	if got, want := manaInPool(g), (model.Mana{model.ColorGreen: 1}); got != want {
		t.Errorf("player 0's mana pool = %v, want %v", got, want)
	}
}

// TestRule601_2b_APhyrexianSymbolAnEffectAsksForIsPaidWithATreasure checks 601.2b, 107.4f, 605.3a: no card in print asks for Phyrexian mana as it resolves, so a spell of the test asks player 0 for {W/P}.
// DefaultChooser announces mana where the player can add it, and a Treasure, which the game may have them sacrifice for an effect, adds it: they keep their life.
func TestRule601_2b_APhyrexianSymbolAnEffectAsksForIsPaidWithATreasure(t *testing.T) {
	t.Parallel()

	var asked int
	var paid bool
	toll := instant("Toll", model.Do(func(ctx model.Ctx) {
		paid = ctx.MayPayMana(ctx.You(), model.ManaCost{Phyrexian: model.Mana{model.ColorWhite: 1}})
	}))
	pays := asksToPayMana(true, &asked)
	var about []model.ObjectID
	chooser := picker{pick: func(v engine.PlayerView, c choices.Choice) []int {
		about = append(about, c.Object)
		chosen, _ := pays.Choose(v, c)
		return chosen
	}}
	g := newPlayerGame(t, 0, chooser, toll, model.TreasureToken())
	engine.PutTokenOntoBattlefield(g, 0, treasureName)
	life := g.Life(0)

	spell := mustCastWith(t, g, 0, "Toll", engine.CastChoices{})
	mustResolveStack(t, g)

	if !paid || asked != 1 {
		t.Errorf("paid = %t after %d questions, want true after 1", paid, asked)
	}
	if got := g.Life(0); got != life {
		t.Errorf("Life(0) = %d, want %d: {W/P} was paid with the Treasure's mana", got, life)
	}
	if got := g.ManaInPool(0, model.ColorWhite); got != 0 {
		t.Errorf("ManaInPool(0, W) = %d, want 0: the Treasure's mana was spent", got)
	}
	if want := []model.ObjectID{spell, spell, spell}; !slices.Equal(about, want) {
		t.Errorf("objects of the choices = %v, want %v: whether to pay, how to pay {W/P} and the Treasure are choices about the spell", about, want)
	}
	if slices.Contains(permanentNames(g, 0), treasureName) {
		t.Errorf("Permanents(0) = %q, want no Treasure: it was sacrificed for {W/P}", permanentNames(g, 0))
	}
}
