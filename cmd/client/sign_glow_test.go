package main

import (
	"testing"

	"github.com/HUA503/minecraft-go/pkg/inventory"
	"github.com/HUA503/minecraft-go/pkg/sim"
	"github.com/HUA503/minecraft-go/pkg/world"
)

func TestLocalGlowInkSacLightsSignAndInkSacClearsIt(t *testing.T) {
	engine := sim.NewEngine()
	pos := world.BlockPos{X: 2, Y: 64, Z: 2}
	engine.SetBlock(pos.X, pos.Y, pos.Z, inventory.SignBlockState(inventory.FirstSignItem, 0, 0, false, false))
	if err := engine.SetSignText(pos, false, []string{"Hello"}); err != nil {
		t.Fatal(err)
	}
	player := engine.AddPlayer("sign writer", [16]byte{44}, sim.Vec3{X: 2.5, Y: 64, Z: 3.5})
	glowInk, ok := inventory.ItemIDByRegistryName("minecraft:glow_ink_sac")
	if !ok {
		t.Fatal("glow ink sac is missing from the item registry")
	}
	ink, ok := inventory.ItemIDByRegistryName("minecraft:ink_sac")
	if !ok {
		t.Fatal("ink sac is missing from the item registry")
	}
	player.Inventory.Slots[0] = inventory.ItemStack{ItemID: glowInk, Count: 1}
	client := &Client{isLocal: true, engine: engine, player: player, hasTarget: true, targetedPos: pos, advancements: make(map[string]bool)}
	client.UpdateRightClick(true, .016)
	if player.Inventory.Slots[0].Count != 0 {
		t.Fatal("glow ink sac was not consumed")
	}
	if !client.advancements["minecraft:husbandry/make_a_sign_glow"] {
		t.Fatal("glowing a sign did not unlock Make a Sign Glow")
	}
	signs, err := engine.SignSnapshotsInChunks(0, []world.ChunkPos{pos.ToChunkPos()})
	if err != nil || len(signs) != 1 || !signs[0].FrontGlowing || signs[0].Front[0] != "Hello" {
		t.Fatalf("glowing sign=%+v err=%v", signs, err)
	}

	player.Inventory.Slots[0] = inventory.ItemStack{ItemID: ink, Count: 1}
	client.placeCooldown = 0
	client.UpdateRightClick(true, .016)
	if player.Inventory.Slots[0].Count != 0 {
		t.Fatal("ink sac was not consumed")
	}
	signs, err = engine.SignSnapshotsInChunks(0, []world.ChunkPos{pos.ToChunkPos()})
	if err != nil || len(signs) != 1 || signs[0].FrontGlowing || signs[0].Front[0] != "Hello" {
		t.Fatalf("sign after ink sac=%+v err=%v", signs, err)
	}
}

func TestCreativeGlowInkSacIsNotConsumed(t *testing.T) {
	engine := sim.NewEngine()
	pos := world.BlockPos{X: 2, Y: 64, Z: 2}
	engine.SetBlock(pos.X, pos.Y, pos.Z, inventory.SignBlockState(inventory.FirstSignItem, 0, 0, false, false))
	player := engine.AddPlayer("creative sign writer", [16]byte{45}, sim.Vec3{X: 2.5, Y: 64, Z: 3.5})
	player.GameMode = 1
	glowInk, ok := inventory.ItemIDByRegistryName("minecraft:glow_ink_sac")
	if !ok {
		t.Fatal("glow ink sac is missing from the item registry")
	}
	player.Inventory.Slots[0] = inventory.ItemStack{ItemID: glowInk, Count: 3}
	client := &Client{isLocal: true, engine: engine, player: player, hasTarget: true, targetedPos: pos, advancements: make(map[string]bool)}
	client.UpdateRightClick(true, .016)
	if player.Inventory.Slots[0].Count != 3 {
		t.Fatalf("creative glow ink count=%d, want 3", player.Inventory.Slots[0].Count)
	}
	if !client.advancements["minecraft:husbandry/make_a_sign_glow"] {
		t.Fatal("creative sign glow did not unlock Make a Sign Glow")
	}
}
