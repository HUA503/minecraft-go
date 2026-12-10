package main

import (
	"io"
	"net"
	"testing"
	"time"

	"github.com/HUA503/minecraft-go/pkg/protocol"
)

type panicEncodePacket struct{}

func (panicEncodePacket) PacketID() int32        { return 0 }
func (panicEncodePacket) Encode(io.Writer) error { panic("injected packet encoder panic") }
func (panicEncodePacket) Decode(io.Reader) error { return nil }

func TestPacketWriterPanicClosesSessionWithoutCrashingProcess(t *testing.T) {
	server := &Server{}
	clientConn, peerConn := net.Pipe()
	defer peerConn.Close()
	session := &ClientSession{
		ID:       7,
		conn:     clientConn,
		server:   server,
		outbound: make(chan protocol.Packet, 1),
		done:     make(chan struct{}),
	}
	session.outbound <- panicEncodePacket{}
	server.writeWG.Add(1)
	go session.runWriteLoop()

	select {
	case <-session.done:
	case <-time.After(2 * time.Second):
		t.Fatal("writer panic did not close the client session")
	}
	joined := make(chan struct{})
	go func() {
		server.writeWG.Wait()
		close(joined)
	}()
	select {
	case <-joined:
	case <-time.After(2 * time.Second):
		t.Fatal("writer goroutine did not finish after its panic")
	}

	session.mu.Lock()
	closed := session.closed
	session.mu.Unlock()
	if !closed {
		t.Fatal("session remained open after packet writer panic")
	}
}
