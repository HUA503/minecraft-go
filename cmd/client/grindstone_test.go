package main

import (
	"testing"

	"github.com/HUA503/minecraft-go/pkg/inventory"
	"github.com/HUA503/minecraft-go/pkg/nbt"
	"github.com/HUA503/minecraft-go/pkg/sim"
)

func TestTakingGrindstoneOutputAwardsXPOnceAndConsumesInputs(t *testing.T) {
	levels := nbt.NewCompound()
	levels.Put("minecraft:sharpness", &nbt.IntTag{Value: 5})
	enchants := nbt.NewCompound()
	enchants.Put("levels", levels)
	components := nbt.NewCompound()
	components.Put("minecraft:enchantments", enchants)
	input := inventory.ItemStack{ItemID: inventory.ItemDiamondSword, Count: 1, Components: components}
	output, ok := inventory.GrindstoneResult(input, inventory.ItemStack{})
	if !ok {
		t.Fatal("grindstone input did not produce a result")
	}
	client := &Client{
		player:           &sim.PlayerEntity{},
		grindstoneInputs: [2]inventory.ItemStack{input, {}},
		grindstoneResult: output,
	}

	client.takeGrindstoneOutput()
	if client.cursorItem.ItemID != inventory.ItemDiamondSword {
		t.Fatalf("cursor output = %#v, want the disenchanted diamond sword", client.cursorItem)
	}
	if client.player.ExperienceTotal < 23 || client.player.ExperienceTotal > 45 {
		t.Fatalf("awarded XP = %d, want Sharpness V vanilla range 23..45", client.player.ExperienceTotal)
	}
	if !client.grindstoneInputs[0].IsEmpty() || !client.grindstoneInputs[1].IsEmpty() {
		t.Fatalf("inputs were not consumed: %#v", client.grindstoneInputs)
	}
	awarded := client.player.ExperienceTotal
	client.takeGrindstoneOutput()
	if client.player.ExperienceTotal != awarded {
		t.Fatalf("second output click awarded XP again: %d -> %d", awarded, client.player.ExperienceTotal)
	}
}
