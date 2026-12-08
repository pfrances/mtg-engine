package engine_test

import (
	"fmt"
	"hash/fnv"
	"math/rand/v2"
	"slices"
	"strconv"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// arbitrary makes every choice arbitrarily, always the same one for the same choice, or waits for it.
type arbitrary struct {
	waits   bool
	watches func(g *engine.Game) // is given the game as each choice is made
}

func (a *arbitrary) Choose(g *engine.Game, c engine.Choice) (chosen []int, now bool) {
	if a.waits {
		return nil, false
	}
	if a.watches != nil {
		a.watches(g)
	}
	return arbitraryAnswer(c), true
}

// arbitraryAnswer returns legal options of the choice, the same ones for the same choice.
func arbitraryAnswer(c engine.Choice) []int {
	h := fnv.New64a()
	fmt.Fprintf(h, "%+v", c)
	r := rand.New(rand.NewPCG(h.Sum64(), 1))
	n := c.Least + r.IntN(c.Most-c.Least+1)
	if !c.MoreThanOnce {
		return r.Perm(len(c.Options))[:n]
	}
	chosen := make([]int, n)
	for i := range chosen {
		chosen[i] = r.IntN(len(c.Options))
	}
	return chosen
}

// answered answers every choice the game waits for, in a clone each time or not, and returns the game it comes to.
func answered(t *testing.T, g *engine.Game, inClones bool) *engine.Game {
	t.Helper()

	for c, ok := g.Waiting(); ok; c, ok = g.Waiting() {
		if inClones {
			g = g.Clone()
		}
		mustAnswer(t, g, arbitraryAnswer(c)...)
	}
	return g
}

// choosyCards have their controllers choose a lot, and Lens has the layers read much of the game (613.1).
func choosyCards() []*model.OracleCard {
	return []*model.OracleCard{
		model.Permanent(model.CopiableValues{
			Name: "Lens", Types: model.NewTypeSet(model.CardTypeEnchantment),
			// "Tapped creatures, and creatures with counters on them, have flying."
			Statics: model.Statics{Layered: []model.LayeredEffect{{
				Objects: func(_ model.View, o model.Object) bool {
					return o.Zone == model.ZoneBattlefield && o.Types.Has(model.CardTypeCreature) && (o.Tapped || o.Counters != model.Counters{})
				},
				Mods: []model.Mod{model.AddKeywords{Keywords: model.NewKeywordSet(model.KeywordFlying)}},
			}}},
		}),
		gamble(),
		testCreature("Mourner", model.Whenever(model.Dies(model.A(model.ObjectFilter{})), model.On(model.TargetAPlayer(nil), func(ctx model.Ctx, ps []model.PlayerID) { ctx.LoseLife(7, ps...) }))),
		testCreature("Bell", model.Whenever(model.Cast(model.You(), model.A(model.ObjectFilter{})), model.ChooseUpToOne(
			model.NewMode("Return target permanent to its owner's hand.", model.On(anyPermanent(), func(ctx model.Ctx, ids []model.ObjectID) { ctx.ReturnToHand(ids...) })),
			model.NewMode("Destroy up to two target permanents.", model.Reflexive(func(whenYouDo func(model.Ctx)) model.Effect {
				return model.On(model.UpTo(2, anyPermanent()), func(ctx model.Ctx, ids []model.ObjectID) {
					if len(ctx.Destroy(ids...)) > 0 {
						whenYouDo(ctx)
					}
				})
			}, "when you do", model.On(anyPermanent(), func(ctx model.Ctx, ids []model.ObjectID) { ctx.Exile(ids...) }))),
			model.NewMode("Target player gets four poison counters. Proliferate.", model.On(model.TargetAPlayer(nil), func(ctx model.Ctx, ps []model.PlayerID) {
				ctx.GetCounters(model.CounterKindPoison, 4, ps...)
				ctx.Proliferate()
			})),
		))),
		instant("Edict", doAndWhenYouDo(func(ctx model.Ctx, whenYouDo func(model.Ctx)) {
			ctx.SacrificeChosen(1, model.ObjectFilter{}, append(ctx.Opponents(), ctx.You())...)
			ctx.Draw(2, ctx.You())
			if ids := ctx.Order(ctx.You(), model.Purpose{}, ctx.Hand(ctx.You(), model.ObjectFilter{})); len(ids) > 0 {
				ctx.Exile(ids[0])
			}
			if ctx.MayPayLife(ctx.You(), 5) {
				whenYouDo(ctx)
			}
		}, destroyOrGain())),
	}
}

// newChoosyGame starts a three-player game in which a lot triggers and is chosen, and permanents have static abilities that apply in layers,
// Lens and player 0's Teferi, Mage of Zhalfir, whose grant reads the cards off the battlefield.
func newChoosyGame(t *testing.T, catalog *engine.Catalog, seed uint64, every int, chooser engine.Chooser, unreplayable bool) *engine.Game {
	t.Helper()

	cfg := commanderConfig(atraxa, atraxa, atraxa)
	cfg.Catalog, cfg.Chooser, cfg.Unreplayable, cfg.Seed = catalog, chooser, unreplayable, seed
	for p := range cfg.Players {
		cfg.Players[p].Library = slices.Repeat([]string{"Island", "Forest", "Edict", "Gamble", "Nature's Lore"}, 8)
	}
	g, err := startGame(t, cfg, engine.NewGameWithoutOpeningHands) // which isn't verified, being compared to others
	if err != nil {
		t.Fatalf("NewGame() returned unexpected error: %v", err)
	}
	engine.KeepEvery(g, every)
	for p := range engine.PlayerID(3) {
		for _, name := range []string{"Mourner", "Bell", "Venerated Rotpriest", "Zulaport Cutthroat", "Contaminant Grafter", "Hullbreaker Horror", "Grenzo, Havoc Raiser", "Lens"} {
			engine.PutOntoBattlefield(g, p, name)
		}
		engine.PutCommanderOntoBattlefield(g, p, p)
	}
	engine.PutOntoBattlefield(g, 0, "Teferi, Mage of Zhalfir")
	return g
}

// actArbitrarily has the player the game waits for do something arbitrary, the same thing in the same game with the same randomness.
func actArbitrarily(g *engine.Game, r *rand.Rand) {
	if p, ok := g.DeclaringPlayer(); ok {
		var attacks []engine.Attack
		for _, id := range g.Permanents(p) {
			if d := engine.PlayerID(r.IntN(3)); r.IntN(2) == 0 && d != p && !g.HasLost(d) {
				attacks = append(attacks, engine.Attack{Attacker: id, Defender: d})
			}
		}
		if g.Step() != engine.StepDeclareAttackers {
			_ = g.DeclareBlockers(p, nil)
			return
		}
		for g.DeclareAttackers(p, attacks) != nil {
			attacks = attacks[1:]
		}
		return
	}
	p, ok := g.PriorityPlayer()
	if hand := g.Hand(p); ok && len(hand) > 0 && len(g.Stack()) < 4 && r.IntN(3) == 0 {
		id := hand[r.IntN(len(hand))]
		if slices.Contains([]string{"Edict", "Gamble", "Nature's Lore"}, g.Name(id)) && g.CastSpell(p, id, engine.CastChoices{}) == nil {
			return
		}
		if slices.Contains([]string{"Forest", "Island"}, g.Name(id)) {
			_, _ = g.PlayLand(p, id)
			return
		}
	}
	if permanents := g.Permanents(p); ok && r.IntN(6) == 0 && len(permanents) > 0 {
		_ = g.TapForMana(p, permanents[r.IntN(len(permanents))], engine.ManaChoice{})
		return
	}
	g.PassPriority()
}

// TestGamesComeToTheSameHoweverTheirChoicesAreMade checks that games in which players do the same come to the same, whole, whether choices are made at once, replayable or not, or waited for,
// in the game or in a clone each time, as do the clones made in choices, answered then or much later; however often a game is kept.
func TestGamesComeToTheSameHoweverTheirChoicesAreMade(t *testing.T) {
	t.Parallel()

	catalog := mustCatalog(t, choosyCards()...)
	for seed := range uint64(4) {
		t.Run(strconv.FormatUint(seed, 10), func(t *testing.T) {
			t.Parallel()

			var clones []*engine.Game
			watching := false
			every := 3*int(seed) + 1
			atOnce := newChoosyGame(t, catalog, seed, every, &arbitrary{watches: func(g *engine.Game) {
				if watching && len(clones) < 4 {
					clones = append(clones, g.Clone())
				}
			}}, false)
			others := map[string]*engine.Game{
				"unreplayable": newChoosyGame(t, catalog, seed, every, &arbitrary{}, true),
				"waiting":      newChoosyGame(t, catalog, seed, every, &arbitrary{waits: true}, false),
				"in clones":    newChoosyGame(t, catalog, seed, every, &arbitrary{waits: true}, false),
			}
			var late *engine.Game // a clone made in a choice, answered at the end
			var wantLate string
			for i := range uint64(60) {
				random := func() *rand.Rand { return rand.New(rand.NewPCG(seed, i)) }
				clones, watching = nil, true
				actArbitrarily(atOnce, random())
				watching = false
				want := engine.Fingerprint(atOnce)
				for name, g := range others {
					actArbitrarily(g, random())
					others[name] = answered(t, g, name == "in clones")
					if got := engine.Fingerprint(others[name]); got != want {
						t.Fatalf("act %d, %s: the game came to\n%s, want\n%s", i, name, got, want)
					}
				}
				for n, clone := range clones {
					if late == nil && i > 4 {
						late, wantLate = clone, want
						continue
					}
					if got := engine.Fingerprint(answered(t, clone, n%2 == 0)); got != want {
						t.Fatalf("act %d: clone %d came to\n%s, want\n%s", i, n, got, want)
					}
				}
			}
			if late == nil {
				t.Fatal("no clone was made in a choice, want one")
			}
			if got := engine.Fingerprint(answered(t, late, false)); got != wantLate {
				t.Errorf("clone answered at the end came to\n%s, want\n%s", got, wantLate)
			}
		})
	}
}
