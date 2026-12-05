package db

import (
	"database/sql"
	"testing"
	"time"

	_ "github.com/mattn/go-sqlite3"
)

func newProfileTestDB(t *testing.T) *Db {
	t.Helper()
	conn, err := sql.Open("sqlite3", ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := conn.Close(); err != nil {
			t.Error(err)
		}
	})
	db := &Db{conn: conn}
	db.createTrainingGamesTable()
	db.createGameProfilesTable()
	return db
}

func TestGameProfilesRoundTripAndNamesIncludeHistory(t *testing.T) {
	db := newProfileTestDB(t)
	if err := db.SaveGameProfile("  Saved profile  ", `{"0":2}`); err != nil {
		t.Fatal(err)
	}
	profiles, err := db.GetGameProfiles()
	if err != nil {
		t.Fatal(err)
	}
	if len(profiles) != 1 || profiles[0].Name != "Saved profile" || profiles[0].Config != `{"0":2}` {
		t.Fatalf("stored profiles = %#v", profiles)
	}

	start := time.Date(2026, time.January, 1, 12, 0, 0, 0, time.UTC)
	if err := db.SaveTrainingGame(TrainingGame{
		Profile:   "History only",
		StartedAt: start, FinishedAt: start.Add(time.Minute),
		Mode: "pos1", Level: 1,
	}); err != nil {
		t.Fatal(err)
	}
	names, err := db.GetProfileNames()
	if err != nil {
		t.Fatal(err)
	}
	if len(names) != 2 || names[0] != "History only" || names[1] != "Saved profile" {
		t.Fatalf("profile names = %v, want sorted saved and history profiles", names)
	}
}

func TestSaveGameProfileRejectsInvalidInputAndDuplicate(t *testing.T) {
	db := newProfileTestDB(t)
	if err := db.SaveGameProfile("empty config", ""); err == nil {
		t.Fatal("expected invalid JSON to be rejected")
	}
	if err := db.SaveGameProfile("profile", `{}`); err != nil {
		t.Fatal(err)
	}
	if err := db.SaveGameProfile("profile", `{}`); err == nil {
		t.Fatal("expected duplicate profile name to be rejected")
	}
}

func TestGetTrainingGamesForProfileFiltersResults(t *testing.T) {
	db := newProfileTestDB(t)
	start := time.Date(2026, time.January, 1, 12, 0, 0, 0, time.UTC)
	for _, profile := range []string{"first", "second"} {
		if err := db.SaveTrainingGame(TrainingGame{
			Profile:   profile,
			StartedAt: start, FinishedAt: start.Add(time.Minute),
			Mode: "pos1", Level: 1,
		}); err != nil {
			t.Fatal(err)
		}
	}
	games, err := db.GetTrainingGamesForProfile("second", start, start.Add(time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	if len(games) != 1 || games[0].Profile != "second" {
		t.Fatalf("profile history = %#v, want only second profile", games)
	}
}
