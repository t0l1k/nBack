package db

import (
	"database/sql"
	"testing"
	"time"

	_ "github.com/mattn/go-sqlite3"
)

func newHistoryTestDB(t *testing.T) *Db {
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
	return db
}

func TestTrainingHistoryRoundTripAndRange(t *testing.T) {
	db := newHistoryTestDB(t)
	location := time.FixedZone("test", 2*60*60)
	start := time.Date(2026, time.January, 12, 14, 30, 0, 0, location)
	expected := TrainingGame{
		Profile:    "Тест",
		StartedAt:  start,
		FinishedAt: start.Add(3 * time.Minute),
		Mode:       "pos2",
		Level:      2,
		Score:      17,
		Percent:    85,
		Moves:      20,
		TotalMoves: 20,
	}
	if err := db.SaveTrainingGame(expected); err != nil {
		t.Fatal(err)
	}
	boundaryGame := expected
	boundaryGame.StartedAt = start.Add(time.Hour)
	boundaryGame.FinishedAt = boundaryGame.StartedAt.Add(time.Minute)
	if err := db.SaveTrainingGame(boundaryGame); err != nil {
		t.Fatal(err)
	}

	games, err := db.GetTrainingGames(start, start.Add(time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	if len(games) != 1 {
		t.Fatalf("got %d games, want 1", len(games))
	}
	got := games[0]
	if got.Profile != expected.Profile || got.Mode != expected.Mode || got.Level != expected.Level ||
		got.Score != expected.Score || got.Percent != expected.Percent || got.Moves != expected.Moves ||
		got.TotalMoves != expected.TotalMoves || !got.StartedAt.Equal(expected.StartedAt) ||
		!got.FinishedAt.Equal(expected.FinishedAt) {
		t.Fatalf("round-trip mismatch:\n got: %#v\nwant: %#v", got, expected)
	}

	games, err = db.GetTrainingGames(start.Add(time.Hour), start.Add(2*time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	if len(games) != 1 || !games[0].StartedAt.Equal(boundaryGame.StartedAt) {
		t.Fatalf("range starting at the boundary returned %#v, want the boundary game", games)
	}
}

func TestSaveTrainingGameRejectsInvalidRecord(t *testing.T) {
	db := newHistoryTestDB(t)
	if err := db.SaveTrainingGame(TrainingGame{}); err == nil {
		t.Fatal("expected invalid training game to be rejected")
	}
}
