package engine_test

// Merfolk Branchwalker: "When Merfolk Branchwalker enters, it explores."
// Act of Aggression: "Gain control of target creature an opponent controls until end of turn. Untap that creature. It gains haste until end of turn."

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/engine/choices"
	"mtg-engine/model"
)

// TestRule701_44a_AnExploredLandGoesIntoTheHand checks 701.44a: no counter, and nothing to choose.
func TestRule701_44a_AnExploredLandGoesIntoTheHand(t *testing.T) {
	t.Parallel()

	var asked []model.PlayerID
	g := mustStartExploring(t, exploreChoice{bins: true, asked: &asked})
	engine.PutOnTopOfLibrary(g, 0, "Forest")

	walker := mustCastBranchwalker(t, g)
	mustResolveStack(t, g)

	if got, want := names(g, g.Hand(0)), []string{"Forest"}; !slices.Equal(got, want) {
		t.Errorf("Hand(0) = %q, want %q", got, want)
	}
	if got := g.Counters(walker, model.CounterKindPlusOnePlusOne); got != 0 || len(asked) != 0 {
		t.Errorf("+1/+1 counters = %d, players asked = %v, want none", got, asked)
	}
}

// TestRule701_44a_AnExploredNonlandCardGivesACounterAndMayGoIntoTheGraveyard checks 701.44a.
func TestRule701_44a_AnExploredNonlandCardGivesACounterAndMayGoIntoTheGraveyard(t *testing.T) {
	t.Parallel()

	for name, tc := range map[string]struct {
		bins               bool
		library, graveyard []string
	}{
		"stays_on_top":   {bins: false, library: []string{"Island", "Island", "Grizzly Bears"}, graveyard: nil},
		"into_graveyard": {bins: true, library: []string{"Island", "Island"}, graveyard: []string{"Grizzly Bears"}},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			var asked []model.PlayerID
			g := mustStartExploring(t, exploreChoice{bins: tc.bins, asked: &asked})
			engine.PutOnTopOfLibrary(g, 0, "Grizzly Bears")

			walker := mustCastBranchwalker(t, g)
			mustResolveStack(t, g)

			if got := g.Counters(walker, model.CounterKindPlusOnePlusOne); got != 1 {
				t.Errorf("+1/+1 counters = %d, want 1", got)
			}
			if got := names(g, g.Library(0)); !slices.Equal(got, tc.library) {
				t.Errorf("Library(0) = %q, want %q", got, tc.library)
			}
			if got := names(g, g.Graveyard(0)); !slices.Equal(got, tc.graveyard) {
				t.Errorf("Graveyard(0) = %q, want %q", got, tc.graveyard)
			}
			if hand := g.Hand(0); len(hand) != 0 || !slices.Equal(asked, []model.PlayerID{0}) {
				t.Errorf("Hand(0) = %q, players asked = %v, want an empty hand and player 0", names(g, hand), asked)
			}
		})
	}
}

// TestRule701_44a_ExploringWithAnEmptyLibraryGivesACounter checks 701.44a: no card is revealed, so none is a land.
func TestRule701_44a_ExploringWithAnEmptyLibraryGivesACounter(t *testing.T) {
	t.Parallel()

	var asked []model.PlayerID
	g := mustStartExploring(t, exploreChoice{asked: &asked})
	engine.EmptyLibrary(g, 0)

	walker := mustCastBranchwalker(t, g)
	mustResolveStack(t, g)

	if got := g.Counters(walker, model.CounterKindPlusOnePlusOne); got != 1 || len(asked) != 0 {
		t.Errorf("+1/+1 counters = %d, players asked = %v, want 1 and none", got, asked)
	}
}

// TestRule701_44a_ThePermanentsControllerExplores checks 701.44a, 122.6a: player 1 gains control of Merfolk Branchwalker with its ability on the stack, so player 1
// explores and puts the counter, which their Vorinclex, Monstrous Raider doubles, though player 0 controls the ability.
func TestRule701_44a_ThePermanentsControllerExplores(t *testing.T) {
	t.Parallel()

	var asked []model.PlayerID
	g := mustStartExploring(t, exploreChoice{bins: true, asked: &asked})
	engine.PutOnTopOfLibrary(g, 0, "Forest")
	engine.PutOnTopOfLibrary(g, 1, "Grizzly Bears")
	engine.PutOntoBattlefield(g, 1, vorinclex)
	walker := mustCastBranchwalker(t, g)
	mustStealWithActOfAggression(t, g, walker)

	mustResolveStack(t, g)

	if got, want := names(g, g.Graveyard(1)), []string{"Act of Aggression", "Grizzly Bears"}; !slices.Equal(got, want) {
		t.Errorf("Graveyard(1) = %q, want %q", got, want)
	}
	if got := len(g.Hand(0)); got != 0 {
		t.Errorf("len(Hand(0)) = %d, want 0: player 0 doesn't explore", got)
	}
	if got := g.Counters(walker, model.CounterKindPlusOnePlusOne); got != 2 || !slices.Equal(asked, []model.PlayerID{1}) {
		t.Errorf("+1/+1 counters = %d, players asked = %v, want 2 and player 1", got, asked)
	}
}

// TestRule701_44c_APermanentThatLeftTheBattlefieldStillExplores checks 701.44c: the Merfolk Branchwalker player 1 gained control of has left, so player 1,
// its last controller, explores, though player 0 owns it and controls the ability, and no counter is put.
func TestRule701_44c_APermanentThatLeftTheBattlefieldStillExplores(t *testing.T) {
	t.Parallel()

	for name, leave := range map[string]func(*engine.Game, model.ObjectID){"exiled": engine.ExilePermanent, "returned": engine.ReturnToHand} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			var asked []model.PlayerID
			g := mustStartExploring(t, exploreChoice{bins: true, asked: &asked})
			engine.PutOnTopOfLibrary(g, 0, "Forest")
			engine.PutOnTopOfLibrary(g, 1, "Grizzly Bears")
			walker := mustCastBranchwalker(t, g)
			mustStealWithActOfAggression(t, g, walker)
			passAll(t, g) // Act of Aggression resolves
			leave(g, walker)

			mustResolveStack(t, g)

			if got, want := names(g, g.Graveyard(1)), []string{"Act of Aggression", "Grizzly Bears"}; !slices.Equal(got, want) {
				t.Errorf("Graveyard(1) = %q, want %q", got, want)
			}
			if !slices.Equal(asked, []model.PlayerID{1}) {
				t.Errorf("players asked = %v, want player 1", asked)
			}
			for _, id := range append(g.Exile(), g.Hand(0)...) {
				if got := g.Counters(id, model.CounterKindPlusOnePlusOne); got != 0 {
					t.Errorf("+1/+1 counters on %s = %d, want 0", g.Name(id), got)
				}
			}
		})
	}
}

const branchwalker = "Merfolk Branchwalker"

func merfolkBranchwalker() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name:      branchwalker,
		ManaCost:  model.ManaCost{Generic: 1, Symbols: model.Mana{model.ColorGreen: 1}},
		Types:     model.NewTypeSet(model.CardTypeCreature),
		Subtypes:  model.ListOf("Merfolk", "Scout"),
		Power:     2,
		Toughness: 1,
		Oracle:    "When Merfolk Branchwalker enters, it explores.",
		Abilities: []model.Ability{
			model.Whenever(model.Enters(model.This()), model.Do(func(ctx model.Ctx) { ctx.Explore(ctx.Source()) })).Paragraph(1),
		},
	})
}

func actOfAggression() *model.OracleCard {
	creature := model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeCreature), Controller: model.AnOpponent()}
	return model.Instant(model.CopiableValues{
		Name:     "Act of Aggression",
		ManaCost: model.ManaCost{Generic: 3, Phyrexian: model.Mana{model.ColorRed: 2}},
		Types:    model.NewTypeSet(model.CardTypeInstant),
		Oracle:   "Gain control of target creature an opponent controls until end of turn. Untap that creature. It gains haste until end of turn.",
		Abilities: []model.Ability{
			model.SpellAbility{Effect: model.On(model.TargetPermanent(creature), func(ctx model.Ctx, targets []model.ObjectID) {
				ctx.Create(model.UntilEndOfTurn, model.Continuous{Objects: model.TheseObjects(targets), Mods: []model.Mod{model.GainControl{}}})
				ctx.Untap(targets...)
				ctx.Create(model.UntilEndOfTurn, model.Continuous{Objects: model.TheseObjects(targets), Mods: []model.Mod{model.AddKeywords{Keywords: model.NewKeywordSet(model.KeywordHaste)}}})
			})},
		},
	})
}

// exploreChoice records the players asked whether they put an explored card into their graveyard, which they do if bins is true.
type exploreChoice struct {
	engine.DefaultChooser

	bins  bool
	asked *[]model.PlayerID
}

func (e exploreChoice) Choose(v engine.PlayerView, c choices.Choice) (chosen []int, ok bool) {
	if c.Purpose.Action != model.ActionExplore {
		return e.DefaultChooser.Choose(v, c)
	}
	*e.asked = append(*e.asked, c.Player)
	if e.bins {
		return []int{0}, true
	}
	return e.DefaultChooser.Choose(v, c)
}

// mustStartExploring starts a game of player 0's main phase with the chooser, in which Merfolk Branchwalker can be cast.
func mustStartExploring(t *testing.T, chooser engine.Chooser) *engine.Game {
	t.Helper()

	cfg := engine.Config{Catalog: mustCatalog(t, merfolkBranchwalker(), actOfAggression()), Chooser: chooser}
	return mustStartAt(t, cfg, startAt(model.StepPrecombatMain))
}

// mustCastBranchwalker has player 0 cast Merfolk Branchwalker and everyone let it resolve, so that its ability is on the stack, and returns the permanent.
func mustCastBranchwalker(t *testing.T, g *engine.Game) model.ObjectID {
	t.Helper()

	mustCastWith(t, g, 0, branchwalker, engine.CastChoices{}, model.ColorGreen, model.ColorGreen)
	passAll(t, g)
	return g.Permanents(0)[0]
}

// mustStealWithActOfAggression has player 0 pass priority and player 1 gain control of the creature.
func mustStealWithActOfAggression(t *testing.T, g *engine.Game, id model.ObjectID) {
	t.Helper()

	mustPass(t, g, 0)
	mustCastWith(t, g, 1, "Act of Aggression", engine.CastChoices{Targets: oneEach(model.TargetObject(id))},
		model.ColorRed, model.ColorRed, model.ColorRed, model.ColorRed, model.ColorRed)
}
