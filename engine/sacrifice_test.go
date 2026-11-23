package engine_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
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

// fixedSacrificeChooser sacrifices what it holds, whatever the candidates, and chooses everything else as DefaultChooser does.
type fixedSacrificeChooser struct {
	engine.DefaultChooser

	sacrificed *[]engine.ObjectID
}

func (c fixedSacrificeChooser) Sacrifice(*engine.Game, engine.PlayerID, []engine.ObjectID, int) []engine.ObjectID {
	return *c.sacrificed
}

// sacrificeTwoDef returns the definition of an instant, outside the catalog, reading "Each opponent sacrifices two creatures of their choice".
func sacrificeTwoDef() *engine.CardDef {
	return &engine.CardDef{
		Name: "Test Edict", Types: engine.NewTypeSet(engine.CardTypeInstant),
		Abilities: []engine.Ability{{Effects: []engine.Effect{{
			Kind: engine.EffectKindSacrifice, Players: engine.PlayersEachOpponent, Filter: engine.ObjectFilter{Types: engine.NewTypeSet(engine.CardTypeCreature)}, Amount: engine.Fixed(2),
		}}}},
	}
}

// TestRule701_21a_SacrificeChoiceIsCorrected checks the engine's check of [engine.Chooser.Sacrifice]: a player sacrifices as many permanents as the effect says, all candidates,
// so it ignores a permanent that isn't one, here another player's, or one returned twice, and makes up the shortfall with the first candidate not chosen.
func TestRule701_21a_SacrificeChoiceIsCorrected(t *testing.T) {
	t.Parallel()

	var sacrificed []engine.ObjectID
	g := mustNewGameInMainPhaseWith(t, fixedSacrificeChooser{sacrificed: &sacrificed})
	mine := engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
	oldest := engine.PutOntoBattlefield(g, 1, "Grizzly Bears")
	engine.PutOntoBattlefield(g, 1, "Hill Giant")
	newest := engine.PutOntoBattlefield(g, 1, "Giant Spider")
	sacrificed = []engine.ObjectID{mine, newest, newest}

	mustCastDef(t, g, sacrificeTwoDef())

	if !controls(g, 0, mine) {
		t.Errorf("Permanents(0) = %q, want its Grizzly Bears still there: it isn't a candidate", permanentNames(g, 0))
	}
	if got, want := permanentNames(g, 1), []string{"Hill Giant"}; !slices.Equal(got, want) {
		t.Errorf("Permanents(1) = %q, want %q: it sacrificed %s, chosen, and %s, the oldest not chosen", got, want, g.Name(newest), g.Name(oldest))
	}
}

// recordingSacrificeChooser chooses as DefaultChooser does, recording for each choice of permanents to sacrifice the player choosing
// and how many permanents are then on the battlefield.
type recordingSacrificeChooser struct {
	engine.DefaultChooser

	players    *[]engine.PlayerID
	permanents *[]int
}

func (c recordingSacrificeChooser) Sacrifice(g *engine.Game, p engine.PlayerID, candidates []engine.ObjectID, n int) []engine.ObjectID {
	*c.players = append(*c.players, p)
	count := 0
	for q := range engine.PlayerID(g.PlayerCount()) {
		count += len(g.Permanents(q))
	}
	*c.permanents = append(*c.permanents, count)
	return c.DefaultChooser.Sacrifice(g, p, candidates, n)
}

// TestRule101_4_SacrificeChoicesInAPNAPOrderThenAllAtOnce checks 101.4, 701.21a: Vraska's Fall, cast by player 2 on player 0's turn, has its opponents
// choose what they sacrifice in APNAP order, starting with the active player, player 0, then players 1 and 3; nothing is sacrificed until all have chosen.
func TestRule101_4_SacrificeChoicesInAPNAPOrderThenAllAtOnce(t *testing.T) {
	t.Parallel()

	var players []engine.PlayerID
	var permanents []int
	g := mustNewGameInMainPhaseWith(t, recordingSacrificeChooser{players: &players, permanents: &permanents})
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
