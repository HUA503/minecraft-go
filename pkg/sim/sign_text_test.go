package sim

import (
	"strings"
	"testing"

	"github.com/HUA503/minecraft-go/pkg/inventory"
	"github.com/HUA503/minecraft-go/pkg/nbt"
	"github.com/HUA503/minecraft-go/pkg/world"
)

func TestSignTextPersistsBothSidesAcrossChunkReload(t *testing.T) {
	pos := world.BlockPos{X: 4, Y: 70, Z: -3}
	chunkPos := pos.ToChunkPos()
	engine := NewEngine()
	engine.SetBlock(pos.X, pos.Y, pos.Z, inventory.SignBlockState(inventory.FirstSignItem, 0, 0, false, false))
	front := []string{"Hello, 世界", "line 2", "", `quote "`}
	back := []string{"Back side", "two", "three", "four"}
	if err := engine.SetSignText(pos, false, front); err != nil {
		t.Fatal(err)
	}
	if err := engine.SetSignText(pos, true, back); err != nil {
		t.Fatal(err)
	}

	chunk := engine.World[chunkPos]
	serialized := chunk.ToNBT()
	reloaded, err := world.ChunkFromNBT(serialized)
	if err != nil {
		t.Fatalf("reload chunk NBT: %v", err)
	}
	restoredEngine := NewEngine()
	restoredEngine.LoadChunk(chunkPos, reloaded)
	gotFront, err := restoredEngine.SignText(pos, false)
	if err != nil {
		t.Fatal(err)
	}
	gotBack, err := restoredEngine.SignText(pos, true)
	if err != nil {
		t.Fatal(err)
	}
	for index := range front {
		if gotFront[index] != front[index] || gotBack[index] != back[index] {
			t.Fatalf("sign line %d changed after reload: front=%q back=%q", index, gotFront[index], gotBack[index])
		}
	}
	snapshots, err := restoredEngine.SignSnapshotsInChunks(0, []world.ChunkPos{chunkPos})
	if err != nil {
		t.Fatal(err)
	}
	if len(snapshots) != 1 || snapshots[0].Position != pos || snapshots[0].Front != [4]string{"Hello, 世界", "line 2", "", `quote "`} || snapshots[0].Back != [4]string{"Back side", "two", "three", "four"} || snapshots[0].FrontColor != "black" || snapshots[0].FrontGlowing {
		t.Fatalf("render snapshot did not preserve sign text: %+v", snapshots)
	}
}

func TestUseSignInkValidatesHeldItemConsumesAndChangesRequestedSide(t *testing.T) {
	engine := NewEngine()
	pos := world.BlockPos{X: 2, Y: 70, Z: 2}
	engine.SetBlock(pos.X, pos.Y, pos.Z, inventory.SignBlockState(inventory.FirstSignItem, 0, 0, false, false))
	player := engine.AddPlayer("sign-ink", [16]byte{3}, Vec3{X: 2.5, Y: 70, Z: 2.5})
	glowInk, ok := inventory.ItemIDByRegistryName("minecraft:glow_ink_sac")
	if !ok {
		t.Fatal("glow ink sac item missing")
	}
	ink, ok := inventory.ItemIDByRegistryName("minecraft:ink_sac")
	if !ok {
		t.Fatal("ink sac item missing")
	}
	player.Inventory.Slots[player.Inventory.SelectedHotbar] = inventory.ItemStack{ItemID: glowInk, Count: 2}
	if engine.UseSignInk(player.ID, pos, true, false) {
		t.Fatal("accepted glow ink as a request to remove glow")
	}
	if player.Inventory.Slots[player.Inventory.SelectedHotbar].Count != 2 {
		t.Fatal("rejected item use consumed inventory")
	}
	if !engine.UseSignInk(player.ID, pos, true, true) {
		t.Fatal("glow ink did not light the sign back side")
	}
	if player.Inventory.Slots[player.Inventory.SelectedHotbar].Count != 1 {
		t.Fatal("glow ink use did not consume one item")
	}
	snapshots, err := engine.SignSnapshotsInChunks(0, []world.ChunkPos{pos.ToChunkPos()})
	if err != nil || len(snapshots) != 1 || !snapshots[0].BackGlowing || snapshots[0].FrontGlowing {
		t.Fatalf("unexpected sign glow snapshot: %+v err=%v", snapshots, err)
	}
	player.Inventory.Slots[player.Inventory.SelectedHotbar] = inventory.ItemStack{ItemID: ink, Count: 1}
	if !engine.UseSignInk(player.ID, pos, true, false) {
		t.Fatal("ink sac did not clear sign glow")
	}
	snapshots, err = engine.SignSnapshotsInChunks(0, []world.ChunkPos{pos.ToChunkPos()})
	if err != nil || len(snapshots) != 1 || snapshots[0].BackGlowing {
		t.Fatalf("sign glow did not clear: %+v err=%v", snapshots, err)
	}
}

func TestSignGlowUpdatesOneFaceAndPreservesTextColorAndOtherFace(t *testing.T) {
	pos := world.BlockPos{X: 2, Y: 66, Z: 3}
	engine := NewEngine()
	engine.SetBlock(pos.X, pos.Y, pos.Z, inventory.SignBlockState(inventory.FirstSignItem, 0, 0, false, false))
	if err := engine.SetSignText(pos, false, []string{"Front"}); err != nil {
		t.Fatal(err)
	}
	if err := engine.SetSignText(pos, true, []string{"Back"}); err != nil {
		t.Fatal(err)
	}
	if err := engine.SetSignGlowingInDimension(0, pos, false, true); err != nil {
		t.Fatal(err)
	}
	snapshots, err := engine.SignSnapshotsInChunks(0, []world.ChunkPos{pos.ToChunkPos()})
	if err != nil || len(snapshots) != 1 {
		t.Fatalf("sign snapshots=%+v err=%v", snapshots, err)
	}
	got := snapshots[0]
	if got.Front[0] != "Front" || got.Back[0] != "Back" || got.FrontColor != "black" || !got.FrontGlowing || got.BackGlowing {
		t.Fatalf("glowing front changed unrelated sign data: %+v", got)
	}
	if err := engine.SetSignGlowingInDimension(0, pos, false, false); err != nil {
		t.Fatal(err)
	}
	snapshots, err = engine.SignSnapshotsInChunks(0, []world.ChunkPos{pos.ToChunkPos()})
	if err != nil || len(snapshots) != 1 || snapshots[0].FrontGlowing {
		t.Fatalf("cleared sign glow snapshots=%+v err=%v", snapshots, err)
	}
}

func TestSignTextRejectsInvalidUpdatesWithoutChangingStoredText(t *testing.T) {
	pos := world.BlockPos{X: 0, Y: 64, Z: 0}
	engine := NewEngine()
	engine.SetBlock(pos.X, pos.Y, pos.Z, inventory.SignBlockState(inventory.FirstSignItem, 0, 0, false, false))
	if err := engine.SetSignText(pos, false, []string{"stable"}); err != nil {
		t.Fatal(err)
	}
	if err := engine.SetSignText(pos, false, []string{"1", "2", "3", "4", "5"}); err == nil {
		t.Fatal("expected five-line update to be rejected")
	}
	if err := engine.SetSignText(pos, false, []string{strings.Repeat("x", signLineLimit+1)}); err == nil {
		t.Fatal("expected overlong line to be rejected")
	}
	got, err := engine.SignText(pos, false)
	if err != nil {
		t.Fatal(err)
	}
	if got[0] != "stable" {
		t.Fatalf("rejected update changed text to %q", got[0])
	}
}

func TestRemovingSignAlsoRemovesItsBlockEntity(t *testing.T) {
	pos := world.BlockPos{X: 1, Y: 65, Z: 1}
	engine := NewEngine()
	engine.SetBlock(pos.X, pos.Y, pos.Z, inventory.SignBlockState(inventory.FirstSignItem, 0, 0, false, false))
	if err := engine.SetSignText(pos, false, []string{"remove me"}); err != nil {
		t.Fatal(err)
	}
	engine.SetBlock(pos.X, pos.Y, pos.Z, inventory.ItemAir)
	chunk := engine.World[pos.ToChunkPos()]
	entities, err := chunk.BlockEntities()
	if err != nil {
		t.Fatal(err)
	}
	if len(entities) != 0 {
		t.Fatalf("sign block entity remained after block removal: %d entries", len(entities))
	}
}

func TestPlacingSignCreatesEmptyVanillaBlockEntity(t *testing.T) {
	pos := world.BlockPos{X: -2, Y: 80, Z: 5}
	engine := NewEngine()
	engine.SetBlock(pos.X, pos.Y, pos.Z, inventory.SignBlockState(inventory.FirstSignItem, 0, 0, false, false))
	entities, err := engine.World[pos.ToChunkPos()].BlockEntities()
	if err != nil {
		t.Fatal(err)
	}
	if len(entities) != 1 || entities[0].GetString("id") != "minecraft:sign" {
		t.Fatalf("placing a sign should create one minecraft:sign block entity; got %#v", entities)
	}
	for _, side := range []string{"front_text", "back_text"} {
		lines, err := parseSignMessages(entities[0].Get(side))
		if err != nil {
			t.Fatalf("parse blank %s: %v", side, err)
		}
		if lines != ([4]string{}) {
			t.Fatalf("new sign %s is not empty: %q", side, lines)
		}
	}
}

func TestEditingSignPreservesSideStyleAndUnknownBlockEntityData(t *testing.T) {
	pos := world.BlockPos{X: 2, Y: 66, Z: 3}
	engine := NewEngine()
	engine.SetBlock(pos.X, pos.Y, pos.Z, inventory.SignBlockState(inventory.FirstSignItem, 0, 0, false, false))
	chunk := engine.World[pos.ToChunkPos()]
	entities, err := chunk.BlockEntities()
	if err != nil || len(entities) != 1 {
		t.Fatalf("read newly placed sign: entities=%d err=%v", len(entities), err)
	}
	front, ok := entities[0].Get("front_text").(*nbt.CompoundTag)
	if !ok {
		t.Fatal("new sign has no front_text compound")
	}
	front.Put("color", &nbt.StringTag{Value: "red"})
	front.Put("has_glowing_text", &nbt.ByteTag{Value: 1})
	front.Put("custom_extension", &nbt.StringTag{Value: "retain"})
	if err := chunk.SetBlockEntities(entities); err != nil {
		t.Fatal(err)
	}
	if err := engine.SetSignText(pos, false, []string{"styled"}); err != nil {
		t.Fatal(err)
	}
	entities, err = chunk.BlockEntities()
	if err != nil {
		t.Fatal(err)
	}
	front, ok = entities[0].Get("front_text").(*nbt.CompoundTag)
	if !ok || front.GetString("color") != "red" || front.GetByte("has_glowing_text") != 1 || front.GetString("custom_extension") != "retain" {
		t.Fatalf("editing text discarded sign side metadata: %#v", front)
	}
	lines, err := parseSignMessages(front)
	if err != nil || lines[0] != "styled" {
		t.Fatalf("updated sign messages = %q, err=%v", lines, err)
	}
	snapshots, err := engine.SignSnapshotsInChunks(0, []world.ChunkPos{pos.ToChunkPos()})
	if err != nil || len(snapshots) != 1 || snapshots[0].FrontColor != "red" || !snapshots[0].FrontGlowing {
		t.Fatalf("renderer snapshot lost sign style: snapshots=%+v err=%v", snapshots, err)
	}
}
