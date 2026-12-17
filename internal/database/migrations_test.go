package database

import "testing"

func TestLoadMigrations(t *testing.T) {
	migrations, err := loadMigrations()
	if err != nil {
		t.Fatalf("loadMigrations() returned an error: %v", err)
	}
	if len(migrations) != 1 {
		t.Fatalf("len(migrations) = %d, want 1", len(migrations))
	}

	migration := migrations[0]
	if migration.Version != 1 {
		t.Fatalf("version = %d, want 1", migration.Version)
	}
	if migration.Name != "initial" {
		t.Fatalf("name = %q, want initial", migration.Name)
	}
	if len(migration.Up) == 0 || len(migration.Down) == 0 {
		t.Fatal("migration must include both up and down SQL")
	}
}
