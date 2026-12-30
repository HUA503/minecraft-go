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
