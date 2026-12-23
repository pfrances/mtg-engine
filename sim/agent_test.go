package sim_test

import (
	"slices"
	"testing"

	"mtg-engine/cards"
	"mtg-engine/engine"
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
	g.PassPriority()
	if p, ok := g.PriorityPlayer(); !ok || p != 1 {
		t.Fatalf("PriorityPlayer() = %d, %t, want player 1 with priority", p, ok)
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
	if total.OtherModes == 0 {
		t.Errorf("modes past the first over %d seeds = %d, want some", seeds, total.OtherModes)
	}
}

// TestAgentChoosesTargetsItCanPayFor checks that player 0, who casts Diplomatic Relations with three lands, listed payable at {2}{G}, targets another creature of player 1
// rather than Charix, the Raging Isle, at which it would cost {4}{G}, and gives the cast up, with no refusal of the game counted, when Charix is the only one (#222).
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
				ctx.Create(model.UntilEndOfTurn, model.Continuous{Objects: model.TheseObjects(targets), Mods: []model.Mod{model.ModifyPT{PT: model.PT{Power: -ctx.X(), Toughness: -ctx.X()}}}})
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
			between := 0 // the casts that divide between the two
			for seed := range uint64(seeds) {
				clone := g.Clone()
				total.Add(sim.CastOnce(clone, seed, cast))
				if stack := clone.Stack(); len(stack) == 1 && len(clone.Targets(stack[0])) == 2 {
					between++
				}
			}
			if total.Casts != seeds || total.RefusedCasts != 0 || (between > 0) != (len(theirs) > 1) {
				t.Errorf("over %d seeds: casts = %d, refused = %d, dividing between two = %d, refusing %v; want all cast, none refused, dividing between two if there are two",
					seeds, total.Casts, total.RefusedCasts, between, total.FirstRefusal)
			}
		})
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
		g.PassPriority()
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
		if p, ok := g.DeclaringPlayer(); ok {
			t.Fatalf("player %d declares before the goaded Druid's turn", p)
		}
		g.PassPriority()
	}

	var total sim.Stats
	for seed := range uint64(seeds) {
		total.Add(playTurn(t, g.Clone(), seed))
	}
	if total.RefusedAttacks != 0 || total.Attackers != seeds {
		t.Errorf("over %d seeds: declarations refused = %d, attackers = %d; want none refused and the Druid in every game, refusing %v", seeds, total.RefusedAttacks, total.Attackers, total.FirstRefusal)
	}
}
