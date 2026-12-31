package world

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"github.com/HUA503/minecraft-go/pkg/nbt"
)

func TestSaveLevelRefusesToReplaceMalformedBrewingStands(t *testing.T) {
	dir := t.TempDir()
	manager, err := NewSaveManager(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer manager.Close()

	level := &LevelData{Seed: 42, LevelName: "preserve brewing corruption", GameMode: 0}
	if err := manager.SaveLevel(level); err != nil {
		t.Fatal(err)
	}

	path := filepath.Join(dir, "level.dat")
	encoded, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	_, root, err := nbt.ReadGzipped(bytes.NewReader(encoded))
	if err != nil {
		t.Fatal(err)
	}
	data := root.Get("Data").(*nbt.CompoundTag)
	data.Put("MinecraftGoBrewingStands", &nbt.StringTag{Value: "malformed"})
	var malformed bytes.Buffer
	if err := nbt.WriteGzipped(&malformed, "", root); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, malformed.Bytes(), 0o600); err != nil {
		t.Fatal(err)
	}
	preserved := append([]byte(nil), malformed.Bytes()...)

	level.Time = 99
	if err := manager.SaveLevel(level); err == nil {
		t.Fatal("SaveLevel replaced malformed brewing-stand data")
	}
	after, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(after, preserved) {
		t.Fatal("refusing to save modified malformed level.dat")
	}
}
