package engine_test

// Reconstructed Thopter: "Flying / Unearth {2}", an artifact creature. Dissenter's Deliverance: "Destroy target artifact. / Cycling {G}".

import (
	"errors"
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/engine/choices"
	"mtg-engine/model"
)

const thopter = "Reconstructed Thopter"

// TestRule702_84a_UnearthReturnsTheCardWithHaste checks 702.84a: the card comes back from the graveyard, under its owner's control, and gains haste.
func TestRule702_84a_UnearthReturnsTheCardWithHaste(t *testing.T) {
	t.Parallel()

	g := mustStartAt(t, engine.Config{}, unearthStart())
	permanent := mustUnearth(t, g)

	if o, _ := g.Object(permanent); !o.Keywords.Has(model.KeywordHaste) || o.Controller != 0 {
		t.Errorf("the Thopter has keywords %v under player %d, want haste under player 0", o.Keywords, o.Controller)
	}
	if got := g.Graveyard(0); len(got) != 0 {
		t.Errorf("graveyard = %v, want empty", names(g, got))
	}
}

// TestRule702_84a_AnUnearthedPermanentIsExiledAtTheNextEndStep checks 702.84a, 603.7a-b: the delayed triggered ability exiles it at the beginning of the next end step.
func TestRule702_84a_AnUnearthedPermanentIsExiledAtTheNextEndStep(t *testing.T) {
	t.Parallel()

	g := mustStartAt(t, engine.Config{}, unearthStart())
	permanent := mustUnearth(t, g)

	mustPassUntil(t, g, 3, model.StepEnd)
	if !slices.Contains(g.Permanents(0), permanent) {
		t.Fatalf("Permanents(0) = %q as the end step begins, want the Thopter there until the ability resolves", names(g, g.Permanents(0)))
	}
	resolveStack(t, g)

	if got := names(g, g.Exile()); len(got) != 1 || got[0] != thopter {
		t.Errorf("exile = %v, want the Thopter", got)
	}
}

// TestRule702_84a_AnUnearthedPermanentThatWouldLeaveTheBattlefieldIsExiled checks 702.84a, 614.1a: destroyed, it goes to exile and not to the graveyard, and the delayed
// triggered ability then finds nothing (603.7c).
func TestRule702_84a_AnUnearthedPermanentThatWouldLeaveTheBattlefieldIsExiled(t *testing.T) {
	t.Parallel()

	g := mustStartAt(t, engine.Config{}, unearthStart(deliverance))
	permanent := mustUnearth(t, g)
	mustCastID(t, g, 0, inHand(t, g, 0, deliverance), engine.CastChoices{Targets: [][]model.Target{{model.TargetObject(permanent)}}}, model.ColorGreen)
	resolveStack(t, g)

	if got := names(g, g.Exile()); len(got) != 1 || got[0] != thopter {
		t.Errorf("exile = %v, want the Thopter", got)
	}
	if got := names(g, g.Graveyard(0)); len(got) != 1 || got[0] != deliverance {
		t.Errorf("graveyard = %v, want the Deliverance alone", got)
	}
	exiled := g.Exile()[0]
	mustPassUntil(t, g, 3, model.StepEnd)
	resolveStack(t, g)

	if got := g.Exile(); !slices.Equal(got, []model.ObjectID{exiled}) {
		t.Errorf("exile after the end step = %v, want the same object, %d", got, exiled)
	}
}

// TestRule702_84a_UnearthIsActivatedOnlyAsASorcery checks 702.84a, 602.5d: it is neither listed nor activated outside its owner's main phase.
func TestRule702_84a_UnearthIsActivatedOnlyAsASorcery(t *testing.T) {
	t.Parallel()

	s := unearthStart()
	s.Active = 1
	g := mustStartAt(t, engine.Config{}, s)
	mustPass(t, g, 1)
	card := g.Graveyard(0)[0]

	if got := offered(g, 0, card); len(got) != 0 {
		t.Errorf("Actions(0) offers %v in player 1's turn, want nothing", got)
	}
	if err := g.ActivateAbility(0, card, 0, engine.CastChoices{}); !errors.Is(err, engine.ErrCantActivateNow) {
		t.Errorf("ActivateAbility(unearth) error = %v, want %v", err, engine.ErrCantActivateNow)
	}
}

// TestRule113_6m_UnearthFunctionsInAGraveyardOnly checks 113.6m, 702.84a: it can't be activated, and isn't listed, from a hand or the battlefield.
func TestRule113_6m_UnearthFunctionsInAGraveyardOnly(t *testing.T) {
	t.Parallel()

	s := cyclingStart(thopter)
	s.Battlefield = append(s.Battlefield, engine.Permanent{Card: thopter})
	g := mustStartAt(t, engine.Config{}, s)

	permanents := g.Permanents(0)
	for _, card := range []model.ObjectID{inHand(t, g, 0, thopter), permanents[len(permanents)-1]} {
		if got := offered(g, 0, card); len(got) != 0 {
			t.Errorf("Actions(0) offers %v, want nothing", got)
		}
		if err := g.ActivateAbility(0, card, 0, engine.CastChoices{}); !errors.Is(err, engine.ErrNotFunctioning) {
			t.Errorf("ActivateAbility(unearth) error = %v, want %v", err, engine.ErrNotFunctioning)
		}
	}
}

// TestRule702_84a_ACardPutElsewhereThanTheBattlefieldIsLeftThere checks 702.84a, 614.1a, 603.7c: a card a replacement effect exiles instead of letting it enter is
// no permanent, which neither gains haste nor is exiled at the next end step.
func TestRule702_84a_ACardPutElsewhereThanTheBattlefieldIsLeftThere(t *testing.T) {
	t.Parallel()

	doorward := testEnchantment("Test Doorward", "If a card would be put onto the battlefield, exile it instead.",
		func(_ model.View, m model.ProposedZoneChange) bool { return m.To == model.ZoneBattlefield }, model.ZoneExile)
	s := unearthStart()
	s.Battlefield = append(s.Battlefield, engine.Permanent{Card: "Test Doorward"})
	g := mustStartAt(t, engine.Config{Catalog: mustCatalog(t, doorward)}, s)

	if err := g.ActivateAbility(0, g.Graveyard(0)[0], 0, engine.CastChoices{}); err != nil {
		t.Fatalf("ActivateAbility(unearth) returned unexpected error: %v", err)
	}
	resolveStack(t, g)
	if got := names(g, g.Exile()); len(got) != 1 || got[0] != thopter {
		t.Fatalf("exile = %v, want the Thopter", got)
	}
	exiled := g.Exile()[0]
	mustPassUntil(t, g, 3, model.StepEnd)

	if got := g.Stack(); len(got) != 0 {
		t.Errorf("stack at the end step = %v, want empty", names(g, got))
	}
	if got := g.Exile(); !slices.Equal(got, []model.ObjectID{exiled}) {
		t.Errorf("exile = %v, want the same object, %d", got, exiled)
	}
}

// TestRule702_84a_UnearthExilesACardThatAnotherEffectWouldTakeFromExile checks 702.84a, 614.5: unearth's replacement says nothing of an exile, and applies to the
// event once another effect has made it a return to the hand.
func TestRule702_84a_UnearthExilesACardThatAnotherEffectWouldTakeFromExile(t *testing.T) {
	t.Parallel()

	doorward := testEnchantment("Test Doorward", "If a card would be put into exile, return it to its owner's hand instead.",
		func(_ model.View, m model.ProposedZoneChange) bool { return m.To == model.ZoneExile }, model.ZoneHand)
	s := unearthStart()
	s.Battlefield = append(s.Battlefield, engine.Permanent{Card: "Test Doorward"})
	asked := 0
	g := mustStartAt(t, engine.Config{Catalog: mustCatalog(t, doorward), Chooser: picker{pick: func(_ engine.PlayerView, c choices.Choice) []int {
		if c.Purpose.Action == model.ActionApplyReplacement {
			asked++
		}
		return []int{0}
	}}}, s)
	mustUnearth(t, g)

	mustPassUntil(t, g, 3, model.StepEnd)
	resolveStack(t, g)

	if got := names(g, g.Exile()); !slices.Equal(got, []string{thopter}) {
		t.Errorf("exile = %v, want the Thopter", got)
	}
	if asked != 0 {
		t.Errorf("asked %d times which replacement applies, want never", asked)
	}
}

// TestRule702_84a_UnearthLastsBeyondItsCounteredTrigger checks 702.84a, 611.2a: with the delayed triggered ability countered, the permanent keeps haste and is still
// exiled when it would leave the battlefield in a later turn.
func TestRule702_84a_UnearthLastsBeyondItsCounteredTrigger(t *testing.T) {
	t.Parallel()

	stifle := instant("Test Stifle", model.On(model.TargetAbility(model.ObjectFilter{}), func(ctx model.Ctx, ids []model.ObjectID) { ctx.Counter(ids...) }))
	g := mustStartAt(t, engine.Config{Catalog: mustCatalog(t, stifle)}, unearthStart(deliverance, "Test Stifle"))
	permanent := mustUnearth(t, g)

	mustPassUntil(t, g, 3, model.StepEnd)
	mustCastID(t, g, 0, inHand(t, g, 0, "Test Stifle"), engine.CastChoices{Targets: [][]model.Target{{model.TargetObject(g.Stack()[0])}}})
	resolveStack(t, g)
	mustPassUntil(t, g, 4, model.StepUpkeep)

	if o, _ := g.Object(permanent); !o.Keywords.Has(model.KeywordHaste) {
		t.Errorf("the Thopter has keywords %v in the next turn, want haste", o.Keywords)
	}
	mustPass(t, g, 1)
	mustCastID(t, g, 0, inHand(t, g, 0, deliverance), engine.CastChoices{Targets: [][]model.Target{{model.TargetObject(permanent)}}}, model.ColorGreen)
	resolveStack(t, g)

	if got := names(g, g.Exile()); !slices.Equal(got, []string{thopter}) {
		t.Errorf("exile = %v, want the Thopter", got)
	}
}

// unearthStart is a game in player 0's main phase, where player 0 has the cards in hand, lands to pay with and a Thopter in their graveyard, and player 1 nothing.
func unearthStart(hand ...string) engine.Start {
	s := cyclingStart(hand...)
	s.Players[0].Graveyard = []string{thopter}
	return s
}

// mustUnearth has player 0 activate the unearth of the Thopter in their graveyard and resolve it, and returns the permanent it becomes.
func mustUnearth(t *testing.T, g *engine.Game) model.ObjectID {
	t.Helper()

	if err := g.ActivateAbility(0, g.Graveyard(0)[0], 0, engine.CastChoices{}); err != nil {
		t.Fatalf("ActivateAbility(unearth) returned unexpected error: %v", err)
	}
	resolveStack(t, g)
	permanents := g.Permanents(0)
	if got := g.Name(permanents[len(permanents)-1]); got != thopter {
		t.Fatalf("Permanents(0) = %q, want the Thopter last", names(g, permanents))
	}
	return permanents[len(permanents)-1]
}

// testEnchantment returns an enchantment that sends the objects whose zone change it applies to, as the text says, to the zone instead.
func testEnchantment(name, text string, applies func(model.View, model.ProposedZoneChange) bool, to model.Zone) *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name: name, Types: model.NewTypeSet(model.CardTypeEnchantment),
		Abilities: []model.Ability{model.Static{Effect: model.Continuous{Replacements: []model.ScopedReplacement{{Effect: model.Replacement[model.ProposedZoneChange]{
			Text:    text,
			Applies: applies,
			Modify: func(_ model.Replacing, m model.ProposedZoneChange) model.ProposedZoneChange {
				m.To = to
				return m
			},
		}}}}}},
	})
}
