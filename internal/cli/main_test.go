package cli

import (
	"os"
	"testing"

	"github.com/srnnkls/henia/internal/gittest"
)

func TestMain(m *testing.M) {
	gittest.Isolate()
	dir, err := os.MkdirTemp("", "henia-cli-config")
	if err != nil {
		panic(err)
	}
	os.Setenv("XDG_CONFIG_HOME", dir)
	code := m.Run()
	os.RemoveAll(dir)
	os.Exit(code)
}
