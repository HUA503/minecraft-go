package main

import (
	"path/filepath"
	"testing"

	"github.com/HUA503/minecraft-go/pkg/inventory"
)

func TestSingleplayerWorldStartupSaveAndReloadRoundTrip(t *testing.T) {
	root := t.TempDir()
	t.Chdir(root)
	setTestUserConfigDir(t, filepath.Join(root, "config"))

	const seed int64 = 0x5A17C0DE
	client := NewClient("", "PersistenceTester", false, 640, 480)
	client.isLocal = true
	client.newWorldAllowCommands = true
	t.Cleanup(func() {
		if client.engine != nil {
			if err := client.SaveAndQuitToTitle(); err != nil {
				t.Errorf("save and close first test world: %v", err)
			}
		}
	})
	client.StartSingleplayerWorld("lifecycle", true, seed, "Lifecycle", 1)
	if client.engine == nil || client.saveMgr == nil || client.player == nil || client.screenState != ScreenPlaying {
		t.Fatal("new singleplayer world did not reach the playing state")
	}
	client.waitForChunkStreamIdle()
	for tick := 0; tick < 100; tick++ {
		client.MoveRelative(0.6, 0.2)
		client.AdvanceSimulation(0.05)
		if client.simulationTickFailed.Load() {
			t.Fatalf("singleplayer simulation failed during headless soak at tick %d", tick)
		}
		if tick%20 == 0 {
			client.EnsureChunksAroundPlayer(client.player.Position.X, client.player.Position.Z, 3)
			client.waitForChunkStreamIdle()
			client.RenderFrame()
		}
	}

	client.engine.SetWorldClock(123456, 9876)
	client.player.Position.X = 1.5
	client.player.Position.Y = 70.25
	client.player.Position.Z = -2.5
	client.player.Health = 12.5
	client.player.Hunger = 13
	client.player.Saturation = 4.25
	client.player.Level = 7
	client.player.ExpTotal = 11
	client.player.ExperienceTotal = 203
	client.player.Inventory.Slots[0] = inventory.ItemStack{ItemID: inventory.ItemDiamondSword, Count: 1, Damage: 9}
	client.camera.Yaw = 137.5
	client.camera.Pitch = -22.25
	client.advancements["minecraft:adventure/kill_a_mob"] = true
	if !client.engine.SetBlockChecked(1, 100, -3, inventory.ItemDiamondBlock) {
		t.Fatal("could not place persistence sentinel block in the loaded spawn chunk")
	}

	worldPath := client.currentWorldDir
	if err := client.SaveAndQuitToTitle(); err != nil {
		t.Fatalf("save and quit first session: %v", err)
	}
	if client.engine != nil || client.saveMgr != nil || client.player != nil {
		t.Fatal("successful save and quit retained the old world session")
	}
	resolvedWorldPath, err := filepath.Abs(worldPath)
	if err != nil {
		t.Fatalf("resolve test world path %q: %v", worldPath, err)
	}
	if want := filepath.Join(root, "saves", "lifecycle"); resolvedWorldPath != want {
		t.Fatalf("world path = %q, want isolated test world %q", resolvedWorldPath, want)
	}

	reloaded := NewClient("", "PersistenceTester", false, 640, 480)
	reloaded.isLocal = true
	t.Cleanup(func() {
		if reloaded.engine != nil {
			if err := reloaded.SaveAndQuitToTitle(); err != nil {
				t.Errorf("save and close reloaded test world: %v", err)
			}
		}
	})
	reloaded.StartSingleplayerWorld("lifecycle", false, 0, "", 0)
	if reloaded.engine == nil || reloaded.saveMgr == nil || reloaded.player == nil || reloaded.screenState != ScreenPlaying {
		t.Fatal("saved singleplayer world did not reload into the playing state")
	}
	reloaded.waitForChunkStreamIdle()
	if got := reloaded.genOverworld.Seed; got != seed {
		t.Errorf("reloaded seed = %d, want %d", got, seed)
	}
	if !reloaded.isCreative {
		t.Error("reloaded creative world lost its game mode")
	}
	if !reloaded.allowCommands {
		t.Error("reloaded world lost its allow-commands setting")
	}
	ticks, dayTime := reloaded.engine.GetWorldClock()
	if ticks != 123456 || dayTime != 9876 {
		t.Errorf("reloaded world clock = ticks=%d dayTime=%d, want 123456/9876", ticks, dayTime)
	}
	if got := reloaded.player.Position; got.X != 1.5 || got.Y != 70.25 || got.Z != -2.5 {
		t.Errorf("reloaded player position = %+v, want (1.5, 70.25, -2.5)", got)
	}
	if reloaded.player.Health != 12.5 || reloaded.player.Hunger != 13 || reloaded.player.Saturation != 4.25 {
		t.Errorf("reloaded player status = health %.2f hunger %d saturation %.2f", reloaded.player.Health, reloaded.player.Hunger, reloaded.player.Saturation)
	}
	if reloaded.player.Level != 7 || reloaded.player.ExpTotal != 11 || reloaded.player.ExperienceTotal != 203 {
		t.Errorf("reloaded XP = level %d bar %d total %d", reloaded.player.Level, reloaded.player.ExpTotal, reloaded.player.ExperienceTotal)
	}
	if got := reloaded.player.Inventory.Slots[0]; got.ItemID != inventory.ItemDiamondSword || got.Count != 1 || got.Damage != 9 {
		t.Errorf("reloaded hotbar item = %+v, want diamond sword count=1 damage=9", got)
	}
	if reloaded.camera.Yaw != 137.5 || reloaded.camera.Pitch != -22.25 {
		t.Errorf("reloaded camera rotation = yaw %.2f pitch %.2f", reloaded.camera.Yaw, reloaded.camera.Pitch)
	}
	if !reloaded.advancements["minecraft:adventure/kill_a_mob"] {
		t.Error("reloaded advancement state lost minecraft:adventure/kill_a_mob")
	}
	if got := reloaded.engine.GetBlock(1, 100, -3); got != inventory.ItemDiamondBlock {
		t.Errorf("reloaded chunk sentinel block = %d, want %d", got, inventory.ItemDiamondBlock)
	}
}
