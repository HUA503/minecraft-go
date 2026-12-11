package main

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/HUA503/minecraft-go/pkg/render"
	"github.com/HUA503/minecraft-go/pkg/sim"
	"github.com/HUA503/minecraft-go/pkg/world"
)

func TestSaveAndQuitRetainsWorldAfterDiskFailureAndCanRetry(t *testing.T) {
	for _, failurePoint := range []string{"chunk", "level"} {
		t.Run(failurePoint, func(t *testing.T) {
			root := t.TempDir()
			setTestUserConfigDir(t, root)

			storage, err := world.NewSaveManager(root)
			if err != nil {
				t.Fatalf("create save manager: %v", err)
			}
			engine := sim.NewEngine()
			defer engine.CloseStorage()
			if err := engine.SetStorage(storage); err != nil {
				t.Fatalf("configure engine storage: %v", err)
			}
			chunkPos := world.ChunkPos{}
			chunk := world.NewChunk(chunkPos)
			chunk.SetBlock(0, 64, 0, 1)
			engine.LoadGeneratedChunk(chunkPos, chunk)
			player := engine.AddPlayer("save-retry", [16]byte{}, sim.Vec3{X: 0.5, Y: 64, Z: 0.5})
			engine.SetPaused(true)

			obstruction := filepath.Join(root, "region", "r.0.0.mca")
			if failurePoint == "chunk" {
				if err := os.Mkdir(obstruction, 0755); err != nil {
					t.Fatalf("create region write obstruction: %v", err)
				}
			} else if err := os.Mkdir(filepath.Join(root, "level.dat"), 0755); err != nil {
				t.Fatalf("create level write obstruction: %v", err)
			}

			client := &Client{
				engine:           engine,
				player:           player,
				camera:           render.NewCamera(0.5, 65.62, 0.5),
				saveMgr:          storage,
				currentWorldName: "save retry",
				screenState:      ScreenPlaying,
			}
			if err := client.SaveAndQuitToTitle(); err == nil {
				t.Fatal("save unexpectedly succeeded while the target path was a directory")
			}
			if client.engine != engine || client.saveMgr != storage || client.player != player {
				t.Fatal("failed save discarded the active world or its storage manager")
			}
			if client.screenState != ScreenPlaying || !client.quitSaveFailed.Load() {
				t.Fatal("failed save did not keep the player in the world with an error state")
			}
			if !engine.IsPaused || engine.GetBlock(0, 64, 0) != 1 {
				t.Fatal("failed save did not preserve the paused world data")
			}

			if failurePoint == "chunk" {
				if err := os.RemoveAll(obstruction); err != nil {
					t.Fatalf("remove region write obstruction: %v", err)
				}
			} else if err := os.RemoveAll(filepath.Join(root, "level.dat")); err != nil {
				t.Fatalf("remove level write obstruction: %v", err)
			}

			if err := client.SaveAndQuitToTitle(); err != nil {
				t.Fatalf("retry save after fixing disk path: %v", err)
			}
			if client.engine != nil || client.saveMgr != nil || client.player != nil || client.screenState != ScreenTitle {
				t.Fatal("successful retry did not finish returning to the title screen")
			}
			if client.quitSaveFailed.Load() {
				t.Fatal("successful retry left a stale save failure state")
			}
		})
	}
}
