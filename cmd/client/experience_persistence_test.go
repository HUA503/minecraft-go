package main

import (
	"testing"

	"github.com/HUA503/minecraft-go/pkg/render"
	"github.com/HUA503/minecraft-go/pkg/sim"
	"github.com/HUA503/minecraft-go/pkg/world"
)

func TestSnapshotLevelDataIncludesPlayerExperience(t *testing.T) {
	client := &Client{
		engine:       sim.NewEngine(),
		player:       &sim.PlayerEntity{Level: 24, ExpTotal: 37, ExperienceTotal: 865},
		camera:       render.NewCamera(0, 0, 0),
		advancements: make(map[string]bool),
	}
	level, err := client.snapshotLevelData()
	if err != nil {
		t.Fatalf("snapshot level data: %v", err)
	}
	if level == nil || level.Player == nil {
		t.Fatal("snapshotLevelData returned no player data")
	}
	if level.Player.ExperienceLevel != 24 || level.Player.ExperiencePoints != 37 || level.Player.ExperienceTotal != 865 {
		t.Fatalf("snapshot XP = level %d, bar %d, total %d; want 24, 37, 865", level.Player.ExperienceLevel, level.Player.ExperiencePoints, level.Player.ExperienceTotal)
	}
}

func TestSaveAndQuitPersistsPlayerExperience(t *testing.T) {
	dir := t.TempDir()
	storage, err := world.NewSaveManager(dir)
	if err != nil {
		t.Fatalf("create save manager: %v", err)
	}
	engine := sim.NewEngine()
	defer engine.CloseStorage()
	if err := engine.SetStorage(storage); err != nil {
		t.Fatalf("configure engine storage: %v", err)
	}
	player := engine.AddPlayer("experience-quit", [16]byte{}, sim.Vec3{X: 1, Y: 64, Z: 2})
	player.Level = 24
	player.ExpTotal = 37
	player.ExperienceTotal = 865
	client := &Client{
		engine:           engine,
		player:           player,
		camera:           render.NewCamera(1, 65.62, 2),
		saveMgr:          storage,
		currentWorldName: "experience quit",
	}
	if err := client.SaveAndQuitToTitle(); err != nil {
		t.Fatalf("save and quit: %v", err)
	}

	reopened, err := world.NewSaveManager(dir)
	if err != nil {
		t.Fatalf("reopen save manager: %v", err)
	}
	defer reopened.Close()
	level, err := reopened.LoadLevel()
	if err != nil {
		t.Fatalf("load saved level: %v", err)
	}
	if level.Player == nil {
		t.Fatal("saved level has no player")
	}
	if level.Player.ExperienceLevel != 24 || level.Player.ExperiencePoints != 37 || level.Player.ExperienceTotal != 865 {
		t.Fatalf("saved XP = level %d, bar %d, total %d; want 24, 37, 865", level.Player.ExperienceLevel, level.Player.ExperiencePoints, level.Player.ExperienceTotal)
	}
}
