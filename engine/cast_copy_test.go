package engine_test

// Casting a copy of a card (707.12): Shiko, Paragon of the Way exiles a card from its controller's graveyard, copies it and may cast the copy without paying its mana cost.

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

const (
	shiko        = "Shiko, Paragon of the Way"
	heartlessAct = "Heartless Act"
)

// shikoEnters has player 0 cast Shiko with the cards in their graveyard, and everyone pass until its enters trigger resolved. The players choose as the chooser does, nil being DefaultChooser.
func shikoEnters(t *testing.T, chooser engine.Chooser, graveyard ...string) *engine.Game {
	t.Helper()

	g := mustNewGameInMainPhaseWith(t, chooser)
	engine.PutOntoBattlefield(g, 1, bears) // a creature for Heartless Act to target
	for _, name := range graveyard {
		engine.PutInGraveyard(g, 0, name)
	}
	mustCastWith(t, g, 0, shiko, engine.CastChoices{}, model.ColorBlue, model.ColorRed, model.ColorWhite, model.ColorColorless, model.ColorColorless)
	passAll(t, g) // Shiko resolves, and its trigger is put on the stack
	passAll(t, g) // the trigger resolves
	return g
}

// TestRule707_12_ACopyOfACardIsCastWhileTheCardStaysWhereItIs checks 707.12, 608.2g, 118.9: Shiko exiles Heartless Act from the graveyard and has player 0 cast a copy of it
// without paying its mana cost (Shiko used all the mana the player had): the copy is a spell on the stack, and the card, which isn't the copy, stays in exile.
func TestRule707_12_ACopyOfACardIsCastWhileTheCardStaysWhereItIs(t *testing.T) {
	t.Parallel()

	g := shikoEnters(t, nil, heartlessAct)

	if got := names(g, g.Stack()); !slices.Equal(got, []string{heartlessAct}) {
		t.Fatalf("Stack() = %q, want a copy of Heartless Act", got)
	}
	if got := names(g, g.Exile()); !slices.Equal(got, []string{heartlessAct}) {
		t.Errorf("Exile() = %q, want the card, which the copy hasn't moved", got)
	}
	if got := names(g, g.Graveyard(0)); len(got) != 0 {
		t.Errorf("Graveyard(0) = %q, want it empty: the card was exiled", got)
	}
}

// TestRule608_3f_ACopyOfAPermanentSpellBecomesATokenAsItResolves checks 608.3f, 707.10f, 707.12: the copy of Grizzly Bears that Shiko has player 0 cast enters the battlefield
// as a token, under player 0's control, while the card stays in exile.
func TestRule608_3f_ACopyOfAPermanentSpellBecomesATokenAsItResolves(t *testing.T) {
	t.Parallel()

	g := shikoEnters(t, nil, bears)
	passAll(t, g) // the copy of Grizzly Bears resolves

	var tokens []model.ObjectID
	for _, id := range g.Permanents(0) {
		if g.Name(id) == bears {
			tokens = append(tokens, id)
		}
	}
	if len(tokens) != 1 || !engine.ObjectAsSeen(g, tokens[0]).Token {
		t.Fatalf("Permanents(0) = %q, want one Grizzly Bears that is a token", names(g, g.Permanents(0)))
	}
	if got := names(g, g.Exile()); !slices.Equal(got, []string{bears}) {
		t.Errorf("Exile() = %q, want the card", got)
	}
}

// TestRule704_5e_ACopyOfAnInstantSpellCeasesToExistOnceItHasResolved checks 704.5e, 707.10a: the copy of Heartless Act is put into its owner's graveyard as it resolves,
// and ceases to exist as state-based actions are checked: only the card is anywhere else.
func TestRule704_5e_ACopyOfAnInstantSpellCeasesToExistOnceItHasResolved(t *testing.T) {
	t.Parallel()

	g := shikoEnters(t, nil, heartlessAct)
	passAll(t, g) // the copy of Heartless Act resolves

	if got := names(g, g.Graveyard(0)); len(got) != 0 {
		t.Errorf("Graveyard(0) = %q, want it empty: the copy has ceased to exist", got)
	}
	if got := names(g, g.Exile()); !slices.Equal(got, []string{heartlessAct}) {
		t.Errorf("Exile() = %q, want only the card", got)
	}
}

// TestRule704_5e_ACopyThatIsNotCastCeasesToExist checks 704.5e, 707.10a, 707.12: the player who declines to cast the copy of Heartless Act doesn't keep it: it is in exile
// until state-based actions are checked, and the card stays.
func TestRule704_5e_ACopyThatIsNotCastCeasesToExist(t *testing.T) {
	t.Parallel()

	g := shikoEnters(t, declines(), heartlessAct)

	if got := len(g.Stack()); got != 0 {
		t.Fatalf("Stack() = %q, want it empty: the copy wasn't cast", names(g, g.Stack()))
	}
	if got := names(g, g.Exile()); !slices.Equal(got, []string{heartlessAct}) {
		t.Errorf("Exile() = %q, want only the card: the copy has ceased to exist", got)
	}
}

// TestRule707_12_ACopyOfACardIsInItsZoneAndItsOwners checks 707.12, 108.3, 903.3: the copy an effect of player 0 makes of a card of player 1 in exile is in exile,
// and player 1's, and is no commander, which only a card is.
func TestRule707_12_ACopyOfACardIsInItsZoneAndItsOwners(t *testing.T) {
	t.Parallel()

	var card model.ObjectID
	var copied model.Object
	copier := instant("Copy It", model.Do(func(ctx model.Ctx) {
		exiled := ctx.Exile(card)
		copied = ctx.Object(ctx.CopyCard(exiled[0].Became))
	}))
	cfg, decks := testConfig(t, copier)
	g := mustNewGameFrom(t, cfg, decks)
	mustPassUntil(t, g, 1, model.StepPrecombatMain)
	engine.PutInGraveyard(g, 1, bears)
	card = lastIn(g.Graveyard(1))

	mustCastWith(t, g, 0, "Copy It", engine.CastChoices{})
	mustResolveStack(t, g)

	if copied.Zone != model.ZoneExile || copied.Owner != 1 || copied.Commander {
		t.Errorf("the copy = %+v, want one in exile that player 1 owns, and no commander", copied)
	}
}

// TestRule707_12_APermanentIsNotCopiedAsACardIs checks 707.12, 702.26d: asked to copy a permanent as it would a card in another zone, one on the battlefield or phased out,
// an effect makes no copy.
func TestRule707_12_APermanentIsNotCopiedAsACardIs(t *testing.T) {
	t.Parallel()

	var copies []model.ObjectID
	copier := instant("Copy Them", model.Do(func(ctx model.Ctx) {
		creatures := ctx.Permanents(model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeCreature)})
		ctx.PhaseOut(creatures[0])
		copies = []model.ObjectID{ctx.CopyCard(creatures[0]), ctx.CopyCard(creatures[1])}
	}))
	cfg, decks := testConfig(t, copier)
	g := mustNewGameFrom(t, cfg, decks)
	mustPassUntil(t, g, 1, model.StepPrecombatMain)
	engine.PutOntoBattlefield(g, 0, bears)
	engine.PutOntoBattlefield(g, 0, bears)

	mustCastWith(t, g, 0, "Copy Them", engine.CastChoices{})
	mustResolveStack(t, g)

	if want := []model.ObjectID{0, 0}; !slices.Equal(copies, want) {
		t.Errorf("CopyCard of a phased-out permanent and of one on the battlefield = %v, want %v", copies, want)
	}
	if got := g.Permanents(0); len(got) != 1 {
		t.Errorf("Permanents(0) = %q, want the other Bears alone", names(g, got))
	}
}

// TestRule707_12_ASpellIsNotCopiedAsACardIs checks 707.12, 707.10: asked to copy a card that is a spell on the stack, as it would a card in another zone, an effect makes no copy.
func TestRule707_12_ASpellIsNotCopiedAsACardIs(t *testing.T) {
	t.Parallel()

	var copied model.ObjectID
	copier := instant("Copy Me", model.Do(func(ctx model.Ctx) {
		copied = ctx.CopyCard(ctx.Source())
	}))
	cfg, decks := testConfig(t, copier)
	g := mustNewGameFrom(t, cfg, decks)
	mustPassUntil(t, g, 1, model.StepPrecombatMain)

	mustCastWith(t, g, 0, "Copy Me", engine.CastChoices{})
	mustResolveStack(t, g)

	if copied != 0 {
		t.Errorf("CopyCard of the resolving spell = %d, want 0", copied)
	}
}

// TestShikoTargetsOnlyANonlandCardWithManaValueThreeOrLess checks Shiko's text: Rout, whose mana value is 5, and an Island are no targets, so nothing is exiled or copied.
func TestShikoTargetsOnlyANonlandCardWithManaValueThreeOrLess(t *testing.T) {
	t.Parallel()

	g := shikoEnters(t, nil, "Rout", "Island")

	if got := len(g.Stack()) + len(g.Exile()); got != 0 {
		t.Errorf("Stack() = %q and Exile() = %q, want both empty", names(g, g.Stack()), names(g, g.Exile()))
	}
	if got := names(g, g.Graveyard(0)); len(got) != 2 {
		t.Errorf("Graveyard(0) = %q, want both cards left", got)
	}
}
