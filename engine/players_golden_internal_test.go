package engine

import (
	"crypto/sha256"
	"fmt"
	"os"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
)

// TestPlayersGamesAreUnchanged checks that the games of the corpus, played through the acts, ask the same choices and come to the same games as they did with the old methods of the players:
// calling the old and the new methods can't tell a caller switched to the wrong one. testdata holds what the old code did, a fingerprint as its hash;
// UPDATE_GOLDEN=1 writes it again, which only a change of main to these games justifies. It goes with the old methods.
func TestPlayersGamesAreUnchanged(t *testing.T) {
	t.Parallel()

	const golden = "testdata/players-golden.txt"
	var got strings.Builder
	for _, s := range scenarios() {
		chooser := &loggingChooser{log: &got}
		s.play(t, chooser, func(g *Game, when string) {
			fmt.Fprintf(&got, "%s, %s: %x\n", s.name, when, sha256.Sum256(g.fingerprint(nil)))
		})
	}
	if os.Getenv("UPDATE_GOLDEN") != "" {
		if err := os.WriteFile(golden, []byte(got.String()), 0o600); err != nil {
			t.Fatalf("WriteFile(%s) returned unexpected error: %v", golden, err)
		}
	}
	want, err := os.ReadFile(golden)
	if err != nil {
		t.Fatalf("ReadFile(%s) returned unexpected error: %v", golden, err)
	}
	if diff := cmp.Diff(strings.Split(string(want), "\n"), strings.Split(got.String(), "\n")); diff != "" {
		t.Errorf("the games of the corpus mismatch (-want +got):\n%s", diff)
	}
}

// loggingChooser chooses as [DefaultChooser] does, and writes each choice it is asked to the log.
type loggingChooser struct{ log *strings.Builder }

func (c *loggingChooser) Choose(g *Game, choice Choice) (chosen []int, now bool) {
	chosen, now = DefaultChooser{}.Choose(g, choice)
	fmt.Fprintf(c.log, "%+v: %v\n", choice, chosen)
	return chosen, now
}
