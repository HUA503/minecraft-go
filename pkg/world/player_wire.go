package world

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

// EncodePlayerSaveData encodes one validated player snapshot using the same
// gzip NBT format as the persistent player save. The temporary storage keeps
// the wire representation byte-for-byte aligned with the world save codec.
func EncodePlayerSaveData(player *PlayerSaveData) ([]byte, error) {
	if player == nil {
		return nil, fmt.Errorf("cannot encode nil player data")
	}
	dir, err := os.MkdirTemp("", "minecraft-go-player-snapshot-")
	if err != nil {
		return nil, fmt.Errorf("create player snapshot storage: %w", err)
	}
	defer os.RemoveAll(dir)
	manager, err := NewSaveManager(dir)
	if err != nil {
		return nil, fmt.Errorf("open player snapshot storage: %w", err)
	}
	saveErr := manager.SaveLevel(&LevelData{LevelName: "Player Snapshot", Player: player})
	closeErr := manager.Close()
	if saveErr != nil || closeErr != nil {
		return nil, errors.Join(saveErr, closeErr)
	}
	encoded, err := os.ReadFile(filepath.Join(dir, "level.dat"))
	if err != nil {
		return nil, fmt.Errorf("read encoded player snapshot: %w", err)
	}
	return encoded, nil
}

// DecodePlayerSaveData decodes a gzip NBT snapshot created by
// EncodePlayerSaveData or read from a project player-data file.
func DecodePlayerSaveData(encoded []byte) (*PlayerSaveData, error) {
	if len(encoded) == 0 {
		return nil, fmt.Errorf("empty player snapshot")
	}
	data, err := decodeLevelData(encoded)
	if err != nil {
		return nil, fmt.Errorf("decode player snapshot: %w", err)
	}
	if data.Player == nil {
		return nil, fmt.Errorf("player snapshot has no Player compound")
	}
	return data.Player, nil
}

// ValidateEncodedPlayerSaveData checks a wire snapshot without exposing the
// internal level.dat decoder to the protocol package.
func ValidateEncodedPlayerSaveData(encoded []byte) error {
	if _, err := DecodePlayerSaveData(bytes.Clone(encoded)); err != nil {
		return err
	}
	return nil
}
