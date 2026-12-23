package migrations_test

import (
	"os/exec"
	"strings"
	"testing"

	"github.com/PuraFome/meuRPG/backend/migrations"
)

// TestFingerprintMatchesTheScript: CI restores the template database of the
// tests under a name it computes without compiling Go
// (.github/scripts/go-db-template.sh). A different name makes every group
// build its own template again.
func TestFingerprintMatchesTheScript(t *testing.T) {
	want, err := migrations.Fingerprint()
	if err != nil {
		t.Fatalf("Fingerprint() error = %v", err)
	}
	out, err := exec.CommandContext(t.Context(), "bash", "../../.github/scripts/go-db-template.sh", "fingerprint").Output()
	if err != nil {
		t.Fatalf("go-db-template.sh fingerprint: %v", err)
	}
	if got := strings.TrimSpace(string(out)); got != want {
		t.Errorf("go-db-template.sh fingerprint = %q, Fingerprint() = %q", got, want)
	}
}
