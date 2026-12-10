package scripts_test

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

// TestShipBodyAttributionCheck runs the attribution pre-flight of ship.sh on PR bodies: an
// attribution trailer or footer is refused (exit 1), while the same text quoted in backticks,
// inline or in a fenced block, passes (exit 0), so a body may document the check (#241).
func TestShipBodyAttributionCheck(t *testing.T) {
	t.Parallel()
	const footer = "🤖 Generated with [Claude Code](https://claude.com/claude-code)"
	const trailer = "Co-authored-by: Claude <noreply@anthropic.com>"
	tests := []struct {
		name     string
		body     string
		wantPass bool
	}{
		{name: "plain body", body: "Fixes the check.\n", wantPass: true},
		{name: "footer", body: "Fixes the check.\n\n" + footer + "\n", wantPass: false},
		{name: "trailer", body: "Fixes the check.\n\n" + trailer + "\n", wantPass: false},
		{
			name:     "trailer holding inline code",
			body:     "Fixes the check.\n\n" + trailer + " `x`\n",
			wantPass: false,
		},
		{
			name:     "footer quoted inline",
			body:     "The check refuses `Generated with [Claude Code]` anywhere in the body.\n",
			wantPass: true,
		},
		{
			name:     "footer after inline code",
			body:     "Run `task test`. Generated with [Claude Code]\n",
			wantPass: false,
		},
		{
			name:     "between two inline spans",
			body:     "`a` Generated with [Claude Code] `b`\n",
			wantPass: false,
		},
		{
			name:     "trailer after a line opening with inline triple backticks",
			body:     "```ship.sh``` checks the body.\n\n" + trailer + "\n",
			wantPass: false,
		},
		{
			name:     "trailer in a fenced block",
			body:     "The check refuses:\n\n```\n" + trailer + "\n" + footer + "\n```\n",
			wantPass: true,
		},
		{
			name:     "trailer after a fenced block",
			body:     "Example:\n\n```\ngo test ./...\n```\n\n" + trailer + "\n",
			wantPass: false,
		},
		{
			name:     "footer in an indented fence with a language",
			body:     "- example:\n  ```text\n  " + footer + "\n  ```\n",
			wantPass: true,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			body := filepath.Join(t.TempDir(), "body.md")
			if err := os.WriteFile(body, []byte(tc.body), 0o600); err != nil {
				t.Fatal(err)
			}
			cmd := exec.CommandContext(t.Context(), "bash", "ship.sh", "--check-body", "HEAD", body)
			cmd.Env = isolatedEnv()
			out, err := cmd.CombinedOutput()
			if _, exited := errors.AsType[*exec.ExitError](err); err != nil && !exited {
				t.Fatalf("running ship.sh: %v", err)
			}
			want := 1
			if tc.wantPass {
				want = 0
			}
			if got := cmd.ProcessState.ExitCode(); got != want {
				t.Errorf("ship.sh --check-body on %q: exit %d, want %d\n%s", tc.body, got, want, out)
			}
		})
	}
}
