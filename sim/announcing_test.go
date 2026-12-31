package sim_test

import (
	"errors"
	"slices"
	"testing"

	"mtg-engine/cards"
	"mtg-engine/engine"
	"mtg-engine/engine/choices"
	"mtg-engine/model"
	"mtg-engine/sim"
)

// recordingChooser makes choices as [engine.DefaultChooser] does, and keeps what each was for.
type recordingChooser struct{ asked []model.Action }

func (r *recordingChooser) Choose(v engine.PlayerView, c choices.Choice) (chosen []int, now bool) {
	r.asked = append(r.asked, c.Purpose.Action)
	return engine.DefaultChooser{}.Choose(v, c)
}

// TestAgentLeavesTheOtherChoicesToTheGamesChooser checks #112: the agent of player 0, casting Grizzly Bears with a Forest, a Mountain and an Island while they control
// Hullbreaker Horror, leaves to the game's chooser the mana abilities that pay for the spell (601.2g) and the mode of the Horror's ability,
// which triggers on the cast (603.3c), and that the game keeps that chooser.
func TestAgentLeavesTheOtherChoicesToTheGamesChooser(t *testing.T) {
	t.Parallel()

	s := agentStart(model.StepPrecombatMain, owned(0, "Hullbreaker Horror", "Forest", "Mountain", "Island")...)
	s.Players[0].Hand = []string{"Grizzly Bears"}
	g := agentGame(t, s)
	games := &recordingChooser{}
	g.SetChooser(games)

	if stats := sim.CastOnce(g, 0, castAction(t, g, "Grizzly Bears")); stats.Casts != 1 {
		t.Fatalf("casts = %d, want Grizzly Bears cast, refusing %v", stats.Casts, stats.FirstRefusal)
	}
	for _, want := range []model.Action{model.ActionActivateMana, model.ActionChooseMode} {
		if !slices.Contains(games.asked, want) {
			t.Errorf("the game's chooser was asked for %v, want a choice to %v among them", games.asked, want)
		}
	}
	if was := g.SetChooser(nil); was != engine.Chooser(games) {
		t.Errorf("the chooser of the game after the cast = %T, want the one it had before", was)
	}
}

// noMana makes choices as [engine.DefaultChooser] does, but activates no mana ability.
type noMana struct{}

func (noMana) Choose(v engine.PlayerView, c choices.Choice) (chosen []int, now bool) {
	if c.Purpose.Action == model.ActionActivateMana {
		return nil, true
	}
	return engine.DefaultChooser{}.Choose(v, c)
}

// TestAgentCountsAsRefusedACastTheGameSaysItCanPay checks that a cast refused for its mana, though [engine.PlayerView.CastCost] says the choices the agent announced can be paid for,
// is counted as refused and not made again (#134): the game's chooser activates no mana for Diplomatic Relations, whose first target the agent isn't asked for, there being one.
// Where player 1 has Charix, the Raging Isle, too, the agent's choices at it can't be paid for, and it is those of the next try that are refused.
func TestAgentCountsAsRefusedACastTheGameSaysItCanPay(t *testing.T) {
	t.Parallel()

	for name, theirs := range map[string][]string{"elves": {"Llanowar Elves"}, "elves_and_Charix": {"Llanowar Elves", "Charix, the Raging Isle"}} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			s := agentStart(model.StepPrecombatMain, slices.Concat(owned(0, "Grizzly Bears", "Forest", "Mountain", "Mountain"), owned(1, theirs...))...)
			s.Players[0].Hand = []string{"Diplomatic Relations"}
			g := agentGame(t, s)
			g.SetChooser(noMana{})
			cast := castAction(t, g, "Diplomatic Relations")

			seeds, unpayable := agentSeeds(), 0
			for seed := range uint64(seeds) {
				stats := sim.CastOnce(g.Clone(), seed, cast)
				unpayable += stats.UnpayableChoices
				if stats.RefusedCasts != 1 || !errors.Is(stats.FirstRefusal, engine.ErrNotEnoughMana) {
					t.Fatalf("seed %d: refused = %d, unpayable choices = %d, first refusal %v; want one refused for its mana",
						seed, stats.RefusedCasts, stats.UnpayableChoices, stats.FirstRefusal)
				}
			}
			if (unpayable > 0) != (len(theirs) > 1) {
				t.Errorf("choices dropped as unpayable over %d seeds = %d, want some where Charix is there and none otherwise", seeds, unpayable)
			}
		})
	}
}

// TestAgentCountsAsUnpayableWhatCastCostCantPayEither checks that casts refused for their mana are counted as unpayable, not as refused, where [engine.PlayerView.CastCost], asked with what
// the agent announced, can't pay for them either (#112): two modes chosen in either order, and damage divided with one target or two, at Charix, the Raging Isle, which costs {2} more.
func TestAgentCountsAsUnpayableWhatCastCostCantPayEither(t *testing.T) {
	t.Parallel()

	catalog, err := engine.NewCatalog(append(cards.All(), lifeAndDeathCommand())...)
	if err != nil {
		t.Fatalf("NewCatalog() returned unexpected error: %v", err)
	}
	for _, tc := range []struct {
		name, spell string
		mine        []string
		theirs      []string
	}{
		{name: "two_modes", spell: "Life and Death Command", mine: []string{"Swamp"}, theirs: []string{"Charix, the Raging Isle"}},
		{name: "one_target", spell: "Shatterskull Smashing", mine: times(5, "Mountain"), theirs: []string{"Charix, the Raging Isle"}},
		// The agent draws X up to half the permanents it controls: the Bears let it draw 3, more than the two targets get 1 each of.
		{name: "two_targets", spell: "Shatterskull Smashing", mine: append(times(5, "Mountain"), "Grizzly Bears"), theirs: []string{"Charix, the Raging Isle", "Grizzly Bears"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			s := agentStart(model.StepPrecombatMain, slices.Concat(owned(0, tc.mine...), owned(1, tc.theirs...))...)
			s.Players[0].Hand = []string{tc.spell}
			g := agentGameOf(t, catalog, s)
			cast := castAction(t, g, tc.spell)

			seeds := agentSeeds()
			var total sim.Stats
			for seed := range uint64(seeds) {
				total.Add(sim.CastOnce(g.Clone(), seed, cast))
			}
			if total.RefusedCasts != 0 || total.UnpayableChoices == 0 {
				t.Errorf("over %d seeds: refused = %d, choices dropped as unpayable = %d, refusing %v; want some dropped and none refused",
					seeds, total.RefusedCasts, total.UnpayableChoices, total.FirstRefusal)
			}
		})
	}
}

// TestAgentAsksCastCostAboutTheGiftItPromised checks that a gift cast whose targets can't be paid for is counted as unpayable: [engine.PlayerView.CastCost] is asked with
// the opponent the agent promised the gift to. The one creature the gift lets it target is Charix, the Raging Isle, which costs {2} more.
func TestAgentAsksCastCostAboutTheGiftItPromised(t *testing.T) {
	t.Parallel()

	catalog, err := engine.NewCatalog(append(cards.All(), giftedDoom())...)
	if err != nil {
		t.Fatalf("NewCatalog() returned unexpected error: %v", err)
	}
	s := agentStart(model.StepPrecombatMain, slices.Concat(owned(0, "Swamp"), owned(1, "Charix, the Raging Isle"))...)
	s.Players[0].Hand = []string{"Gifted Doom"}
	g := agentGameOf(t, catalog, s)
	actions := g.Actions(0)
	i := slices.IndexFunc(actions, func(a engine.Action) bool { return a.Kind == engine.ActionKindCast && len(a.Optional) > 0 })
	if i < 0 {
		t.Fatalf("Actions(0) = %+v, want casting Gifted Doom with its gift listed", actions)
	}

	stats := sim.CastOnce(g, 0, actions[i])

	if stats.RefusedCasts != 0 || stats.UnpayableChoices == 0 {
		t.Errorf("refused = %d, choices dropped as unpayable = %d, refusing %v; want some dropped and none refused",
			stats.RefusedCasts, stats.UnpayableChoices, stats.FirstRefusal)
	}
}

// giftedDoom returns an instant with gift which destroys a creature if the gift was promised.
func giftedDoom() *model.OracleCard {
	return model.Instant(model.CopiableValues{
		Name: "Gifted Doom", ManaCost: model.ManaCost{Symbols: model.Mana{model.ColorBlack: 1}}, Types: model.NewTypeSet(model.CardTypeInstant),
		Oracle:        "Gift a card\nIf the gift was promised, destroy target creature.",
		OptionalCosts: []model.OptionalCost{model.GiftACard.Cost()},
		Abilities: []model.Ability{model.SpellAbility{Effect: model.On(model.IfGiftPromised(model.TargetPermanent(model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeCreature)})),
			func(ctx model.Ctx, targets []model.ObjectID) { ctx.Destroy(targets...) })}},
	})
}

// lifeAndDeathCommand returns an instant that chooses two of three modes, the last of which targets a creature.
func lifeAndDeathCommand() *model.OracleCard {
	return model.Instant(model.CopiableValues{
		Name: "Life and Death Command", ManaCost: model.ManaCost{Symbols: model.Mana{model.ColorBlack: 1}}, Types: model.NewTypeSet(model.CardTypeInstant),
		Oracle: "Choose two —\n• Target player gains 2 life.\n• Target player gains 4 life.\n• Destroy target creature.",
		Abilities: []model.Ability{model.SpellAbility{Effect: model.Choose(2, 2,
			model.NewMode("Target player gains 2 life.",
				model.On(model.TargetAPlayer(), func(ctx model.Ctx, players []model.PlayerID) { ctx.GainLife(2, players...) })),
			model.NewMode("Target player gains 4 life.",
				model.On(model.TargetAPlayer(), func(ctx model.Ctx, players []model.PlayerID) { ctx.GainLife(4, players...) })),
			model.NewMode("Destroy target creature.",
				model.On(model.TargetPermanent(model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeCreature)}),
					func(ctx model.Ctx, targets []model.ObjectID) { ctx.Destroy(targets...) })),
		)}},
	})
}

// TestAgentTargetsOneCardOfEachOpponentAtMost checks that the agent, casting Assimilate the Wounded while three cards of one opponent and one of another may be targeted,
// chooses targets the game takes: one of each at most (601.2c), and at times one of both.
func TestAgentTargetsOneCardOfEachOpponentAtMost(t *testing.T) {
	t.Parallel()

	dying := slices.Concat(owned(1, "Hill Giant", "Giant Spider", "Craw Giant"), owned(2, "Grizzly Bears"))
	for i := range dying {
		dying[i].Damage = 20 // it dies as the game begins, so was put into a graveyard from the battlefield this turn
	}
	s := agentStart(model.StepPrecombatMain, slices.Concat(owned(0, "Swamp", "Swamp", "Swamp"), dying)...)
	s.Players[0].Hand = []string{"Assimilate the Wounded"}
	g := agentGame(t, s)
	cast := castAction(t, g, "Assimilate the Wounded")

	both := 0
	for seed := range uint64(agentSeeds()) {
		c := g.Clone()
		if stats := sim.CastOnce(c, seed, cast); stats.Casts != 1 {
			t.Fatalf("seed %d: casts = %d, want Assimilate the Wounded cast, refusing %v", seed, stats.Casts, stats.FirstRefusal)
		}
		stack := c.Stack()
		if len(mustObject(t, c, stack[len(stack)-1]).Targets) == 2 {
			both++
		}
	}
	if both == 0 {
		t.Errorf("the agent never targeted a card of each opponent")
	}
}
