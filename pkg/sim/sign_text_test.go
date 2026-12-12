package sim

import (
	"strings"
	"testing"

	"github.com/HUA503/minecraft-go/pkg/inventory"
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
	if len(snapshots) != 1 || snapshots[0].Position != pos || snapshots[0].Front != [4]string{"Hello, 世界", "line 2", "", `quote "`} || snapshots[0].Back != [4]string{"Back side", "two", "three", "four"} {
		t.Fatalf("render snapshot did not preserve sign text: %+v", snapshots)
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
