package main

import (
	"strings"
	"testing"

	"github.com/HUA503/minecraft-go/pkg/inventory"
	"github.com/HUA503/minecraft-go/pkg/sim"
)

func newGiveCommandClient() (*Client, *sim.PlayerEntity) {
	engine := sim.NewEngine()
	player := engine.AddPlayer("tester", [16]byte{}, sim.Vec3{X: 1, Y: 64, Z: 2})
	return &Client{engine: engine, player: player, username: "tester", allowCommands: true}, player
}

func TestGiveCommandRejectsNumericItemIDThatWouldOverflowRuntimeID(t *testing.T) {
	client, player := newGiveCommandClient()
	client.ExecuteCommand("/give 4294967297") // int32 conversion previously wrapped this to stone (ID 1).
	for slot, stack := range player.Inventory.Slots {
		if !stack.IsEmpty() {
			t.Fatalf("out-of-range item ID inserted into slot %d: %+v", slot, stack)
		}
	}
	if len(client.chatMessages) != 1 || !strings.Contains(client.chatMessages[0].Text, "Unknown item") {
		t.Fatalf("out-of-range ID was not rejected clearly: %+v", client.chatMessages)
	}
}

func TestCommandsAreDisabledWhenWorldDoesNotAllowThem(t *testing.T) {
	client, player := newGiveCommandClient()
	client.allowCommands = false
	client.ExecuteCommand("/gamemode creative")
	if client.isCreative || player.GameMode != 0 {
		t.Fatalf("command changed game mode while disabled: clientCreative=%t playerMode=%d", client.isCreative, player.GameMode)
	}
	if len(client.chatMessages) != 1 || !strings.Contains(client.chatMessages[0].Text, "未启用命令") {
		t.Fatalf("disabled command did not report world setting: %+v", client.chatMessages)
	}
}

func TestGiveCommandReportsOnlyItemsThatFit(t *testing.T) {
	client, player := newGiveCommandClient()
	client.ExecuteCommand("/give 1 3000")
	inserted := 0
	for _, stack := range player.Inventory.Slots {
		if stack.ItemID != 0 {
			if stack.ItemID != 1 || stack.Count <= 0 || stack.Count > inventory.GetMaxStackSize(1) {
				t.Fatalf("invalid inserted stack: %+v", stack)
			}
			inserted += stack.Count
		}
	}
	if inserted != 36*inventory.GetMaxStackSize(1) {
		t.Fatalf("inserted %d items, want capacity %d", inserted, 36*inventory.GetMaxStackSize(1))
	}
	if len(client.chatMessages) != 2 || !strings.Contains(client.chatMessages[0].Text, "Gave 2304") || !strings.Contains(client.chatMessages[1].Text, "696") {
		t.Fatalf("give result did not report inserted and overflow counts: %+v", client.chatMessages)
	}
}
