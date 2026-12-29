package engine_test

import (
	"slices"
	"testing"

	"github.com/google/go-cmp/cmp"

	"mtg-engine/engine"
	"mtg-engine/model"
)

const lilianaTheLastHope = "Liliana, the Last Hope"

// lastHopeMinusSeven is the index of Liliana, the Last Hope's −7 among her abilities.
const lastHopeMinusSeven = 2

// TestRule114_2_AnEmblemIsOwnedAndControlledByThePlayerWhoGetsIt checks 114.2, 114.3 and 114.5: Liliana's −7 puts an emblem into the command zone, which player 0 owns and
// controls, and which has no characteristics but its ability, and is neither a card nor a permanent.
func TestRule114_2_AnEmblemIsOwnedAndControlledByThePlayerWhoGetsIt(t *testing.T) {
	t.Parallel()

	g := newThreePlayerGame(t, nil)
	emblem := mustGetLastHopeEmblem(t, g)

	o, ok := g.Object(emblem)
	want := engine.Object{ID: emblem, Kind: model.ObjectKindEmblem, Zone: model.ZoneCommand, Owner: 0, Controller: 0, Source: emblem}
	if diff := cmp.Diff(want, o, cmp.AllowUnexported(model.List[string]{}, model.Counters{})); !ok || diff != "" {
		t.Errorf("Object(emblem) mismatch (-want +got), want no characteristics:\n%s", diff)
	}
	if got := g.Permanents(0); len(got) != 0 {
		t.Errorf("Permanents(0) = %q, want none: the emblem is no permanent, and Liliana, left without loyalty, is gone", permanentNames(g, 0))
	}
}

// TestRule114_4_AnEmblemsTriggeredAbilityTriggersFromTheCommandZone checks 114.4 and 113.6p: the emblem's ability triggers at the beginning of its owner's end step.
func TestRule114_4_AnEmblemsTriggeredAbilityTriggersFromTheCommandZone(t *testing.T) {
	t.Parallel()

	g := newThreePlayerGame(t, nil)
	emblem := mustGetLastHopeEmblem(t, g)

	mustPassUntil(t, g, 1, model.StepEnd)

	stack := g.Stack()
	if len(stack) != 1 || g.Source(stack[0]) != emblem {
		t.Fatalf("Stack() = %v, want the triggered ability of the emblem %d", stack, emblem)
	}
}

// TestRule800_4a_AnEmblemLeavesTheGameWithItsOwner checks 800.4a: the emblem of a player who leaves the game leaves it with them, and triggers no more.
func TestRule800_4a_AnEmblemLeavesTheGameWithItsOwner(t *testing.T) {
	t.Parallel()

	g := newThreePlayerGame(t, nil)
	emblem := mustGetLastHopeEmblem(t, g)

	mustConcede(t, g, 0)

	if got := g.CommandZone(0); slices.Contains(got, emblem) {
		t.Errorf("CommandZone(0) = %v, want the emblem %d gone", got, emblem)
	}
	mustPassUntil(t, g, 2, model.StepEnd)
	if got := g.Stack(); len(got) != 0 {
		t.Errorf("Stack() = %v at player 1's end step, want nothing triggered", got)
	}
}

// TestRule800_4a_APlayerWhoHasLeftGetsNoEmblem checks 800.4a: an effect that would give a player who has left the game an emblem gives them none.
func TestRule800_4a_APlayerWhoHasLeftGetsNoEmblem(t *testing.T) {
	t.Parallel()

	emblem := model.NewEmblem("", model.Whenever(model.BeginningOf(model.You(), model.StepEnd), model.Do(func(model.Ctx) {})))
	g := mustEmblemGiverGame(t, func(ctx model.Ctx) {
		ctx.LoseGame(1)
		ctx.GetEmblem(1, emblem)
	})

	mustCastGiver(t, g)

	if got := g.CommandZone(1); len(got) != 0 {
		t.Errorf("CommandZone(1) = %v, want no emblem", got)
	}
}

// TestRefusedEmblemIsToldToTheCardsCheck checks #195: an emblem that [model.Emblem.Check] refuses isn't created, and a game that checks cards tells why.
func TestRefusedEmblemIsToldToTheCardsCheck(t *testing.T) {
	t.Parallel()

	for _, checked := range []bool{true, false} {
		var told []error
		cfg, decks := testConfig(t, emblemGiver(func(ctx model.Ctx) { ctx.GetEmblem(ctx.You(), model.NewEmblem("")) }))
		cfg.Checks = engine.Checks{Cards: checked, Report: func(err error) { told = append(told, err) }}
		g := mustNewGameFrom(t, cfg, decks)
		mustPassUntil(t, g, 1, model.StepPrecombatMain)

		mustCastGiver(t, g)

		if got := g.CommandZone(0); len(got) != 0 {
			t.Errorf("CommandZone(0) = %v, want no emblem", got)
		}
		if (len(told) > 0) != checked {
			t.Errorf("with Checks.Cards %t, told %v, want something told only if checked", checked, told)
		}
	}
}

// TestRule114_2_EachOpponentGetsAnEmblemOfTheirOwn checks 114.2 and 800.4a: Chandra, Awakened Inferno's "+2: Each opponent gets an emblem with "At the beginning of
// your upkeep, this emblem deals 1 damage to you."" gives each opponent one, which they own and control, and which stays as Chandra's controller leaves.
func TestRule114_2_EachOpponentGetsAnEmblemOfTheirOwn(t *testing.T) {
	t.Parallel()

	cfg, decks := testConfig(t, chandra())
	g := mustNewGameFrom(t, cfg, append(decks, decks[0]))
	mustPassUntil(t, g, 1, model.StepPrecombatMain)
	walker := putWalker(g, 0, "Chandra, Awakened Inferno", 6)

	if err := g.ActivateAbility(0, walker, 0, engine.CastChoices{}); err != nil {
		t.Fatalf("ActivateAbility(0, Chandra, +2) returned unexpected error: %v", err)
	}
	resolveStack(t, g)

	if got := g.CommandZone(0); len(got) != 0 {
		t.Errorf("CommandZone(0) = %v, want no emblem", got)
	}
	for _, p := range []model.PlayerID{1, 2} {
		emblems := g.CommandZone(p)
		if len(emblems) != 1 {
			t.Fatalf("CommandZone(%d) = %v, want their emblem", p, emblems)
		}
		if o, _ := g.Object(emblems[0]); o.Owner != p || o.Controller != p {
			t.Errorf("the emblem of player %d is owned by %d and controlled by %d", p, o.Owner, o.Controller)
		}
	}
	mustConcede(t, g, 0)
	life := g.Life(1)
	mustPassUntil(t, g, 2, model.StepDraw)
	if got := life - g.Life(1); got != 1 {
		t.Errorf("player 1 lost %d life at their upkeep, want 1", got)
	}
}

// TestRule114_5_AnEmblemMovesNowhere checks 114.5: an emblem is neither a card nor a permanent, so an instruction to move it does nothing.
func TestRule114_5_AnEmblemMovesNowhere(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name string
		move func(ctx model.Ctx)
	}{
		{name: "exiled", move: func(ctx model.Ctx) { ctx.Exile(ctx.Source()) }},
		{name: "returned to a hand", move: func(ctx model.Ctx) { ctx.ReturnToHand(ctx.Source()) }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			emblem := model.NewEmblem("", model.Whenever(model.BeginningOf(model.You(), model.StepEnd), model.Do(tc.move)))
			g := mustEmblemGiverGame(t, func(ctx model.Ctx) { ctx.GetEmblem(ctx.You(), emblem) })
			mustCastGiver(t, g)
			hand := len(g.Hand(0))

			mustPassUntil(t, g, 1, model.StepEnd)
			resolveStack(t, g)

			if got := g.CommandZone(0); len(got) != 1 {
				t.Errorf("CommandZone(0) = %v, want the emblem", got)
			}
			if len(g.Exile()) != 0 || len(g.Hand(0)) != hand {
				t.Errorf("Exile() = %v and Hand(0) = %v, want nothing moved", g.Exile(), g.Hand(0))
			}
		})
	}
}

// TestEmblemsOfTwoTextsAreTwoGames checks #195: an emblem is of no card of the catalog, so the fingerprint writes its face, which tells the games of two emblems apart.
func TestEmblemsOfTwoTextsAreTwoGames(t *testing.T) {
	t.Parallel()

	withEmblem := func(text string) engine.Fingerprint {
		emblem := model.NewEmblem(text, model.Whenever(model.BeginningOf(model.You(), model.StepEnd), model.Do(func(model.Ctx) {})).Paragraph(1))
		g := mustEmblemGiverGame(t, func(ctx model.Ctx) { ctx.GetEmblem(ctx.You(), emblem) })
		mustCastGiver(t, g)
		return g.Fingerprint()
	}

	if withEmblem("At the beginning of your end step, draw a card.") == withEmblem("At the beginning of your end step, you gain 1 life.") {
		t.Errorf("the fingerprints of the games with two emblems are the same")
	}
}

// chandra is Chandra, Awakened Inferno with her +2 alone.
func chandra() *model.OracleCard {
	const text = "At the beginning of your upkeep, this emblem deals 1 damage to you."
	emblem := model.NewEmblem(text, model.Whenever(model.BeginningOf(model.You(), model.StepUpkeep), model.Do(func(ctx model.Ctx) {
		ctx.Damage(ctx.Source(), 1, model.RecipientPlayer(ctx.You()))
	})).Paragraph(1))
	return model.Permanent(model.CopiableValues{
		Name: "Chandra, Awakened Inferno", Supertypes: model.NewSupertypeSet(model.SupertypeLegendary), Types: model.NewTypeSet(model.CardTypePlaneswalker), Loyalty: 6,
		Abilities: []model.Ability{model.LoyaltyAbility(2, model.Do(func(ctx model.Ctx) {
			for _, p := range ctx.Opponents() {
				ctx.GetEmblem(p, emblem)
			}
		}))},
	})
}

const testEmblemGiver = "Test Emblem Giver"

// emblemGiver is a test sorcery that does what is given, which gives emblems.
func emblemGiver(does func(ctx model.Ctx)) *model.OracleCard {
	return model.Sorcery(model.CopiableValues{Name: testEmblemGiver, Abilities: []model.Ability{model.SpellAbility{Effect: model.Do(does)}}})
}

// mustEmblemGiverGame starts a game of three players with the [emblemGiver], at player 0's precombat main phase.
func mustEmblemGiverGame(t *testing.T, does func(ctx model.Ctx)) *engine.Game {
	t.Helper()

	cfg, decks := testConfig(t, emblemGiver(does))
	g := mustNewGameFrom(t, cfg, append(decks, decks[0]))
	mustPassUntil(t, g, 1, model.StepPrecombatMain)
	return g
}

// mustCastGiver has player 0 cast the [emblemGiver] and lets it resolve.
func mustCastGiver(t *testing.T, g *engine.Game) {
	t.Helper()

	mustCastWith(t, g, 0, testEmblemGiver, engine.CastChoices{})
	resolveStack(t, g)
}

// mustGetLastHopeEmblem has player 0 activate the −7 of a Liliana, the Last Hope with 7 loyalty, lets it resolve, and returns the emblem it gives them.
func mustGetLastHopeEmblem(t *testing.T, g *engine.Game) model.ObjectID {
	t.Helper()

	walker := putWalker(g, 0, lilianaTheLastHope, 7)
	mustPassUntil(t, g, 1, model.StepPrecombatMain)
	if err := g.ActivateAbility(0, walker, lastHopeMinusSeven, engine.CastChoices{}); err != nil {
		t.Fatalf("ActivateAbility(0, Liliana, −7) returned unexpected error: %v", err)
	}
	resolveStack(t, g)
	emblems := g.CommandZone(0)
	if len(emblems) != 1 {
		t.Fatalf("CommandZone(0) = %v, want the emblem", emblems)
	}
	return emblems[0]
}
