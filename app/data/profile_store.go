package data

import (
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"

	"github.com/t0l1k/nBack/app/db"
	"github.com/t0l1k/nBack/app/game"
)

func (p GameProfiles) SaveProfile(name string, conf *game.GameConf) error {
	name = strings.TrimSpace(name)
	if name == "" {
		return fmt.Errorf("game profile name must not be empty")
	}
	if conf == nil {
		return fmt.Errorf("game profile %q has no configuration", name)
	}
	if len(*conf) == 0 {
		return fmt.Errorf("game profile %q has an empty configuration", name)
	}
	encoded, err := json.Marshal(conf)
	if err != nil {
		return fmt.Errorf("encode game profile %q: %w", name, err)
	}
	if err := db.GetDb().SaveGameProfile(name, string(encoded)); err != nil {
		return err
	}
	return nil
}

func (p GameProfiles) LoadSavedProfiles() error {
	storedProfiles, err := db.GetDb().GetGameProfiles()
	if err != nil {
		return err
	}
	var loadErrors []error
	for _, stored := range storedProfiles {
		if _, exists := p[stored.Name]; exists {
			continue
		}
		conf, err := decodeGameConf(stored.Config)
		if err != nil {
			loadErrors = append(loadErrors, fmt.Errorf("load profile %q: %w", stored.Name, err))
			continue
		}
		p.AddGameProfile(stored.Name, conf)
	}
	return errors.Join(loadErrors...)
}

func decodeGameConf(encoded string) (*game.GameConf, error) {
	var values map[string]json.RawMessage
	if err := json.Unmarshal([]byte(encoded), &values); err != nil {
		return nil, fmt.Errorf("decode configuration: %w", err)
	}
	if values == nil {
		return nil, fmt.Errorf("decode configuration: expected an object")
	}
	conf := game.DefaultSettings()
	for rawKey, rawValue := range values {
		keyValue, err := strconv.Atoi(rawKey)
		if err != nil {
			return nil, fmt.Errorf("invalid configuration key %q: %w", rawKey, err)
		}
		key := game.GameConfValue(keyValue)
		if key < game.DefaultLevel || key > game.ChechIn {
			continue
		}
		switch key {
		case game.Modals:
			var value game.ModalType
			if err := json.Unmarshal(rawValue, &value); err != nil {
				return nil, fmt.Errorf("decode modality setting: %w", err)
			}
			conf.Set(key, value)
		case game.MoveTime, game.ShowCellPercent:
			var value float64
			if err := json.Unmarshal(rawValue, &value); err != nil {
				return nil, fmt.Errorf("decode decimal setting %d: %w", key, err)
			}
			conf.Set(key, value)
		case game.ShowGrid, game.UseCenterCell, game.ShowCrossHair, game.ResetOnFirstWrong,
			game.UseAddSub, game.UseMulDiv, game.ShowGameLabel, game.ChechIn:
			var value bool
			if err := json.Unmarshal(rawValue, &value); err != nil {
				return nil, fmt.Errorf("decode boolean setting %d: %w", key, err)
			}
			conf.Set(key, value)
		default:
			var value int
			if err := json.Unmarshal(rawValue, &value); err != nil {
				return nil, fmt.Errorf("decode integer setting %d: %w", key, err)
			}
			conf.Set(key, value)
		}
	}
	return conf, nil
}
