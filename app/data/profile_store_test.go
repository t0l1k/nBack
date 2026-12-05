package data

import (
	"encoding/json"
	"testing"

	"github.com/t0l1k/nBack/app/game"
)

func TestDecodeGameConfPreservesSettingTypes(t *testing.T) {
	original := game.DefaultSettings()
	original.Set(game.DefaultLevel, 4)
	original.Set(game.Modals, game.Pos+game.Ari)
	original.Set(game.MoveTime, 2.5)
	original.Set(game.ShowGrid, false)
	encoded, err := json.Marshal(original)
	if err != nil {
		t.Fatal(err)
	}

	decoded, err := decodeGameConf(string(encoded))
	if err != nil {
		t.Fatal(err)
	}
	if got := decoded.Get(game.DefaultLevel); got != 4 {
		t.Fatalf("default level = %#v, want int(4)", got)
	}
	if got := decoded.Get(game.Modals); got != game.Pos+game.Ari {
		t.Fatalf("modalities = %#v, want %q", got, game.Pos+game.Ari)
	}
	if got := decoded.Get(game.MoveTime); got != 2.5 {
		t.Fatalf("move time = %#v, want float64(2.5)", got)
	}
	if got := decoded.Get(game.ShowGrid); got != false {
		t.Fatalf("show grid = %#v, want false", got)
	}
	if got := decoded.Get(game.Trials); got != 10 {
		t.Fatalf("defaulted trials = %#v, want int(10)", got)
	}
}
