package engine_test

// Permanents that enter with counters (614.1c, 122.6): Master Biomancer gives the other creatures of its controller +1/+1 counters as they enter,
// which are counters put on them, so that the replacement effects of counters put apply to them as the permanent would exist on the battlefield (614.12).

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/engine/choices"
	"mtg-engine/model"
)

const (
	masterBiomancer = "Master Biomancer"
	mowu            = "Mowu, Loyal Companion"
	conclaveMentor  = "Conclave Mentor"
)

// mustCastEntering has player 0 cast the creature with the mana, lets the stack resolve, and returns the permanent it becomes.
func mustCastEntering(t *testing.T, g *engine.Game, name string, mana ...model.Color) model.ObjectID {
	t.Helper()

	mustCastWithManaInPool(t, g, 0, name, mana...)
	mustResolveStack(t, g)
	id, ok := hasCardNamed(g, g.Permanents(0), name)
	if !ok {
		t.Fatalf("Permanents(0) = %q, want %s", names(g, g.Permanents(0)), name)
	}
	return id
}

// TestRule614_1c_MasterBiomancerGivesTheOtherCreaturesCountersAsTheyEnter checks 614.1c, 122.6: with Master Biomancer (power 2) on the battlefield, Grizzly Bears cast
// by its controller enters with two +1/+1 counters; an opponent's doesn't.
func TestRule614_1c_MasterBiomancerGivesTheOtherCreaturesCountersAsTheyEnter(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	engine.PutOntoBattlefield(g, 0, masterBiomancer)
	engine.PutOntoBattlefield(g, 1, masterBiomancer)

	bears := mustCastEntering(t, g, "Grizzly Bears", model.ColorGreen, model.ColorGreen)

	if got := g.Counters(bears, model.CounterKindPlusOnePlusOne); got != 2 {
		t.Errorf("Counters(Grizzly Bears, +1/+1) = %d, want 2", got)
	}
	if got := g.Power(bears); got != 4 {
		t.Errorf("Power(Grizzly Bears) = %d, want 4", got)
	}
}

// TestRule122_6a_APermanentsControllerNotItsOwnerPutsTheCountersItEntersWith checks 122.6a: player 0 casts player 1's Servant of the Scale, which their Hostage Taker exiled.
// It enters under player 0's control with a +1/+1 counter, which player 0 puts, so player 0's Vorinclex, Monstrous Raider doubles it rather than halving it.
func TestRule122_6a_APermanentsControllerNotItsOwnerPutsTheCountersItEntersWith(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	engine.PutCounters(g, engine.PutOntoBattlefield(g, 1, servant), model.CounterKindPlusOnePlusOne, 1)
	mustCastID(t, g, 0, engine.PutInHand(g, 0, "Hostage Taker")[0], engine.CastChoices{}, U, B, B, B)
	mustResolveStack(t, g)
	exiled, ok := hasCardNamed(g, g.Exile(), servant)
	if !ok {
		t.Fatalf("Exile() = %q, want Servant of the Scale, exiled by Hostage Taker", names(g, g.Exile()))
	}
	engine.PutOntoBattlefield(g, 0, "Vorinclex, Monstrous Raider")

	mustCastID(t, g, 0, exiled, engine.CastChoices{}, G)
	mustResolveStack(t, g)

	id, ok := hasCardNamed(g, g.Permanents(0), servant)
	if !ok {
		t.Fatalf("Permanents(0) = %q, want Servant of the Scale", names(g, g.Permanents(0)))
	}
	if got := g.Counters(id, model.CounterKindPlusOnePlusOne); got != 2 {
		t.Errorf("Counters(Servant of the Scale, +1/+1) = %d, want 2", got)
	}
}

// TestRule614_1c_EntersWithAppliesOnlyAsItEnters checks 614.1c: Servant of the Scale's "enters with a +1/+1 counter" watches for it entering, so as it is put into
// player 1's graveyard under player 1's Leyline of the Void, the Leyline's is the only replacement that applies: there is no order of replacements to choose.
func TestRule614_1c_EntersWithAppliesOnlyAsItEnters(t *testing.T) {
	t.Parallel()

	var asked []choices.Choice
	var none model.ObjectID
	g := mustNewReplacementGame(t, replacementChooser(&none, &asked))
	engine.PutOntoBattlefield(g, 0, leylineOfTheVoidName)
	id := engine.PutOntoBattlefield(g, 1, servant)
	engine.PutCounters(g, id, model.CounterKindPlusOnePlusOne, 1)

	engine.PutIntoGraveyard(g, id)

	if len(asked) != 0 {
		t.Errorf("replacement choices = %+v, want none", asked)
	}
	if got := names(g, g.Exile()); !slices.Contains(got, servant) {
		t.Errorf("Exile() = %q, want Servant of the Scale, exiled by the Leyline", got)
	}
}

// TestRule614_12_MowuAppliesItsOwnReplacementToTheCountersItEntersWith checks 614.12, 614.1c, 122.6: Mowu, Loyal Companion's "If one or more +1/+1 counters would be put on Mowu"
// affects only Mowu, so it applies to the counters Master Biomancer has it enter with, read as it would exist on the battlefield: two plus one.
// Conclave Mentor's "on a creature you control" is a general effect: it applies to Mowu entering if it was already on the battlefield, not if it enters at the same time.
// It is the same whether Mowu is cast alone or returned with Conclave Mentor by Eerie Ultimatum.
func TestRule614_12_MowuAppliesItsOwnReplacementToTheCountersItEntersWith(t *testing.T) {
	t.Parallel()

	t.Run("cast alone", func(t *testing.T) {
		t.Parallel()

		g := mustNewGameInMainPhase(t)
		engine.PutOntoBattlefield(g, 0, masterBiomancer)

		id := mustCastEntering(t, g, mowu, model.ColorGreen, model.ColorGreen, model.ColorGreen, model.ColorGreen)

		if got := g.Counters(id, model.CounterKindPlusOnePlusOne); got != 3 {
			t.Errorf("Counters(Mowu, +1/+1) = %d, want 3", got)
		}
	})
	t.Run("cast under Conclave Mentor", func(t *testing.T) {
		t.Parallel()

		g := mustNewGameInMainPhase(t)
		engine.PutOntoBattlefield(g, 0, masterBiomancer)
		engine.PutOntoBattlefield(g, 0, conclaveMentor)

		id := mustCastEntering(t, g, mowu, model.ColorGreen, model.ColorGreen, model.ColorGreen, model.ColorGreen)

		if got := g.Counters(id, model.CounterKindPlusOnePlusOne); got != 4 {
			t.Errorf("Counters(Mowu, +1/+1) = %d, want 4", got)
		}
	})
	for _, tc := range []struct {
		name      string
		graveyard []string
	}{
		{name: "returned with Conclave Mentor, Mowu first", graveyard: []string{mowu, conclaveMentor}},
		{name: "returned with Conclave Mentor, Mowu last", graveyard: []string{conclaveMentor, mowu}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			g := mustNewGameInMainPhaseWith(t, choosingAll())
			engine.PutOntoBattlefield(g, 0, masterBiomancer)
			for _, name := range tc.graveyard {
				engine.PutInGraveyard(g, 0, name)
			}

			mustCastEerieUltimatum(t, g)

			id, ok := hasCardNamed(g, g.Permanents(0), mowu)
			mentor, entered := hasCardNamed(g, g.Permanents(0), conclaveMentor)
			if !ok || !entered {
				t.Fatalf("Permanents(0) = %q, want Mowu and Conclave Mentor", names(g, g.Permanents(0)))
			}
			if got := g.Counters(id, model.CounterKindPlusOnePlusOne); got != 3 {
				t.Errorf("Counters(Mowu, +1/+1) = %d, want 3: its own replacement, not Conclave Mentor's", got)
			}
			if got := g.Counters(mentor, model.CounterKindPlusOnePlusOne); got != 2 {
				t.Errorf("Counters(Conclave Mentor, +1/+1) = %d, want 2: neither its own general replacement nor Mowu's", got)
			}
		})
	}
}

// TestRule614_12_ConclaveMentorDoesNotApplyToTheCountersItEntersWith checks 614.12: Conclave Mentor's replacement is about creatures its controller controls,
// a general subset of permanents, so it doesn't apply to its own entering with counters (the rule's example of Orb of Dreams): with Master Biomancer, it enters with two.
func TestRule614_12_ConclaveMentorDoesNotApplyToTheCountersItEntersWith(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	engine.PutOntoBattlefield(g, 0, masterBiomancer)

	id := mustCastEntering(t, g, conclaveMentor, model.ColorGreen, model.ColorWhite)

	if got := g.Counters(id, model.CounterKindPlusOnePlusOne); got != 2 {
		t.Errorf("Counters(Conclave Mentor, +1/+1) = %d, want 2", got)
	}
}

// TestRule614_1a_ConclaveMentorAddsOneToTheCountersPutOnACreatureOfItsController checks 614.1a: Vengeful Townsfolk's +1/+1 counter under Conclave Mentor is two,
// and Conclave Mentor's controller gains life equal to its power as it dies (603.10a).
func TestRule614_1a_ConclaveMentorAddsOneToTheCountersPutOnACreatureOfItsController(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	mentor := engine.PutOntoBattlefield(g, 0, conclaveMentor)
	townsfolk := engine.PutOntoBattlefield(g, 0, "Vengeful Townsfolk")
	bears := engine.PutOntoBattlefield(g, 0, "Grizzly Bears")

	mustDestroyBears(t, g, bears)

	if got := g.Counters(townsfolk, model.CounterKindPlusOnePlusOne); got != 2 {
		t.Errorf("Counters(Vengeful Townsfolk, +1/+1) = %d, want 2", got)
	}
	life := g.Life(0)
	mustDestroyBears(t, g, mentor) // Heartless Act destroys it as it does the bears
	if got := g.Life(0) - life; got != 2 {
		t.Errorf("life gained = %d, want 2, Conclave Mentor's power", got)
	}
}

// TestRule614_12_APermanentAsItWouldExistHasWhatItsCountersGiveIt checks 614.12, 613.4c, 122.1b: a 1/1 that would enter with a counter is read with the power
// a +1/+1 counter gives it and the flying a flying counter gives it, by an effect that applies to the other creatures with them.
func TestRule614_12_APermanentAsItWouldExistHasWhatItsCountersGiveIt(t *testing.T) {
	t.Parallel()

	for _, tt := range []struct {
		name    string
		counter model.CounterKind
		applies func(o model.Object) bool
	}{
		{"power", model.CounterKindPlusOnePlusOne, func(o model.Object) bool { return o.Power == 2 }},
		{"flying", model.CounterKindFlying, func(o model.Object) bool { return o.Keywords.Has(model.KeywordFlying) }},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			hatchling := model.Permanent(model.CopiableValues{Name: "Hatchling", Types: model.NewTypeSet(model.CardTypeCreature), Power: 1, Toughness: 1, Abilities: []model.Ability{
				model.EntersWithCounters("This creature enters with a counter on it.", tt.counter, 1),
			}})
			keeper := timeKeeper(tt.applies)
			cfg, decks := testConfig(t, hatchling, keeper)
			g := mustNewGameFrom(t, cfg, decks)
			mustPassUntil(t, g, 1, model.StepPrecombatMain)
			engine.PutOntoBattlefield(g, 0, "Keeper")

			mustCastWith(t, g, 0, "Hatchling", engine.CastChoices{})
			mustResolveStack(t, g)

			if got := g.Counters(permanentNamed(g, 0, "Hatchling"), model.CounterKindTime); got != 1 {
				t.Errorf("Counters(Hatchling, time) = %d, want 1", got)
			}
		})
	}
}

// TestRule614_12_AnUntappedCreatureAboutToEnterIsOneAsItWouldBeThere checks 614.12, 110.5b: with "Untapped creatures are Bears in addition to their other types",
// a Hatchling would be an untapped Bear on the battlefield, so it enters with the time counter each Bear enters with.
func TestRule614_12_AnUntappedCreatureAboutToEnterIsOneAsItWouldBeThere(t *testing.T) {
	t.Parallel()

	den := model.Permanent(model.CopiableValues{Name: "Den", Types: model.NewTypeSet(model.CardTypeEnchantment), Abilities: []model.Ability{
		model.Static{Effect: model.Continuous{
			Objects: model.Matching{Filter: model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeCreature), Untapped: true}},
			Mods:    []model.Mod{model.AddSubtypes{Subtypes: model.ListOf("Bear")}},
		}},
	}})
	hatchling := model.Permanent(model.CopiableValues{Name: "Hatchling", Types: model.NewTypeSet(model.CardTypeCreature), Power: 1, Toughness: 1})
	keeper := timeKeeper(func(o model.Object) bool { return o.Subtypes.Has("Bear") })
	cfg := engine.Config{Catalog: mustCatalog(t, hatchling, keeper, den)}
	s := startInMainPhase(engine.Permanent{Card: "Keeper"}, engine.Permanent{Card: "Den"})
	s.Players[0].Hand = []string{"Hatchling"}
	g := mustStartAt(t, cfg, s)

	mustCastWith(t, g, 0, "Hatchling", engine.CastChoices{})
	mustResolveStack(t, g)

	if got := g.Counters(permanentNamed(g, 0, "Hatchling"), model.CounterKindTime); got != 1 {
		t.Errorf("time counters on the Hatchling = %d, want 1", got)
	}
}

// timeKeeper is a creature "Each other creature that applies enters with a time counter on it".
func timeKeeper(applies func(model.Object) bool) *model.OracleCard {
	return model.Permanent(model.CopiableValues{Name: "Keeper", Types: model.NewTypeSet(model.CardTypeCreature), Power: 1, Toughness: 1, Abilities: []model.Ability{
		model.Static{Effect: model.Continuous{Replacements: []model.ScopedReplacement{{Effect: model.Replacement[model.ProposedZoneChange]{
			Text: "Each other creature that applies enters with a time counter on it.",
			Applies: func(v model.View, m model.ProposedZoneChange) bool {
				return m.To == model.ZoneBattlefield && m.Object != v.Source() && applies(v.Object(m.Object))
			},
			Modify: func(_ model.Replacing, m model.ProposedZoneChange) model.ProposedZoneChange {
				m.Counters = m.Counters.With(model.CounterKindTime, 1)
				return m
			},
		}}}}},
	}})
}
