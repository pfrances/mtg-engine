package engine

import "testing"

// TestPermanentsAreControlledAsTheGameSaid checks #277: the permanents mechanic says which permanents each player controls as the old Game methods it replaces do, of every object
// each state of the corpus has had, and of IDs none has had. It goes with the old code.
func TestPermanentsAreControlledAsTheGameSaid(t *testing.T) {
	t.Parallel()

	for _, s := range mustCorpus(t) {
		t.Run(s.name, func(t *testing.T) {
			t.Parallel()

			old := controlledOf(
				func(g *Game, p PlayerID, id ObjectID) bool { return g.permanentControlledBy(p, id) != nil },
				(*Game).permanentsControlledBy,
			)
			tip := controlledOf(
				func(g *Game, p PlayerID, id ObjectID) bool { return g.permanents.controls((*permanentsPort)(g), p, id) },
				func(g *Game, p PlayerID) []ObjectID { return g.permanents.controlledBy((*permanentsPort)(g), p) },
			)
			if diff := mustCompare(t, s, old, tip); diff != "" {
				t.Errorf("%s: the game and the permanents mechanic differ (-game +mechanic):\n%s", s.name, diff)
			}
		})
	}
}

// permanentsTold is what the code tells of the permanents a player controls: the permanents listed, and those of every ID said to be theirs.
type permanentsTold struct {
	Listed, Said []ObjectID
}

// controlledOf returns a call that tells, for each player, what they control by the code.
func controlledOf(controls func(*Game, PlayerID, ObjectID) bool, controlledBy func(*Game, PlayerID) []ObjectID) func(g *Game) any {
	return func(g *Game) any {
		var came []permanentsTold
		for p := range g.players.Count() {
			c := permanentsTold{Listed: controlledBy(g, p)}
			for id := range g.objects.IDs() + 2 {
				if controls(g, p, id) {
					c.Said = append(c.Said, id)
				}
			}
			came = append(came, c)
		}
		return came
	}
}
