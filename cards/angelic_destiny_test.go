package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// destinyGame casts Angelic Destiny on the Grizzly Bears of the player, an opponent's Hill Giant beside, player 0 holding the removal spell besides, with the
// mana for both.
func destinyGame(t *testing.T, of model.PlayerID, removal string) *engine.Game {
	t.Helper()

	bears := engine.Permanent{Card: "Grizzly Bears", Owner: of, EnteredUnder: of}
	giant := engine.Permanent{Card: "Hill Giant", Owner: 1, EnteredUnder: 1}
	lands := permanentsNamed(append(slices.Repeat([]string{"Plains"}, 9), "Mountain")...)
	s := mainPhase([]string{"Angelic Destiny", removal}, append(lands, bears, giant)...)
	g := mustGameAt(t, s)

	mustCast(t, g, "Angelic Destiny", model.TargetObject(mustPermanentNamed(t, g, of, "Grizzly Bears").ID))
	mustResolveStack(t, g)
	return g
}

// TestAngelicDestinyMakesTheEnchantedCreatureAnAngel checks "Enchanted creature gets +4/+4, has flying and first strike, and is an Angel in addition to its
// other types.".
func TestAngelicDestinyMakesTheEnchantedCreatureAnAngel(t *testing.T) {
	t.Parallel()

	g := destinyGame(t, 0, "Rout")

	bears := mustPermanentNamed(t, g, 0, "Grizzly Bears")
	if got := [2]int{bears.Power, bears.Toughness}; got != [2]int{6, 6} || !bears.Keywords.Has(model.KeywordFlying) || !bears.Keywords.Has(model.KeywordFirstStrike) {
		t.Errorf("Grizzly Bears is %v with %v, want a 6/6 with flying and first strike", got, bears.Keywords)
	}
	if !bears.Subtypes.Has("Angel") || !bears.Subtypes.Has("Bear") {
		t.Errorf("Grizzly Bears has the subtypes %v, want Bear and Angel", bears.Subtypes)
	}
}

// TestAngelicDestinyEnchantsAnyCreatureAndNothingElse checks "Enchant creature".
func TestAngelicDestinyEnchantsAnyCreatureAndNothingElse(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mainPhase([]string{"Angelic Destiny"}, with(theirs("Hill Giant", "Glorious Anthem"),
		"Plains", "Plains", "Plains", "Plains", "Grizzly Bears", "Marble Diamond")...))

	got := targetNames(g, mustInHand(t, g, "Angelic Destiny"))

	slices.Sort(got)
	if want := []string{"Grizzly Bears", "Hill Giant"}; !slices.Equal(got, want) {
		t.Errorf("targets = %q, want %q", got, want)
	}
}

// TestAngelicDestinyReturnsToItsOwnersHandAsTheCreatureDies checks "When enchanted creature dies, return this card to its owner's hand.": whoever controls
// the creature.
func TestAngelicDestinyReturnsToItsOwnersHandAsTheCreatureDies(t *testing.T) {
	t.Parallel()

	for _, of := range []model.PlayerID{0, 1} {
		g := destinyGame(t, of, "Rout")

		mustCastAndResolve(t, g, "Rout")

		if got := names(g, g.Hand(0)); !slices.Equal(got, []string{"Angelic Destiny"}) {
			t.Errorf("enchanting player %d's creature: Hand(0) = %q, want Angelic Destiny", of, got)
		}
	}
}

// TestAngelicDestinyStaysAsAnotherCreatureDies checks "enchanted creature dies": nothing triggers as another one does.
func TestAngelicDestinyStaysAsAnotherCreatureDies(t *testing.T) {
	t.Parallel()

	g := destinyGame(t, 0, "Abrade")
	choices := engine.CastChoices{Modes: []int{0}, Targets: [][]model.Target{{model.TargetObject(mustPermanentNamed(t, g, 1, "Hill Giant").ID)}}}
	if err := g.CastSpell(0, g.Hand(0)[0], choices); err != nil {
		t.Fatalf("CastSpell(Abrade) returned unexpected error: %v", err)
	}
	passRound(t, g)

	if got := countNamed(g, 1, "Hill Giant"); got != 0 {
		t.Fatalf("player 1 controls %d Hill Giants, want it dead", got)
	}
	if got := len(g.Stack()); got != 0 {
		t.Errorf("the stack holds %d abilities, want none", got)
	}
}

// TestAngelicDestinyStaysInTheGraveyardAsTheCreatureIsExiled checks "dies": not as the creature leaves the battlefield otherwise.
func TestAngelicDestinyStaysInTheGraveyardAsTheCreatureIsExiled(t *testing.T) {
	t.Parallel()

	g := destinyGame(t, 0, "Swords to Plowshares")

	mustCast(t, g, "Swords to Plowshares", model.TargetObject(mustPermanentNamed(t, g, 0, "Grizzly Bears").ID))
	mustResolveStack(t, g)

	if got, want := names(g, g.Graveyard(0)), []string{"Swords to Plowshares", "Angelic Destiny"}; !slices.Equal(slices.Sorted(slices.Values(got)), slices.Sorted(slices.Values(want))) {
		t.Errorf("Graveyard(0) = %q, want %q", got, want)
	}
}
