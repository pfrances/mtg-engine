package sim_test

import (
	"errors"
	"slices"
	"strconv"
	"testing"

	"mtg-engine/cards"
	"mtg-engine/engine"
	"mtg-engine/engine/choices"
	"mtg-engine/model"
	"mtg-engine/sim"
)

// agentSeeds returns how many seeds the tests of the agent's chances play a position under, each from a clone of the position, so that only the agent's choices differ:
// 40, or the first 16 where the race detector runs, as in the CI, or under -short, as in the mutation runs. Each test's case comes up in at least four of the first 16 seeds,
// as measured when the count was cut: a planeswalker attacked, a mode past the first, a response, an X above 0, a stolen creature's attack, first choices the player couldn't pay for.
func agentSeeds() int {
	if raceDetector || testing.Short() {
		return 16
	}
	return 40
}

// playTurn has the agent of the seed play the game to the end of its turn, and returns what it did.
func playTurn(t *testing.T, g *engine.Game, seed uint64) sim.Stats {
	t.Helper()

	var stats sim.Stats
	if err := sim.Play(g, sim.PlayOptions{Seed: seed, StopAfter: g.Turn()}, &stats); err != nil {
		t.Fatalf("seed %d: Play() returned unexpected error: %v", seed, err)
	}
	return stats
}

// TestAgentRespondsToAnotherPlayersSpell checks that player 1, who has priority with another player's Grizzly Bears on the stack and holds a Counterspell they can pay for, responds
// far more often than the one in so many times they would act at any other time they have priority (actAtInstantSpeed), as the policy has it (#199):
// the turn played on from there gives them that one chance to respond.
func TestAgentRespondsToAnotherPlayersSpell(t *testing.T) {
	t.Parallel()

	seeds := agentSeeds()
	s := agentStart(model.StepPrecombatMain, slices.Concat(owned(0, "Forest", "Forest"), owned(1, "Island", "Island"))...)
	s.Players[0].Hand = []string{"Grizzly Bears"}
	s.Players[1].Hand = []string{"Counterspell"}
	g := agentGame(t, s)
	if err := g.CastSpell(0, g.Hand(0)[0], engine.CastChoices{}); err != nil {
		t.Fatalf("CastSpell(0, Grizzly Bears) returned unexpected error: %v", err)
	}
	mustPass(t, g, 0)
	if w := g.WaitsOn(); w.Kind != engine.WaitKindPriority || w.Player != 1 {
		t.Fatalf("WaitsOn() = %+v, want player 1 with priority", w)
	}

	responded := 0
	for seed := range uint64(seeds) {
		responded += playTurn(t, g.Clone(), seed).Responses
	}
	if responded <= seeds/4 {
		t.Errorf("responses of the agent over %d seeds = %d, want more than a quarter of them", seeds, responded)
	}
}

// TestAgentChoosesModesPastTheFirst checks that player 0, who holds Archmage's Charm and three Islands with no spell to counter on the stack, chooses its second mode, Target player draws two cards, in some games,
// and its third, to gain control of a permanent with mana value 1 or less, in others, and that the game accepts what it chooses (#199).
func TestAgentChoosesModesPastTheFirst(t *testing.T) {
	t.Parallel()

	seeds := agentSeeds()
	s := agentStart(model.StepPrecombatMain, slices.Concat(owned(0, times(3, "Island")...), owned(1, "Llanowar Elves"))...)
	s.Players[0].Hand = []string{"Archmage's Charm"}
	g := agentGame(t, s)

	var total sim.Stats
	for seed := range uint64(seeds) {
		total.Add(playTurn(t, g.Clone(), seed))
	}
	if total.Casts == 0 || total.RefusedCasts != 0 {
		t.Errorf("casts over %d seeds = %d with %d refused, want some cast and none refused, refusing %v", seeds, total.Casts, total.RefusedCasts, total.FirstRefusal)
	}
	if total.OtherModes == 0 || total.OtherModes >= total.Casts {
		t.Errorf("modes past the first over %d seeds = %d of %d casts, want one in some casts but not all", seeds, total.OtherModes, total.Casts)
	}
}

// TestAgentCountsTheModesOfTheCastsItMakes checks that player 0, who holds a charm with one Swamp whose second mode targets Charix, the Raging Isle, the only creature,
// at which it costs {2} more, casts it with its first mode in the games where they cast it, and counts no mode of the choices they couldn't pay for (#222).
func TestAgentCountsTheModesOfTheCastsItMakes(t *testing.T) {
	t.Parallel()

	catalog, err := engine.NewCatalog(append(cards.All(), lifeOrDeathCharm())...)
	if err != nil {
		t.Fatalf("NewCatalog() returned unexpected error: %v", err)
	}
	seeds := agentSeeds()
	s := agentStart(model.StepPrecombatMain, slices.Concat(owned(0, "Swamp"), owned(1, "Charix, the Raging Isle"))...)
	s.Players[0].Hand = []string{"Life or Death Charm"}
	g := agentGameOf(t, catalog, s)
	cast := castAction(t, g, "Life or Death Charm")

	var total sim.Stats
	for seed := range uint64(seeds) {
		total.Add(sim.CastOnce(g.Clone(), seed, cast))
	}
	if total.Casts == 0 || total.UnpayableChoices == 0 || total.OtherModes != 0 {
		t.Errorf("over %d seeds: casts = %d, choices dropped as unpayable = %d, modes past the first = %d; want some cast, some dropped and no such mode",
			seeds, total.Casts, total.UnpayableChoices, total.OtherModes)
	}
}

// lifeOrDeathCharm returns a charm whose first mode needs no creature and whose second targets one.
func lifeOrDeathCharm() *model.OracleCard {
	return model.Instant(model.CopiableValues{
		Name: "Life or Death Charm", ManaCost: model.ManaCost{Symbols: model.Mana{model.ColorBlack: 1}}, Types: model.NewTypeSet(model.CardTypeInstant),
		Oracle: "Choose one —\n• Target player gains 2 life.\n• Destroy target creature.",
		Abilities: []model.Ability{model.SpellAbility{Effect: model.ChooseOne(
			model.NewMode("Target player gains 2 life.",
				model.On(model.TargetAPlayer(), func(ctx model.Ctx, players []model.PlayerID) { ctx.GainLife(2, players...) })),
			model.NewMode("Destroy target creature.",
				model.On(model.TargetPermanent(model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeCreature)}),
					func(ctx model.Ctx, targets []model.ObjectID) { ctx.Destroy(targets...) })),
		)}},
	})
}

// TestAgentChoosesTargetsItCanPayFor checks that player 0, who casts Diplomatic Relations with three lands, listed payable at {2}{G}, targets another creature of player 1
// rather than Charix, the Raging Isle, at which it would cost {4}{G}, and gives the cast up, counted as unpayable and not as refused, when Charix is the only one (#222).
// The agent casts it once for each seed, as a turn played on would cast it again in each step.
func TestAgentChoosesTargetsItCanPayFor(t *testing.T) {
	t.Parallel()

	seeds := agentSeeds()
	for _, tc := range []struct {
		name      string
		bears     bool // whether player 1 controls a creature besides Charix
		wantCasts int
		// The choices dropped as unpayable: at Charix, at most one a seed when the next targets the other creature, and every try when Charix is alone.
		leastUnpayable, mostUnpayable int
	}{
		{name: "another_creature", bears: true, wantCasts: seeds, leastUnpayable: 1, mostUnpayable: seeds},
		{name: "Charix_alone", wantCasts: 0, leastUnpayable: seeds * sim.ChooseTries, mostUnpayable: seeds * sim.ChooseTries},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			battlefield := slices.Concat(owned(0, "Grizzly Bears", "Forest", "Mountain", "Mountain"), owned(1, "Charix, the Raging Isle"))
			if tc.bears {
				battlefield = append(battlefield, owned(1, "Grizzly Bears")...)
			}
			s := agentStart(model.StepPrecombatMain, battlefield...)
			s.Players[0].Hand = []string{"Diplomatic Relations"}
			g := agentGame(t, s)
			cast := castAction(t, g, "Diplomatic Relations")

			var total sim.Stats
			for seed := range uint64(seeds) {
				total.Add(sim.CastOnce(g.Clone(), seed, cast))
			}
			if total.Casts != tc.wantCasts || total.RefusedCasts != 0 {
				t.Errorf("casts over %d seeds = %d with %d refused, want %d and none refused, refusing %v", seeds, total.Casts, total.RefusedCasts, tc.wantCasts, total.FirstRefusal)
			}
			if n := total.UnpayableChoices; n < tc.leastUnpayable || n > tc.mostUnpayable {
				t.Errorf("choices dropped as unpayable over %d seeds = %d, want %d to %d", seeds, n, tc.leastUnpayable, tc.mostUnpayable)
			}
		})
	}
}

// TestAgentTriesTheLeastXAfterALargerOneItCantPayFor checks that player 0, who casts Death Wind with four Swamps at Charix, the Raging Isle, the only creature,
// casts it in every game, at the least X where they couldn't pay for the one they chose first (#222).
func TestAgentTriesTheLeastXAfterALargerOneItCantPayFor(t *testing.T) {
	t.Parallel()

	catalog, err := engine.NewCatalog(append(cards.All(), deathWind())...)
	if err != nil {
		t.Fatalf("NewCatalog() returned unexpected error: %v", err)
	}
	seeds := agentSeeds()
	s := agentStart(model.StepPrecombatMain, slices.Concat(owned(0, times(4, "Swamp")...), owned(1, "Charix, the Raging Isle"))...)
	s.Players[0].Hand = []string{"Death Wind"}
	g := agentGameOf(t, catalog, s)
	cast := castAction(t, g, "Death Wind")

	var total sim.Stats
	for seed := range uint64(seeds) {
		total.Add(sim.CastOnce(g.Clone(), seed, cast))
	}
	if total.Casts != seeds || total.UnpayableChoices == 0 {
		t.Errorf("over %d seeds: casts = %d, choices dropped as unpayable = %d; want all cast and some dropped", seeds, total.Casts, total.UnpayableChoices)
	}
}

// TestAgentMakesAsManyChoicesWhateverTheX checks that player 0, who casts Death Wind, {X}{B}, with two Swamps at Charix, the Raging Isle, the only creature,
// at which it costs {2} more whatever X, drops sim.ChooseTries choices in each game, the X it chose first counted among them, and casts nothing (#222).
// The agent casts it once for each seed, as a turn played on would cast it again in each step.
func TestAgentMakesAsManyChoicesWhateverTheX(t *testing.T) {
	t.Parallel()

	catalog, err := engine.NewCatalog(append(cards.All(), deathWind())...)
	if err != nil {
		t.Fatalf("NewCatalog() returned unexpected error: %v", err)
	}
	seeds := agentSeeds()
	s := agentStart(model.StepPrecombatMain, slices.Concat(owned(0, "Swamp", "Swamp"), owned(1, "Charix, the Raging Isle"))...)
	s.Players[0].Hand = []string{"Death Wind"}
	g := agentGameOf(t, catalog, s)
	cast := castAction(t, g, "Death Wind")

	var total sim.Stats
	for seed := range uint64(seeds) {
		total.Add(sim.CastOnce(g.Clone(), seed, cast))
	}
	if total.Casts != 0 || total.RefusedCasts != 0 || total.UnpayableChoices != seeds*sim.ChooseTries {
		t.Errorf("over %d seeds: casts = %d, refused = %d, choices dropped as unpayable = %d; want none cast, none refused and %d dropped",
			seeds, total.Casts, total.RefusedCasts, total.UnpayableChoices, seeds*sim.ChooseTries)
	}
}

// deathWind returns Death Wind, a spell with {X} that must have a target.
func deathWind() *model.OracleCard {
	return model.Instant(model.CopiableValues{
		Name: "Death Wind", ManaCost: model.ManaCost{X: 1, Symbols: model.Mana{model.ColorBlack: 1}}, Types: model.NewTypeSet(model.CardTypeInstant),
		Oracle: "Target creature gets -X/-X until end of turn.",
		Abilities: []model.Ability{model.SpellAbility{Effect: model.On(model.TargetPermanent(model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeCreature)}),
			func(ctx model.Ctx, targets []model.ObjectID) {
				ctx.Create(model.UntilEndOfTurn, model.Continuous{Objects: model.TheseObjects(targets), Mods: []model.Mod{model.ModifyPT{PT: model.Fixed(model.PT{Power: -ctx.X(), Toughness: -ctx.X()})}}})
			})}},
	})
}

// TestAgentDividesDamage checks that player 0, who has Shatterskull Smashing in hand with six Mountains, casts it in every game with targets and a division
// the game accepts (601.2d): between two creatures of player 1 in some games, and with no target when no creature is on the battlefield (115.6).
func TestAgentDividesDamage(t *testing.T) {
	t.Parallel()

	for name, theirs := range map[string][]string{"two_creatures": {"Grizzly Bears", "Grizzly Bears"}, "nothing_to_target": nil} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			seeds := agentSeeds()
			s := agentStart(model.StepPrecombatMain, slices.Concat(owned(0, times(6, "Mountain")...), owned(1, theirs...))...)
			s.Players[0].Hand = []string{"Shatterskull Smashing"}
			g := agentGame(t, s)
			cast := castAction(t, g, "Shatterskull Smashing")

			var total sim.Stats
			between := 0      // the casts that divide between the two
			var larger [2]int // of them, those where the first target, or the second, gets more than 1
			for seed := range uint64(seeds) {
				clone := g.Clone()
				total.Add(sim.CastOnce(clone, seed, cast))
				if stack := clone.Stack(); len(stack) == 1 && len(mustObject(t, clone, stack[0]).Targets) == 2 {
					between++
					targets := mustObject(t, clone, stack[0]).Targets
					for len(clone.Stack()) > 0 {
						mustPass(t, clone, clone.WaitsOn().Player)
					}
					for i, target := range targets {
						if mustObject(t, clone, target.Object).Damage > 1 {
							larger[i]++
						}
					}
				}
			}
			if len(theirs) > 1 && (larger[0] == 0 || larger[1] == 0) {
				t.Errorf("over %d seeds: the first target gets more than 1 in %d casts and the second in %d, want both in some", seeds, larger[0], larger[1])
			}
			if total.Casts != seeds || total.RefusedCasts != 0 || (between > 0) != (len(theirs) > 1) {
				t.Errorf("over %d seeds: casts = %d, refused = %d, dividing between two = %d, refusing %v; want all cast, none refused, dividing between two if there are two",
					seeds, total.Casts, total.RefusedCasts, between, total.FirstRefusal)
			}
		})
	}
}

// TestAgentTargetsAsManyAsAnInstanceAllows checks that player 0, who casts Frost Breath, which may target up to two creatures, targets one or both of player 1's Grizzly Bears (#112).
func TestAgentTargetsAsManyAsAnInstanceAllows(t *testing.T) {
	t.Parallel()

	seeds := agentSeeds()
	s := agentStart(model.StepPrecombatMain, slices.Concat(owned(0, times(3, "Island")...), owned(1, "Grizzly Bears", "Grizzly Bears"))...)
	s.Players[0].Hand = []string{"Frost Breath"}
	g := agentGame(t, s)
	cast := castAction(t, g, "Frost Breath")

	targeted := map[int]int{} // the casts, by their number of targets
	for seed := range uint64(seeds) {
		clone := g.Clone()
		sim.CastOnce(clone, seed, cast)
		if stack := clone.Stack(); len(stack) == 1 {
			targeted[len(mustObject(t, clone, stack[0]).Targets)]++
		}
	}
	if targeted[1] == 0 || targeted[2] == 0 || targeted[1]+targeted[2] != seeds {
		t.Errorf("casts over %d seeds by number of targets = %v, want one or two targets in every game, each in some", seeds, targeted)
	}
}

// TestAgentTargetsItsOwnWhereItMust checks that player 0, who casts Swords to Plowshares with no creature but their two Grizzly Bears, targets one of them (115.1).
func TestAgentTargetsItsOwnWhereItMust(t *testing.T) {
	t.Parallel()

	seeds := agentSeeds()
	s := agentStart(model.StepPrecombatMain, owned(0, "Grizzly Bears", "Grizzly Bears", "Plains")...)
	s.Players[0].Hand = []string{"Swords to Plowshares"}
	g := agentGame(t, s)
	cast := castAction(t, g, "Swords to Plowshares")

	var total sim.Stats
	for seed := range uint64(seeds) {
		total.Add(sim.CastOnce(g.Clone(), seed, cast))
	}
	if total.Casts != seeds || total.RefusedCasts != 0 {
		t.Errorf("over %d seeds: casts = %d, refused = %d; want all cast, refusing %v", seeds, total.Casts, total.RefusedCasts, total.FirstRefusal)
	}
}

// TestAgentDoesntCastWhatHasNothingToTarget checks 601.2c: player 0, who has Swords to Plowshares in hand with no creature on the battlefield, doesn't cast it,
// and the game is asked nothing it refuses.
func TestAgentDoesntCastWhatHasNothingToTarget(t *testing.T) {
	t.Parallel()

	s := agentStart(model.StepPrecombatMain, owned(0, "Plains")...)
	s.Players[0].Hand = []string{"Swords to Plowshares"}
	g := agentGame(t, s)

	if got := sim.CastOnce(g, 0, castAction(t, g, "Swords to Plowshares")); got.Casts != 0 || got.RefusedCasts != 0 {
		t.Errorf("casts = %d, refused = %d, want none of either, refusing %v", got.Casts, got.RefusedCasts, got.FirstRefusal)
	}
}

// TestAgentNamesAtRandomWhatACostHasItName checks 601.2b: the agent names each of the two it may, in some game, for a cost that sacrifices, discards or chooses one.
func TestAgentNamesAtRandomWhatACostHasItName(t *testing.T) {
	t.Parallel()

	// graveyard is what a cost put in the player's graveyard, the spell being on the stack.
	graveyard := func(t *testing.T, g *engine.Game) string {
		t.Helper()

		return mustObject(t, g, g.Graveyard(0)[0]).Name
	}
	for _, tc := range []struct {
		name, spell string
		lands       []string
		others      []string // the cards of player 0's besides the lands, on the battlefield
		hand        []string // the cards besides the spell
		named       func(t *testing.T, g *engine.Game) string
	}{
		{name: "sacrificed", spell: "Embrace Oblivion", lands: times(1, "Swamp"), others: []string{"Grizzly Bears", "Llanowar Elves"}, named: graveyard},
		{name: "discarded", spell: "Thrill of Possibility", lands: times(2, "Mountain"), hand: []string{"Forest", "Island"}, named: graveyard},
		// Close Encounter deals damage equal to the power of the creature chosen.
		{name: "chosen", spell: "Close Encounter", lands: times(2, "Forest"), others: []string{"Grizzly Bears", "Llanowar Elves"}, named: func(t *testing.T, g *engine.Game) string {
			t.Helper()

			target := mustObject(t, g, g.Stack()[0]).Targets[0].Object
			for len(g.Stack()) > 0 {
				mustPass(t, g, g.WaitsOn().Player)
			}
			return strconv.Itoa(mustObject(t, g, target).Damage)
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			seeds := agentSeeds()
			s := agentStart(model.StepPrecombatMain, slices.Concat(owned(0, slices.Concat(tc.lands, tc.others)...), owned(1, "Grizzly Bears"))...)
			s.Players[0].Hand = append([]string{tc.spell}, tc.hand...)
			g := agentGame(t, s)
			cast := castAction(t, g, tc.spell)

			named := map[string]int{}
			for seed := range uint64(seeds) {
				clone := g.Clone()
				sim.CastOnce(clone, seed, cast)
				named[tc.named(t, clone)]++
			}
			if len(named) != 2 {
				t.Errorf("what %s's cost named over %d seeds = %v, want each of the two in some game", tc.spell, seeds, named)
			}
		})
	}
}

// TestAgentNamesAtRandomThePermanentACostTaps checks 602.2b: the agent names each of its two untapped creatures, in some game, for a cost that taps one.
func TestAgentNamesAtRandomThePermanentACostTaps(t *testing.T) {
	t.Parallel()

	catalog, err := engine.NewCatalog(append(cards.All(), drum())...)
	if err != nil {
		t.Fatalf("NewCatalog() returned unexpected error: %v", err)
	}
	seeds := agentSeeds()
	g := agentGameOf(t, catalog, agentStart(model.StepPrecombatMain, owned(0, "Drum", "Grizzly Bears", "Llanowar Elves")...))
	activations := slices.DeleteFunc(g.Actions(0), func(a engine.Action) bool { return a.Kind != engine.ActionKindActivate })
	if len(activations) != 1 {
		t.Fatalf("activations = %+v, want the Drum's", activations)
	}

	tapped := map[string]int{}
	for seed := range uint64(seeds) {
		clone := g.Clone()
		sim.ActivateOnce(clone, seed, activations[0])
		for _, id := range clone.Permanents(0) {
			if o, _ := clone.Object(id); o.Tapped {
				tapped[o.Name]++
			}
		}
	}
	if len(tapped) != 2 {
		t.Errorf("permanents the Drum's cost tapped over %d seeds = %v, want each of the two creatures in some game", seeds, tapped)
	}
}

// TestAgentNamesAtRandomTheArtifactACostReturns checks 602.2b: the agent names each of the two artifacts it may, in some game, for Master Transmuter's cost.
func TestAgentNamesAtRandomTheArtifactACostReturns(t *testing.T) {
	t.Parallel()

	seeds := agentSeeds()
	g := agentGame(t, agentStart(model.StepPrecombatMain, owned(0, "Island", "Master Transmuter", "Darksteel Plate")...))
	i := slices.IndexFunc(g.Actions(0), func(a engine.Action) bool {
		return a.Kind == engine.ActionKindActivate && mustObject(t, g, a.Object).Name == "Master Transmuter"
	})
	if i < 0 {
		t.Fatal("Actions(0) lists no ability of Master Transmuter")
	}

	returned := map[string]int{}
	for seed := range uint64(seeds) {
		clone := g.Clone()
		sim.ActivateOnce(clone, seed, g.Actions(0)[i])
		for _, id := range clone.Hand(0) {
			returned[mustObject(t, clone, id).Name]++
		}
	}
	if len(returned) != 2 {
		t.Errorf("artifacts returned over %d seeds = %v, want each of the two in some game", seeds, returned)
	}
}

// TestAgentCrewsWithCreaturesDrawnAtRandom checks 702.122a, 602.2b: the agent crews with creatures drawn at random until their power reaches the crew's, so it is never refused.
func TestAgentCrewsWithCreaturesDrawnAtRandom(t *testing.T) {
	t.Parallel()

	seeds := agentSeeds()
	g := agentGame(t, agentStart(model.StepPrecombatMain, owned(0, "Cultivator's Caravan", "Hill Giant", "Grizzly Bears", "Grizzly Bears")...))
	crews := slices.DeleteFunc(g.Actions(0), func(a engine.Action) bool { return a.Kind != engine.ActionKindActivate })
	if len(crews) != 1 {
		t.Fatalf("activations = %+v, want the Caravan's crew", crews)
	}

	tapped := map[int]int{}
	var total sim.Stats
	for seed := range uint64(seeds) {
		clone := g.Clone()
		total.Add(sim.ActivateOnce(clone, seed, crews[0]))
		n := 0
		for _, id := range clone.Permanents(0) {
			if o, _ := clone.Object(id); o.Tapped {
				n++
			}
		}
		tapped[n]++
	}
	if total.Activations != seeds || total.RefusedActivations != 0 || len(tapped) != 2 {
		t.Errorf("over %d seeds: activations = %d, refused = %d, creatures tapped = %v, want all done, with one creature in some and two in others", seeds, total.Activations, total.RefusedActivations, tapped)
	}
}

// drum returns an artifact whose ability taps a creature.
func drum() *model.OracleCard {
	creature := model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeCreature)}
	return model.Permanent(model.CopiableValues{
		Name: "Drum", Types: model.NewTypeSet(model.CardTypeArtifact),
		Oracle: "Tap an untapped creature you control: You gain 1 life.",
		Abilities: []model.Ability{model.ActivatedAbility{
			Cost:   model.Cost{TapUntapped: model.NamedCost{N: 1, Filter: &creature}},
			Effect: model.Do(func(ctx model.Ctx) { ctx.GainLife(1, ctx.You()) }),
		}},
	})
}

// TestAgentCountsTheChoicesTheGameRefuses checks that the agent counts as refused, once, what the game refuses of its choices for another reason than their cost: here
// a target that must have mana value X, listed as the Dryad Arbor has one at X = 0 and none at the X the agent may choose (601.2b-c).
func TestAgentCountsTheChoicesTheGameRefuses(t *testing.T) {
	t.Parallel()

	catalog, err := engine.NewCatalog(append(cards.All(), pinpoint(), sniper())...)
	if err != nil {
		t.Fatalf("NewCatalog() returned unexpected error: %v", err)
	}
	seeds := agentSeeds()
	s := agentStart(model.StepPrecombatMain, slices.Concat(owned(0, slices.Concat([]string{"Sniper"}, times(4, "Forest"))...), owned(1, "Dryad Arbor"))...)
	s.Players[0].Hand = []string{"Pinpoint"}
	g := agentGameOf(t, catalog, s)
	cast := castAction(t, g, "Pinpoint")
	activations := slices.DeleteFunc(g.Actions(0), func(a engine.Action) bool { return a.Kind != engine.ActionKindActivate })
	if len(activations) != 1 {
		t.Fatalf("activations = %+v, want the Sniper's", activations)
	}

	var total sim.Stats
	for seed := range uint64(seeds) {
		total.Add(sim.CastOnce(g.Clone(), seed, cast))
		total.Add(sim.ActivateOnce(g.Clone(), seed, activations[0]))
	}
	if total.RefusedCasts == 0 || total.Casts+total.RefusedCasts != seeds || total.UnpayableChoices != 0 {
		t.Errorf("over %d seeds: casts = %d, refused = %d, choices dropped as unpayable = %d; want each cast or refused, some refused and none dropped",
			seeds, total.Casts, total.RefusedCasts, total.UnpayableChoices)
	}
	if total.RefusedActivations == 0 || total.Activations+total.RefusedActivations != seeds {
		t.Errorf("over %d seeds: activations = %d, refused = %d; want each activated or refused, some refused", seeds, total.Activations, total.RefusedActivations)
	}
}

// TestAgentCountsTheAttacksItCantPayForApart checks that the agent counts as unpaid, not as refused, a declaration of attackers whose cost it can't pay (508.1h-j):
// here two Grizzly Bears on a player whose tax asks {2} for each, with one Forest.
func TestAgentCountsTheAttacksItCantPayForApart(t *testing.T) {
	t.Parallel()

	for name, tax := range map[string]string{"propaganda": "Propaganda", "ghostly_prison": "Ghostly Prison", "windborn_muse": "Windborn Muse"} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			seeds := agentSeeds()
			s := agentStart(model.StepBeginningOfCombat, slices.Concat(owned(0, "Grizzly Bears", "Grizzly Bears", "Forest"), owned(1, tax))...)
			s.Players[1].Life = 10
			g := agentGame(t, s)

			var total sim.Stats
			for seed := range uint64(seeds) {
				total.Add(playTurn(t, g.Clone(), seed))
			}
			if total.UnpaidAttacks == 0 || total.RefusedAttacks != 0 || total.FirstRefusal != nil {
				t.Errorf("over %d seeds: unpaid declarations = %d, refused = %d, first refusal = %v; want some unpaid and none refused",
					seeds, total.UnpaidAttacks, total.RefusedAttacks, total.FirstRefusal)
			}
		})
	}
}

// TestAgentLooksOnceAtWhatItGaveUp checks that the agent doesn't look again, in the same step, at a spell it gave up as too dear (#222), nor at abilities with
// nothing to target (601.2c).
func TestAgentLooksOnceAtWhatItGaveUp(t *testing.T) {
	t.Parallel()

	s := agentStart(model.StepPrecombatMain, slices.Concat(owned(0, "Grizzly Bears", "Forest", "Mountain", "Mountain"), owned(1, "Charix, the Raging Isle"))...)
	s.Players[0].Hand = []string{"Diplomatic Relations"}
	if did, _ := sim.LookAgain(agentGame(t, s), 1); did.UnpayableChoices != sim.ChooseTries {
		t.Errorf("choices dropped as unpayable over two looks = %d, want %d", did.UnpayableChoices, sim.ChooseTries)
	}

	catalog, err := engine.NewCatalog(append(cards.All(), sniper())...)
	if err != nil {
		t.Fatalf("NewCatalog() returned unexpected error: %v", err)
	}
	snipers := agentGameOf(t, catalog, agentStart(model.StepPrecombatMain, owned(0, "Sniper", "Sniper")...))
	if _, drew := sim.LookAgain(snipers, 1); drew {
		t.Error("the second look drew at random, want nothing left to choose among")
	}
}

// destroyTargetWithManaValueX is "destroy target creature with mana value X".
func destroyTargetWithManaValueX() model.Effect {
	return model.On(model.TargetPermanent(model.ObjectFilter{
		Types: model.NewTypeSet(model.CardTypeCreature),
		Where: func(v model.View, o model.Object) bool { return o.ManaValue() == v.X() },
	}), func(ctx model.Ctx, targets []model.ObjectID) { ctx.Destroy(targets...) })
}

// pinpoint returns an instant whose target depends on X.
func pinpoint() *model.OracleCard {
	return model.Instant(model.CopiableValues{
		Name: "Pinpoint", ManaCost: model.ManaCost{X: 1}, Types: model.NewTypeSet(model.CardTypeInstant),
		Oracle:    "Destroy target creature with mana value X.",
		Abilities: []model.Ability{model.SpellAbility{Effect: destroyTargetWithManaValueX()}},
	})
}

// sniper returns a creature whose ability has a target that depends on X.
func sniper() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name: "Sniper", ManaCost: model.ManaCost{Generic: 1}, Types: model.NewTypeSet(model.CardTypeCreature), Power: 1, Toughness: 1,
		Oracle:    "{X}: Destroy target creature with mana value X.",
		Abilities: []model.Ability{model.ActivatedAbility{Cost: model.Cost{Mana: model.ManaCost{X: 1}}, Effect: destroyTargetWithManaValueX()}},
	})
}

// TestAgentPlaysItsLand checks that player 0, who has a Forest in hand and nothing else to do, plays it (#112).
func TestAgentPlaysItsLand(t *testing.T) {
	t.Parallel()

	s := agentStart(model.StepPrecombatMain)
	s.Players[0].Hand = []string{"Forest"}
	g := agentGame(t, s)

	if acted, _ := sim.PlayOrCastOrActivate(g, 1); !acted || len(g.Permanents(0)) != 1 {
		t.Errorf("PlayOrCastOrActivate() = %t with %d permanents, want true and the Forest", acted, len(g.Permanents(0)))
	}
}

// TestAgentChoosesALargerX checks that player 0, who has Toxic Deluge in hand with three Swamps and six creatures, casts it with an X above 0 in some games, and that the game accepts it (#199).
func TestAgentChoosesALargerX(t *testing.T) {
	t.Parallel()

	seeds := agentSeeds()
	s := agentStart(model.StepPrecombatMain, owned(0, slices.Concat(times(6, "Grizzly Bears"), times(3, "Swamp"))...)...)
	s.Players[0].Hand = []string{"Toxic Deluge"}
	g := agentGame(t, s)

	var total sim.Stats
	for seed := range uint64(seeds) {
		total.Add(playTurn(t, g.Clone(), seed))
	}
	if total.RefusedCasts != 0 {
		t.Errorf("casts refused over %d seeds = %d, want none, refusing %v", seeds, total.RefusedCasts, total.FirstRefusal)
	}
	if total.LargerX == 0 {
		t.Errorf("casts with X above 0 over %d seeds = %d, want some", seeds, total.LargerX)
	}
}

// TestAgentCastsAtTheLeastXWhatItCantPayALargerXFor checks that player 0, who has Stroke of Genius in hand with three Islands and six creatures, casts it in every game
// at X = 0, the only value the Islands pay, with nothing dropped as unpayable nor refused by the game (#222, #424).
// The agent casts it once for each seed, as a turn played on might not cast it in every game.
func TestAgentCastsAtTheLeastXWhatItCantPayALargerXFor(t *testing.T) {
	t.Parallel()

	seeds := agentSeeds()
	s := agentStart(model.StepPrecombatMain, owned(0, slices.Concat(times(6, "Grizzly Bears"), times(3, "Island"))...)...)
	s.Players[0].Hand = []string{"Stroke of Genius"}
	g := agentGame(t, s)
	cast := castAction(t, g, "Stroke of Genius")

	var total sim.Stats
	for seed := range uint64(seeds) {
		total.Add(sim.CastOnce(g.Clone(), seed, cast))
	}
	if total.Casts != seeds || total.RefusedCasts != 0 || total.UnpayableChoices != 0 || total.LargerX != 0 {
		t.Errorf("over %d seeds: casts = %d, refused = %d, choices dropped as unpayable = %d, with X above 0 = %d; want all cast at X = 0 and none dropped or refused",
			seeds, total.Casts, total.RefusedCasts, total.UnpayableChoices, total.LargerX)
	}
}

// TestAgentAttacksAPlaneswalker checks that player 0, whose Grizzly Bears has been under their control since the turn began, attacks the Liliana, the Last Hope that player 1 controls
// in some games and player 1 in others, and that the game accepts what it declares (#199).
func TestAgentAttacksAPlaneswalker(t *testing.T) {
	t.Parallel()

	seeds := agentSeeds()
	liliana := engine.Permanent{Card: "Liliana, the Last Hope", Owner: 1, EnteredUnder: 1, Counters: model.Counters{}.With(model.CounterKindLoyalty, 3)}
	g := agentGame(t, agentStart(model.StepDeclareAttackers, engine.Permanent{Card: "Grizzly Bears"}, liliana))

	var total sim.Stats
	for seed := range uint64(seeds) {
		total.Add(playTurn(t, g.Clone(), seed))
	}
	if total.RefusedAttacks != 0 {
		t.Errorf("declarations refused over %d seeds = %d, want none, refusing %v", seeds, total.RefusedAttacks, total.FirstRefusal)
	}
	if total.AttackersOnWalkers == 0 || total.AttackersOnWalkers >= total.Attackers {
		t.Errorf("attackers on the planeswalker over %d seeds = %d of %d attackers, want some of them but not all", seeds, total.AttackersOnWalkers, total.Attackers)
	}
}

// TestRule302_6_AgentAttacksWithNoCreatureItGainedControlOfThisTurn checks 302.6, 508.1a: on turn 5, player 0 takes player 1's Grenzo, Havoc Raiser, which player 1 has controlled since their turn,
// with Control Magic, so it is summoning sick for player 0; the agent declares attackers with their Grizzly Bears alone, and the game refuses none of its declarations,
// where seed 2005 of the daily simulation attacked with a Grenzo taken so.
func TestRule302_6_AgentAttacksWithNoCreatureItGainedControlOfThisTurn(t *testing.T) {
	t.Parallel()

	seeds := agentSeeds()
	s := agentStart(model.StepPrecombatMain, slices.Concat(owned(1, "Grenzo, Havoc Raiser"), owned(0, "Grizzly Bears"), owned(0, times(4, "Island")...))...)
	s.Players[0].Hand = []string{"Control Magic"}
	g := agentGame(t, s)
	grenzo := model.ObjectID(1) // the first permanent of the start
	if err := g.CastSpell(0, g.Hand(0)[0], engine.CastChoices{Targets: [][]model.Target{{model.TargetObject(grenzo)}}}); err != nil {
		t.Fatalf("CastSpell(0, Control Magic at Grenzo) returned unexpected error: %v", err)
	}
	for g.Step() != model.StepDeclareAttackers { // Control Magic resolves, then the players pass in the main phase and the beginning of combat
		mustPass(t, g, g.WaitsOn().Player)
	}
	if o, _ := g.Object(grenzo); o.Controller != 0 {
		t.Fatalf("Object(Grenzo).Controller = %d, want player 0", o.Controller)
	}

	var total sim.Stats
	for seed := range uint64(seeds) {
		total.Add(playTurn(t, g.Clone(), seed))
	}
	if total.RefusedAttacks != 0 {
		t.Errorf("declarations refused over %d seeds = %d, want none, refusing %v", seeds, total.RefusedAttacks, total.FirstRefusal)
	}
	if total.Attackers == 0 {
		t.Errorf("attackers over %d seeds = 0, want the Bears in some games", seeds)
	}
}

// TestAgentNamesTheCardsACostDiscards checks #160: the agent names the card Seismic Assault's cost discards, so it activates the ability and the game refuses none.
func TestAgentNamesTheCardsACostDiscards(t *testing.T) {
	t.Parallel()

	s := agentStart(model.StepPrecombatMain, owned(0, "Seismic Assault")...)
	s.Players[0].Hand = []string{"Forest", "Forest", "Forest"}
	g := agentGame(t, s)
	var total sim.Stats
	for seed := range uint64(16) {
		total.Add(playTurn(t, g.Clone(), seed))
	}
	if total.Activations == 0 || total.RefusedActivations != 0 {
		t.Errorf("activations = %d, refused = %d, want some and none refused, refusing %v", total.Activations, total.RefusedActivations, total.FirstRefusal)
	}
}

// TestAgentLeavesManaAbilitiesAlone checks that player 0, whose only actions are to pass and to activate the mana abilities of two Forests, is left with nothing
// to choose among: the agent activates none, as casting activates what it needs, and draws nothing (#425).
func TestAgentLeavesManaAbilitiesAlone(t *testing.T) {
	t.Parallel()

	g := agentGame(t, agentStart(model.StepPrecombatMain, owned(0, "Forest", "Forest")...))

	if acted, drew := sim.PlayOrCastOrActivate(g, 1); acted || drew {
		t.Errorf("PlayOrCastOrActivate() = %t, %t, want false, false", acted, drew)
	}
}

// TestRule508_1d_AgentAttacksWithACreatureThatMust checks 508.1d: both of player 0's Bloodrock Cyclops, which attack each combat if able, are declared in every game,
// each at player 1 in some and at their Liliana, the Last Hope in others, and the game refuses no declaration (#170).
func TestRule508_1d_AgentAttacksWithACreatureThatMust(t *testing.T) {
	t.Parallel()

	seeds := agentSeeds()
	liliana := engine.Permanent{Card: "Liliana, the Last Hope", Owner: 1, EnteredUnder: 1, Counters: model.Counters{}.With(model.CounterKindLoyalty, 3)}
	g := agentGame(t, agentStart(model.StepDeclareAttackers, engine.Permanent{Card: "Bloodrock Cyclops"}, engine.Permanent{Card: "Bloodrock Cyclops"}, liliana))

	var total sim.Stats
	for seed := range uint64(seeds) {
		total.Add(playTurn(t, g.Clone(), seed))
	}
	if total.RefusedAttacks != 0 || total.Attackers != 2*seeds {
		t.Errorf("over %d seeds: declarations refused = %d, attackers = %d; want none refused and both Cyclops in every game, refusing %v", seeds, total.RefusedAttacks, total.Attackers, total.FirstRefusal)
	}
	if total.AttackersOnWalkers == 0 || total.AttackersOnWalkers == 2*seeds {
		t.Errorf("attackers on the planeswalker over %d seeds = %d, want some but not all", seeds, total.AttackersOnWalkers)
	}
}

// TestRule508_1d_AgentPaysNothingForARequirement checks 508.1d: player 0, with no mana, declares both of their Bloodrock Cyclops in every game, at players 2 and 3 who ask nothing for it,
// and never at player 1, whose Propaganda asks {2} for each, so the game refuses no declaration.
func TestRule508_1d_AgentPaysNothingForARequirement(t *testing.T) {
	t.Parallel()

	seeds := agentSeeds()
	battlefield := slices.Concat(owned(0, times(2, "Bloodrock Cyclops")...), owned(1, "Propaganda"))
	g := agentGame(t, agentStart(model.StepDeclareAttackers, battlefield...))

	var total sim.Stats
	for seed := range uint64(seeds) {
		total.Add(playTurn(t, g.Clone(), seed))
	}
	if total.RefusedAttacks != 0 || total.Attackers != 2*seeds {
		t.Errorf("over %d seeds: declarations refused = %d, attackers = %d; want none refused and both Cyclops in every game, refusing %v", seeds, total.RefusedAttacks, total.Attackers, total.FirstRefusal)
	}
}

// TestRule508_1d_AgentKeepsAFreeAttackAsTheOthersGoUnpaid checks 508.1d, 734.1: player 0, with no mana, attacks with a Bloodrock Cyclops and two Grizzly Bears against three players who each have a Propaganda
// but player 3, and the Cyclops is declared in every game, whatever becomes of the declaration with the Bears.
func TestRule508_1d_AgentKeepsAFreeAttackAsTheOthersGoUnpaid(t *testing.T) {
	t.Parallel()

	seeds := agentSeeds()
	battlefield := slices.Concat(owned(0, "Bloodrock Cyclops", "Grizzly Bears", "Grizzly Bears"), owned(1, "Propaganda"), owned(2, "Propaganda"))
	g := agentGame(t, agentStart(model.StepDeclareAttackers, battlefield...))

	var total sim.Stats
	for seed := range uint64(seeds) {
		stats := playTurn(t, g.Clone(), seed)
		if stats.Attackers == 0 {
			t.Errorf("seed %d: attackers = 0, want the Cyclops at least", seed)
		}
		total.Add(stats)
	}
	if total.UnpaidAttacks == 0 {
		t.Errorf("declarations unpaid over %d seeds = 0, want some: the Grizzly Bears attack a player who asks for mana in some", seeds)
	}
}

// TestRule701_15b_AgentAttacksWithAGoadedCreatureWithoutPower checks 701.15b, 508.1d: player 0 goads player 1's Devoted Druid, a 0/2, with Disrupt Decorum, and the agent of player 1,
// who attacks with no creature without power otherwise, declares it in every game, and the game refuses no declaration (#170).
func TestRule701_15b_AgentAttacksWithAGoadedCreatureWithoutPower(t *testing.T) {
	t.Parallel()

	seeds := agentSeeds()
	s := agentStart(model.StepPrecombatMain, slices.Concat(owned(1, "Devoted Druid"), owned(0, times(4, "Mountain")...))...)
	s.Players[0].Hand = []string{"Disrupt Decorum"}
	g := agentGame(t, s)
	cast := castAction(t, g, "Disrupt Decorum")
	sim.CastOnce(g, 0, cast)
	for g.Turn() < s.Turn+1 || g.Step() != model.StepDeclareAttackers {
		if w := g.WaitsOn(); w.Kind == engine.WaitKindAttackers || w.Kind == engine.WaitKindBlockers {
			t.Fatalf("player %d declares before the goaded Druid's turn", w.Player)
		}
		mustPass(t, g, g.WaitsOn().Player)
	}

	var total sim.Stats
	for seed := range uint64(seeds) {
		total.Add(playTurn(t, g.Clone(), seed))
	}
	if total.RefusedAttacks != 0 || total.Attackers != seeds {
		t.Errorf("over %d seeds: declarations refused = %d, attackers = %d; want none refused and the Druid in every game, refusing %v", seeds, total.RefusedAttacks, total.Attackers, total.FirstRefusal)
	}
}

// TestRule508_1c_AgentAttacksNoPlayerItsCreatureCantAttack checks 508.1c: player 0, who has the least life and a Liliana, the Last Hope, casts Promise of Loyalty, so the Grizzly Bears of player 1
// keep a vow counter and can't attack them or their planeswalkers; the agent of player 1 attacks another player with the Bears, and the game refuses none of its declarations (#519).
func TestRule508_1c_AgentAttacksNoPlayerItsCreatureCantAttack(t *testing.T) {
	t.Parallel()

	seeds := agentSeeds()
	liliana := engine.Permanent{Card: "Liliana, the Last Hope", Owner: 0, EnteredUnder: 0, Counters: model.Counters{}.With(model.CounterKindLoyalty, 3)}
	s := agentStart(model.StepPrecombatMain, slices.Concat(owned(1, "Grizzly Bears"), owned(0, times(5, "Plains")...), []engine.Permanent{liliana})...)
	s.Players[0].Hand = []string{"Promise of Loyalty"}
	s.Players[0].Life = 10
	g := agentGame(t, s)
	sim.CastOnce(g, 0, castAction(t, g, "Promise of Loyalty"))
	for g.Turn() < s.Turn+1 || g.Step() != model.StepDeclareAttackers {
		if w := g.WaitsOn(); w.Kind == engine.WaitKindAttackers || w.Kind == engine.WaitKindBlockers {
			t.Fatalf("player %d declares before the turn of player 1", w.Player)
		}
		mustPass(t, g, g.WaitsOn().Player)
	}

	var total sim.Stats
	for seed := range uint64(seeds) {
		total.Add(playTurn(t, g.Clone(), seed))
	}
	if total.RefusedAttacks != 0 || total.Attackers == 0 || total.AttackersOnWalkers != 0 {
		t.Errorf("over %d seeds: declarations refused = %d, attackers = %d, on the planeswalker = %d; want none refused, the Bears in some games and never on Liliana, refusing %v",
			seeds, total.RefusedAttacks, total.Attackers, total.AttackersOnWalkers, total.FirstRefusal)
	}
}

// TestRule702_111b_AgentBlocksACreatureWithMenaceWithTwoCreaturesOrNone checks 509.1b and 702.111b: player 0's Boggart Brute attacks player 1, who has the least life
// and controls the Grizzly Bears of the case. The agent of player 1 blocks it with both of two, in some games, or with neither, and never with a lone one; the game refuses no declaration.
func TestRule702_111b_AgentBlocksACreatureWithMenaceWithTwoCreaturesOrNone(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name         string
		blockers     int
		wantBlockers bool
	}{{name: "one_creature", blockers: 1}, {name: "two_creatures", blockers: 2, wantBlockers: true}} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			seeds := agentSeeds()
			s := agentStart(model.StepDeclareAttackers, slices.Concat(owned(0, "Boggart Brute"), owned(1, times(tc.blockers, "Grizzly Bears")...))...)
			s.Players[1].Life = 10
			g := agentGame(t, s)

			var total sim.Stats
			for seed := range uint64(seeds) {
				stats := playTurn(t, g.Clone(), seed)
				if stats.Blockers != 0 && stats.Blockers != 2 {
					t.Errorf("seed %d: blockers = %d, want 0 or 2", seed, stats.Blockers)
				}
				total.Add(stats)
			}
			if total.RefusedBlocks != 0 || (total.Blockers > 0) != tc.wantBlockers {
				t.Errorf("over %d seeds: declarations refused = %d, blockers = %d; want none refused, and blockers %t, refusing %v",
					seeds, total.RefusedBlocks, total.Blockers, tc.wantBlockers, total.FirstRefusal)
			}
		})
	}
}

// TestRule509_1a_AgentBlocksOneAttackerWithTwoCreatures checks that the agent of player 1 gives player 0's attacking Grizzly Bears, which need no more than one blocker,
// both of its own Grizzly Bears in some games.
func TestRule509_1a_AgentBlocksOneAttackerWithTwoCreatures(t *testing.T) {
	t.Parallel()

	s := agentStart(model.StepDeclareAttackers, slices.Concat(owned(0, "Grizzly Bears"), owned(1, times(2, "Grizzly Bears")...))...)
	s.Players[1].Life = 10
	g := agentGame(t, s)

	seeds := agentSeeds()
	double := false
	for seed := range uint64(seeds) {
		double = double || playTurn(t, g.Clone(), seed).Blockers == 2
	}
	if !double {
		t.Errorf("no declaration of two blockers over %d seeds, want one", seeds)
	}
}

// TestRule509_1b_AgentBlocksACreatureThatAllowsOneBlockerWithOneAtMost checks 509.1b: player 0's Colossal Dreadmaw, which Challenger Troll lets no more than one
// creature block, attacks player 1, who has two Grizzly Bears. The agent of player 1 blocks it with one of them in some games; the game refuses no declaration.
func TestRule509_1b_AgentBlocksACreatureThatAllowsOneBlockerWithOneAtMost(t *testing.T) {
	t.Parallel()

	seeds := agentSeeds()
	s := agentStart(model.StepDeclareAttackers, slices.Concat(owned(0, "Colossal Dreadmaw", "Challenger Troll"), owned(1, times(2, "Grizzly Bears")...))...)
	s.Players[1].Life = 6
	g := agentGame(t, s)

	var total sim.Stats
	for seed := range uint64(seeds) {
		total.Add(playTurn(t, g.Clone(), seed))
	}
	if total.RefusedBlocks != 0 || total.Blockers == 0 {
		t.Errorf("over %d seeds: declarations refused = %d, blockers = %d; want none refused and some blockers, refusing %v", seeds, total.RefusedBlocks, total.Blockers, total.FirstRefusedBlock)
	}
}

// TestARefusedDeclarationIsKeptAsTheFirstOfItsKind checks that the agent counts a declaration the game refuses and keeps why, attackers and blockers apart (#521).
// The game refuses both here as it waits for no declaration.
func TestARefusedDeclarationIsKeptAsTheFirstOfItsKind(t *testing.T) {
	t.Parallel()

	g := agentGame(t, agentStart(model.StepPrecombatMain))

	attacks, blocks := sim.DeclareAttackersOnce(g.Clone(), 1), sim.DeclareBlockersOnce(g.Clone(), 1)

	if attacks.RefusedAttacks != 1 || !errors.Is(attacks.FirstRefusedAttack, engine.ErrCantDeclareNow) {
		t.Errorf("attackers refused = %d, the first %v; want 1, %v", attacks.RefusedAttacks, attacks.FirstRefusedAttack, engine.ErrCantDeclareNow)
	}
	if blocks.RefusedBlocks != 1 || !errors.Is(blocks.FirstRefusedBlock, engine.ErrCantDeclareNow) {
		t.Errorf("blockers refused = %d, the first %v; want 1, %v", blocks.RefusedBlocks, blocks.FirstRefusedBlock, engine.ErrCantDeclareNow)
	}
}

// TestAgentAttacksTheNextPlayerInTurnOrderAmongThoseWithTheLeastLife checks #519: players 0 and 2 have the least life, and the Grizzly Bears of player 1 attack player 2, the next of them
// in turn order, in the games where they attack.
func TestAgentAttacksTheNextPlayerInTurnOrderAmongThoseWithTheLeastLife(t *testing.T) {
	t.Parallel()

	s := agentStart(model.StepDeclareAttackers, owned(1, "Grizzly Bears")...)
	s.Active = 1
	s.Players[0].Life, s.Players[2].Life = 10, 10
	g := agentGame(t, s)

	var total sim.Stats
	for seed := range uint64(agentSeeds()) {
		turn := g.Clone()
		stats := playTurn(t, turn, seed)
		total.Add(stats)
		first, third := mustPlayer(t, turn, 0).Life, mustPlayer(t, turn, 2).Life
		if want := 10 - 2*stats.Attackers; first != 10 || third != want {
			t.Errorf("seed %d: life of players 0 and 2 = %d, %d, want 10, %d", seed, first, third, want)
		}
	}
	if total.Attackers == 0 {
		t.Error("attackers over every seed = 0, want the Bears in some games")
	}
}

// TestAgentAttacksThePlaneswalkerOfAPlayerWithMoreLife checks #519: player 1 has the least life, and the Grizzly Bears of player 0 attack the Liliana, the Last Hope of player 2 in some games.
func TestAgentAttacksThePlaneswalkerOfAPlayerWithMoreLife(t *testing.T) {
	t.Parallel()

	seeds := agentSeeds()
	liliana := engine.Permanent{Card: "Liliana, the Last Hope", Owner: 2, EnteredUnder: 2, Counters: model.Counters{}.With(model.CounterKindLoyalty, 3)}
	s := agentStart(model.StepDeclareAttackers, engine.Permanent{Card: "Grizzly Bears"}, liliana)
	s.Players[1].Life = 10
	g := agentGame(t, s)

	var total sim.Stats
	for seed := range uint64(seeds) {
		total.Add(playTurn(t, g.Clone(), seed))
	}
	if total.RefusedAttacks != 0 || total.AttackersOnWalkers == 0 {
		t.Errorf("over %d seeds: declarations refused = %d, attackers on the planeswalker = %d; want none refused and some on Liliana, refusing %v",
			seeds, total.RefusedAttacks, total.AttackersOnWalkers, total.FirstRefusal)
	}
}

// TestRule701_43d_AgentExertsAsItAttacks checks 701.43d, 508.1g: player 0's agent, who attacks with Combat Celebrant and two Grizzly Bears, exerts the Celebrant in some games and not in others, the
// untapped creatures of its additional combat phase attacking again, and the game refuses none of its declarations.
func TestRule701_43d_AgentExertsAsItAttacks(t *testing.T) {
	t.Parallel()

	seeds := agentSeeds()
	g := agentGame(t, agentStart(model.StepDeclareAttackers, owned(0, "Combat Celebrant", "Grizzly Bears", "Grizzly Bears")...))

	var again, once int
	for seed := range uint64(seeds) {
		stats := playTurn(t, g.Clone(), seed)
		if stats.RefusedAttacks != 0 {
			t.Fatalf("declarations refused with seed %d = %d, want none, refusing %v", seed, stats.RefusedAttacks, stats.FirstRefusal)
		}
		if stats.Attackers > 3 {
			again++
		} else {
			once++
		}
	}
	if again == 0 || once == 0 {
		t.Errorf("games with more than three attackers over %d seeds = %d, others = %d, want some of each", seeds, again, once)
	}
}

// TestRule701_43d_AgentExertsAGoadedAttackerOrNot checks 701.43d: player 0 goads player 1's Combat Celebrant with Disrupt Decorum, and the agent of player 1, whose Celebrant attacks in every
// game, exerts it in some and not in others, as it stays tapped through their next untap step in some alone.
func TestRule701_43d_AgentExertsAGoadedAttackerOrNot(t *testing.T) {
	t.Parallel()

	seeds := agentSeeds()
	s := agentStart(model.StepPrecombatMain, slices.Concat(owned(1, "Combat Celebrant"), owned(0, times(4, "Mountain")...))...)
	s.Players[0].Hand = []string{"Disrupt Decorum"}
	g := agentGame(t, s)
	celebrant := g.Permanents(1)[0]
	sim.CastOnce(g, 0, castAction(t, g, "Disrupt Decorum"))
	for g.Turn() < s.Turn+1 || g.Step() != model.StepDeclareAttackers {
		mustPass(t, g, g.WaitsOn().Player)
	}

	var exerted int
	for seed := range uint64(seeds) {
		turn := g.Clone()
		playTurn(t, turn, seed)
		for turn.ActivePlayer() != 1 || turn.Step() != model.StepUpkeep {
			mustPass(t, turn, turn.WaitsOn().Player)
		}
		if o, _ := turn.Object(celebrant); o.Tapped {
			exerted++
		}
	}
	if exerted == 0 || exerted == seeds {
		t.Errorf("games the Celebrant stayed tapped in = %d of %d, want some and not all", exerted, seeds)
	}
}

// TestStatsAddSumsTheSuspensions checks what a game the agent plays refuses no suspension in can't show.
func TestStatsAddSumsTheSuspensions(t *testing.T) {
	t.Parallel()

	total := sim.Stats{Suspends: 1, RefusedSuspends: 1}
	total.Add(sim.Stats{Suspends: 2, RefusedSuspends: 3})

	if total.Suspends != 3 || total.RefusedSuspends != 4 {
		t.Errorf("Add() = %d suspended and %d refused, want 3 and 4", total.Suspends, total.RefusedSuspends)
	}
}

// TestAgentSuspendsAndCastsTheSuspendedCard checks that the agent suspends the Chronomantic Escape it can't cast (116.2f), and casts it as its last time counter
// is removed (702.62a), which exiles it again, a new object with its counters.
func TestAgentSuspendsAndCastsTheSuspendedCard(t *testing.T) {
	t.Parallel()

	s := agentStart(model.StepPrecombatMain, owned(0, "Plains", "Plains", "Plains")...)
	for p := range s.Players {
		s.Players[p].Library = engine.NewLibrary(times(20, "Grizzly Bears")...)
	}
	s.Players[0].Hand = []string{"Chronomantic Escape"}
	g := agentGame(t, s)

	recast := 0
	var total sim.Stats
	for seed := range uint64(agentSeeds()) {
		game := g.Clone()
		var first sim.Stats
		if err := sim.Play(game, sim.PlayOptions{Seed: seed, StopAfter: game.Turn()}, &first); err != nil {
			t.Fatalf("seed %d: Play() returned unexpected error: %v", seed, err)
		}
		total.Add(first)
		if first.Suspends == 0 {
			continue
		}
		suspended := game.Exile()[0]
		if err := sim.Play(game, sim.PlayOptions{Seed: seed, StopAfter: game.Turn() + 12}, &total); err != nil {
			t.Fatalf("seed %d: Play() returned unexpected error: %v", seed, err)
		}
		if exile := game.Exile(); len(exile) == 1 && exile[0] != suspended && mustObject(t, game, exile[0]).Counters.Of(model.CounterKindTime) > 0 {
			recast++
		}
	}
	if total.Suspends == 0 || total.RefusedSuspends != 0 {
		t.Errorf("suspends = %d, refused = %d, want some and none refused, refusing %v", total.Suspends, total.RefusedSuspends, total.FirstRefusal)
	}
	if recast == 0 {
		t.Error("games in which the suspended Escape was cast = 0, want some")
	}
}

// TestAgentTurnsAManifestedCreatureFaceUp checks that the agent turns face up the creature card its Reality Shift had it manifest (116.2b, 701.40b),
// and that [sim.Stats.Add] sums what it turned up and what was refused.
func TestAgentTurnsAManifestedCreatureFaceUp(t *testing.T) {
	t.Parallel()

	s := agentStart(model.StepPrecombatMain, append(owned(0, "Island", "Island", "Mountain", "Mountain", "Mountain", "Mountain"), owned(0, "Grizzly Bears")...)...)
	for p := range s.Players {
		s.Players[p].Library = engine.NewLibrary(times(20, "Hill Giant")...)
	}
	s.Players[0].Hand = []string{"Reality Shift"}
	g := agentGame(t, s)

	var total sim.Stats
	for seed := range uint64(agentSeeds()) {
		game := g.Clone()
		if err := sim.Play(game, sim.PlayOptions{Seed: seed, StopAfter: game.Turn() + 6}, &total); err != nil {
			t.Fatalf("seed %d: Play() returned unexpected error: %v", seed, err)
		}
	}
	if total.TurnedFaceUp == 0 || total.RefusedTurnsFaceUp != 0 {
		t.Errorf("turned face up = %d, refused = %d, want some and none refused, refusing %v", total.TurnedFaceUp, total.RefusedTurnsFaceUp, total.FirstRefusal)
	}
	sum := sim.Stats{TurnedFaceUp: 1, RefusedTurnsFaceUp: 1}
	sum.Add(sim.Stats{TurnedFaceUp: 2, RefusedTurnsFaceUp: 3})
	if sum.TurnedFaceUp != 3 || sum.RefusedTurnsFaceUp != 4 {
		t.Errorf("Add() = %d turned up and %d refused, want 3 and 4", sum.TurnedFaceUp, sum.RefusedTurnsFaceUp)
	}
}

// TestAgentCastsWhatOnlyAManaAbilityThatDealsDamagePays checks 601.2g: player 0, whose one land is Ancient Tomb, casts Mind Stone, its {2} paid with the Tomb (#605).
func TestAgentCastsWhatOnlyAManaAbilityThatDealsDamagePays(t *testing.T) {
	t.Parallel()

	s := agentStart(model.StepPrecombatMain, owned(0, "Ancient Tomb")...)
	s.Players[0].Hand = []string{"Mind Stone"}
	g := agentGame(t, s)

	if got := sim.CastOnce(g, 0, castAction(t, g, "Mind Stone")); got.Casts != 1 || got.RefusedCasts != 0 {
		t.Errorf("casts = %d, refused = %d, want one cast, refusing %v", got.Casts, got.RefusedCasts, got.FirstRefusal)
	}
}

// TestAgentTurnsFaceUpACreatureItCastFaceDown checks that the agent casts Akroma face down with the six Mountains that can't cast it face up, and later turns it face up by paying its
// morph cost (702.37a, 702.37e).
func TestAgentTurnsFaceUpACreatureItCastFaceDown(t *testing.T) {
	t.Parallel()

	s := agentStart(model.StepPrecombatMain, owned(0, "Mountain", "Mountain", "Mountain", "Mountain", "Mountain", "Mountain")...)
	for p := range s.Players {
		s.Players[p].Library = engine.NewLibrary(times(20, "Hill Giant")...)
	}
	s.Players[0].Hand = []string{"Akroma, Angel of Fury"}
	g := agentGame(t, s)

	var total sim.Stats
	for seed := range uint64(agentSeeds()) {
		game := g.Clone()
		if err := sim.Play(game, sim.PlayOptions{Seed: seed, StopAfter: game.Turn() + 6}, &total); err != nil {
			t.Fatalf("seed %d: Play() returned unexpected error: %v", seed, err)
		}
	}
	if total.TurnedFaceUp == 0 || total.RefusedTurnsFaceUp != 0 || total.RefusedCasts != 0 {
		t.Errorf("turned face up = %d, refused = %d, refused casts = %d, want some and none refused, refusing %v",
			total.TurnedFaceUp, total.RefusedTurnsFaceUp, total.RefusedCasts, total.FirstRefusal)
	}
}

// TestAgentCountsTheBlocksItCantPayForApart checks 509.1d-f, 734.1: player 1, with no mana, is attacked by player 0's Archangel of Tithes, which asks {1}
// for each creature that blocks. The agent of player 1 then blocks with nothing, and that declaration is counted apart from the refused ones.
func TestAgentCountsTheBlocksItCantPayForApart(t *testing.T) {
	t.Parallel()

	g := agentGame(t, agentStart(model.StepDeclareAttackers, slices.Concat(owned(0, "Archangel of Tithes", "Grizzly Bears"), owned(1, times(2, "Grizzly Bears")...))...))

	seeds := agentSeeds()
	var total sim.Stats
	for seed := range uint64(seeds) {
		total.Add(playTurn(t, g.Clone(), seed))
	}
	if total.UnpaidBlocks == 0 || total.RefusedBlocks != 0 || total.FirstRefusal != nil {
		t.Errorf("over %d seeds: unpaid declarations = %d, refused = %d, first refusal = %v; want some unpaid and none refused",
			seeds, total.UnpaidBlocks, total.RefusedBlocks, total.FirstRefusal)
	}
}

// forgeOnly pays with Battlefield Forge alone, by the last of its mana abilities offered, which deals damage to its controller, and with nothing more once it is tapped.
type forgeOnly struct{ engine.DefaultChooser }

func (c forgeOnly) Choose(v engine.PlayerView, choice choices.Choice) ([]int, bool) {
	if choice.Purpose.Action != model.ActionActivateMana {
		return c.DefaultChooser.Choose(v, choice)
	}
	for i, option := range slices.Backward(choice.Options) {
		if p, ok := v.Object(option.Object); ok && p.Name == "Battlefield Forge" {
			return []int{i}, true
		}
	}
	return nil, true
}

// TestRule104_3b_TheGameGoesOnWhenAnActRefusedLosesItsPlayerTheGame checks 104.3b, 734.1, 800.4a: player 0, at 1 life, activates Mirage Mirror and pays with Battlefield Forge alone.
// The activation is reversed but not the mana ability that dealt them damage, so they lose and leave before the agent passes for them; the game goes on, or is over.
func TestRule104_3b_TheGameGoesOnWhenAnActRefusedLosesItsPlayerTheGame(t *testing.T) {
	t.Parallel()

	for _, players := range []int{2, 3} {
		t.Run(strconv.Itoa(players)+" players", func(t *testing.T) {
			t.Parallel()

			s := engine.Start{Turn: 5, Step: model.StepPrecombatMain, Players: make([]engine.PlayerStart, players), Battlefield: owned(0, "Battlefield Forge", "Forest", "Mirage Mirror")}
			for p := range s.Players {
				s.Players[p] = engine.PlayerStart{Life: 20, Library: engine.NewLibrary(times(5, "Island")...)}
			}
			s.Players[0].Life = 1
			start := agentGame(t, s)
			lost := 0
			for seed := range uint64(agentSeeds()) {
				g := start.Clone()
				g.SetChooser(forgeOnly{})
				playTurn(t, g, seed)
				if p, _ := g.Player(0); p.Lost {
					lost++
				}
			}
			if lost == 0 {
				t.Errorf("player 0 lost under no seed, want the agent to activate Mirage Mirror under one")
			}
		})
	}
}
