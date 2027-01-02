package engine_test

import (
	"errors"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/engine/spellcast"
	"mtg-engine/model"
)

// Cost effects read the spell being cast, as it would be on the stack in the form chosen (601.2f, 601.3e), not the card where it sits.

// mustNewTestGameInMainPhase is [mustNewGameInMainPhase] for a game with the cards besides those of [mustCatalog].
func mustNewTestGameInMainPhase(t *testing.T, cards ...*model.OracleCard) *engine.Game {
	t.Helper()

	cfg := engine.Config{Catalog: mustCatalog(t, cards...)}
	decks := make([]engine.Deck, 4)
	for p := range decks {
		decks[p].Library = []string{"Island", "Island", "Island", "Island", "Island"}
	}
	g := mustNewGameFrom(t, cfg, decks)
	passAll(t, g) // upkeep
	passAll(t, g) // draw
	if got := g.Step(); got != model.StepPrecombatMain {
		t.Fatalf("Step() = %v, want %v", got, model.StepPrecombatMain)
	}
	return g
}

// costEffectCard returns a noncreature permanent with the name whose static ability adds generic mana to the cost of the spells the filter covers (611.3).
func costEffectCard(name string, spells model.CostFilter, generic int) *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name: name, Types: model.NewTypeSet(model.CardTypeArtifact),
		Abilities: []model.Ability{
			model.Static{Effect: model.Continuous{Rules: []model.ScopedRulesMod{{Mod: model.SpellCostEffect{Spells: spells, Generic: generic}}}}},
		},
	})
}

// TestRule601_2f_ThaliaTaxesStompAsAnInstant checks 601.2f, 716.3a-b: Thalia's "Noncreature spells cost {1} more to cast" reads the spell, which cast as
// Stomp is an instant: the card in the hand is a creature, the spell isn't.
func TestRule601_2f_ThaliaTaxesStompAsAnInstant(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	giant := engine.PutInHand(g, 0, "Bonecrusher Giant")[0]
	engine.PutOntoBattlefield(g, 1, "Thalia, Guardian of Thraben")

	// Bonecrusher Giant, a creature spell: {2}{R}, not taxed.
	// Stomp, an instant spell: {1}{R} + {1} = {2}{R}.
	wantOffers(t, g, "Bonecrusher Giant",
		castOffer{Way: spellcast.Way{From: model.ZoneHand}, Cost: manaCost(2, R)},
		castOffer{Way: spellcast.Way{From: model.ZoneHand, Form: model.FormAdventure}, Cost: manaCost(2, R)},
	)

	engine.AddMana(g, 0, model.ColorRed)
	engine.AddMana(g, 0, model.ColorRed)
	err := g.CastSpell(0, giant, engine.CastChoices{Way: spellcast.Way{Form: model.FormAdventure}, Targets: oneEach(model.TargetPlayer(1))})
	if !errors.Is(err, engine.ErrNotEnoughMana) {
		t.Errorf("CastSpell(Stomp) with {R}{R} error = %v, want %v: it costs {2}{R}", err, engine.ErrNotEnoughMana)
	}
}

// TestRule601_2f_CostEffectReadsTheFormCast checks 601.2f, 716.3b: a cost effect that names a subtype sees the Adventure's, which the card in the hand
// doesn't have (716.4).
func TestRule601_2f_CostEffectReadsTheFormCast(t *testing.T) {
	t.Parallel()

	adventures := func(_ model.View, c model.AnnouncedCasting) bool { return c.Spell.Subtypes.Has(model.SubtypeAdventure) }
	g := mustNewTestGameInMainPhase(t, costEffectCard("Taxing Storybook", adventures, 1))
	engine.PutInHand(g, 0, "Bonecrusher Giant")
	engine.PutOntoBattlefield(g, 1, "Taxing Storybook")

	// Bonecrusher Giant, a Giant: {2}{R}, not taxed. Stomp, an Adventure: {1}{R} + {1} = {2}{R}.
	wantOffers(t, g, "Bonecrusher Giant",
		castOffer{Way: spellcast.Way{From: model.ZoneHand}, Cost: manaCost(2, R)},
		castOffer{Way: spellcast.Way{From: model.ZoneHand, Form: model.FormAdventure}, Cost: manaCost(2, R)},
	)
}

// TestRule601_2f_CostEffectReadsTheZoneCastFrom checks 601.2a, 601.2f, 716.3d: "spells cast from exile" is the zone the spell is cast from;
// the spell itself is on the stack.
func TestRule601_2f_CostEffectReadsTheZoneCastFrom(t *testing.T) {
	t.Parallel()

	fromExile := func(_ model.View, c model.AnnouncedCasting) bool {
		return c.From == model.ZoneExile && c.Spell.Zone == model.ZoneStack
	}
	g := mustNewTestGameInMainPhase(t, costEffectCard("Exile Toll", fromExile, 1))
	giant := engine.PutInHand(g, 0, "Bonecrusher Giant")[0]
	engine.PutOntoBattlefield(g, 1, "Exile Toll")

	// From the hand, not taxed: Bonecrusher Giant {2}{R}, Stomp {1}{R}.
	wantOffers(t, g, "Bonecrusher Giant",
		castOffer{Way: spellcast.Way{From: model.ZoneHand}, Cost: manaCost(2, R)},
		castOffer{Way: spellcast.Way{From: model.ZoneHand, Form: model.FormAdventure}, Cost: manaCost(1, R)},
	)
	mustCastID(t, g, 0, giant, engine.CastChoices{Way: spellcast.Way{Form: model.FormAdventure}, Targets: oneEach(model.TargetPlayer(1))}, model.ColorRed, model.ColorRed)
	mustResolveStack(t, g)
	// From exile, after Stomp resolved (716.3d): {2}{R} + {1} = {3}{R}.
	wantOffers(t, g, "Bonecrusher Giant", castOffer{Way: spellcast.Way{From: model.ZoneExile}, Via: "Stomp", Cost: manaCost(3, R)})
}

// TestRule305_9_ALandIsCastOnlyAsANonlandForm checks 305.9, 601.3e, 716.3a: the form cast is what is evaluated, so a land card may be cast as its
// Adventure, an instant, but not as itself; and a form that is a land can't be cast either.
func TestRule305_9_ALandIsCastOnlyAsANonlandForm(t *testing.T) {
	t.Parallel()

	lodge := model.Permanent(model.CopiableValues{Name: "Storied Lodge", Types: model.NewTypeSet(model.CardTypeLand)})
	tale := model.Instant(model.CopiableValues{
		Name: "Tall Tale", ManaCost: model.ManaCost{Symbols: model.Mana{model.ColorGreen: 1}}, Subtypes: model.ListOf(model.SubtypeAdventure),
		Abilities: []model.Ability{
			model.SpellAbility{Effect: model.Do(func(model.Ctx) {})},
		},
	})
	arbor := model.Prototype(model.Permanent(model.CopiableValues{
		Name: "Prototype Arbor", Types: model.NewTypeSet(model.CardTypeLand, model.CardTypeCreature), Power: 1, Toughness: 1,
	}), model.ManaCost{Generic: 1}, 1, 1)
	g := mustNewTestGameInMainPhase(t, model.Adventurer(lodge, tale), arbor)
	card := engine.PutInHand(g, 0, "Storied Lodge")[0]
	prototype := engine.PutInHand(g, 0, "Prototype Arbor")[0]

	wantOffers(t, g, "Storied Lodge", castOffer{Way: spellcast.Way{From: model.ZoneHand, Form: model.FormAdventure}, Cost: manaCost(0, G)})
	if err := g.CastSpell(0, card, engine.CastChoices{}); !errors.Is(err, engine.ErrCantCastLand) {
		t.Errorf("CastSpell(Storied Lodge) error = %v, want %v", err, engine.ErrCantCastLand)
	}
	wantOffers(t, g, "Prototype Arbor")
	if err := g.CastSpell(0, prototype, engine.CastChoices{Way: spellcast.Way{Form: model.FormPrototyped}}); !errors.Is(err, engine.ErrCantCastLand) {
		t.Errorf("CastSpell(Prototype Arbor prototyped) error = %v, want %v", err, engine.ErrCantCastLand)
	}
}

// TestRule601_2f_ASpellCostsLessIfItTargetsATappedCreature checks 601.2f, 601.2c: Magnificent End's "This spell costs {3} less to cast if it targets a tapped
// creature" reads the target chosen, which the cost of a spell that is only begun (601.3) doesn't yet know.
func TestRule601_2f_ASpellCostsLessIfItTargetsATappedCreature(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name    string
		tapped  bool
		wantErr error
	}{
		{name: "tapped", tapped: true},
		{name: "untapped", wantErr: engine.ErrNotEnoughMana},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			g := mustNewGameInMainPhase(t)
			bears := engine.PutOntoBattlefield(g, 1, "Grizzly Bears")
			if tc.tapped {
				engine.Tap(g, bears)
			}
			end := engine.PutInHand(g, 0, "Magnificent End")[0]
			engine.AddMana(g, 0, model.ColorWhite)
			engine.AddMana(g, 0, model.ColorWhite)

			err := g.CastSpell(0, end, engine.CastChoices{Targets: oneEach(model.TargetObject(bears))})
			if !errors.Is(err, tc.wantErr) {
				t.Errorf("CastSpell(Magnificent End) with {W}{W} targeting a creature that is tapped = %v: error = %v, want %v", tc.tapped, err, tc.wantErr)
			}
		})
	}
}

// TestRule601_2f_ASpellCostsMoreIfItTargetsThePermanent checks 601.2f, 601.2c: Charix's "Spells your opponents cast that target Charix cost {2} more to cast"
// reads the targets chosen, and only those of the spells its controller's opponents cast.
func TestRule601_2f_ASpellCostsMoreIfItTargetsThePermanent(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	charix := engine.PutOntoBattlefield(g, 1, "Charix, the Raging Isle")
	bears := engine.PutOntoBattlefield(g, 1, "Grizzly Bears")
	swords := engine.PutInHand(g, 0, "Swords to Plowshares")[0]
	engine.AddMana(g, 0, model.ColorWhite)

	// Swords to Plowshares costs {W}: {2}{W} when it targets Charix, which one {W} doesn't pay.
	if err := g.CastSpell(0, swords, engine.CastChoices{Targets: oneEach(model.TargetObject(charix))}); !errors.Is(err, engine.ErrNotEnoughMana) {
		t.Errorf("CastSpell(Swords to Plowshares) at Charix with {W} error = %v, want %v", err, engine.ErrNotEnoughMana)
	}
	if err := g.CastSpell(0, swords, engine.CastChoices{Targets: oneEach(model.TargetObject(bears))}); err != nil {
		t.Errorf("CastSpell(Swords to Plowshares) at another creature with {W} error = %v, want none", err)
	}
}

// TestRule601_2f_ACostEffectReadsTheValueOfX checks 601.2f, 202.3e: Spectacle Mage's "Instant and sorcery spells you cast with mana value 5 or greater cost {1} less"
// reads the mana value of Stroke of Genius, {X}{2}{U}, with the X chosen: 5 for X = 2, so that its cost, {2}{2}{U}, is {1} less, and 4 for X = 1, which isn't.
func TestRule601_2f_ACostEffectReadsTheValueOfX(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name    string
		mage    bool
		x       int
		wantErr error
	}{
		{name: "mana_value_5", mage: true, x: 2},
		{name: "mana_value_5_without_the_effect", x: 2, wantErr: engine.ErrNotEnoughMana},
		{name: "mana_value_6", mage: true, x: 3, wantErr: engine.ErrNotEnoughMana}, // 6 mana less 1 is 5
		{name: "mana_value_4", mage: true, x: 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			g := mustNewGameInMainPhase(t)
			if tc.mage {
				engine.PutOntoBattlefield(g, 0, "Spectacle Mage")
			}
			stroke := engine.PutInHand(g, 0, "Stroke of Genius")[0]
			for range 4 {
				engine.AddMana(g, 0, model.ColorBlue)
			}

			err := g.CastSpell(0, stroke, engine.CastChoices{Targets: oneEach(model.TargetPlayer(0)), X: tc.x})
			if !errors.Is(err, tc.wantErr) {
				t.Errorf("CastSpell(Stroke of Genius, X = %d) with {U}{U}{U}{U} error = %v, want %v", tc.x, err, tc.wantErr)
			}
		})
	}
}

// TestRule601_2f_ACostEffectReducesTheManaPaidForX checks 601.2f, 107.3: the value chosen for X is generic mana of the total cost before cost effects apply,
// so that Krosan Drover's "Creature spells you cast with mana value 6 or greater cost {2} less" lowers the {X}{X} of Walking Ballista: X = 3 is {6}, then {4}.
func TestRule601_2f_ACostEffectReducesTheManaPaidForX(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name    string
		mana    int
		wantErr error
	}{
		{name: "enough", mana: 4},
		{name: "not_enough", mana: 3, wantErr: engine.ErrNotEnoughMana},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			g := mustNewGameInMainPhase(t)
			engine.PutOntoBattlefield(g, 0, "Krosan Drover")
			ballista := engine.PutInHand(g, 0, "Walking Ballista")[0]
			for range tc.mana {
				engine.AddMana(g, 0, model.ColorColorless)
			}

			err := g.CastSpell(0, ballista, engine.CastChoices{X: 3})
			if !errors.Is(err, tc.wantErr) {
				t.Errorf("CastSpell(Walking Ballista, X = 3) with %d mana error = %v, want %v", tc.mana, err, tc.wantErr)
			}
		})
	}
}

// TestRule601_2f_TotalCostEffectCountsX checks 601.2f, 107.3: Trinisphere raises the total cost, which holds the mana paid for X, to three:
// Walking Ballista with X = 1 costs {2}, so {3}, not {3} more.
func TestRule601_2f_TotalCostEffectCountsX(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	engine.PutOntoBattlefield(g, 1, "Trinisphere")
	ballista := engine.PutInHand(g, 0, "Walking Ballista")[0]
	for range 3 {
		engine.AddMana(g, 0, model.ColorColorless)
	}

	if err := g.CastSpell(0, ballista, engine.CastChoices{X: 1}); err != nil {
		t.Errorf("CastSpell(Walking Ballista, X = 1) with three mana error = %v, want none", err)
	}
}

// TestRule118_8_ASpellWithoutAnAdditionalCostIsCastWithNothingNamedForIt checks 118.8, 601.2b: Grizzly Bears has no additional cost, so player 0 naming a creature
// for one is refused with ErrIllegalPaid, and the creature stays.
func TestRule118_8_ASpellWithoutAnAdditionalCostIsCastWithNothingNamedForIt(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	elves := engine.PutOntoBattlefield(g, 0, "Llanowar Elves")
	bears := engine.PutInHand(g, 0, "Grizzly Bears")[0]
	engine.AddMana(g, 0, model.ColorGreen)
	engine.AddMana(g, 0, model.ColorGreen)

	if err := g.CastSpell(0, bears, engine.CastChoices{Paid: []model.ObjectID{elves}}); !errors.Is(err, engine.ErrIllegalPaid) {
		t.Errorf("CastSpell(0, Grizzly Bears, Paid: Llanowar Elves) = %v, want %v", err, engine.ErrIllegalPaid)
	}
	if !onBattlefield(g, 0, "Llanowar Elves") {
		t.Error("Llanowar Elves left the battlefield, want it to stay")
	}
}

// TestRule109_5_YourGraveyardInACostIsTheOneOfThePlayerWhoWouldCastTheSpell checks 109.5, 601.2f: Karador, Ghost Chieftain costs {1} less for each creature card in "your graveyard":
// cast by player 1, it counts the two in theirs, and not the one in player 0's.
func TestRule109_5_YourGraveyardInACostIsTheOneOfThePlayerWhoWouldCastTheSpell(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	engine.PutInGraveyard(g, 0, "Grizzly Bears")
	engine.PutInGraveyard(g, 1, "Grizzly Bears")
	engine.PutInGraveyard(g, 1, "Hill Giant")
	engine.PutOntoBattlefield(g, 1, "Vedalken Orrery") // so that player 1 may cast it on player 0's turn
	karador := engine.PutInHand(g, 1, "Karador, Ghost Chieftain")[0]

	total, err := g.CastCost(1, karador, engine.CastChoices{})
	if err != nil {
		t.Fatalf("CastCost(1, Karador) returned unexpected error: %v", err)
	}
	if got, want := total.Cost.Mana.Generic, 5-2; got != want {
		t.Errorf("CastCost(1, Karador) = %s, want {%d} of generic mana", formatCost(total.Cost), want)
	}
}

// TestRule702_125a_ACostLessForEachOpponentCountsThePlayersStillInTheGame checks 702.125a-c: each effect takes {1} off for each opponent there is as the cost is determined,
// a player who has left not counted, and two effects apply each.
func TestRule702_125a_ACostLessForEachOpponentCountsThePlayersStillInTheGame(t *testing.T) {
	t.Parallel()

	rally := func(name string) *model.OracleCard {
		return model.Permanent(model.CopiableValues{
			Name: name, Types: model.NewTypeSet(model.CardTypeArtifact),
			Abilities: []model.Ability{
				model.Static{Effect: model.Continuous{Rules: []model.ScopedRulesMod{{Mod: model.SpellCostEffect{
					Spells:  func(v model.View, c model.AnnouncedCasting) bool { return c.Player == v.You() },
					Generic: -1,
					ForEach: model.Opponents,
				}}}}},
			},
		})
	}
	colossus := model.Permanent(model.CopiableValues{
		Name: "Test Colossus", ManaCost: model.ManaCost{Generic: 8}, Types: model.NewTypeSet(model.CardTypeArtifact),
	})
	blaze := model.Permanent(model.CopiableValues{
		Name: "Test Blaze", ManaCost: model.ManaCost{X: 1}, Types: model.NewTypeSet(model.CardTypeArtifact),
	})
	g := mustNewTestGameInMainPhase(t, rally("Rallying Horn"), rally("Rallying Drum"), colossus, blaze)
	engine.PutInHand(g, 0, "Test Colossus")
	engine.PutOntoBattlefield(g, 0, "Rallying Horn")

	// Three opponents: {8} - {3}.
	wantOffers(t, g, "Test Colossus", castOffer{Way: spellcast.Way{From: model.ZoneHand}, Cost: manaCost(5)})
	mustConcede(t, g, 2)
	// Two opponents: {8} - {2}.
	wantOffers(t, g, "Test Colossus", castOffer{Way: spellcast.Way{From: model.ZoneHand}, Cost: manaCost(6)})
	engine.PutOntoBattlefield(g, 0, "Rallying Drum")
	wantOffers(t, g, "Test Colossus", castOffer{Way: spellcast.Way{From: model.ZoneHand}, Cost: manaCost(4)})
	// With one mana, {X} is up to 1 + 4.
	id := engine.PutInHand(g, 0, "Test Blaze")[0]
	engine.AddMana(g, 0, model.ColorColorless)
	wantValuesOfX(t, g, id, 0, 1, 2, 3, 4, 5)
}
