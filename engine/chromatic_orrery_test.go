package engine_test

import (
	"errors"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/engine/spellcast"
	"mtg-engine/model"
)

// TestRule609_4b_ChromaticOrreryLetsItsControllerSpendManaAsThoughItWereOfAnyColor checks 609.4b, 107.4c, 601.2h, 602.2b: Chromatic Orrery's "You may spend mana as though it were mana
// of any color" is about its controller, and every cost they pay with mana. Its own five colorless mana pay the {1}{G} of Grizzly Bears, which Actions and CastCost say is payable and CastSpell casts;
// two red mana pay the {1}{B}{G} of Necrogen Rotpriest's ability with a colorless one. A red and a green mana don't pay the {1}{C} of Spatial Contortion, whose {C} only colorless mana pays, the Orrery being tapped.
// Player 1, its controller's opponent, can't pay the {U} of Opt with a red mana. A cost asked for as a spell or ability resolves is paid so too (118.12a): its five colorless mana
// pay the {G}{G}{G}{G} of Force of Nature's upkeep trigger, so its controller takes no damage.
func TestRule609_4b_ChromaticOrreryLetsItsControllerSpendManaAsThoughItWereOfAnyColor(t *testing.T) {
	t.Parallel()

	t.Run("a_spell_with_its_own_mana", func(t *testing.T) {
		t.Parallel()

		g := mustNewGameInMainPhase(t)
		orrery := engine.PutOntoBattlefield(g, 0, "Chromatic Orrery")
		bears := engine.PutInHand(g, 0, "Grizzly Bears")[0]
		if err := g.TapForMana(0, orrery, engine.ManaChoice{Ability: 1}); err != nil { // its second ability
			t.Fatalf("TapForMana(0, Chromatic Orrery) returned unexpected error: %v", err)
		}
		wantOffers(t, g, "Grizzly Bears", castOffer{Way: spellcast.Way{From: model.ZoneHand}, Cost: manaCost(1, G), Payable: true})
		if total, err := g.CastCost(0, bears, engine.CastChoices{}); err != nil || !total.Payable {
			t.Errorf("CastCost(0, Grizzly Bears) = %+v, %v, want it payable", total, err)
		}
		mustCastID(t, g, 0, bears, engine.CastChoices{})
		if got := g.ManaInPool(0, model.ColorColorless); got != 3 {
			t.Errorf("ManaInPool(0, colorless) = %d, want 3: two of the five paid {1}{G}", got)
		}
	})
	t.Run("an_activated_ability", func(t *testing.T) {
		t.Parallel()

		g := mustNewGameInMainPhase(t)
		engine.PutOntoBattlefield(g, 0, "Chromatic Orrery")
		rotpriest := engine.PutOntoBattlefield(g, 0, necrogenRotpriest)
		for _, c := range []model.Color{R, R, model.ColorColorless} {
			engine.AddMana(g, 0, c)
		}
		if a := offered(g, 0, rotpriest)[necrogenGivesDeathtouch]; !a.Payable {
			t.Errorf("Actions(0) to activate Necrogen Rotpriest's ability = %+v, want it payable", a)
		}
		if err := g.ActivateAbility(0, rotpriest, necrogenGivesDeathtouch, engine.CastChoices{Targets: oneEach(model.TargetObject(rotpriest))}); err != nil {
			t.Errorf("ActivateAbility(0, Necrogen Rotpriest) with {R}{R}{C} returned unexpected error: %v", err)
		}
	})
	t.Run("colored_mana_doesnt_pay_colorless_mana", func(t *testing.T) {
		t.Parallel()

		g := mustNewGameInMainPhase(t)
		engine.Tap(g, engine.PutOntoBattlefield(g, 0, "Chromatic Orrery")) // its own {C} would pay it
		bears := engine.PutOntoBattlefield(g, 1, "Grizzly Bears")
		contortion := engine.PutInHand(g, 0, "Spatial Contortion")[0]
		engine.AddMana(g, 0, R)
		engine.AddMana(g, 0, G)
		wantOffers(t, g, "Spatial Contortion", castOffer{Way: spellcast.Way{From: model.ZoneHand}, Cost: manaCost(1, model.ColorColorless)})
		if err := g.CastSpell(0, contortion, engine.CastChoices{Targets: oneEach(model.TargetObject(bears))}); !errors.Is(err, engine.ErrNotEnoughMana) {
			t.Errorf("CastSpell(0, Spatial Contortion) with {R}{G} = %v, want %v", err, engine.ErrNotEnoughMana)
		}
	})
	t.Run("a_cost_asked_as_it_resolves", func(t *testing.T) {
		t.Parallel()

		cfg, decks := testConfig(t, forceOfNature())
		g := mustNewGameFrom(t, cfg, decks)
		engine.PutOntoBattlefield(g, 1, "Force of Nature")
		engine.PutOntoBattlefield(g, 1, "Chromatic Orrery")
		mustPassUntil(t, g, 2, model.StepUpkeep)
		resolveStack(t, g)
		if got := g.Life(1); got != 40 {
			t.Errorf("Life(1) = %d, want 40: Chromatic Orrery's mana paid {G}{G}{G}{G}", got)
		}
	})
	t.Run("not_an_opponent", func(t *testing.T) {
		t.Parallel()

		g := mustNewGameInMainPhase(t)
		engine.PutOntoBattlefield(g, 0, "Chromatic Orrery")
		opt := engine.PutInHand(g, 1, "Opt")[0]
		engine.AddMana(g, 1, R)
		mustPassToPlayer(t, g, 1)
		wantOffersOf(t, g, 1, "Opt", castOffer{Way: spellcast.Way{From: model.ZoneHand}, Cost: manaCost(0, U)})
		if err := g.CastSpell(1, opt, engine.CastChoices{}); !errors.Is(err, engine.ErrNotEnoughMana) {
			t.Errorf("CastSpell(1, Opt) with {R} = %v, want %v", err, engine.ErrNotEnoughMana)
		}
	})
}

// TestChromaticOrreryDrawsACardForEachColorAmongPermanentsItsControllerControls checks Chromatic Orrery's "{5}, {T}: Draw a card for each color among permanents you control"
// (ruling of 2020-06-23: colorless isn't a color): with Grizzly Bears, green, Hill Giant, red, and the Orrery, colorless, its controller draws two cards;
// player 1's Tekuthal, Inquiry Dominus, blue, isn't theirs. Its own mana pays the {5}.
func TestChromaticOrreryDrawsACardForEachColorAmongPermanentsItsControllerControls(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	orrery := engine.PutOntoBattlefield(g, 0, "Chromatic Orrery")
	engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
	engine.PutOntoBattlefield(g, 0, "Hill Giant")
	engine.PutOntoBattlefield(g, 1, "Tekuthal, Inquiry Dominus")
	engine.PutOnTopOfLibrary(g, 0, "Opt", "Opt", "Opt")
	for range 5 {
		engine.AddMana(g, 0, model.ColorColorless)
	}
	hand := len(g.Hand(0))
	if err := g.ActivateAbility(0, orrery, orreryDraws, engine.CastChoices{}); err != nil {
		t.Fatalf("ActivateAbility(0, Chromatic Orrery) returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)
	if got, want := len(g.Hand(0)), hand+2; got != want {
		t.Errorf("len(Hand(0)) = %d, want %d: green and red", got, want)
	}
}

// orreryDraws is the index of Chromatic Orrery's draw ability among its abilities.
const orreryDraws = 2

// TestRule609_4a_ManaOfAnyTypeAndOfAnyColorAtOnceAllowTheBroader checks 609.4a, 609.4b, 107.4c: player 0's Hostage Taker exiles player 1's Matter Reshaper, which player 0 may cast
// spending mana as though it were mana of any type, and player 0 controls a Chromatic Orrery, tapped, which lets them spend it as though it were of any color. Both apply,
// so the broader one does: three red mana pay its {2}{C}, which mana of any color alone wouldn't.
func TestRule609_4a_ManaOfAnyTypeAndOfAnyColorAtOnceAllowTheBroader(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	engine.PutOntoBattlefield(g, 1, "Matter Reshaper")
	mustCastID(t, g, 0, engine.PutInHand(g, 0, "Hostage Taker")[0], engine.CastChoices{}, U, B, B, B)
	mustResolveStack(t, g)                                             // the creature, then its trigger: Matter Reshaper is the only legal target
	engine.Tap(g, engine.PutOntoBattlefield(g, 0, "Chromatic Orrery")) // its own {C} would pay it
	for _, c := range mana(R, R, R) {
		engine.AddMana(g, 0, c)
	}
	wantOffers(t, g, "Matter Reshaper", castOffer{Way: spellcast.Way{From: model.ZoneExile}, Via: "Hostage Taker", Cost: manaCost(2, model.ColorColorless), Payable: true})
	mustCastID(t, g, 0, lastIn(g.Exile()), engine.CastChoices{})
}

// forceOfNature is Force of Nature's "At the beginning of your upkeep, Force of Nature deals 8 damage to you unless you pay {G}{G}{G}{G}", a cost asked for
// as it resolves with colored mana in it: those of package cards ask for generic mana only.
func forceOfNature() *model.OracleCard {
	return testCreature("Force of Nature",
		model.Whenever(model.BeginningOf(model.You(), model.StepUpkeep), model.Do(func(ctx model.Ctx) {
			if !ctx.MayPayMana(ctx.You(), model.ManaCost{Symbols: model.Mana{model.ColorGreen: 4}}) {
				ctx.Damage(ctx.Source(), 8, model.RecipientPlayers(ctx.You())...)
			}
		})),
	)
}
