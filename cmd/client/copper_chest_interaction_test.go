package main

import (
	"testing"

	"github.com/HUA503/minecraft-go/pkg/inventory"
	"github.com/HUA503/minecraft-go/pkg/render"
	"github.com/HUA503/minecraft-go/pkg/sim"
	"github.com/HUA503/minecraft-go/pkg/world"
)

func copperChestInteractionClient(t *testing.T, state int32, itemID int32, count int) (*Client, *sim.Engine, *sim.PlayerEntity, world.BlockPos) {
	t.Helper()
	engine := sim.NewEngine()
	pos := world.BlockPos{X: 8, Y: 64, Z: 8}
	if !engine.SetBlockChecked(pos.X, pos.Y, pos.Z, state) {
		t.Fatal("place copper chest")
	}
	loadClientTestChunkNeighborhood(engine)
	player := engine.AddPlayer("copper-chest-interaction", [16]byte{}, sim.Vec3{X: 8.5, Y: 64, Z: 8.5})
	player.Inventory.Slots[0] = inventory.ItemStack{ItemID: itemID, Count: count}
	client := &Client{
		isLocal: true, engine: engine, player: player, camera: render.NewCamera(8.5, 64.5, 0),
		hasTarget: true, targetedPos: pos,
	}
	return client, engine, player, pos
}

func TestCopperChestWaxAndAxePreserveInventoryAndSpendResourcesOnlyOnChange(t *testing.T) {
	t.Run("wax consumes honeycomb and preserves contents/state", func(t *testing.T) {
		start := inventory.CopperChestBlockState(inventory.CopperChestItem(2, false), inventory.CopperChestFacingWest, inventory.CopperChestTypeSingle, false, true)
		client, engine, player, pos := copperChestInteractionClient(t, start, inventory.ItemHoneycomb, 2)
		if !engine.UpdateChest(pos, func(chest inventory.ChestBlockEntity) inventory.ChestBlockEntity {
			chest.Slots[26] = inventory.ItemStack{ItemID: inventory.ItemDiamond, Count: 9}
			return chest
		}) {
			t.Fatal("fill copper chest")
		}
		client.UpdateRightClick(true, 0.05)
		if !client.advancements["minecraft:husbandry/wax_on"] {
			t.Fatal("successful copper chest waxing did not unlock wax_on")
		}
		if client.advancements["minecraft:husbandry/wax_off"] {
			t.Fatal("waxing incorrectly unlocked wax_off")
		}
		item, facing, chestType, open, wet, ok := inventory.CopperChestStateProperties(engine.GetBlockIfLoaded(pos.X, pos.Y, pos.Z))
		if !ok || item != inventory.CopperChestItem(2, true) || facing != inventory.CopperChestFacingWest || chestType != inventory.CopperChestTypeSingle || open || !wet {
			t.Fatalf("waxed state=(%d,%d,%d,%v,%v,%v)", item, facing, chestType, open, wet, ok)
		}
		if got := player.Inventory.Slots[0].Count; got != 1 {
			t.Fatalf("honeycomb count=%d, want 1", got)
		}
		if got := engine.ChestSnapshot(pos).Slots[26]; got != (inventory.ItemStack{ItemID: inventory.ItemDiamond, Count: 9}) {
			t.Fatalf("waxing lost contents: %+v", got)
		}
	})

	t.Run("axe unwaxes and damages once while preserving contents", func(t *testing.T) {
		start := inventory.CopperChestBlockState(inventory.CopperChestItem(3, true), inventory.CopperChestFacingEast, inventory.CopperChestTypeRight, false, false)
		client, engine, player, pos := copperChestInteractionClient(t, start, inventory.ItemIronAxe, 1)
		if !engine.UpdateChest(pos, func(chest inventory.ChestBlockEntity) inventory.ChestBlockEntity {
			chest.Slots[0] = inventory.ItemStack{ItemID: inventory.ItemApple, Count: 6}
			return chest
		}) {
			t.Fatal("fill copper chest")
		}
		client.UpdateRightClick(true, 0.05)
		if !client.advancements["minecraft:husbandry/wax_off"] {
			t.Fatal("successful copper chest unwaxing did not unlock wax_off")
		}
		item, facing, chestType, open, wet, ok := inventory.CopperChestStateProperties(engine.GetBlockIfLoaded(pos.X, pos.Y, pos.Z))
		if !ok || item != inventory.CopperChestItem(3, false) || facing != inventory.CopperChestFacingEast || chestType != inventory.CopperChestTypeRight || open || wet {
			t.Fatalf("axed state=(%d,%d,%d,%v,%v,%v)", item, facing, chestType, open, wet, ok)
		}
		if got := player.Inventory.Slots[0].Damage; got != 1 {
			t.Fatalf("axe durability used=%d, want 1", got)
		}
		if got := engine.ChestSnapshot(pos).Slots[0]; got != (inventory.ItemStack{ItemID: inventory.ItemApple, Count: 6}) {
			t.Fatalf("axe use lost contents: %+v", got)
		}
	})

	t.Run("no-op axe does not consume durability", func(t *testing.T) {
		start := inventory.CopperChestBlockState(inventory.CopperChestItem(0, false), inventory.CopperChestFacingNorth, inventory.CopperChestTypeSingle, false, false)
		client, engine, player, _ := copperChestInteractionClient(t, start, inventory.ItemIronAxe, 1)
		client.UpdateRightClick(true, 0.05)
		if got := engine.GetBlockIfLoaded(8, 64, 8); got != start {
			t.Fatalf("unoxidized state changed to %d", got)
		}
		if got := player.Inventory.Slots[0].Damage; got != 0 {
			t.Fatalf("no-op axe durability=%d, want 0", got)
		}
		if client.advancements["minecraft:husbandry/wax_off"] {
			t.Fatal("no-op axe use incorrectly unlocked wax_off")
		}
	})
}
