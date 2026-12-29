package scripts_test

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// TestScriptsBuildWithTrimpath runs the scripts that build in a throwaway worktree: each go test
// and go vet of theirs has -trimpath in GOFLAGS, after the flags of the caller, so that the
// worktree's path is no part of go's build cache.
func TestScriptsBuildWithTrimpath(t *testing.T) {
	t.Parallel()
	for _, script := range []string{"percommit.sh", "bench.sh", "mutate.sh"} {
		t.Run(script, func(t *testing.T) {
			t.Parallel()
			repo := newFixtureRepo(t)
			git(t, repo, "commit", "-q", "--allow-empty", "-m", "second")
			dir := t.TempDir()
			record := filepath.Join(dir, "record")
			fakes := map[string]string{
				"go": fmt.Sprintf("#!/bin/sh\ncase $1 in test|vet) echo \"$GOFLAGS\" >> '%s' ;; esac\ncat '%s'\n",
					record, writeOutput(t, "bench", benchOutput(runs("no_clones", 1, 1, 1)...))),
				"golangci-lint": "#!/bin/sh\n",
			}
			for name, content := range fakes {
				if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o700); err != nil {
					t.Fatal(err)
				}
			}
			args := map[string][]string{
				"percommit.sh": {"HEAD~1..HEAD"},
				"bench.sh":     {"HEAD~1", "HEAD"},
				"mutate.sh":    {writeOutput(t, "table.tsv", "neg\tcalc/sign.go\tn < 0\tn > 0\n")},
			}[script]
			abs, err := filepath.Abs(script)
			if err != nil {
				t.Fatal(err)
			}
			cmd := exec.CommandContext(t.Context(), "bash", append([]string{abs}, args...)...)
			cmd.Dir = repo
			cmd.Env = isolatedEnv("GOFLAGS=-p=4", "PATH="+dir+string(os.PathListSeparator)+os.Getenv("PATH"))
			out, _ := cmd.CombinedOutput() // the fake go passes every mutant, which mutate.sh exits 1 on
			got, err := os.ReadFile(record)
			if err != nil {
				t.Fatalf("%s ran no go test: %v\n%s", script, err, out)
			}
			for line := range strings.Lines(string(got)) {
				if line != "-p=4 -trimpath\n" {
					t.Errorf("%s ran go with GOFLAGS %q, want %q", script, line, "-p=4 -trimpath")
				}
			}
		})
	}
}
