package catalog

import (
	"os"
	"testing"
)

// pending skips a model-level test written ahead of its implementation unless
// RUN_PENDING=1, so the suite stays green while the test waits for its task.
func pending(t *testing.T) {
	t.Helper()
	if os.Getenv("RUN_PENDING") != "1" {
		t.Skip("pending: set RUN_PENDING=1 to run")
	}
}
