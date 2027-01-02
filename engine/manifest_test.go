package engine_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// manifestSpell is an instant that has its controller manifest the top card of their library (701.40a).
func manifestSpell() *model.OracleCard {
	return instant("Test Manifest", model.Do(func(ctx model.Ctx) { ctx.Manifest(ctx.You()) }))
}

// manifest puts the card on top of player 0's library and has them manifest it, and returns the permanent.
func manifest(t *testing.T, g *engine.Game, card string) model.ObjectID {
	t.Helper()

	engine.PutOnTopOfLibrary(g, 0, card)
	before := g.Permanents(0)
	mustCastWith(t, g, 0, "Test Manifest", engine.CastChoices{})
	passAll(t, g)
	for _, id := range g.Permanents(0) {
		if !slices.Contains(before, id) {
			return id
		}
	}
	t.Fatalf("Permanents(0) = %v after manifesting %s, want one more", g.Permanents(0), card)
	return 0
}

// TestRule701_40a_AManifestedCardIsANamelessTwoTwoCreature checks that a manifested card is put onto the battlefield face down, a 2/2 creature
// with no text, name, subtypes, colors or mana cost (701.40a, 708.2a, 613.2b).
func TestRule701_40a_AManifestedCardIsANamelessTwoTwoCreature(t *testing.T) {
	t.Parallel()

	g := newPlayerGame(t, 0, nil, manifestSpell())

	id := manifest(t, g, "Hill Giant")

	got := mustObject(t, g, id)
	if !got.FaceDown || got.Name != "" || !got.Types.Has(model.CardTypeCreature) || got.Subtypes.Len() != 0 || got.Power != 2 || got.Toughness != 2 ||
		got.ManaValue != 0 || got.Colors != 0 {
		t.Errorf("Object(%d) = %+v, want a face-down, nameless, colorless 2/2 creature with mana value 0", id, got)
	}
}

// TestRule701_40a_ManifestingFromAnEmptyLibraryDoesNothing checks that a player with no card in their library manifests nothing (701.40a).
func TestRule701_40a_ManifestingFromAnEmptyLibraryDoesNothing(t *testing.T) {
	t.Parallel()

	g := newPlayerGame(t, 0, nil, manifestSpell())
	engine.EmptyLibrary(g, 0)

	mustCastWith(t, g, 0, "Test Manifest", engine.CastChoices{})
	passAll(t, g)

	if got := g.Permanents(0); len(got) != 0 {
		t.Errorf("Permanents(0) = %v, want none", got)
	}
}

// TestRule708_3_AManifestedCardsAbilitiesDontFunctionAsItEnters checks that a card is turned face down before it enters the battlefield: its "enters tapped" doesn't apply,
// its "when this enters" doesn't trigger, and it gets no loyalty or lore counters (708.3, 708.2).
func TestRule708_3_AManifestedCardsAbilitiesDontFunctionAsItEnters(t *testing.T) {
	t.Parallel()

	for _, card := range []string{"Door to Nothingness", "Wall of Omens", "Liliana, the Last Hope", "History of Benalia"} {
		t.Run(card, func(t *testing.T) {
			t.Parallel()

			g := newPlayerGame(t, 0, nil, manifestSpell())

			hand := len(g.Hand(0))

			id := manifest(t, g, card)

			got := mustObject(t, g, id)
			if got.Tapped || got.Name != "" || !got.Counters.IsZero() || len(g.Stack()) != 0 || len(g.Hand(0)) != hand {
				t.Errorf("Object(%d) = %+v, Stack() = %v, Hand(0) = %q, want an untapped face-down creature with no counters and nothing triggered", id, got, g.Stack(), names(g, g.Hand(0)))
			}
		})
	}
}

// TestRule707_2_ACopyOfAManifestedCardIsAFaceDownCreaturesValues checks that the copiable values of a face-down permanent are those its face-down status gives it (707.2, 708.2a):
// a permanent that becomes a copy of it is a nameless 2/2 creature.
func TestRule707_2_ACopyOfAManifestedCardIsAFaceDownCreaturesValues(t *testing.T) {
	t.Parallel()

	g := newPlayerGame(t, 0, nil, manifestSpell())
	manifested := manifest(t, g, "Liliana, the Last Hope")
	bears := engine.PutOntoBattlefield(g, 0, "Grizzly Bears")

	engine.BecomeCopy(g, model.UntilEndOfTurn, bears, manifested)

	if got := mustObject(t, g, bears); got.Name != "" || got.ManaValue != 0 || got.Power != 2 || got.Toughness != 2 || !got.Types.Has(model.CardTypeCreature) ||
		got.Types.Has(model.CardTypePlaneswalker) || got.Subtypes.Len() != 0 || got.FaceDown {
		t.Errorf("Object(%d) = %+v, want the face-up copy of a face-down creature", bears, got)
	}
}

// TestRule708_10_AManifestedCardThatBecomesACopyKeepsItsFaceDownValues checks that a face-down permanent that becomes a copy of another keeps the characteristics
// its face-down status gives it (708.10, 613.2b), whether or not a static ability applies in the layers.
func TestRule708_10_AManifestedCardThatBecomesACopyKeepsItsFaceDownValues(t *testing.T) {
	t.Parallel()

	for name, test := range map[string]struct {
		static string
		power  int
	}{
		"alone":                 {power: 2},
		"with_a_static_ability": {static: "Glorious Anthem", power: 3},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			g := newPlayerGame(t, 0, nil, manifestSpell())
			if test.static != "" {
				engine.PutOntoBattlefield(g, 0, test.static)
			}
			manifested := manifest(t, g, "Island")
			giant := engine.PutOntoBattlefield(g, 0, "Hill Giant")

			engine.BecomeCopy(g, model.UntilEndOfTurn, manifested, giant)

			if got := mustObject(t, g, manifested); got.Name != "" || got.Power != test.power || got.Subtypes.Len() != 0 || got.ManaValue != 0 {
				t.Errorf("Object(%d) = %+v, want a nameless creature with power %d", manifested, got, test.power)
			}
		})
	}
}
