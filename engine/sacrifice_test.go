package engine_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestVraskasFallHasEachOpponentSacrificeACreatureOrPlaneswalkerAndPoisonsThem checks Vraska's Fall and 701.21a: each opponent sacrifices a creature or planeswalker they control,
// moving it to its owner's graveyard, and gets a poison counter; an opponent without one sacrifices nothing, and its caster sacrifices nothing.
func TestVraskasFallHasEachOpponentSacrificeACreatureOrPlaneswalkerAndPoisonsThem(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	mine := engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
	engine.PutOntoBattlefield(g, 1, "Sol Ring")
	bears := engine.PutOntoBattlefield(g, 1, "Grizzly Bears")
	giant := engine.PutOntoBattlefield(g, 2, "Hill Giant")
	mustCastWithFloatingMana(t, g, 0, "Vraska's Fall", engine.ColorBlack, engine.ColorBlack, engine.ColorBlack)

	passAll(g)

	if !controls(g, 0, mine) {
		t.Errorf("Permanents(0) = %q, want its Grizzly Bears still there", permanentNames(g, 0))
	}
	if got, want := permanentNames(g, 1), []string{"Sol Ring"}; !slices.Equal(got, want) {
		t.Errorf("Permanents(1) = %q, want %q: it sacrificed %s, its only creature", got, want, g.Name(bears))
	}
	if got, want := names(g, g.Graveyard(2)), []string{"Hill Giant"}; !slices.Equal(got, want) || controls(g, 2, giant) {
		t.Errorf("Graveyard(2) = %q, want %q", got, want)
	}
	for p, want := range []int{0, 1, 1, 1} {
		if got := g.PoisonCounters(engine.PlayerID(p)); got != want {
			t.Errorf("PoisonCounters(%d) = %d, want %d", p, got, want)
		}
	}
}

// TestRule701_21a_DefaultChooserSacrificesTheOldestPermanent checks that DefaultChooser, for an opponent of Vraska's Fall's caster who controls two creatures,
// sacrifices the one that has been on the battlefield the longest.
func TestRule701_21a_DefaultChooserSacrificesTheOldestPermanent(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	engine.PutOntoBattlefield(g, 1, "Grizzly Bears")
	engine.PutOntoBattlefield(g, 1, "Hill Giant")
	mustCastWithFloatingMana(t, g, 0, "Vraska's Fall", engine.ColorBlack, engine.ColorBlack, engine.ColorBlack)

	passAll(g)

	if got, want := permanentNames(g, 1), []string{"Hill Giant"}; !slices.Equal(got, want) {
		t.Errorf("Permanents(1) = %q, want %q: Grizzly Bears entered first", got, want)
	}
}

// sacrificeTwoDef returns the definition of an instant, outside the catalog, reading "Each opponent sacrifices two creatures of their choice".
func sacrificeTwoDef() *model.OracleCard {
	return model.Instant(model.CopiableValues{Name: "Test Edict",
		Abilities: []model.Ability{
			model.SpellAbility{Effect: model.Do(func(ctx model.Ctx) {
				ctx.SacrificeChosen(2, model.ObjectFilter{Types: engine.NewTypeSet(engine.CardTypeCreature)}, ctx.Opponents()...)
			})},
		},
	})
}

// TestRule701_21a_PlayerChoosesWhatTheySacrifice checks 701.21a: a player told to sacrifice some permanents chooses them among those they control, as many as the effect says;
// a choice of too few, or of one twice, isn't one, and [engine.DefaultChooser] chooses.
func TestRule701_21a_PlayerChoosesWhatTheySacrifice(t *testing.T) {
	t.Parallel()

	for name, test := range map[string]struct {
		chosen []int
		left   string
	}{
		"legal": {[]int{2, 0}, "Hill Giant"}, "too_few": {[]int{2}, "Giant Spider"}, "twice": {[]int{2, 2}, "Giant Spider"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			var purpose model.Action
			g := mustNewGameInMainPhaseWith(t, picker{pick: func(_ *engine.Game, c engine.Choice) []int {
				purpose = c.Purpose.Action
				return test.chosen
			}})
			engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
			for _, name := range []string{"Grizzly Bears", "Hill Giant", "Giant Spider"} {
				engine.PutOntoBattlefield(g, 1, name)
			}

			mustCastDef(t, g, sacrificeTwoDef())

			if got, want := permanentNames(g, 1), []string{test.left}; !slices.Equal(got, want) {
				t.Errorf("Permanents(1) = %q, want %q", got, want)
			}
			if purpose != model.ActionSacrifice {
				t.Errorf("purpose of the choice = %v, want %v", purpose, model.ActionSacrifice)
			}
		})
	}
}

// TestRule101_4_SacrificeChoicesInAPNAPOrderThenAllAtOnce checks 101.4, 701.21a: Vraska's Fall, cast by player 2 on player 0's turn, has its opponents
// choose what they sacrifice in APNAP order, starting with the active player, player 0, then players 1 and 3; nothing is sacrificed until all have chosen.
func TestRule101_4_SacrificeChoicesInAPNAPOrderThenAllAtOnce(t *testing.T) {
	t.Parallel()

	var players []engine.PlayerID
	var permanents []int
	g := mustNewGameInMainPhaseWith(t, picker{pick: func(g *engine.Game, c engine.Choice) []int {
		players = append(players, c.Player)
		count := 0
		for q := range engine.PlayerID(g.PlayerCount()) {
			count += len(g.Permanents(q))
		}
		permanents = append(permanents, count)
		return []int{0}
	}})
	for _, p := range []engine.PlayerID{0, 1, 3} {
		engine.PutOntoBattlefield(g, p, "Grizzly Bears")
		engine.PutOntoBattlefield(g, p, "Hill Giant")
	}
	g.PassPriority() // player 0
	g.PassPriority() // player 1
	mustCastWithFloatingMana(t, g, 2, "Vraska's Fall", engine.ColorBlack, engine.ColorBlack, engine.ColorBlack)

	passAll(g)

	if want := []engine.PlayerID{0, 1, 3}; !slices.Equal(players, want) {
		t.Errorf("players choosing what they sacrifice = %v, want %v", players, want)
	}
	if want := []int{6, 6, 6}; !slices.Equal(permanents, want) {
		t.Errorf("permanents on the battlefield at each choice = %v, want %v: none is sacrificed before all have chosen", permanents, want)
	}
	for _, p := range []engine.PlayerID{0, 1, 3} {
		if got, want := permanentNames(g, p), []string{"Hill Giant"}; !slices.Equal(got, want) {
			t.Errorf("Permanents(%d) = %q, want %q", p, got, want)
		}
	}
}

// TestRule701_21a_ASacrificedPermanentGoesWhereItReallyGoes checks 701.21a, 614.1a, 700.4: a sacrificed Luminous Phantom is exiled instead of put into the graveyard,
// and what the sacrifice returns says so: it went to exile, and didn't die.
func TestRule701_21a_ASacrificedPermanentGoesWhereItReallyGoes(t *testing.T) {
	t.Parallel()

	var sacrificed []model.LeftZone
	edict := instant("Test Edict", model.Do(func(ctx model.Ctx) {
		sacrificed = ctx.SacrificeChosen(1, model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeCreature)}, ctx.You())
	}))
	g := mustNewMainPhaseWith(t, nil, edict)
	mustDisturbVeteran(t, g)
	mustResolveStack(t, g)
	phantom := lastIn(g.Permanents(0))

	mustCastWith(t, g, 0, "Test Edict", engine.CastChoices{})
	mustResolveStack(t, g)

	if len(sacrificed) != 1 {
		t.Fatalf("sacrificed = %+v, want one permanent", sacrificed)
	}
	got := sacrificed[0]
	if got.Object != phantom || got.From != model.ZoneBattlefield || got.To != model.ZoneExile {
		t.Errorf("sacrificed = %+v, want %d from the battlefield to exile", got, phantom)
	}
	if got.Dies() {
		t.Error("sacrificed[0].Dies() = true, want false: it was exiled")
	}
	if exiled := lastIn(g.Exile()); got.Became != exiled {
		t.Errorf("sacrificed[0].Became = %d, want the card in exile, %d", got.Became, exiled)
	}
}

// TestASacrificeIsAskedAboutTheAbilityThatResolves checks that the choice of what to sacrifice names the ability that resolves ([engine.Choice.Object]),
// not the permanent whose ability it is (#277).
func TestASacrificeIsAskedAboutTheAbilityThatResolves(t *testing.T) {
	t.Parallel()

	var asked []engine.ObjectID
	g := mustNewGameInMainPhaseWith(t, picker{pick: func(_ *engine.Game, c engine.Choice) []int {
		if c.Purpose.Action == model.ActionSacrifice {
			asked = append(asked, c.Object)
		}
		return nil
	}})
	engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
	engine.PutOntoBattlefield(g, 0, "Hill Giant")
	altar := mustCastDef(t, g, model.Permanent(model.CopiableValues{
		Name: "Test Altar", Types: engine.NewTypeSet(engine.CardTypeArtifact),
		Abilities: []model.Ability{
			model.ActivatedAbility{Cost: model.Cost{Tap: true}, Effect: model.Do(func(ctx model.Ctx) {
				ctx.SacrificeChosen(1, model.ObjectFilter{Types: engine.NewTypeSet(engine.CardTypeCreature)}, ctx.You())
			})},
		},
	}))
	if err := g.ActivateAbility(0, altar, 0, engine.CastChoices{}); err != nil {
		t.Fatalf("ActivateAbility(0, Test Altar, 0) returned unexpected error: %v", err)
	}
	ability := lastIn(g.Stack())

	passAll(g)

	if want := []engine.ObjectID{ability}; !slices.Equal(asked, want) {
		t.Errorf("objects of the choices to sacrifice = %v, want %v, the ability of Test Altar, %d", asked, want, altar)
	}
}
