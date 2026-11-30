// Package gittest runs git in tests apart from any git that invoked the suite,
// such as a hook or a rebase.
package gittest

import (
	"fmt"
	"os"
	"os/exec"
	"slices"
	"strings"
	"testing"
)

var controlled = []string{
	"GIT_CONFIG_GLOBAL=" + os.DevNull, "GIT_CONFIG_NOSYSTEM=1",
	"GIT_AUTHOR_NAME=Test", "GIT_AUTHOR_EMAIL=test@example.invalid",
	"GIT_COMMITTER_NAME=Test", "GIT_COMMITTER_EMAIL=test@example.invalid",
}

// Env returns the process environment without the variables a calling git
// exports, with user and system configuration off and a fixed identity.
func Env() ([]string, error) {
	out, err := exec.Command("git", "rev-parse", "--local-env-vars").Output()
	if err != nil {
		return nil, fmt.Errorf("list git's local variables: %w", err)
	}
	local := strings.Fields(string(out))
	env := slices.DeleteFunc(os.Environ(), func(entry string) bool {
		name, _, _ := strings.Cut(entry, "=")
		return slices.Contains(local, name)
	})
	return append(env, controlled...), nil
}

// Isolate makes Env the environment of the test binary, so git run by the
// code under test also sees only the repositories the tests build. Call it
// from TestMain before m.Run.
func Isolate() {
	env, err := Env()
	if err != nil {
		panic(err)
	}
	os.Clearenv()
	for _, entry := range env {
		name, value, _ := strings.Cut(entry, "=")
		os.Setenv(name, value)
	}
}

// Run runs git with args in dir under Env and returns its trimmed output.
func Run(t testing.TB, dir string, args ...string) string {
	t.Helper()
	env, err := Env()
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	cmd.Env = env
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %s: %v\n%s", strings.Join(args, " "), err, out)
	}
	return strings.TrimSpace(string(out))
}
