package main

import (
	"testing"

	"github.com/HUA503/minecraft-go/pkg/sim"
	"github.com/HUA503/minecraft-go/pkg/world/gen"
)

func TestSwitchDimensionBeforePlayerInitializationIsIgnored(t *testing.T) {
	engine := sim.NewEngine()
	client := &Client{engine: engine}

	client.SwitchDimension(gen.DimensionNether)

	if client.currentDim != gen.DimensionOverworld {
		t.Fatalf("client dimension changed without an initialized player: got %d", client.currentDim)
	}
	if engine.CurrentDimension != int(gen.DimensionOverworld) {
		t.Fatalf("engine dimension changed without an initialized player: got %d", engine.CurrentDimension)
	}
}
