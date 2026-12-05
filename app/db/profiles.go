package db

import (
	"encoding/json"
	"fmt"
	"strings"
)

type StoredGameProfile struct {
	Name   string
	Config string
}

func (d *Db) createGameProfilesTable() {
	_, err := d.conn.Exec(`
		CREATE TABLE IF NOT EXISTS game_profiles (
			name TEXT PRIMARY KEY,
			config_json TEXT NOT NULL
		)`)
	if err != nil {
		panic(fmt.Errorf("create game_profiles table: %w", err))
	}
}

func (d *Db) SaveGameProfile(name, config string) error {
	name = strings.TrimSpace(name)
	if name == "" {
		return fmt.Errorf("game profile name must not be empty")
	}
	if !json.Valid([]byte(config)) {
		return fmt.Errorf("game profile %q has invalid JSON configuration", name)
	}
	if d.conn == nil {
		d.setup()
	}
	if _, err := d.conn.Exec(
		`INSERT INTO game_profiles(name, config_json) VALUES (?, ?)`,
		name,
		config,
	); err != nil {
		return fmt.Errorf("save game profile %q: %w", name, err)
	}
	return nil
}

func (d *Db) GetGameProfiles() ([]StoredGameProfile, error) {
	if d.conn == nil {
		d.setup()
	}
	rows, err := d.conn.Query(`SELECT name, config_json FROM game_profiles ORDER BY name`)
	if err != nil {
		return nil, fmt.Errorf("read game profiles: %w", err)
	}
	defer rows.Close()

	profiles := make([]StoredGameProfile, 0)
	for rows.Next() {
		var profile StoredGameProfile
		if err := rows.Scan(&profile.Name, &profile.Config); err != nil {
			return nil, fmt.Errorf("scan game profile: %w", err)
		}
		profiles = append(profiles, profile)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate game profiles: %w", err)
	}
	return profiles, nil
}

func (d *Db) GetProfileNames() ([]string, error) {
	if d.conn == nil {
		d.setup()
	}
	rows, err := d.conn.Query(`
		SELECT name FROM game_profiles
		UNION
		SELECT DISTINCT profile FROM training_games
		ORDER BY name`)
	if err != nil {
		return nil, fmt.Errorf("read profile names: %w", err)
	}
	defer rows.Close()

	names := make([]string, 0)
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			return nil, fmt.Errorf("scan profile name: %w", err)
		}
		names = append(names, name)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate profile names: %w", err)
	}
	return names, nil
}
