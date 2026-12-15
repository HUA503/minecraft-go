package world

import (
	"strings"
	"testing"

	"github.com/HUA503/minecraft-go/pkg/inventory"
	"github.com/HUA503/minecraft-go/pkg/nbt"
)

func TestClonePlayerItemStacksDetachesNestedComponents(t *testing.T) {
	leaf := nbt.NewCompound()
	leaf.Put("text", &nbt.StringTag{Value: "original"})
	components := nbt.NewCompound()
	components.Put("minecraft:custom_name", leaf)
	bundleComponents := nbt.NewCompound()
	bundleComponents.Put("minecraft:custom_data", leaf)
	inventoryStacks := []SavedItemStack{{
		Components:         components,
		BundleContentCount: 1,
		BundleContents:     [inventory.BundleCapacity]inventory.BundleContentStack{{Components: bundleComponents}},
	}}
	armorStacks := []SavedItemStack{{Components: components}}

	clonedInventory, clonedArmor, err := ClonePlayerItemStacks(inventoryStacks, armorStacks)
	if err != nil {
		t.Fatalf("clone item stacks: %v", err)
	}
	clonedName := clonedInventory[0].Components.Get("minecraft:custom_name").(*nbt.CompoundTag)
	clonedBundleData := clonedInventory[0].BundleContents[0].Components.Get("minecraft:custom_data").(*nbt.CompoundTag)
	clonedName.Put("text", &nbt.StringTag{Value: "snapshot"})
	clonedBundleData.Put("text", &nbt.StringTag{Value: "bundle snapshot"})
	clonedArmor[0].Components.Put("new", &nbt.ByteTag{Value: 1})

	if leaf.GetString("text") != "original" || components.Get("new") != nil {
		t.Fatal("snapshot mutations reached source item NBT")
	}
	if clonedInventory[0].Components == clonedArmor[0].Components {
		t.Fatal("two snapshot stacks still share their component compound")
	}
}

func TestClonePlayerItemStacksRejectsOverBudgetWithoutPartialResult(t *testing.T) {
	root := nbt.NewCompound()
	cursor := root
	for i := 0; i < 257; i++ {
		child := nbt.NewCompound()
		cursor.Put("child", child)
		cursor = child
	}
	_, _, err := ClonePlayerItemStacks([]SavedItemStack{{Components: root}}, nil)
	if err == nil || !strings.Contains(err.Error(), "nesting exceeds clone limit") {
		t.Fatalf("clone error = %v, want NBT nesting limit error", err)
	}
}

func TestClonePlayerItemStacksUsesOneBudgetAcrossInventoryAndArmor(t *testing.T) {
	elements := make([]nbt.Tag, maxPlayerItemNBTNodes/2)
	for i := range elements {
		elements[i] = &nbt.ByteTag{Value: int8(i)}
	}
	makeStack := func() SavedItemStack {
		components := nbt.NewCompound()
		components.Put("items", &nbt.ListTag{Elements: elements})
		return SavedItemStack{Components: components}
	}

	_, _, err := ClonePlayerItemStacks([]SavedItemStack{makeStack()}, []SavedItemStack{makeStack()})
	if err == nil || !strings.Contains(err.Error(), "tag count exceeds clone limit") {
		t.Fatalf("clone error = %v, want shared NBT node budget error", err)
	}
}
