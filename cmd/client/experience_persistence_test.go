package main

import (
	"testing"

	"github.com/HUA503/minecraft-go/pkg/render"
	"github.com/HUA503/minecraft-go/pkg/sim"
)

func TestSnapshotLevelDataIncludesPlayerExperience(t *testing.T) {
	client := &Client{
		engine:       sim.NewEngine(),
		player:       &sim.PlayerEntity{Level: 24, ExpTotal: 37, ExperienceTotal: 865},
		camera:       render.NewCamera(0, 0, 0),
		advancements: make(map[string]bool),
	}
	level := client.snapshotLevelData()
	if level == nil || level.Player == nil {
		t.Fatal("snapshotLevelData returned no player data")
	}
	if level.Player.ExperienceLevel != 24 || level.Player.ExperiencePoints != 37 || level.Player.ExperienceTotal != 865 {
		t.Fatalf("snapshot XP = level %d, bar %d, total %d; want 24, 37, 865", level.Player.ExperienceLevel, level.Player.ExperiencePoints, level.Player.ExperienceTotal)
	}
}
