package migrations

import (
	"strings"
	"testing"
)

// deathSavesMigration is the version of the migration that adds the death save counts to
// character_vitals (00377).
const deathSavesMigration = 377

// TestDeathSavesMigrationRunsTwice: 00377 runs, is taken down and runs again, and runs again over itself (a migration
// that failed halfway runs again), and leaves the same schema each time: both counts with their checks.
func TestDeathSavesMigrationRunsTwice(t *testing.T) {
	t.Parallel()
	db := freshDatabase(t)
	ctx := t.Context()
	provider, err := NewTestProvider(ctx, db)
	if err != nil {
		t.Fatalf("NewProvider() error = %v", err)
	}
	if _, err := provider.Up(ctx); err != nil {
		t.Fatalf("Up() error = %v", err)
	}
	before := schema(t, db)

	// 00377 and every later migration run again: goose runs none lower than the database version.
	exec(t, db, "DELETE FROM goose_db_version WHERE version_id >= 377")
	if _, err := provider.Up(ctx); err != nil {
		t.Fatalf("second Up() error = %v", err)
	}
	if after := schema(t, db); after != before {
		t.Errorf("schema changed when 00377 ran again.\nbefore:\n%s\nafter:\n%s", before, after)
	}

	if _, err := provider.DownTo(ctx, deathSavesMigration-1); err != nil {
		t.Fatalf("DownTo(%d) error = %v", deathSavesMigration-1, err)
	}
	for _, gone := range []string{"death_successes_valid", "death_failures_valid"} {
		if strings.Contains(schema(t, db), "character_vitals_"+gone) {
			t.Errorf("the Down of 00377 left character_vitals_%s behind", gone)
		}
	}
	if _, err := provider.Up(ctx); err != nil {
		t.Fatalf("Up() after the Down error = %v", err)
	}
	after := schema(t, db)
	if after != before {
		t.Errorf("schema changed after the Down and Up of 00377.\nbefore:\n%s\nafter:\n%s", before, after)
	}
	for _, want := range []string{"character_vitals_death_successes_valid", "character_vitals_death_failures_valid"} {
		if !strings.Contains(after, want) {
			t.Errorf("the schema has no %s", want)
		}
	}
}
