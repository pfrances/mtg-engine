package engine_test

// #134: a spell or ability whose cost [engine.Action.Payable] reports payable is paid with priority, the game activating the mana abilities (601.2g) as it does for a spell cast as another resolves.

import (
	"errors"
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/engine/spellcast"
	"mtg-engine/model"
)

// TestRule601_2g_ASpellCastWithPriorityIsPaidWithManaAbilities checks 601.2g, 605.3b: Glorious Anthem ({1}{W}{W}) is payable with Plains, Swamp and Chromatic Lantern,
// the Lantern and the Swamp adding the {W} the Plains alone can't, and casting it taps them for it without the player tapping any.
func TestRule601_2g_ASpellCastWithPriorityIsPaidWithManaAbilities(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	engine.PutInHand(g, 0, "Glorious Anthem")
	plains := engine.PutOntoBattlefield(g, 0, "Plains")
	swamp := engine.PutOntoBattlefield(g, 0, "Swamp")
	lantern := engine.PutOntoBattlefield(g, 0, "Chromatic Lantern")
	wantOffers(t, g, "Glorious Anthem", castOffer{Way: spellcast.Way{From: model.ZoneHand}, Cost: manaCost(1, model.ColorWhite, model.ColorWhite), Payable: true})

	if err := g.CastSpell(0, inHand(t, g, 0, "Glorious Anthem"), engine.CastChoices{}); err != nil {
		t.Fatalf("CastSpell(0, Glorious Anthem) with a payable cost returned unexpected error: %v", err)
	}

	if got, want := names(g, g.Stack()), []string{"Glorious Anthem"}; !slices.Equal(got, want) {
		t.Errorf("Stack() = %v, want %v", got, want)
	}
	for _, id := range []model.ObjectID{plains, swamp, lantern} {
		if tapped, _ := g.IsTapped(id); !tapped {
			t.Errorf("IsTapped(%s) after paying with it = false, want true", g.Name(id))
		}
	}
}

// TestRule601_2g_ASpellItCantPayForIsRefusedAndUntapsNothing checks 601.2g, 601.2h, 734: with Plains and Swamp, Glorious Anthem isn't payable, and the refused cast leaves them untapped.
func TestRule601_2g_ASpellItCantPayForIsRefusedAndUntapsNothing(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	engine.PutInHand(g, 0, "Glorious Anthem")
	plains := engine.PutOntoBattlefield(g, 0, "Plains")
	engine.PutOntoBattlefield(g, 0, "Swamp")
	wantOffers(t, g, "Glorious Anthem", castOffer{Way: spellcast.Way{From: model.ZoneHand}, Cost: manaCost(1, model.ColorWhite, model.ColorWhite)})

	if err := g.CastSpell(0, inHand(t, g, 0, "Glorious Anthem"), engine.CastChoices{}); !errors.Is(err, engine.ErrNotEnoughMana) {
		t.Fatalf("CastSpell(0, Glorious Anthem) with {W}{B} error = %v, want %v", err, engine.ErrNotEnoughMana)
	}
	if tapped, _ := g.IsTapped(plains); tapped {
		t.Errorf("IsTapped(Plains) after the refused cast = true, want false")
	}
}

// TestRule602_2_AnAbilityWithManaInItsCostIsPaidWithManaAbilities checks 602.2b, 601.2g: Equip {1} of Swiftfoot Boots, reported payable with a Plains, is paid by tapping it as the ability is activated.
func TestRule602_2_AnAbilityWithManaInItsCostIsPaidWithManaAbilities(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	bears := engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
	gear := engine.PutOntoBattlefield(g, 0, "Swiftfoot Boots")
	plains := engine.PutOntoBattlefield(g, 0, "Plains")
	if !slices.ContainsFunc(g.Actions(0), func(a engine.Action) bool {
		return a.Kind == engine.ActionKindActivate && a.Object == gear && a.Payable
	}) {
		t.Fatalf("Actions(0) = %v, want the equip ability of Swiftfoot Boots payable", g.Actions(0))
	}

	if err := equip(g, gear, bears); err != nil {
		t.Fatalf("ActivateAbility(0, Swiftfoot Boots) with a Plains returned unexpected error: %v", err)
	}

	if tapped, _ := g.IsTapped(plains); !tapped {
		t.Errorf("IsTapped(Plains) after paying equip with it = false, want true")
	}
}

// TestRule605_1a_ManaAbilitiesActivatedToPayTriggerAbilities checks 605.1a, 603.2: the game tapping an opponent's Sol Ring to pay a spell, or an ability, with priority is that player
// tapping an artifact for mana, which triggers Treasure Nabber.
func TestRule605_1a_ManaAbilitiesActivatedToPayTriggerAbilities(t *testing.T) {
	t.Parallel()

	for _, test := range []struct {
		name string
		pay  func(t *testing.T, g *engine.Game) error
	}{
		{"spell", func(t *testing.T, g *engine.Game) error {
			t.Helper()

			return g.CastSpell(1, inHand(t, g, 1, "Swiftfoot Boots"), engine.CastChoices{})
		}},
		{"ability", func(t *testing.T, g *engine.Game) error {
			t.Helper()

			bears := engine.PutOntoBattlefield(g, 1, "Grizzly Bears")
			boots := engine.PutOntoBattlefield(g, 1, "Swiftfoot Boots")
			return g.ActivateAbility(1, boots, equipAbility, engine.CastChoices{Targets: oneEach(model.TargetObject(bears))})
		}},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			g := mustNewGameInMainPhase(t)
			engine.PutOntoBattlefield(g, 0, "Treasure Nabber")
			engine.PutInHand(g, 1, "Swiftfoot Boots")
			ring := engine.PutOntoBattlefield(g, 1, "Sol Ring")
			mustPassUntil(t, g, 2, model.StepPrecombatMain)

			if err := test.pay(t, g); err != nil {
				t.Fatalf("paying with Sol Ring returned unexpected error: %v", err)
			}
			passAll(g)

			if !controls(g, 0, ring) {
				t.Errorf("Permanents(0) = %q, Permanents(1) = %q, want Sol Ring player 0's: tapping it to pay triggered Treasure Nabber", permanentNames(g, 0), permanentNames(g, 1))
			}
		})
	}
}

// castleScry puts that many Islands and Castle Vantress onto player 0's battlefield, and returns the Castle, the Islands, and the action of its Scry ability.
func castleScry(t *testing.T, g *engine.Game, islands int) (castle model.ObjectID, lands []model.ObjectID, scry engine.Action) {
	t.Helper()

	lands = append(lands, engine.PutOntoBattlefield(g, 0, "Island")) // the Castle enters untapped for it
	castle = engine.PutOntoBattlefield(g, 0, "Castle Vantress")      // before the other Islands, so the game offers its mana first
	for range islands - 1 {
		lands = append(lands, engine.PutOntoBattlefield(g, 0, "Island"))
	}
	actions := g.Actions(0)
	i := slices.IndexFunc(actions, func(a engine.Action) bool { return a.Kind == engine.ActionKindActivate && a.Object == castle })
	if i < 0 {
		t.Fatalf("Actions(0) = %v, want the Scry ability of Castle Vantress", actions)
	}
	return castle, lands, actions[i]
}

// TestRule118_3_AnAbilityThatTapsItsSourceIsNotPaidWithItsMana checks 118.3, 601.2g: Castle Vantress's {2}{U}{U},{T}: Scry 2 is paid by four Islands; the Castle's {T} is its cost,
// so it isn't also tapped for the {U} it could add.
func TestRule118_3_AnAbilityThatTapsItsSourceIsNotPaidWithItsMana(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	castle, islands, scry := castleScry(t, g, 4)
	if !scry.Payable {
		t.Fatalf("Actions(0) = %v, want the Scry ability payable with four Islands", g.Actions(0))
	}

	if err := g.ActivateAbility(0, castle, scry.Ability, engine.CastChoices{}); err != nil {
		t.Fatalf("ActivateAbility(0, Castle Vantress, Scry) with four Islands returned unexpected error: %v", err)
	}

	for _, id := range islands {
		if tapped, _ := g.IsTapped(id); !tapped {
			t.Errorf("IsTapped(Island) after paying the Scry ability with it = false, want true")
		}
	}
	if tapped, _ := g.IsTapped(castle); !tapped {
		t.Errorf("IsTapped(Castle Vantress) after activating its ability = false, want true: its cost")
	}
}

// TestRule118_3_AnAbilityThatTapsItsSourceIsNotReportedPayableWithItsMana checks 118.3: with three Islands, Castle Vantress could add the fourth {U}, but its {T} pays its own cost.
func TestRule118_3_AnAbilityThatTapsItsSourceIsNotReportedPayableWithItsMana(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	_, _, scry := castleScry(t, g, 3)

	if scry.Payable {
		t.Errorf("Actions(0) reports the Scry ability of Castle Vantress payable with three Islands, want not: the Castle's mana is not available to pay its own cost")
	}
}

// TestRule734_ARefusedActivationLeavesThePermanentsItWouldHaveTappedUntapped checks 601.2g, 734: Contagion Engine's {4},{T} with the Engine tapped is refused after four Plains were tapped
// for the {4}, which the refusal gives back.
func TestRule734_ARefusedActivationLeavesThePermanentsItWouldHaveTappedUntapped(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	contagion := engine.PutOntoBattlefield(g, 0, "Contagion Engine")
	engine.Tap(g, contagion)
	var plains []model.ObjectID
	for range 4 {
		plains = append(plains, engine.PutOntoBattlefield(g, 0, "Plains"))
	}

	if err := g.ActivateAbility(0, contagion, contagionEngineProliferate, engine.CastChoices{}); !errors.Is(err, engine.ErrTapped) {
		t.Fatalf("ActivateAbility(0, Contagion Engine) while it is tapped error = %v, want %v", err, engine.ErrTapped)
	}

	for _, id := range plains {
		if tapped, _ := g.IsTapped(id); tapped {
			t.Errorf("IsTapped(Plains) after the refused activation = true, want false")
		}
	}
}

// TestRule734_ARefusedCastLeavesTheManaPoolAsItWas checks 601.2g, 734: Glorious Anthem ({1}{W}{W}) with {B} in the pool is refused as its controller stops activating mana abilities
// once one of their two Plains is tapped; the pool is the {B} it held, without that Plains' mana.
func TestRule734_ARefusedCastLeavesTheManaPoolAsItWas(t *testing.T) {
	t.Parallel()

	activations := 0
	g := mustNewGameInMainPhaseWith(t, picker{pick: func(_ *engine.Game, c engine.Choice) []int {
		if c.Purpose.Action != model.ActionActivateMana {
			return nil
		}
		activations++
		if activations > 1 {
			return []int{}
		}
		return []int{0}
	}})
	anthem := engine.PutInHand(g, 0, "Glorious Anthem")[0]
	engine.AddMana(g, 0, model.ColorBlack)
	plains := []model.ObjectID{engine.PutOntoBattlefield(g, 0, "Plains"), engine.PutOntoBattlefield(g, 0, "Plains")}

	if err := g.CastSpell(0, anthem, engine.CastChoices{}); !errors.Is(err, engine.ErrNotEnoughMana) {
		t.Fatalf("CastSpell(0, Glorious Anthem) with one of two Plains tapped error = %v, want %v", err, engine.ErrNotEnoughMana)
	}

	if activations != 2 {
		t.Fatalf("mana abilities asked for %d times, want 2: one Plains tapped, then none", activations)
	}
	if got := g.ManaInPool(0, model.ColorBlack); got != 1 {
		t.Errorf("ManaInPool(0, black) after the refused cast = %d, want 1", got)
	}
	if got := g.ManaInPool(0, model.ColorWhite); got != 0 {
		t.Errorf("ManaInPool(0, white) after the refused cast = %d, want 0: the Plains' mana is given back", got)
	}
	for _, id := range plains {
		if tapped, _ := g.IsTapped(id); tapped {
			t.Errorf("IsTapped(Plains) after the refused cast = true, want false")
		}
	}
}

// TestRule734_ARefusedActivationLeavesTheManaPoolAsItWas checks 602.2, 601.2g, 734: Contagion Engine's proliferate ability ({4}, {T}) is refused as its controller stops activating
// mana abilities once one of their four Plains is tapped; the pool is empty again and every Plains is untapped.
func TestRule734_ARefusedActivationLeavesTheManaPoolAsItWas(t *testing.T) {
	t.Parallel()

	activations := 0
	g := mustNewGameInMainPhaseWith(t, picker{pick: func(_ *engine.Game, c engine.Choice) []int {
		if c.Purpose.Action != model.ActionActivateMana {
			return nil
		}
		activations++
		if activations > 1 {
			return []int{}
		}
		return []int{0}
	}})
	contagion := engine.PutOntoBattlefield(g, 0, "Contagion Engine")
	plains := []model.ObjectID{
		engine.PutOntoBattlefield(g, 0, "Plains"),
		engine.PutOntoBattlefield(g, 0, "Plains"),
		engine.PutOntoBattlefield(g, 0, "Plains"),
		engine.PutOntoBattlefield(g, 0, "Plains"),
	}

	if err := g.ActivateAbility(0, contagion, contagionEngineProliferate, engine.CastChoices{}); !errors.Is(err, engine.ErrNotEnoughMana) {
		t.Fatalf("ActivateAbility(0, Contagion Engine) with one of four Plains tapped error = %v, want %v", err, engine.ErrNotEnoughMana)
	}

	if activations != 2 {
		t.Fatalf("mana abilities asked for %d times, want 2: one Plains tapped, then none", activations)
	}
	if got := g.ManaInPool(0, model.ColorWhite); got != 0 {
		t.Errorf("ManaInPool(0, white) after the refused activation = %d, want 0: the Plains' mana is given back", got)
	}
	for _, id := range plains {
		if tapped, _ := g.IsTapped(id); tapped {
			t.Errorf("IsTapped(Plains) after the refused activation = true, want false")
		}
	}
}

// TestRule107_4f_APhyrexianSymbolIsPaidWithManaFromSourcesTheGameTaps checks 107.4f, 601.2b, 601.2g: Tezzeret's Gambit ({3}{U/P}) with an Island and three Plains is announced as paid with {U},
// which the Island will add, so no life is paid.
func TestRule107_4f_APhyrexianSymbolIsPaidWithManaFromSourcesTheGameTaps(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	spell := engine.PutInHand(g, 0, tezzeretsGambit)[0]
	engine.PutOntoBattlefield(g, 0, "Island")
	for range 3 {
		engine.PutOntoBattlefield(g, 0, "Plains")
	}

	if err := g.CastSpell(0, spell, engine.CastChoices{}); err != nil {
		t.Fatalf("CastSpell(0, %s) with an Island and three Plains returned unexpected error: %v", tezzeretsGambit, err)
	}

	if got := g.Life(0); got != 40 {
		t.Errorf("Life(0) = %d, want 40: {U/P} was paid with the Island's {U}", got)
	}
}

// TestRule601_2g_XIsPaidWithManaFromSourcesTheGameTaps checks 107.3a, 601.2b, 601.2g: Stroke of Genius ({X}{2}{U}) with X = 2 is paid with five Islands, all tapped for it.
func TestRule601_2g_XIsPaidWithManaFromSourcesTheGameTaps(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	var islands []model.ObjectID
	for range 5 {
		islands = append(islands, engine.PutOntoBattlefield(g, 0, "Island"))
	}
	stroke := engine.PutInHand(g, 0, "Stroke of Genius")[0]

	if err := g.CastSpell(0, stroke, engine.CastChoices{X: 2, Targets: oneEach(model.TargetPlayer(0))}); err != nil {
		t.Fatalf("CastSpell(0, Stroke of Genius, X = 2) with five Islands returned unexpected error: %v", err)
	}

	for _, id := range islands {
		if tapped, _ := g.IsTapped(id); !tapped {
			t.Errorf("IsTapped(Island %d) = false, want true: the five Islands pay {2}{2}{U}", id)
		}
	}
}

// TestACastIsPaidWithoutTheManaAbilityThatDealsDamage is about the game's policy, not a rule (see paying.manaSources): Ancient Tomb and two Forests could each help to pay the {1}{G} of Grizzly Bears. The game leaves out the Tomb,
// as it couldn't undo the damage if the cast were illegal: it taps the Forests, though the Tomb entered first, and player 0 is dealt no damage.
func TestACastIsPaidWithoutTheManaAbilityThatDealsDamage(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	tomb := engine.PutOntoBattlefield(g, 0, "Ancient Tomb")
	for range 2 {
		engine.PutOntoBattlefield(g, 0, "Forest")
	}
	life := g.Life(0)

	if err := g.CastSpell(0, engine.PutInHand(g, 0, "Grizzly Bears")[0], engine.CastChoices{}); err != nil {
		t.Fatalf("CastSpell(0, Grizzly Bears) returned unexpected error: %v", err)
	}

	if tapped, _ := g.IsTapped(tomb); tapped {
		t.Error("IsTapped(Ancient Tomb) = true, want false: the Forests pay")
	}
	if got := g.Life(0); got != life {
		t.Errorf("Life(0) = %d, want %d", got, life)
	}
}

// TestRule601_2g_ASourceWhoseManaPaysNothingLeftIsPassedOver checks 601.2g, 118.3: Llanowar Elves's {G} is payable and paid with a Forest though an Island entered before it, and Growth Spiral's {G}{U}
// with a Forest and Birds of Paradise, which entered first and adds the {U}, not the {G} the Forest alone could add besides.
func TestRule601_2g_ASourceWhoseManaPaysNothingLeftIsPassedOver(t *testing.T) {
	t.Parallel()

	growthSpiral := model.PartlyWired(model.Instant(model.CopiableValues{
		Name: "Growth Spiral", ManaCost: model.ManaCost{Symbols: model.Mana{model.ColorGreen: 1, model.ColorBlue: 1}},
		Abilities: []model.Ability{model.SpellAbility{Effect: model.Do(func(model.Ctx) {})}},
	}), "what it does as it resolves, which the test doesn't read")
	for _, tc := range []struct {
		spell   string
		sources []string
	}{
		{spell: "Llanowar Elves", sources: []string{"Island", "Forest"}},
		{spell: "Growth Spiral", sources: []string{"Birds of Paradise", "Forest"}},
	} {
		t.Run(tc.spell, func(t *testing.T) {
			t.Parallel()

			g, _ := newNamedCostGame(t, []*model.OracleCard{growthSpiral}, tc.sources...)
			card := engine.PutInHand(g, 0, tc.spell)[0]

			if !mustPayable(t, g, card) {
				t.Errorf("Actions(0) lists casting %s Payable false, want true", tc.spell)
			}
			if err := g.CastSpell(0, card, engine.CastChoices{}); err != nil {
				t.Errorf("CastSpell(0, %s) returned unexpected error: %v", tc.spell, err)
			}
		})
	}
}
