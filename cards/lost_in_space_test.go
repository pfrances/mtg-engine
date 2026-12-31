package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/engine/choices"
	"mtg-engine/model"
)

// positionPicker is a chooser whose players put their cards at the position in their library, and put all they surveil into their graveyard.
// It keeps the choices of a position it was asked.
type positionPicker struct {
	engine.DefaultChooser

	at    model.LibraryPosition
	asked *[]choices.Choice
}

func (p positionPicker) Choose(v engine.PlayerView, c choices.Choice) (chosen []int, now bool) {
	if c.Purpose.Action == model.ActionChooseLibraryPosition {
		*p.asked = append(*p.asked, c)
		return []int{slices.IndexFunc(c.Options, func(o choices.Option) bool {
			return o.Kind == choices.OptionKindLibraryPosition && model.LibraryPosition(o.Number) == p.at
		})}, true
	}
	if c.Purpose.Action == model.ActionSurveil {
		return []int{0}, true
	}
	return p.DefaultChooser.Choose(v, c)
}

// TestLostInSpaceOwnerChoosesTheTopOrBottom checks "Target artifact or creature's owner puts it on their choice of the top or bottom of their library. Surveil 1.":
// the owner of the creature chooses, though its controller is the caster, and the caster surveils.
func TestLostInSpaceOwnerChoosesTheTopOrBottom(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		at   model.LibraryPosition
		want []string // the owner's library, bottom first
	}{
		{name: "top", at: model.LibraryPositionTop, want: []string{"Forest", "Swamp", "Grizzly Bears"}},
		{name: "bottom", at: model.LibraryPositionBottom, want: []string{"Grizzly Bears", "Forest", "Swamp"}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			asked := new([]choices.Choice)
			g := mustGameChoosingAt(t, positionPicker{at: tc.at, asked: asked}, engine.Start{
				Turn: 3, Step: model.StepPrecombatMain,
				Players: []engine.PlayerStart{
					{Life: 20, Hand: []string{"Lost in Space"}, Library: engine.NewLibrary("Island", "Mountain")},
					{Life: 20, Library: engine.NewLibrary("Forest", "Swamp")},
				},
				Battlefield: append(slices.Repeat([]engine.Permanent{{Card: "Island"}}, 4), engine.Permanent{Card: "Grizzly Bears", Owner: 1}),
			})
			bears := g.Permanents(0)[4]

			if err := g.CastSpell(0, g.Hand(0)[0], engine.CastChoices{Targets: [][]model.Target{{model.TargetObject(bears)}}}); err != nil {
				t.Fatalf("CastSpell(0, Lost in Space) returned unexpected error: %v", err)
			}
			mustResolveStack(t, g)

			if got := names(g, g.Library(1)); !slices.Equal(got, tc.want) {
				t.Errorf("Library(1), bottom first = %q, want %q", got, tc.want)
			}
			if len(*asked) != 1 || (*asked)[0].Player != 1 || len((*asked)[0].Options) != 2 {
				t.Errorf("the choices of a position = %+v, want one of player 1 between two", *asked)
			}
			if got := names(g, g.Library(0)); !slices.Equal(got, []string{"Island"}) {
				t.Errorf("Library(0) after surveilling the top card into the graveyard = %q, want Island alone", got)
			}
		})
	}
}

// TestLostInSpaceSurveilsTheCardUnderATokenPutOnTop checks "Surveil 1." with a token of the caster's own put on top of their library: it is there until state-based
// actions are performed (704.5d), and is no card (108.2b), so the card under it is surveilled (701.25a).
func TestLostInSpaceSurveilsTheCardUnderATokenPutOnTop(t *testing.T) {
	t.Parallel()

	g := mustGameChoosingAt(t, positionPicker{at: model.LibraryPositionTop, asked: new([]choices.Choice)}, engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players: []engine.PlayerStart{
			{Life: 20, Hand: []string{"Lost in Space"}, Library: engine.NewLibrary("Island", "Mountain")},
			{Life: 20},
		},
		Battlefield: append(slices.Repeat([]engine.Permanent{{Card: "Island"}}, 4), engine.Permanent{Card: "Grizzly Bears", Token: true}),
	})
	bears := g.Permanents(0)[4]

	if err := g.CastSpell(0, g.Hand(0)[0], engine.CastChoices{Targets: [][]model.Target{{model.TargetObject(bears)}}}); err != nil {
		t.Fatalf("CastSpell(0, Lost in Space) returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)

	if got := names(g, g.Library(0)); !slices.Equal(got, []string{"Island"}) {
		t.Errorf("Library(0) = %q, want Island alone, Mountain surveilled into the graveyard", got)
	}
}
