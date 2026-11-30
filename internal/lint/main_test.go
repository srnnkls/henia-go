package lint_test

import (
	"os"
	"testing"

	"github.com/srnnkls/henia/internal/gittest"
)

func TestMain(m *testing.M) {
	gittest.Isolate()
	os.Exit(m.Run())
}
