package data

import (
	"testing"
	"time"

	"github.com/t0l1k/nBack/app/db"
)

func TestTrainingDayStartsAtFour(t *testing.T) {
	location := time.FixedZone("test", 2*60*60)
	beforeBoundary := time.Date(2026, time.January, 2, 3, 59, 0, 0, location)
	if got, want := TrainingDayStart(beforeBoundary), time.Date(2026, time.January, 1, 4, 0, 0, 0, location); !got.Equal(want) {
		t.Fatalf("training day start = %v, want %v", got, want)
	}
	atBoundary := time.Date(2026, time.January, 2, 4, 0, 0, 0, location)
	if got, want := TrainingDayStart(atBoundary), atBoundary; !got.Equal(want) {
		t.Fatalf("training day start at boundary = %v, want %v", got, want)
	}
}

func TestDailyMaximumLevelsByTrainingDay(t *testing.T) {
	location := time.FixedZone("test", 2*60*60)
	firstDay := time.Date(2026, time.January, 1, 4, 0, 0, 0, location)
	games := []db.TrainingGame{
		{StartedAt: firstDay.Add(2 * time.Hour), Level: 3},
		{StartedAt: firstDay.Add(10 * time.Hour), Level: 5},
		{StartedAt: firstDay.AddDate(0, 0, 1).Add(time.Hour), Level: 4},
	}
	got := DailyMaximumLevels(games, firstDay, 2)
	if len(got) != 2 || got[0] != 5 || got[1] != 4 {
		t.Fatalf("daily maxima = %v, want [5 4]", got)
	}
}

func TestCurrentTrainingSessionUsesTenMinuteGap(t *testing.T) {
	start := time.Date(2026, time.January, 1, 10, 0, 0, 0, time.UTC)
	games := []db.TrainingGame{
		{StartedAt: start, FinishedAt: start.Add(time.Minute), Level: 1},
		{StartedAt: start.Add(11 * time.Minute), FinishedAt: start.Add(12 * time.Minute), Level: 2},
		{StartedAt: start.Add(22*time.Minute + time.Second), FinishedAt: start.Add(23 * time.Minute), Level: 3},
	}
	session := CurrentTrainingSession(games)
	if len(session) != 1 || session[0].Level != 3 {
		t.Fatalf("session = %#v, want only the last game", session)
	}

	games[2].StartedAt = start.Add(22 * time.Minute)
	session = CurrentTrainingSession(games)
	if len(session) != 3 {
		t.Fatalf("session contains %d games, want 3 at the exact 10-minute boundary", len(session))
	}
}

func TestCurrentTrainingSessionDoesNotMutateInput(t *testing.T) {
	start := time.Date(2026, time.January, 1, 10, 0, 0, 0, time.UTC)
	games := []db.TrainingGame{
		{StartedAt: start.Add(time.Minute), FinishedAt: start.Add(2 * time.Minute)},
		{StartedAt: start, FinishedAt: start.Add(time.Second)},
	}
	originalFirst := games[0].StartedAt
	CurrentTrainingSession(games)
	if !games[0].StartedAt.Equal(originalFirst) {
		t.Fatal("CurrentTrainingSession modified the input")
	}
}
