package engine

import (
	"cmp"
	"slices"
	"testing"

	"mtg-engine/engine/internal/continuous"
	"mtg-engine/engine/internal/objects"
	"mtg-engine/engine/internal/phasing"
	"mtg-engine/model"
)

// TestControlChangesAreNotedOnceWithWhoControlledEachBefore tests the contract of permanents.Permanents.NoteControlChanges, which #277 made the permanents' own.
// Effects give player 0 three of player 1's creatures, one of which phases out; then the first two effects end and a newer one gives the third to player 2.
// Noting returns each once with player 0, who controlled it until then, and nothing once it has been noted. The phased-out one is no permanent,
// so it keeps the turn it entered under its controller's control (302.6, 702.26b).
func TestControlChangesAreNotedOnceWithWhoControlledEachBefore(t *testing.T) {
	t.Parallel()

	g := mustCorpusGame(t, DefaultChooser{}, 3)
	var given []model.ObjectID
	for _, until := range []model.Duration{model.UntilEndOfTurn, model.UntilEndOfTurn, model.UntilEndOfGame} {
		id := PutOntoBattlefield(g, 1, "Grizzly Bears")
		Create(g, id, 0, until, model.Continuous{Objects: model.TheseObjects{id}, Mods: []model.Mod{model.GainControl{}}})
		given = append(given, id)
	}
	Simultaneously(g, func() { phasing.PhaseOut(&g.world, (*asks)(g), given[1:2]) })
	before := g.world.Turn.Number() - 1 // not the turn in which the changes are noted
	for _, id := range given {
		g.world.Objects.SetControlledSinceTurn(id, before)
	}
	g.world.Batch.Begin() // nothing is settled until it ends
	g.world.Effects.EndAt(&g.world, (*asks)(g), continuous.CleanupOf(g.world.Turn.Active(), g.world.Turn.Number()))
	Create(g, given[2], 2, model.UntilEndOfGame, model.Continuous{Objects: model.TheseObjects{given[2]}, Mods: []model.Mod{model.GainControl{}}})

	want := []objects.Controlled{objects.ControlledOf(given[0], 0), objects.ControlledOf(given[1], 0), objects.ControlledOf(given[2], 0)}
	got := g.permanents.NoteControlChanges(&g.world)
	slices.SortFunc(got, func(a, b objects.Controlled) int { return cmp.Compare(a.ID(), b.ID()) })
	if !slices.Equal(got, want) {
		t.Errorf("NoteControlChanges() as the effects change = %v, want %v", got, want)
	}
	if got := g.world.Objects.Object(given[0]).ControlledSinceTurn(); got != g.world.Turn.Number() {
		t.Errorf("entered turn of a permanent that changed controllers = %d, want %d", got, g.world.Turn.Number())
	}
	if got := g.world.Objects.Object(given[1]).ControlledSinceTurn(); got != before {
		t.Errorf("entered turn of the phased-out permanent = %d, want %d, as it was", got, before)
	}
	if got := g.permanents.NoteControlChanges(&g.world); len(got) != 0 {
		t.Errorf("NoteControlChanges() with nothing changed since = %v, want none", got)
	}
}
