package main

import (
	"io"
	"net"
	"testing"
	"time"

	"github.com/HUA503/minecraft-go/pkg/inventory"
	"github.com/HUA503/minecraft-go/pkg/protocol"
	"github.com/HUA503/minecraft-go/pkg/render"
	"github.com/HUA503/minecraft-go/pkg/world"
)

func TestClientDisconnectsWhenOutboundQueueIsFull(t *testing.T) {
	setTestUserConfigDir(t, t.TempDir())
	clientConn, peerConn := net.Pipe()
	defer peerConn.Close()

	c := &Client{
		conn:             clientConn,
		networkSendQueue: make(chan protocol.Packet, 1),
		networkSendStop:  make(chan struct{}),
	}
	packet := &protocol.PingPacket{Payload: 1}
	if err := c.sendPacket(packet); err != nil {
		t.Fatalf("first queued packet failed: %v", err)
	}
	if err := c.sendPacket(packet); err == nil {
		t.Fatal("expected a full outbound queue to reject the packet")
	}
	if !c.networkDisconnected.Load() {
		t.Fatal("queue overflow did not mark the connection disconnected")
	}
	select {
	case <-c.networkSendStop:
	default:
		t.Fatal("queue overflow did not stop the network sender")
	}
	if _, err := peerConn.Write([]byte{1}); err == nil {
		t.Fatal("peer connection remained open after queue overflow")
	}
}

func TestConnectClosesSocketWhenLoginResponseIsInvalid(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()

	serverDone := make(chan error, 1)
	go func() {
		conn, err := listener.Accept()
		if err != nil {
			serverDone <- err
			return
		}
		defer conn.Close()
		if _, err := protocol.ReadRawPacket(conn); err != nil { // handshake
			serverDone <- err
			return
		}
		if _, err := protocol.ReadRawPacket(conn); err != nil { // login start
			serverDone <- err
			return
		}
		if err := protocol.WriteRawPacket(conn, 0x02, []byte{1}); err != nil {
			serverDone <- err
			return
		}
		_ = conn.SetReadDeadline(time.Now().Add(time.Second))
		_, err = protocol.ReadRawPacket(conn)
		if err == nil {
			serverDone <- io.ErrUnexpectedEOF
			return
		}
		serverDone <- nil
	}()

	client := &Client{
		serverAddr: listener.Addr().String(),
		username:   "test",
		camera:     &render.Camera{},
	}
	if err := client.Connect(); err == nil {
		t.Fatal("expected malformed login response to fail")
	}
	if err := <-serverDone; err != nil {
		t.Fatalf("server did not observe failed connection cleanup: %v", err)
	}
}

func TestClientReconnectCanQuitTwice(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()
	c := &Client{serverAddr: listener.Addr().String(), username: "test", camera: &render.Camera{}, isLocal: true}
	for session := 1; session <= 2; session++ {
		peerDone := make(chan error, 1)
		go func() {
			conn, err := listener.Accept()
			if err != nil {
				peerDone <- err
				return
			}
			defer conn.Close()
			_ = conn.SetDeadline(time.Now().Add(5 * time.Second))
			for i := 0; i < 2; i++ {
				if _, err = protocol.ReadRawPacket(conn); err != nil {
					peerDone <- err
					return
				}
			}
			if err = protocol.SendPacket(conn, &protocol.LoginSuccessPacket{Username: "test"}); err != nil {
				peerDone <- err
				return
			}
			snapshot, snapshotErr := world.EncodePlayerSaveData(&world.PlayerSaveData{
				X: 12.5, Y: 70, Z: -3.5, Health: 18, Hunger: 16, Saturation: 4,
				SelectedHotbar: 4,
				Inventory:      []world.SavedItemStack{{Slot: 4, ItemID: inventory.ItemOakPlanks, Count: 23}},
			})
			if snapshotErr != nil {
				peerDone <- snapshotErr
				return
			}
			if err = protocol.SendPacket(conn, &protocol.PlayerSnapshotPacket{Data: snapshot}); err != nil {
				peerDone <- err
				return
			}
			_, err = protocol.ReadRawPacket(conn)
			peerDone <- err
		}()
		if err := c.Connect(); err != nil {
			t.Fatal(err)
		}
		if c.networkDisconnected.Load() {
			t.Errorf("session %d inherited disconnect", session)
		}
		if c.isLocal {
			t.Errorf("session %d still running local controls", session)
		}
		if c.player == nil || c.player.Position.X != 12.5 || c.player.Position.Y != 70 || c.player.Position.Z != -3.5 {
			t.Errorf("session %d did not apply server position snapshot: player=%+v", session, c.player)
		} else if c.player.Inventory.SelectedHotbar != 4 || c.player.Inventory.Slots[4].ItemID != inventory.ItemOakPlanks || c.player.Inventory.Slots[4].Count != 23 {
			t.Errorf("session %d did not apply server inventory snapshot: inventory=%+v", session, c.player.Inventory)
		}
		done := make(chan error, 1)
		go func() { done <- c.SaveAndQuitToTitle() }()
		select {
		case err := <-done:
			if err != nil {
				t.Fatal(err)
			}
		case <-time.After(2 * time.Second):
			t.Fatalf("session %d blocked on shutdown", session)
		}
		if err := <-peerDone; err != io.EOF {
			t.Fatalf("peer close: %v", err)
		}
		if c.conn != nil || c.networkDisconnected.Load() {
			t.Errorf("session %d retained closed network state", session)
		}
	}
}
