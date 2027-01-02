package engine_test

// Raffine's Informant: "When this creature enters, it connives."
// Act of Aggression: "Gain control of target creature an opponent controls until end of turn. Untap that creature. It gains haste until end of turn."
// Change of Plans: "Each of X target creatures you control connive. You may have any number of them phase out."
// Raffine, Scheming Seer: "Flying, ward {1}. Whenever you attack, target attacking creature connives X, where X is the number of attacking creatures."
// Spymaster's Vault: "{B}, {T}: Target creature you control connives X, where X is the number of creatures that died this turn."

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/engine/choices"
	"mtg-engine/model"
)

// TestRule701_50a_ADiscardedNonlandCardGivesACounter checks 701.50a: the permanent's controller draws a card and discards it, and gets a +1/+1 counter for a nonland card alone.
func TestRule701_50a_ADiscardedNonlandCardGivesACounter(t *testing.T) {
	t.Parallel()

	for drawn, counters := range map[string]int{"Grizzly Bears": 1, "Forest": 0} {
		t.Run(drawn, func(t *testing.T) {
			t.Parallel()

			g := mustStartConniving(t, drawn)

			informant := mustCastInformant(t, g)
			mustResolveStack(t, g)

			if got, want := names(g, g.Graveyard(0)), []string{drawn}; !slices.Equal(got, want) {
				t.Errorf("Graveyard(0) = %q, want %q", got, want)
			}
			if got := g.Counters(informant, model.CounterKindPlusOnePlusOne); got != counters {
				t.Errorf("+1/+1 counters = %d, want %d", got, counters)
			}
		})
	}
}

// TestRule701_50a_ThePermanentsControllerConnives checks 701.50a: player 1 gains control of the Informant with its ability on the stack, so player 1 draws and discards,
// though player 0 controls the ability.
func TestRule701_50a_ThePermanentsControllerConnives(t *testing.T) {
	t.Parallel()

	g := mustStartConniving(t, "Forest")
	engine.PutOnTopOfLibrary(g, 1, "Grizzly Bears")
	informant := mustCastInformant(t, g)
	mustStealWithActOfAggression(t, g, informant)

	mustResolveStack(t, g)

	if got, want := names(g, g.Graveyard(1)), []string{"Act of Aggression", "Grizzly Bears"}; !slices.Equal(got, want) {
		t.Errorf("Graveyard(1) = %q, want %q", got, want)
	}
	if got := g.Counters(informant, model.CounterKindPlusOnePlusOne); got != 1 || len(g.Graveyard(0)) != 0 {
		t.Errorf("+1/+1 counters = %d, Graveyard(0) = %q, want 1 and empty", got, names(g, g.Graveyard(0)))
	}
}

// TestRule701_50a_ThePermanentsControllerPutsTheCounter checks 701.50a, 122.6a: player 1, who has gained control of the Informant, puts the counter,
// which their Vorinclex, Monstrous Raider doubles.
func TestRule701_50a_ThePermanentsControllerPutsTheCounter(t *testing.T) {
	t.Parallel()

	g := mustStartConniving(t, "Forest")
	engine.PutOnTopOfLibrary(g, 1, "Grizzly Bears")
	engine.PutOntoBattlefield(g, 1, vorinclex)
	informant := mustCastInformant(t, g)
	mustStealWithActOfAggression(t, g, informant)

	mustResolveStack(t, g)

	if got := g.Counters(informant, model.CounterKindPlusOnePlusOne); got != 2 {
		t.Errorf("+1/+1 counters = %d, want 2", got)
	}
}

// TestRule701_50b_APermanentThatLeftTheBattlefieldStillConnives checks 701.50b: its last controller, player 1, draws and discards, and no counter is put.
func TestRule701_50b_APermanentThatLeftTheBattlefieldStillConnives(t *testing.T) {
	t.Parallel()

	for name, leave := range map[string]func(*engine.Game, model.ObjectID){"exiled": engine.ExilePermanent, "returned": engine.ReturnToHand} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			g := mustStartConniving(t, "Forest")
			engine.PutOnTopOfLibrary(g, 1, "Grizzly Bears")
			informant := mustCastInformant(t, g)
			mustStealWithActOfAggression(t, g, informant)
			passAll(t, g) // Act of Aggression resolves
			leave(g, informant)

			mustResolveStack(t, g)

			if got, want := names(g, g.Graveyard(1)), []string{"Act of Aggression", "Grizzly Bears"}; !slices.Equal(got, want) {
				t.Errorf("Graveyard(1) = %q, want %q", got, want)
			}
			for _, id := range append(g.Exile(), g.Hand(0)...) {
				if got := g.Counters(id, model.CounterKindPlusOnePlusOne); got != 0 {
					t.Errorf("+1/+1 counters on %s = %d, want 0", g.Name(id), got)
				}
			}
		})
	}
}

// TestRule701_9c_ACardDiscardedIntoALibraryIsNoNonlandCard checks 701.9c: with Library of Leng the card drawn is discarded onto the library, where it has no characteristics.
func TestRule701_9c_ACardDiscardedIntoALibraryIsNoNonlandCard(t *testing.T) {
	t.Parallel()

	g := mustStartConniving(t, "Grizzly Bears")
	engine.PutOntoBattlefield(g, 0, "Library of Leng")

	informant := mustCastInformant(t, g)
	mustResolveStack(t, g)

	if got := g.Counters(informant, model.CounterKindPlusOnePlusOne); got != 0 || len(g.Graveyard(0)) != 0 {
		t.Errorf("+1/+1 counters = %d, Graveyard(0) = %q, want 0 and empty", got, names(g, g.Graveyard(0)))
	}
}

// TestRule701_50c_TheControllerChoosesWhichOfTheirPermanentsConnivesNext checks 701.50c: player 0 has the second of their two targets connive first, so it discards the first card drawn.
func TestRule701_50c_TheControllerChoosesWhichOfTheirPermanentsConnivesNext(t *testing.T) {
	t.Parallel()

	var offered [][]string
	chooser := conniveLast{offered: &offered}
	g := mustStartAt(t, engine.Config{Catalog: mustCatalog(t, changeOfPlans()), Chooser: chooser}, engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players: []engine.PlayerStart{
			{Life: 20, Library: engine.NewLibrary("Forest", "Grizzly Bears")}, // the Bears are on top
			{Life: 20},
		},
		Battlefield: []engine.Permanent{{Card: "Grizzly Bears"}, {Card: "Hill Giant"}},
	})
	bears, giant := g.Permanents(0)[0], g.Permanents(0)[1]

	mustCastWith(t, g, 0, "Change of Plans", engine.CastChoices{X: 2, Targets: [][]model.Target{{model.TargetObject(bears), model.TargetObject(giant)}}},
		model.ColorBlue, model.ColorBlue, model.ColorBlue, model.ColorBlue)
	mustResolveStack(t, g)

	if got := []int{g.Counters(bears, model.CounterKindPlusOnePlusOne), g.Counters(giant, model.CounterKindPlusOnePlusOne)}; !slices.Equal(got, []int{0, 1}) {
		t.Errorf("+1/+1 counters on the Bears and the Giant = %v, want [0 1]", got)
	}
	if want := [][]string{{"Grizzly Bears", "Hill Giant"}}; len(offered) != 1 || !slices.Equal(offered[0], want[0]) {
		t.Errorf("permanents offered = %v, want %v: the one left needs no choice", offered, want)
	}
}

// TestRule701_50d_ConniveNDrawsAndDiscardsNCards checks 701.50d: two attackers make Raffine's target connive 2, one counter for each nonland card discarded.
func TestRule701_50d_ConniveNDrawsAndDiscardsNCards(t *testing.T) {
	t.Parallel()

	for name, tc := range map[string]struct {
		library  []string
		counters int
	}{
		"two_nonlands":         {library: []string{"Grizzly Bears", "Hill Giant"}, counters: 2},
		"a_land_and_a_nonland": {library: []string{"Forest", "Hill Giant"}, counters: 1},
		"two_lands":            {library: []string{"Forest", "Island"}, counters: 0},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			g := mustStartAt(t, engine.Config{Catalog: mustCatalog(t, raffine())}, engine.Start{
				Turn: 3, Step: model.StepBeginningOfCombat,
				Players:     []engine.PlayerStart{{Life: 20, Library: engine.NewLibrary(tc.library...)}, {Life: 20}},
				Battlefield: []engine.Permanent{{Card: "Raffine, Scheming Seer"}, {Card: "Grizzly Bears"}},
			})
			seer, bears := g.Permanents(0)[0], g.Permanents(0)[1]
			passAll(t, g)

			mustDeclareAttackers(t, g, model.Attack{Attacker: seer, Defender: 1}, model.Attack{Attacker: bears, Defender: 1})
			mustResolveStack(t, g)

			if got := g.Counters(seer, model.CounterKindPlusOnePlusOne); got != tc.counters || len(g.Graveyard(0)) != len(tc.library) || len(g.Hand(0)) != 0 {
				t.Errorf("+1/+1 counters = %d, Graveyard(0) = %q, Hand(0) = %q, want %d counters and %d cards discarded", got, names(g, g.Graveyard(0)), names(g, g.Hand(0)), tc.counters, len(tc.library))
			}
		})
	}
}

// TestRule701_50e_ConnivingZeroDoesNothing checks 701.50e: no creature died this turn, so nothing is drawn or discarded.
func TestRule701_50e_ConnivingZeroDoesNothing(t *testing.T) {
	t.Parallel()

	g := mustStartAt(t, engine.Config{Catalog: mustCatalog(t, spymastersVault())}, engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players:     []engine.PlayerStart{{Life: 20, Hand: []string{"Forest"}, Library: engine.NewLibrary("Hill Giant")}, {Life: 20}},
		Battlefield: []engine.Permanent{{Card: "Spymaster's Vault"}, {Card: "Grizzly Bears"}},
	})
	vault, bears := g.Permanents(0)[0], g.Permanents(0)[1]

	engine.AddMana(g, 0, model.ColorBlack)
	if err := g.ActivateAbility(0, vault, 0, engine.CastChoices{Targets: oneEach(model.TargetObject(bears))}); err != nil {
		t.Fatalf("ActivateAbility(0, Spymaster's Vault) returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)

	if hand, library := names(g, g.Hand(0)), names(g, g.Library(0)); !slices.Equal(hand, []string{"Forest"}) || !slices.Equal(library, []string{"Hill Giant"}) {
		t.Errorf("Hand(0) = %q, Library(0) = %q, want them untouched", hand, library)
	}
}

// mustStartConniving starts a game of player 0's main phase with Raffine's Informant in their hand, the card on top of their library.
func mustStartConniving(t *testing.T, top string) *engine.Game {
	t.Helper()

	cfg := engine.Config{Catalog: mustCatalog(t, raffinesInformant(), actOfAggression())}
	g := mustStartAt(t, cfg, startAt(model.StepPrecombatMain))
	engine.PutOnTopOfLibrary(g, 0, top)
	return g
}

// mustCastInformant has player 0 cast Raffine's Informant and everyone let it resolve, so that its ability is on the stack, and returns the permanent.
func mustCastInformant(t *testing.T, g *engine.Game) model.ObjectID {
	t.Helper()

	mustCastWith(t, g, 0, "Raffine's Informant", engine.CastChoices{}, model.ColorWhite, model.ColorWhite)
	passAll(t, g)
	return g.Permanents(0)[len(g.Permanents(0))-1]
}

// conniveLast has the last permanent offered connive next, and records the names of those offered.
type conniveLast struct {
	engine.DefaultChooser

	offered *[][]string
}

func (c conniveLast) Choose(v engine.PlayerView, choice choices.Choice) (chosen []int, ok bool) {
	if choice.Purpose.Action != model.ActionConnive {
		return c.DefaultChooser.Choose(v, choice)
	}
	var offered []string
	for _, o := range choice.Options {
		offered = append(offered, v.Name(o.Object))
	}
	*c.offered = append(*c.offered, offered)
	return []int{len(choice.Options) - 1}, true
}

func raffinesInformant() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name:      "Raffine's Informant",
		ManaCost:  model.ManaCost{Generic: 1, Symbols: model.Mana{model.ColorWhite: 1}},
		Types:     model.NewTypeSet(model.CardTypeCreature),
		Subtypes:  model.ListOf("Human", "Wizard"),
		Power:     2,
		Toughness: 1,
		Oracle:    "When this creature enters, it connives.",
		Abilities: []model.Ability{
			model.Whenever(model.Enters(model.This()), model.Do(func(ctx model.Ctx) { ctx.Connive(1, ctx.Source()) })).Paragraph(1),
		},
	})
}

func changeOfPlans() *model.OracleCard {
	targets := model.Exactly(func(v model.View) int { return v.X() }, model.TargetPermanent(model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeCreature), Controller: model.You()}))
	return model.Instant(model.CopiableValues{
		Name:     "Change of Plans",
		ManaCost: model.ManaCost{X: 1, Generic: 1, Symbols: model.Mana{model.ColorBlue: 1}},
		Types:    model.NewTypeSet(model.CardTypeInstant),
		Oracle:   "Each of X target creatures you control connive. You may have any number of them phase out.",
		Abilities: []model.Ability{
			model.SpellAbility{Effect: model.On(targets, func(ctx model.Ctx, creatures []model.ObjectID) {
				ctx.Connive(1, creatures...) // the phasing out that follows is left out
			})},
		},
	})
}

func raffine() *model.OracleCard {
	attacking := model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeCreature), Attacking: true}
	return model.Permanent(model.CopiableValues{
		Name:       "Raffine, Scheming Seer",
		ManaCost:   model.ManaCost{Symbols: model.Mana{model.ColorWhite: 1, model.ColorBlue: 1, model.ColorBlack: 1}},
		Supertypes: model.NewSupertypeSet(model.SupertypeLegendary),
		Types:      model.NewTypeSet(model.CardTypeCreature),
		Subtypes:   model.ListOf("Sphinx", "Demon"),
		Power:      1,
		Toughness:  4,
		Keywords:   model.NewKeywordSet(model.KeywordFlying),
		Oracle:     "Flying, ward {1}\nWhenever you attack, target attacking creature connives X, where X is the number of attacking creatures.",
		Abilities: []model.Ability{
			model.Ward(model.Generic(1)).Paragraph(1),
			model.Whenever(model.PlayerAttacks(model.You()), model.On(model.TargetPermanent(attacking), func(ctx model.Ctx, targets []model.ObjectID) {
				ctx.Connive(len(ctx.Permanents(attacking)), targets...)
			})).Paragraph(2),
		},
	})
}

func spymastersVault() *model.OracleCard {
	yours := model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeCreature), Controller: model.You()}
	return model.Permanent(model.CopiableValues{
		Name:   "Spymaster's Vault",
		Types:  model.NewTypeSet(model.CardTypeLand),
		Oracle: "{B}, {T}: Target creature you control connives X, where X is the number of creatures that died this turn.",
		Abilities: []model.Ability{
			model.ActivatedAbility{
				Cost: model.Cost{Mana: model.ManaCost{Symbols: model.Mana{model.ColorBlack: 1}}, Tap: true},
				Effect: model.On(model.TargetPermanent(yours), func(ctx model.Ctx, targets []model.ObjectID) {
					died := 0
					for _, p := range ctx.Players() {
						for _, card := range ctx.Graveyard(p, model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeCreature)}) {
							if ctx.DiedThisTurn(card) {
								died++
							}
						}
					}
					ctx.Connive(died, targets...)
				}),
			},
		},
	})
}

// TestRule701_50f_APermanentConnivesThoughNoCounterCanBePutOnIt checks 701.50f: Iron Monger triggers on an exiled permanent conniving, and on one that discards a land.
func TestRule701_50f_APermanentConnivesThoughNoCounterCanBePutOnIt(t *testing.T) {
	t.Parallel()

	for name, before := range map[string]func(*engine.Game, model.ObjectID){
		"a_land_discarded": func(*engine.Game, model.ObjectID) {},
		"exiled":           engine.ExilePermanent,
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			cfg := engine.Config{Catalog: mustCatalog(t, raffinesInformant(), ironMonger())}
			g := mustStartAt(t, cfg, startAt(model.StepPrecombatMain, engine.Permanent{Card: "Iron Monger, Sadistic Tycoon"}))
			engine.PutOnTopOfLibrary(g, 0, "Forest")
			monger := g.Permanents(0)[0]
			informant := mustCastInformant(t, g)
			before(g, informant) // as its ability is on the stack

			mustResolveStack(t, g)

			if got := g.Counters(monger, model.CounterKindPlusOnePlusOne); got != 1 {
				t.Errorf("+1/+1 counters on Iron Monger = %d, want 1", got)
			}
		})
	}
}

// TestRule701_50e_ConnivingZeroTriggersNothing checks 701.50e: Iron Monger sees no permanent connive.
func TestRule701_50e_ConnivingZeroTriggersNothing(t *testing.T) {
	t.Parallel()

	g := mustStartAt(t, engine.Config{Catalog: mustCatalog(t, spymastersVault(), ironMonger())}, engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players:     []engine.PlayerStart{{Life: 20}, {Life: 20}},
		Battlefield: []engine.Permanent{{Card: "Spymaster's Vault"}, {Card: "Iron Monger, Sadistic Tycoon"}},
	})
	vault, monger := g.Permanents(0)[0], g.Permanents(0)[1]

	engine.AddMana(g, 0, model.ColorBlack)
	if err := g.ActivateAbility(0, vault, 0, engine.CastChoices{Targets: oneEach(model.TargetObject(monger))}); err != nil {
		t.Fatalf("ActivateAbility(0, Spymaster's Vault) returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)

	if got := g.Counters(monger, model.CounterKindPlusOnePlusOne); got != 0 {
		t.Errorf("+1/+1 counters on Iron Monger = %d, want 0", got)
	}
}

func ironMonger() *model.OracleCard {
	yourCreature := model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeCreature), Controller: model.You()}
	villains := model.ObjectFilter{Subtypes: model.ListOf("Villain"), Controller: model.You()}
	return model.Permanent(model.CopiableValues{
		Name:       "Iron Monger, Sadistic Tycoon",
		ManaCost:   model.ManaCost{Generic: 2, Symbols: model.Mana{model.ColorBlack: 1}},
		Supertypes: model.NewSupertypeSet(model.SupertypeLegendary),
		Types:      model.NewTypeSet(model.CardTypeArtifact, model.CardTypeCreature),
		Subtypes:   model.ListOf("Human", "Villain"),
		Power:      2,
		Toughness:  2,
		Keywords:   model.NewKeywordSet(model.KeywordFlying),
		Oracle:     "Flying\nWhenever a creature you control connives, put a +1/+1 counter on each Villain you control.",
		Abilities: []model.Ability{
			model.Whenever(model.Connives(model.A(yourCreature)), model.Do(func(ctx model.Ctx) {
				ctx.PutCounters(model.CounterKindPlusOnePlusOne, 1, ctx.Permanents(villains)...)
			})).Paragraph(2),
		},
	})
}
