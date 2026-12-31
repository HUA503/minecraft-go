package main

import (
	"testing"

	"github.com/HUA503/minecraft-go/pkg/render"
	"github.com/HUA503/minecraft-go/pkg/sim"
)

func newTeleportCommandClient() (*Client, *sim.PlayerEntity) {
	engine := sim.NewEngine()
	player := engine.AddPlayer("tester", [16]byte{}, sim.Vec3{X: 1, Y: 64, Z: 2})
	engine.SetPlayerClientDriven(player.ID, true)
	return &Client{
		engine:        engine,
		player:        player,
		camera:        render.NewCamera(1, 65.62, 2),
		allowCommands: true,
	}, player
}

func TestTeleportCommandRejectsInvalidCoordinates(t *testing.T) {
	commands := []string{
		"/tp NaN 64 0",
		"/tp +Inf 64 0",
		"/tp -Inf 64 0",
		"/tp 1e100 64 0",
		"/tp 0 2049 0",
		"/tp 30000000 64 0",
	}
	for _, command := range commands {
		t.Run(command, func(t *testing.T) {
			client, player := newTeleportCommandClient()
			client.ExecuteCommand(command)
			if got, want := player.Position, (sim.Vec3{X: 1, Y: 64, Z: 2}); got != want {
				t.Fatalf("invalid teleport changed player position to %+v, want %+v", got, want)
			}
			if client.camera.X != 1 || client.camera.Y != 65.62 || client.camera.Z != 2 {
				t.Fatalf("invalid teleport changed camera position to %+v", client.camera)
			}
			if len(client.chatMessages) == 0 || client.chatMessages[len(client.chatMessages)-1].Text != "Invalid teleport coordinates" {
				t.Fatalf("invalid teleport did not report rejection: %+v", client.chatMessages)
			}
		})
	}
}

func TestTeleportCommandPublishesValidPlayerPosition(t *testing.T) {
	client, player := newTeleportCommandClient()
	client.ExecuteCommand("/tp -120.5 80 999.25")
	want := sim.Vec3{X: -120.5, Y: 80, Z: 999.25}
	if player.Position != want {
		t.Fatalf("player position = %+v, want %+v", player.Position, want)
	}
	if got := client.engine.GetPlayerList()[0].Position; got != want {
		t.Fatalf("published client-player snapshot = %+v, want %+v", got, want)
	}
	if client.camera.X != want.X || client.camera.Y != want.Y+1.62 || client.camera.Z != want.Z {
		t.Fatalf("camera position = %+v, want position %+v", client.camera, want)
	}
}
