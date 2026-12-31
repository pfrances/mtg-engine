package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestTheUrSphinxMakesOtherSphinxSpellsCheaperFromTheCommandZone checks its eminence with Taurean Mauler, whose changeling makes it a Sphinx (702.73a):
// "other Sphinx spells you cast cost {1} less to cast", not The Ur-Sphinx's own nor a Grizzly Bears.
func TestTheUrSphinxMakesOtherSphinxSpellsCheaperFromTheCommandZone(t *testing.T) {
	t.Parallel()

	g := mustGameOfFormatAt(t, model.FormatCommander, nil, engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players: []engine.PlayerStart{
			{Life: 40, Hand: []string{"Taurean Mauler", "Grizzly Bears"}, Commanders: []engine.Commander{{Card: "The Ur-Sphinx"}}},
			{Life: 40, Commanders: []engine.Commander{{Card: "Tobias Andrion"}}},
		},
	})

	for _, tc := range []struct {
		card string
		id   model.ObjectID
		want int
	}{
		{card: "Taurean Mauler", id: mustInHand(t, g, "Taurean Mauler"), want: 1},
		{card: "Grizzly Bears", id: mustInHand(t, g, "Grizzly Bears"), want: 1},
		{card: "The Ur-Sphinx", id: g.CommandZone(0)[0], want: 6},
	} {
		cost, err := g.CastCost(0, tc.id, engine.CastChoices{})
		if err != nil {
			t.Fatalf("CastCost(%s) returned unexpected error: %v", tc.card, err)
		}
		if got := cost.Cost.Mana.Generic; got != tc.want {
			t.Errorf("CastCost(%s) generic = %d, want %d", tc.card, got, tc.want)
		}
	}
}

// TestTheUrSphinxMillsAsManyCardsAsSphinxesAttackAndCastsOneOfEachPlayers checks "Whenever one or more Sphinxes you control attack, each player mills that
// many cards. For each player, you may cast a card that player milled this way without paying its mana cost": a Grizzly Bears that attacks too isn't counted,
// and a card already in a graveyard wasn't milled.
func TestTheUrSphinxMillsAsManyCardsAsSphinxesAttackAndCastsOneOfEachPlayers(t *testing.T) {
	t.Parallel()

	g := mustSphinxesAttack(t, nil, []string{"The Ur-Sphinx", "Taurean Mauler", "Grizzly Bears"}, "Nightmare")

	mine, theirs := []string{"Colossal Dreadmaw", "Serra Angel"}, []string{"Llanowar Elves", "Hill Giant"}
	got := names(g, g.Permanents(0))
	for owner, milled := range [][]string{mine, theirs} {
		cast := slices.DeleteFunc(slices.Clone(milled), func(name string) bool { return !slices.Contains(got, name) })
		if len(cast) != 1 {
			t.Errorf("Permanents(0) = %q, want one of %q, milled by player %d", got, milled, owner)
		}
	}
	if slices.Contains(got, "Nightmare") {
		t.Errorf("Permanents(0) = %q, want no Nightmare, which wasn't milled this way", got)
	}
	if n := len(g.Library(0)) + len(g.Library(1)); n != 2 {
		t.Errorf("the libraries hold %d cards, want 2: each player mills 2", n)
	}
}

// TestTheUrSphinxLetsYouCastNoneOfTheMilledCards checks "you may cast": the cards milled stay in their graveyards.
func TestTheUrSphinxLetsYouCastNoneOfTheMilledCards(t *testing.T) {
	t.Parallel()

	g := mustSphinxesAttack(t, decliner{declined: []model.Action{model.ActionCast}}, []string{"The Ur-Sphinx"})

	if got := len(g.Permanents(0)); got != 1 {
		t.Errorf("Permanents(0) = %q, want The Ur-Sphinx alone", names(g, g.Permanents(0)))
	}
	if len(g.Graveyard(0)) != 1 || len(g.Graveyard(1)) != 1 {
		t.Errorf("Graveyard(0) = %q, Graveyard(1) = %q, want one card each", names(g, g.Graveyard(0)), names(g, g.Graveyard(1)))
	}
}

// TestTheUrSphinxDoesntTriggerForAnOpponentsSphinx checks "Sphinxes you control".
func TestTheUrSphinxDoesntTriggerForAnOpponentsSphinx(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, engine.Start{
		Turn: 3, Active: 1, Step: model.StepPrecombatMain,
		Players:     []engine.PlayerStart{{Life: 20, Library: engine.NewLibrary("Island")}, {Life: 20, Library: engine.NewLibrary("Island")}},
		Battlefield: []engine.Permanent{{Card: "The Ur-Sphinx"}, {Card: "Taurean Mauler", Owner: 1, EnteredUnder: 1}},
	})
	mustPassTo(t, g, 3, model.StepDeclareAttackers)
	mustDeclareAttackersOf(t, g, 1, model.Attack{Attacker: mustPermanentNamed(t, g, 1, "Taurean Mauler").ID, Defender: 0})

	if got := g.Stack(); len(got) != 0 {
		t.Errorf("Stack() = %q, want empty", names(g, got))
	}
}

// mustSphinxesAttack has player 0 attack player 1 with all their creatures, the board, and everyone pass until the stack is empty. The top cards of
// player 0's library are Serra Angel and Colossal Dreadmaw, those of player 1's Hill Giant and Llanowar Elves, and graveyard is player 1's.
func mustSphinxesAttack(t *testing.T, chooser engine.Chooser, board []string, graveyard ...string) *engine.Game {
	t.Helper()

	s := engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players: []engine.PlayerStart{
			{Life: 20, Library: engine.NewLibrary("Island", "Serra Angel", "Colossal Dreadmaw")},
			{Life: 20, Library: engine.NewLibrary("Island", "Hill Giant", "Llanowar Elves"), Graveyard: graveyard},
		},
	}
	for _, c := range board {
		s.Battlefield = append(s.Battlefield, engine.Permanent{Card: c})
	}
	g := mustGameChoosingAt(t, chooser, s)
	mustPassTo(t, g, 3, model.StepDeclareAttackers)
	var attacks []model.Attack
	for _, id := range g.Permanents(0) {
		attacks = append(attacks, model.Attack{Attacker: id, Defender: 1})
	}
	mustDeclareAttackers(t, g, attacks...)
	mustResolveStack(t, g)
	return g
}
