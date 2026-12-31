package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// augurStart is a start of player 0's main phase with Augur of Autumn and the other permanents on the battlefield, and the card on top of their library.
func augurStart(top string, others ...string) engine.Start {
	return engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players:     []engine.PlayerStart{{Life: 20, Library: engine.NewLibrary("Island", top)}, {Life: 20}},
		Battlefield: permanentsNamed(append([]string{"Augur of Autumn", "Forest", "Forest"}, others...)...),
	}
}

// TestAugurOfAutumnLetsYouAloneLookAtTheTopCardOfYourLibrary checks "You may look at the top card of your library any time.".
func TestAugurOfAutumnLetsYouAloneLookAtTheTopCardOfYourLibrary(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, augurStart("Swamp"))
	library := g.Library(0)
	top := library[len(library)-1]

	if o, ok := g.ViewOf(0).Object(top); !ok || o.Name != "Swamp" {
		t.Errorf("ViewOf(0).Object(the top card) = %q, %t, want the Swamp", o.Name, ok)
	}
	if o, ok := g.ViewOf(1).Object(top); ok {
		t.Errorf("ViewOf(1).Object(the top card of player 0's library) = %q, want it unseen", o.Name)
	}
}

// TestAugurOfAutumnPlaysLandsFromTheTopOfYourLibrary checks "You may play lands from the top of your library.".
func TestAugurOfAutumnPlaysLandsFromTheTopOfYourLibrary(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, augurStart("Swamp"))
	library := g.Library(0)

	if _, err := g.PlayLand(0, library[len(library)-1]); err != nil {
		t.Fatalf("PlayLand(0, the Swamp on top) returned unexpected error: %v", err)
	}
	if got := permanentsCount(g, "Swamp"); got != 1 {
		t.Errorf("Swamps on the battlefield = %d, want 1", got)
	}
}

// TestAugurOfAutumnCastsCreatureSpellsFromTheTopOfYourLibraryWithCoven checks "Coven — As long as you control three or more creatures with different powers, you may cast creature spells from the top of your library.".
func TestAugurOfAutumnCastsCreatureSpellsFromTheTopOfYourLibraryWithCoven(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		others []string // besides Augur of Autumn, 2/3
		top    string
		want   bool
	}{
		{name: "three powers", others: []string{"Mother of Runes", "Colossal Rattlewurm"}, top: "Grizzly Bears", want: true},
		{name: "three creatures of two powers", others: []string{"Mother of Runes", "Grizzly Bears"}, top: "Grizzly Bears"},
		{name: "two creatures", others: []string{"Mother of Runes"}, top: "Grizzly Bears"},
		{name: "a noncreature spell", others: []string{"Mother of Runes", "Colossal Rattlewurm"}, top: "Howling Mine"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			g := mustGameAt(t, augurStart(tc.top, tc.others...))
			library := g.Library(0)

			err := g.CastSpell(0, library[len(library)-1], engine.CastChoices{})

			if got := err == nil; got != tc.want {
				t.Errorf("CastSpell(0, the %s on top) returned %v, want it cast %t", tc.top, err, tc.want)
			}
		})
	}
}

// TestAugurOfAutumnCountsOnlyYourCreaturesForCoven checks that the three creatures with different powers are ones "you control".
func TestAugurOfAutumnCountsOnlyYourCreaturesForCoven(t *testing.T) {
	t.Parallel()

	s := augurStart("Grizzly Bears", "Mother of Runes")
	s.Battlefield = append(s.Battlefield, engine.Permanent{Card: "Colossal Rattlewurm", Owner: 1, EnteredUnder: 1})
	g := mustGameAt(t, s)
	library := g.Library(0)

	if err := g.CastSpell(0, library[len(library)-1], engine.CastChoices{}); err == nil {
		t.Error("CastSpell(0, the Grizzly Bears on top) succeeded, want an error: the third power is an opponent's creature's")
	}
}
