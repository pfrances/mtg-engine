package engine_test

import (
	"errors"
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/engine/choices"
	"mtg-engine/model"
)

// faultingPlayers chooses illegally for player 0, and leaves player 1's choices for later.
type faultingPlayers struct{}

func (faultingPlayers) Choose(_ engine.PlayerView, c choices.Choice) (chosen []int, ok bool) {
	return []int{-1}, c.Player == 0
}

// TestFaultOutlivesAChoiceAndAClone checks that a game keeps its first fault ([engine.Game.Fault], #607) as it does its acts again for a choice, though the illegal one isn't asked for again,
// and that a clone has it: each player, with nine Forests, is asked at cleanup to discard down to seven (514.1), player 0 choosing illegally and player 1 later.
func TestFaultOutlivesAChoiceAndAClone(t *testing.T) {
	t.Parallel()

	forests := []string{"Forest", "Forest", "Forest", "Forest", "Forest", "Forest", "Forest", "Forest", "Forest"}
	cfg := engine.Config{Format: model.FormatNoCommander, Catalog: mustCatalog(t), Chooser: faultingPlayers{}}
	cfg.Checks = testChecks(t, cfg)
	g, err := engine.NewGameAt(cfg, engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players: []engine.PlayerStart{{Life: 20, Hand: forests, Library: engine.NewLibrary(forests...)}, {Life: 20, Hand: forests, Library: engine.NewLibrary(forests...)}},
	})
	if err != nil {
		t.Fatalf("NewGameAt() returned unexpected error: %v", err)
	}
	passUntilAChoice := func() {
		for q, ok := g.Question(); ok && q.Kind == engine.QuestionKindPriority && g.Turn() < 6; q, ok = g.Question() {
			mustPass(t, g, waitedOn(g))
		}
	}
	passUntilAChoice() // player 1's, on turn 4
	fault := g.Fault()
	if !errors.Is(fault, engine.ErrIllegalChoice) {
		t.Fatalf("Fault() = %v, want %v", fault, engine.ErrIllegalChoice)
	}
	if got := g.Clone().Fault(); !errors.Is(got, fault) {
		t.Errorf("Fault() of a clone = %v, want %v", got, fault)
	}

	if err := g.Choose(waitedOn(g), []int{0, 1, 2}); err != nil {
		t.Fatalf("Choose(three Forests) returned unexpected error: %v", err)
	}
	if got := g.Fault(); !errors.Is(got, fault) {
		t.Errorf("Fault() once the choice is made = %v, want %v", got, fault)
	}
	passUntilAChoice() // player 0 chooses illegally again on turn 5
	if got := g.Fault(); !errors.Is(got, fault) || g.Turn() != 6 {
		t.Errorf("Fault() on turn %d, after a second illegal choice, = %v, want the first, %v, on turn 6", g.Turn(), got, fault)
	}
}

// TestFaultOfWhatCantBeCreated checks that a game in which an effect creates a token the engine can't play ([model.Token.Check], by name [model.OracleCard.Check]), here an instant (110.4),
// or an emblem it can't, here one without an ability (114.1), creates none and keeps it as its fault ([engine.Game.Fault], #607), whether it checks the cards' data ([engine.Checks.Cards]) or not.
func TestFaultOfWhatCantBeCreated(t *testing.T) {
	t.Parallel()

	token := model.NewToken(model.NewTypeSet(model.CardTypeInstant), 0).Named("Test Instant Token")
	card := model.Permanent(model.CopiableValues{Name: "Test Instant Token", Types: model.NewTypeSet(model.CardTypeInstant)})
	for name, create := range map[string]func(model.Ctx) []model.ObjectID{
		"tokens":          func(ctx model.Ctx) []model.ObjectID { return ctx.CreateTokens(token, 1) },
		"tokens for each": func(ctx model.Ctx) []model.ObjectID { return ctx.CreateTokensForEach(token, 1, ctx.You()) },
		"tokens by name":  func(ctx model.Ctx) []model.ObjectID { return ctx.CreateTokensByName(card, 1) },
		"a replacement's token": func(ctx model.Ctx) []model.ObjectID { // as the spell is put into the graveyard
			ctx.Create(model.UntilEndOfTurn, model.Continuous{Replacements: []model.ScopedReplacement{{Effect: model.Replacement[model.ProposedZoneChange]{
				Applies: func(_ model.View, m model.ProposedZoneChange) bool { return m.To == model.ZoneGraveyard },
				Modify: func(r model.Replacing, m model.ProposedZoneChange) model.ProposedZoneChange {
					m.Creates = append(m.Creates, model.TokenCreation{Player: r.You(), Token: token, Count: 1})
					return m
				},
			}}}})
			return nil
		},
		"an emblem": func(ctx model.Ctx) []model.ObjectID {
			ctx.GetEmblem(ctx.You(), model.Emblem{})
			return nil
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			var created []model.ObjectID
			maker := model.Sorcery(model.CopiableValues{Name: testTokenMaker, Abilities: []model.Ability{
				model.SpellAbility{Effect: model.Do(func(ctx model.Ctx) { created = create(ctx) })},
			}})
			cfg, decks := testConfig(t, maker)
			cfg.Checks = engine.Checks{RecomputeEvery: 1, Report: testReport(t)}
			g := mustNewGameFrom(t, cfg, decks)
			mustPassUntil(t, g, 1, model.StepPrecombatMain)

			mustCastWith(t, g, 0, testTokenMaker, engine.CastChoices{})
			mustResolveStack(t, g)

			if len(created) != 0 || g.Fault() == nil {
				t.Errorf("created %v with Fault() = %v, want nothing and a fault", created, g.Fault())
			}
			if slices.ContainsFunc(g.Permanents(0), func(id model.ObjectID) bool { o, _ := g.Object(id); return o.Name == "Test Instant Token" }) {
				t.Errorf("a Test Instant Token is on the battlefield, want none created")
			}
		})
	}
}
