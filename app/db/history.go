package db

import (
	"fmt"
	"time"
)

type TrainingGame struct {
	ID         int64
	Profile    string
	StartedAt  time.Time
	FinishedAt time.Time
	Mode       string
	Level      int
	Score      int
	Percent    int
	Moves      int
	TotalMoves int
}

func (d *Db) createTrainingGamesTable() {
	_, err := d.conn.Exec(`
		CREATE TABLE IF NOT EXISTS training_games (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			profile TEXT NOT NULL,
			started_at INTEGER NOT NULL,
			finished_at INTEGER NOT NULL,
			mode TEXT NOT NULL,
			level INTEGER NOT NULL,
			score INTEGER NOT NULL,
			percent INTEGER NOT NULL,
			moves INTEGER NOT NULL,
			total_moves INTEGER NOT NULL
		)`)
	if err != nil {
		panic(fmt.Errorf("create training_games table: %w", err))
	}
	if _, err := d.conn.Exec(`CREATE INDEX IF NOT EXISTS idx_training_games_started_at ON training_games(started_at)`); err != nil {
		panic(fmt.Errorf("index training_games by start time: %w", err))
	}
}

func (d *Db) SaveTrainingGame(game TrainingGame) error {
	if game.Profile == "" {
		return fmt.Errorf("training game profile must not be empty")
	}
	if game.StartedAt.IsZero() || game.FinishedAt.IsZero() || game.FinishedAt.Before(game.StartedAt) {
		return fmt.Errorf("training game must have a valid start and finish time")
	}
	if game.Level < 1 {
		return fmt.Errorf("training game level must be positive")
	}
	if d.conn == nil {
		d.setup()
	}
	_, err := d.conn.Exec(`
		INSERT INTO training_games
			(profile, started_at, finished_at, mode, level, score, percent, moves, total_moves)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		game.Profile,
		game.StartedAt.UnixMilli(),
		game.FinishedAt.UnixMilli(),
		game.Mode,
		game.Level,
		game.Score,
		game.Percent,
		game.Moves,
		game.TotalMoves,
	)
	if err != nil {
		return fmt.Errorf("save training game: %w", err)
	}
	return nil
}

func (d *Db) GetTrainingGames(from, to time.Time) ([]TrainingGame, error) {
	return d.getTrainingGames("", from, to)
}

func (d *Db) GetTrainingGamesForProfile(profile string, from, to time.Time) ([]TrainingGame, error) {
	if profile == "" {
		return nil, fmt.Errorf("training history profile must not be empty")
	}
	return d.getTrainingGames(profile, from, to)
}

func (d *Db) getTrainingGames(profile string, from, to time.Time) ([]TrainingGame, error) {
	if !to.After(from) {
		return nil, fmt.Errorf("history range end must be after start")
	}
	if d.conn == nil {
		d.setup()
	}
	query := `
		SELECT id, profile, started_at, finished_at, mode, level, score, percent, moves, total_moves
		FROM training_games
		WHERE started_at >= ? AND started_at < ?`
	args := []interface{}{from.UnixMilli(), to.UnixMilli()}
	if profile != "" {
		query += ` AND profile = ?`
		args = append(args, profile)
	}
	query += ` ORDER BY started_at, id`
	rows, err := d.conn.Query(query, args...)
	if err != nil {
		return nil, fmt.Errorf("read training history: %w", err)
	}
	defer rows.Close()

	games := make([]TrainingGame, 0)
	for rows.Next() {
		var game TrainingGame
		var startedAt, finishedAt int64
		if err := rows.Scan(
			&game.ID,
			&game.Profile,
			&startedAt,
			&finishedAt,
			&game.Mode,
			&game.Level,
			&game.Score,
			&game.Percent,
			&game.Moves,
			&game.TotalMoves,
		); err != nil {
			return nil, fmt.Errorf("scan training history: %w", err)
		}
		game.StartedAt = time.UnixMilli(startedAt).In(from.Location())
		game.FinishedAt = time.UnixMilli(finishedAt).In(from.Location())
		games = append(games, game)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate training history: %w", err)
	}
	return games, nil
}
