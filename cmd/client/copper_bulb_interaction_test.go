package main

import (
	"testing"

	"github.com/HUA503/minecraft-go/pkg/inventory"
	"github.com/HUA503/minecraft-go/pkg/sim"
	"github.com/HUA503/minecraft-go/pkg/world"
)

func TestScrapeCopperBulbUnlocksAdvancementAndWearsAxe(t *testing.T) {
	engine := sim.NewEngine()
	player := engine.AddPlayer("tester", [16]byte{}, sim.Vec3{X: 8, Y: 64, Z: 8})
	player.Inventory.Slots[0] = inventory.ItemStack{ItemID: inventory.ItemIronAxe, Count: 1}
	pos := world.BlockPos{X: 8, Y: 64, Z: 8}
	state := inventory.CopperBulbBlockState(inventory.FirstCopperBulbItem+2, true, false)
	engine.SetBlock(pos.X, pos.Y, pos.Z, state)
	client := &Client{
		isLocal:         true,
		engine:          engine,
		player:          player,
		currentWorldDir: t.TempDir(),
		advancements:    make(map[string]bool),
	}

	if !client.scrapeCopperBulbAt(pos) {
		t.Fatal("axe did not scrape oxidized copper bulb")
	}
	itemID, lit, powered, ok := inventory.CopperBulbStateProperties(engine.GetBlock(pos.X, pos.Y, pos.Z))
	if !ok || itemID != inventory.FirstCopperBulbItem+1 || !lit || powered {
		t.Fatalf("scraped copper bulb state=(%d,%t,%t,%t), want next oxidation with lit preserved", itemID, lit, powered, ok)
	}
	if !client.advancements["minecraft:adventure/lighten_up"] {
		t.Fatal("scraping a copper bulb did not unlock lighten_up")
	}
	if player.Inventory.Slots[0].Damage != 1 {
		t.Fatalf("axe damage=%d, want 1", player.Inventory.Slots[0].Damage)
	}
}
