package data

import (
	"sort"
	"time"

	"github.com/t0l1k/nBack/app/db"
)

const (
	GameDayStartHour = 4
	TrainingGap      = 10 * time.Minute
)

func TrainingDayStart(at time.Time) time.Time {
	local := at.In(at.Location())
	day := time.Date(local.Year(), local.Month(), local.Day(), GameDayStartHour, 0, 0, 0, local.Location())
	if local.Before(day) {
		day = day.AddDate(0, 0, -1)
	}
	return day
}

func DailyMaximumLevels(games []db.TrainingGame, dayStart time.Time, days int) []int {
	maxima := make([]int, days)
	for _, game := range games {
		gameDay := TrainingDayStart(game.StartedAt)
		gameDate := time.Date(gameDay.Year(), gameDay.Month(), gameDay.Day(), 0, 0, 0, 0, time.UTC)
		startDate := time.Date(dayStart.Year(), dayStart.Month(), dayStart.Day(), 0, 0, 0, 0, time.UTC)
		offset := int(gameDate.Sub(startDate).Hours() / 24)
		if offset >= 0 && offset < len(maxima) && game.Level > maxima[offset] {
			maxima[offset] = game.Level
		}
	}
	return maxima
}

func CurrentTrainingSession(games []db.TrainingGame) []db.TrainingGame {
	if len(games) == 0 {
		return nil
	}
	ordered := append([]db.TrainingGame(nil), games...)
	sort.Slice(ordered, func(i, j int) bool {
		return ordered[i].StartedAt.Before(ordered[j].StartedAt)
	})
	sessionStart := len(ordered) - 1
	for i := len(ordered) - 1; i > 0; i-- {
		gap := ordered[i].StartedAt.Sub(ordered[i-1].FinishedAt)
		if gap < 0 || gap > TrainingGap {
			break
		}
		sessionStart = i - 1
	}
	return ordered[sessionStart:]
}
