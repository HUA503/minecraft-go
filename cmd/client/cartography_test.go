package main

import (
	"testing"

	"github.com/HUA503/minecraft-go/pkg/inventory"
	"github.com/HUA503/minecraft-go/pkg/sim"
)

func TestCartographyScaleConsumesInputsAndReturnsNewMap(t *testing.T) {
	engine := sim.NewEngine()
	data, err := engine.CreateMap(12, -8, 1)
	if err != nil {
		t.Fatal(err)
	}
	client := &Client{engine: engine}
	client.cursorItem, _ = inventory.FilledMapStack(data.ID)
	client.clickCartographyInput(0, 1)
	client.cursorItem = inventory.ItemStack{ItemID: inventory.ItemPaper, Count: 3}
	client.clickCartographyInput(1, 1)
	if client.cartographyOperation != inventory.CartographyScaleMap || client.cartographyResult.Count != 1 || client.cursorItem.Count != 2 {
		t.Fatalf("scale preview/input = op %d result %#v cursor %#v", client.cartographyOperation, client.cartographyResult, client.cursorItem)
	}
	client.cursorItem = inventory.ItemStack{}
	client.takeCartographyOutput()
	mapID, ok := inventory.FilledMapID(client.cursorItem)
	if !ok || mapID == data.ID || client.cursorItem.Count != 1 || !client.cartographyInputs[0].IsEmpty() || !client.cartographyInputs[1].IsEmpty() {
		t.Fatalf("scale output/input consumption = cursor %#v inputs %#v", client.cursorItem, client.cartographyInputs)
	}
	scaled, exists, err := engine.MapSnapshot(mapID)
	if err != nil || !exists || scaled.Scale != 2 {
		t.Fatalf("scaled map data = %+v exists=%v err=%v", scaled, exists, err)
	}
}

func TestCartographyScaleDoesNotMergeDifferentMapIDs(t *testing.T) {
	engine := sim.NewEngine()
	data, err := engine.CreateMap(12, -8, 1)
	if err != nil {
		t.Fatal(err)
	}
	mapStack, _ := inventory.FilledMapStack(data.ID)
	client := &Client{engine: engine, cursorItem: mapStack, cartographyInputs: [2]inventory.ItemStack{mapStack, {ItemID: inventory.ItemPaper, Count: 1}}}
	client.updateCartographyResult()
	client.takeCartographyOutput()
	if cursorID, ok := inventory.FilledMapID(client.cursorItem); !ok || cursorID != data.ID {
		t.Fatalf("cursor changed during rejected merge: %#v", client.cursorItem)
	}
	if scaled, ok, err := engine.MapSnapshot(1); err != nil || ok || scaled.ID != 0 {
		t.Fatalf("rejected output created a scaled map: %+v present=%v err=%v", scaled, ok, err)
	}
}

func TestCartographyHidesScaleResultAtMaximumOrMissingMap(t *testing.T) {
	engine := sim.NewEngine()
	maximum, err := engine.CreateMap(0, 0, 4)
	if err != nil {
		t.Fatal(err)
	}
	mapStack, _ := inventory.FilledMapStack(maximum.ID)
	client := &Client{engine: engine, cartographyInputs: [2]inventory.ItemStack{mapStack, {ItemID: inventory.ItemPaper, Count: 1}}}
	client.updateCartographyResult()
	if !client.cartographyResult.IsEmpty() || client.cartographyOperation != inventory.CartographyNoOperation {
		t.Fatalf("maximum-scale map showed an impossible result: %#v op=%d", client.cartographyResult, client.cartographyOperation)
	}
	missing, _ := inventory.FilledMapStack(99)
	client.cartographyInputs = [2]inventory.ItemStack{missing, {ItemID: inventory.ItemMap, Count: 1}}
	client.updateCartographyResult()
	if !client.cartographyResult.IsEmpty() {
		t.Fatalf("missing map ID showed a copy result: %#v", client.cartographyResult)
	}
}

func TestCartographyCopyConsumesInputsAndKeepsSharedMapID(t *testing.T) {
	engine := sim.NewEngine()
	data, err := engine.CreateMap(0, 0, 0)
	if err != nil {
		t.Fatal(err)
	}
	mapStack, _ := inventory.FilledMapStack(data.ID)
	client := &Client{engine: engine, cursorItem: mapStack}
	client.clickCartographyInput(0, 1)
	client.cursorItem = inventory.ItemStack{ItemID: inventory.ItemMap, Count: 1}
	client.clickCartographyInput(1, 1)
	if client.cartographyOperation != inventory.CartographyCopyMap || client.cartographyResult.Count != 2 {
		t.Fatalf("copy preview = op %d result %#v", client.cartographyOperation, client.cartographyResult)
	}
	client.cursorItem = inventory.ItemStack{}
	client.takeCartographyOutput()
	mapID, ok := inventory.FilledMapID(client.cursorItem)
	if !ok || mapID != data.ID || client.cursorItem.Count != 2 || !client.cartographyInputs[0].IsEmpty() || !client.cartographyInputs[1].IsEmpty() {
		t.Fatalf("copy output/input consumption = cursor %#v inputs %#v", client.cursorItem, client.cartographyInputs)
	}
}
