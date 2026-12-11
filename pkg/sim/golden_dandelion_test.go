package sim

import (
	"testing"

	"github.com/HUA503/minecraft-go/pkg/inventory"
	"github.com/HUA503/minecraft-go/pkg/world"
)

func TestGoldenDandelionTogglesBabyAgingAndConsumesOnlyInSurvival(t *testing.T) {
	engine := NewEngine()
	player := engine.AddPlayer("age-lock", [16]byte{3}, Vec3{X: 0.5, Y: 65, Z: 0.5})
	player.Inventory.SelectedHotbar = 0
	player.Inventory.Slots[0] = inventory.ItemStack{ItemID: inventory.ItemGoldenDandelion, Count: 2}
	baby := engine.SpawnMob(MobTurtle, Vec3{X: 0.5, Y: 65, Z: 3.5})
	baby.IsBaby = true
	baby.AgeTicks = -24000
	origin := Vec3{X: 0.5, Y: 66, Z: 0.5}
	look := Vec3{Z: 1}

	id, used := engine.UseGoldenDandelionInFront(player.ID, origin, look, 4.5)
	if !used || id != baby.ID || !baby.AgeLocked || baby.AgeTicks != -24000 {
		t.Fatalf("lock interaction id=%d used=%v baby=%+v", id, used, baby)
	}
	if got := player.Inventory.Slots[0].Count; got != 1 {
		t.Fatalf("survival stack after locking = %d, want 1", got)
	}
	baby.TickMob(engine)
	if baby.AgeTicks != -24000 || !baby.IsBaby {
		t.Fatalf("age-locked baby advanced to age %d, baby=%v", baby.AgeTicks, baby.IsBaby)
	}

	if _, used := engine.UseGoldenDandelionInFront(player.ID, origin, look, 4.5); !used || baby.AgeLocked {
		t.Fatalf("resume interaction used=%v baby=%+v", used, baby)
	}
	if got := player.Inventory.Slots[0].Count; got != 0 {
		t.Fatalf("survival stack after resume = %d, want 0", got)
	}
	baby.TickMob(engine)
	if baby.AgeTicks != -23999 || !baby.IsBaby {
		t.Fatalf("unlocked baby age=%d baby=%v, want -23999 and baby", baby.AgeTicks, baby.IsBaby)
	}
	baby.AgeTicks = -1
	baby.TickMob(engine)
	if baby.AgeTicks != 0 || baby.IsBaby {
		t.Fatalf("baby did not mature at age zero: age=%d baby=%v", baby.AgeTicks, baby.IsBaby)
	}
}

func TestGoldenDandelionRejectsAdultsAndDoesNotConsumeCreativeItems(t *testing.T) {
	engine := NewEngine()
	player := engine.AddPlayer("creative-age-lock", [16]byte{4}, Vec3{X: 0.5, Y: 65, Z: 0.5})
	player.GameMode = 1
	player.Inventory.SelectedHotbar = 0
	player.Inventory.Slots[0] = inventory.ItemStack{ItemID: inventory.ItemGoldenDandelion, Count: 1}
	adult := engine.SpawnMob(MobCow, Vec3{X: 0.5, Y: 65, Z: 3.5})
	origin, look := Vec3{X: 0.5, Y: 66, Z: 0.5}, Vec3{Z: 1}
	if id, used := engine.UseGoldenDandelionInFront(player.ID, origin, look, 4.5); used || id != 0 {
		t.Fatalf("adult interaction id=%d used=%v", id, used)
	}
	adult.IsBaby = true
	adult.AgeTicks = -24000
	if id, used := engine.UseGoldenDandelionInFront(player.ID, origin, look, 4.5); !used || id != adult.ID || !adult.AgeLocked {
		t.Fatalf("creative lock interaction id=%d used=%v mob=%+v", id, used, adult)
	}
	if got := player.Inventory.Slots[0].Count; got != 1 {
		t.Fatalf("creative golden dandelion count = %d, want 1", got)
	}
}

func TestGoldenDandelionCannotTargetBabyThroughSolidBlock(t *testing.T) {
	engine := NewEngine()
	player := engine.AddPlayer("blocked-age-lock", [16]byte{6}, Vec3{X: 0.5, Y: 65, Z: 0.5})
	player.Inventory.Slots[0] = inventory.ItemStack{ItemID: inventory.ItemGoldenDandelion, Count: 1}
	baby := engine.SpawnMob(MobTurtle, Vec3{X: 0.5, Y: 65, Z: 3.5})
	baby.IsBaby = true
	baby.AgeTicks = -24000
	if !engine.SetBlockChecked(0, 65, 2, 1) {
		t.Fatal("failed to place line-of-sight blocker")
	}

	id, used := engine.UseGoldenDandelionInFront(player.ID, Vec3{X: 0.5, Y: 66, Z: 0.5}, Vec3{Z: 1}, 4.5)
	if used || id != 0 || baby.AgeLocked {
		t.Fatalf("blocked baby interaction id=%d used=%v mob=%+v", id, used, baby)
	}
	if got := player.Inventory.Slots[0].Count; got != 1 {
		t.Fatalf("blocked interaction consumed golden dandelion: count=%d", got)
	}
}

func TestGoldenDandelionAgeLockPersistsInChunkNBT(t *testing.T) {
	storage, err := world.NewSaveManager(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer storage.Close()
	engine := NewEngine()
	defer engine.CloseStorage()
	if err := engine.SetStorage(storage); err != nil {
		t.Fatal(err)
	}
	engine.LoadGeneratedChunk(world.ChunkPos{}, world.NewChunk(world.ChunkPos{}))
	player := engine.AddPlayer("persist-age-lock", [16]byte{5}, Vec3{X: 0.5, Y: 65, Z: 0.5})
	player.Inventory.Slots[0] = inventory.ItemStack{ItemID: inventory.ItemGoldenDandelion, Count: 1}
	baby := engine.SpawnMob(MobTurtle, Vec3{X: 1.5, Y: 65, Z: 1.5})
	baby.IsBaby, baby.AgeTicks, baby.AgeLocked = true, -17321, true
	if err := engine.SaveAll(); err != nil {
		t.Fatal(err)
	}
	if err := engine.UnloadChunk(world.ChunkPos{}); err != nil {
		t.Fatal(err)
	}
	if _, err := engine.GetChunkInDimensionWithError(0, world.ChunkPos{}); err != nil {
		t.Fatal(err)
	}
	mobs := engine.GetMobs()
	if len(mobs) != 1 || !mobs[0].IsBaby || !mobs[0].AgeLocked || mobs[0].AgeTicks != -17321 {
		t.Fatalf("reloaded baby age state = %+v", mobs)
	}
}
