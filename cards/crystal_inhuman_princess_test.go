package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

const crystal = "Crystal, Inhuman Princess"

// TestCrystalDealsAsMuchDamageAsTheSpellHasColors checks "Flying" and "Whenever you cast a noncreature spell, Crystal deals X damage to each opponent, where X is the
// number of colors that spell is.".
func TestCrystalDealsAsMuchDamageAsTheSpellHasColors(t *testing.T) {
	t.Parallel()

	for _, c := range []struct {
		spell string
		lands []string
		want  int
	}{
		{"Opt", []string{"Island"}, 19},
		{"Mind Stone", []string{"Island", "Island"}, 20},
		{"Terminate", []string{"Swamp", "Mountain"}, 18},
		{"Grizzly Bears", []string{"Forest", "Forest"}, 20},
	} {
		s := threePlayers(with(theirs("Hill Giant"), append(c.lands, crystal)...)...)
		s.Players[0].Hand = []string{c.spell}
		g := mustGameChoosingAt(t, targeting{"Hill Giant"}, s)
		choices := engine.CastChoices{}
		if c.spell == "Terminate" {
			choices.Targets = [][]model.Target{{model.TargetObject(mustPermanentNamed(t, g, 1, "Hill Giant").ID)}}
		}
		if err := g.CastSpell(0, g.Hand(0)[0], choices); err != nil {
			t.Fatalf("CastSpell(0, %s) returned unexpected error: %v", c.spell, err)
		}
		mustResolveStack(t, g)

		if got := lifeOfEach(g); !slices.Equal(got, []int{20, c.want, c.want}) {
			t.Errorf("%s: life of each = %v, want [20 %d %d]", c.spell, got, c.want, c.want)
		}
		if !mustPermanentNamed(t, g, 0, crystal).Keywords.Has(model.KeywordFlying) {
			t.Error("Crystal doesn't fly")
		}
	}
}

// TestCrystalTapsForFourColors checks "{T}: Add {R}, {G}, {W}, or {U}.".
func TestCrystalTapsForFourColors(t *testing.T) {
	t.Parallel()

	for _, spell := range []string{"Lightning Bolt", "Llanowar Elves", "Mother of Runes", "Opt"} {
		g := mustGameAt(t, mainPhase([]string{spell}, permanentsNamed(crystal)...))
		choices := engine.CastChoices{}
		if spell == "Lightning Bolt" {
			choices.Targets = [][]model.Target{{model.TargetPlayer(1)}}
		}

		if err := g.CastSpell(0, g.Hand(0)[0], choices); err != nil {
			t.Errorf("CastSpell(0, %s) returned unexpected error: %v", spell, err)
		}
	}
	g := mustGameAt(t, mainPhase([]string{"Typhoid Rats"}, permanentsNamed(crystal)...))
	if err := g.CastSpell(0, g.Hand(0)[0], engine.CastChoices{}); err == nil {
		t.Error("Crystal paid a black spell")
	}
}

// TestCrystalIgnoresAnOpponentsNoncreatureSpell checks "you cast".
func TestCrystalIgnoresAnOpponentsNoncreatureSpell(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, opponentsTurn("Opt", []string{"Island"}, crystal))

	mustOpponentCastAndResolve(t, g)

	if got := lifeOfEach(g); !slices.Equal(got, []int{20, 20}) {
		t.Errorf("life of each = %v, want [20 20]", got)
	}
}
