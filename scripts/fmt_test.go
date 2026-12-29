package scripts_test

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// fakeFormatter returns a PATH on which golangci-lint formats by squeezing runs of spaces on
// stdin, and appends its other arguments to the file record, exiting with code.
func fakeFormatter(t *testing.T, code string) (path, record string) {
	t.Helper()
	dir := t.TempDir()
	record = filepath.Join(dir, "record")
	script := "#!/bin/sh\n[ \"$*\" = 'fmt --stdin' ] && exec sed 's/  */ /g'\necho \"$*\" >> '" + record + "'\nexit " + code + "\n"
	if err := os.WriteFile(filepath.Join(dir, "golangci-lint"), []byte(script), 0o700); err != nil {
		t.Fatal(err)
	}
	return dir + string(os.PathListSeparator) + os.Getenv("PATH"), record
}

// runIn runs the script of the path relative to this package in dir, with the PATH given, and
// returns its output and exit status.
func runIn(t *testing.T, dir, script, path string) (string, int) {
	t.Helper()
	abs, err := filepath.Abs(script)
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.CommandContext(t.Context(), "bash", abs)
	cmd.Dir = dir
	cmd.Env = isolatedEnv("PATH=" + path)
	out, err := cmd.CombinedOutput()
	if _, exited := errors.AsType[*exec.ExitError](err); err != nil && !exited {
		t.Fatalf("running %s: %v", script, err)
	}
	return string(out), cmd.ProcessState.ExitCode()
}

// TestPreCommitChecksStagedFiles runs the pre-commit hook on a repository with files staged:
// it refuses the commit for the staged content of a Go file, whatever the worktree holds.
func TestPreCommitChecksStagedFiles(t *testing.T) {
	t.Parallel()
	const (
		formatted   = "package calc\n"
		unformatted = "package  calc\n"
	)
	tests := []struct {
		name             string
		file             string
		staged, worktree string
		wantExit         int
	}{
		{name: "formatted", file: "calc/a.go", staged: formatted, worktree: formatted},
		{name: "staged unformatted, mended since", file: "calc/a.go", staged: unformatted, worktree: formatted, wantExit: 1},
		{name: "unformatted since staged", file: "calc/a.go", staged: formatted, worktree: unformatted},
		{name: "a name with a space", file: "calc/a b.go", staged: unformatted, worktree: unformatted, wantExit: 1},
		{name: "not Go", file: "notes.txt", staged: unformatted, worktree: unformatted},
	}
	hook := filepath.Join("..", ".githooks", "pre-commit")
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			repo := newFixtureRepo(t)
			// Already committed and unformatted, but not staged: none of the hook's business.
			writeFile(t, filepath.Join(repo, "calc", "old.go"), unformatted)
			git(t, repo, "add", ".")
			git(t, repo, "commit", "-q", "-m", "old")
			git(t, repo, "rm", "-q", "app/app.go")
			file := filepath.Join(repo, tc.file)
			writeFile(t, file, tc.staged)
			git(t, repo, "add", tc.file)
			writeFile(t, file, tc.worktree)
			path, _ := fakeFormatter(t, "0")

			out, exit := runIn(t, repo, hook, path)
			if exit != tc.wantExit || strings.Contains(out, tc.file) != (tc.wantExit != 0) {
				t.Errorf("pre-commit exited %d, want %d, naming %s only when it refuses it:\n%s", exit, tc.wantExit, tc.file, out)
			}
		})
	}
}

// TestFmtUnlinted runs fmt-unlinted.sh: it hands the formatter the files go lists in no
// package, which golangci-lint run leaves out, and no other.
func TestFmtUnlinted(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name     string
		files    map[string]string
		code     string
		want     string
		wantFail bool
	}{
		{name: "every file in a package", code: "1"},
		{
			name:  "constrained files",
			files: map[string]string{"calc/race_test.go": "//go:build race\n\npackage calc\n", "app/new.go": "//go:build never\n\npackage app\n"},
			code:  "0",
			want:  "fmt --diff app/new.go calc/race_test.go\n",
		},
		{
			name: "files left out by their name or directory",
			files: map[string]string{
				"calc/f_windows.go": "package calc\n", "calc/f_arm64_test.go": "package calc\n",
				"calc/_old.go": "package calc\n", "calc/testdata/case.go": "package case1\n",
			},
			code: "0",
			want: "fmt --diff calc/_old.go calc/f_arm64_test.go calc/f_windows.go calc/testdata/case.go\n",
		},
		{
			name:     "one isn't formatted",
			files:    map[string]string{"calc/race_test.go": "//go:build race\n\npackage calc\n"},
			code:     "1",
			want:     "fmt --diff calc/race_test.go\n",
			wantFail: true,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			repo := newFixtureRepo(t)
			for name, content := range tc.files {
				if err := os.MkdirAll(filepath.Join(repo, filepath.Dir(name)), 0o700); err != nil {
					t.Fatal(err)
				}
				writeFile(t, filepath.Join(repo, name), content)
			}
			path, record := fakeFormatter(t, tc.code)

			out, exit := runIn(t, repo, "fmt-unlinted.sh", path)
			got, err := os.ReadFile(record)
			if err != nil && !errors.Is(err, os.ErrNotExist) {
				t.Fatal(err)
			}
			if (exit != 0) != tc.wantFail || string(got) != tc.want {
				t.Errorf("fmt-unlinted.sh exited %d and ran golangci-lint %q, want failure %v and %q\n%s",
					exit, got, tc.wantFail, tc.want, out)
			}
		})
	}
}
