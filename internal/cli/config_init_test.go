package cli

import (
	"bytes"
	"encoding/json"
	"path/filepath"
	"slices"
	"testing"

	"github.com/omniaura/infinite-disk/internal/disk"
)

func runConfigInit(t *testing.T, config string, args ...string) disk.Config {
	t.Helper()
	cmd := New("test")
	var out bytes.Buffer
	cmd.SetOut(&out)
	cmd.SetErr(&bytes.Buffer{})
	cmd.SetArgs(append([]string{"--config", config, "--json", "config", "init"}, args...))
	if err := cmd.Execute(); err != nil {
		t.Fatal(err)
	}
	var c disk.Config
	if err := json.Unmarshal(out.Bytes(), &c); err != nil {
		t.Fatal(err, out.String())
	}
	return c
}

func TestConfigInitKeepsOfficialAgentWorktreeRoots(t *testing.T) {
	home, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("HOME", home)
	code := filepath.Join(home, "code")

	c := runConfigInit(t, filepath.Join(home, "a.json"), "--root", code)
	if c.Roots[0] != code {
		t.Fatal("explicit root is not first", c.Roots)
	}
	for _, rel := range []string{".t3/worktrees", ".codex/worktrees", ".claude/worktrees"} {
		if !slices.Contains(c.Roots, filepath.Join(home, rel)) {
			t.Fatal("init --root dropped official agent root", rel, c.Roots)
		}
	}

	only := runConfigInit(t, filepath.Join(home, "b.json"), "--root", code, "--only-roots")
	if !slices.Equal(only.Roots, []string{code}) {
		t.Fatal("--only-roots widened discovery", only.Roots)
	}

	cmd := New("test")
	cmd.SetOut(&bytes.Buffer{})
	cmd.SetErr(&bytes.Buffer{})
	cmd.SetArgs([]string{"--config", filepath.Join(home, "d.json"), "config", "init", "--only-roots"})
	if cmd.Execute() == nil {
		t.Fatal("--only-roots without --root saved the default roots")
	}

	// An explicit root that already covers an agent root is not duplicated.
	t3 := filepath.Join(home, ".t3")
	covered := runConfigInit(t, filepath.Join(home, "c.json"), "--root", t3)
	if slices.Contains(covered.Roots, filepath.Join(t3, "worktrees")) {
		t.Fatal("duplicated a root the explicit root covers", covered.Roots)
	}
}
