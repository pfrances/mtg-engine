package engine

import (
	"crypto/sha256"
	"fmt"
	"os"
	"strings"
	"testing"

	"mtg-engine/engine/choices"
)

// TestCorpusGamesAreUnchanged checks #277: the games of the corpus, played through the acts, ask the same choices and come to the same games as testdata holds, a fingerprint as its hash.
// As a mechanic moves, it catches a caller switched to the wrong method or player in a path these games run, which comparing the old and new methods can't; it says nothing of the other paths.
// UPDATE_GOLDEN=1 writes testdata again, which a change that means to change these games justifies.
func TestCorpusGamesAreUnchanged(t *testing.T) {
	t.Parallel()

	const golden = "testdata/corpus-golden.txt"
	var got []string
	for _, s := range scenarios() {
		act := 0 // the states told so far, which tell where in the game a line comes from
		chooser := &loggingChooser{log: func(line string) { got = append(got, fmt.Sprintf("%s #%d choosing %s", s.name, act, line)) }}
		s.play(t, chooser, func(g *Game, when string) {
			act++
			got = append(got, fmt.Sprintf("%s #%d %s: %x", s.name, act, when, sha256.Sum256(appendFingerprint(nil, g))))
		})
	}
	if os.Getenv("UPDATE_GOLDEN") != "" {
		if err := os.WriteFile(golden, []byte(strings.Join(got, "\n")+"\n"), 0o600); err != nil {
			t.Fatalf("WriteFile(%s) returned unexpected error: %v", golden, err)
		}
	}
	file, err := os.ReadFile(golden)
	if err != nil {
		t.Fatalf("ReadFile(%s) returned unexpected error: %v", golden, err)
	}
	want := strings.Split(strings.TrimSuffix(string(file), "\n"), "\n")
	for i := range min(len(got), len(want)) {
		if got[i] != want[i] {
			t.Fatalf("the games of the corpus first differ at line %d of %s:\ngot  %s\nwant %s", i+1, golden, got[i], want[i])
		}
	}
	if len(got) != len(want) {
		t.Errorf("the games of the corpus made %d lines, want the %d of %s", len(got), len(want), golden)
	}
}

// loggingChooser chooses as [DefaultChooser] does, and logs each choice it is asked with what it chose.
type loggingChooser struct{ log func(line string) }

func (c *loggingChooser) Choose(v PlayerView, choice choices.Choice) (chosen []int, now bool) {
	chosen, now = DefaultChooser{}.Choose(v, choice)
	c.log(strings.ReplaceAll(fmt.Sprintf("%+v: %v", choice, chosen), "\n", " ")) // a line of the golden file each
	return chosen, now
}
