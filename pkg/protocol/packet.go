package protocol

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"io"
	"unicode/utf8"
)

// ConnectionState represents the Minecraft client connection phase.
type ConnectionState int

// ProtocolVersion is the canonical protocol version for Minecraft Java Edition 26.4.1.
const ProtocolVersion int32 = 779

const (
	StateHandshake ConnectionState = iota
	StateStatus
	StateLogin
	StateConfiguration
	StatePlay
)

func (s ConnectionState) String() string {
	switch s {
	case StateHandshake:
		return "Handshake"
	case StateStatus:
		return "Status"
	case StateLogin:
		return "Login"
	case StateConfiguration:
		return "Configuration"
	case StatePlay:
		return "Play"
	default:
		return fmt.Sprintf("Unknown(%d)", int(s))
	}
}

// Packet defines the generic interface for serializing and deserializing Minecraft packets.
type Packet interface {
	PacketID() int32
	Encode(w io.Writer) error
	Decode(r io.Reader) error
}

// PacketHeader describes a raw framed packet.
type RawPacket struct {
	ID   int32
	Data []byte
}

const maxPacketSize = 2 * 1024 * 1024
const maxLoginProperties = 1024

func (r *RawPacket) Reader() io.Reader {
	return bytes.NewReader(r.Data)
}

// ReadRawPacket reads a length-prefixed packet frame from an io.Reader.
func ReadRawPacket(r io.Reader) (*RawPacket, error) {
	length, _, err := ReadVarInt(r)
	if err != nil {
		return nil, err
	}
	if length <= 0 {
		return nil, fmt.Errorf("invalid packet length: %d", length)
	}
	if length > maxPacketSize {
		return nil, fmt.Errorf("packet length %d exceeds maximum %d", length, maxPacketSize)
	}

	frame := make([]byte, length)
	if _, err := io.ReadFull(r, frame); err != nil {
		return nil, err
	}

	buf := bytes.NewReader(frame)
	packetID, idLen, err := ReadVarInt(buf)
	if err != nil {
		return nil, err
	}

	payload := frame[idLen:]
	return &RawPacket{
		ID:   packetID,
		Data: payload,
	}, nil
}

// WriteRawPacket writes a length-prefixed packet frame to an io.Writer.
func WriteRawPacket(w io.Writer, packetID int32, data []byte) error {
	var idBuf bytes.Buffer
	if _, err := WriteVarInt(&idBuf, packetID); err != nil {
		return err
	}

	frameLen := idBuf.Len() + len(data)
	if frameLen > maxPacketSize {
		return fmt.Errorf("packet length %d exceeds maximum %d", frameLen, maxPacketSize)
	}
	totalLen := int32(frameLen)
	if _, err := WriteVarInt(w, totalLen); err != nil {
		return err
	}
	if _, err := w.Write(idBuf.Bytes()); err != nil {
		return err
	}
	if len(data) > 0 {
		_, err := w.Write(data)
		return err
	}
	return nil
}

// SendPacket serializes a typed Packet into a length-prefixed frame.
func SendPacket(w io.Writer, p Packet) error {
	var buf bytes.Buffer
	if err := p.Encode(&buf); err != nil {
		return err
	}
	return WriteRawPacket(w, p.PacketID(), buf.Bytes())
}

// --- Specific Packets ---

// HandshakePacket (Serverbound 0x00 in Handshake state)
type HandshakePacket struct {
	ProtocolVersion int32
	ServerAddress   string
	ServerPort      uint16
	NextState       int32 // 1: Status, 2: Login
}

func (p *HandshakePacket) PacketID() int32 { return 0x00 }
func (p *HandshakePacket) Encode(w io.Writer) error {
	if _, err := WriteVarInt(w, p.ProtocolVersion); err != nil {
		return err
	}
	if err := WriteString(w, p.ServerAddress); err != nil {
		return err
	}
	if err := binary.Write(w, binary.BigEndian, p.ServerPort); err != nil {
		return err
	}
	_, err := WriteVarInt(w, p.NextState)
	return err
}

func (p *HandshakePacket) Decode(r io.Reader) error {
	var err error
	if p.ProtocolVersion, _, err = ReadVarInt(r); err != nil {
		return err
	}
	if p.ServerAddress, err = ReadString(r, 255); err != nil {
		return err
	}
	if err = binary.Read(r, binary.BigEndian, &p.ServerPort); err != nil {
		return err
	}
	p.NextState, _, err = ReadVarInt(r)
	return err
}

// StatusRequestPacket (Serverbound 0x00 in Status state)
type StatusRequestPacket struct{}

func (p *StatusRequestPacket) PacketID() int32          { return 0x00 }
func (p *StatusRequestPacket) Encode(w io.Writer) error { return nil }
func (p *StatusRequestPacket) Decode(r io.Reader) error { return nil }

// StatusResponsePacket (Clientbound 0x00 in Status state)
type StatusResponsePacket struct {
	JSONResponse string
}

func (p *StatusResponsePacket) PacketID() int32 { return 0x00 }
func (p *StatusResponsePacket) Encode(w io.Writer) error {
	return WriteString(w, p.JSONResponse)
}
func (p *StatusResponsePacket) Decode(r io.Reader) error {
	var err error
	p.JSONResponse, err = ReadString(r, 32767)
	return err
}

// PingPacket (Bidirectional 0x01 in Status state)
type PingPacket struct {
	Payload int64
}

func (p *PingPacket) PacketID() int32 { return 0x01 }
func (p *PingPacket) Encode(w io.Writer) error {
	return binary.Write(w, binary.BigEndian, p.Payload)
}
func (p *PingPacket) Decode(r io.Reader) error {
	return binary.Read(r, binary.BigEndian, &p.Payload)
}

// LoginStartPacket (Serverbound 0x00 in Login state)
type LoginStartPacket struct {
	Username   string
	PlayerUUID [16]byte
}

func (p *LoginStartPacket) PacketID() int32 { return 0x00 }
func (p *LoginStartPacket) Encode(w io.Writer) error {
	if err := WriteString(w, p.Username); err != nil {
		return err
	}
	_, err := w.Write(p.PlayerUUID[:])
	return err
}
func (p *LoginStartPacket) Decode(r io.Reader) error {
	var err error
	if p.Username, err = ReadString(r, 16); err != nil {
		return err
	}
	_, err = io.ReadFull(r, p.PlayerUUID[:])
	return err
}

// LoginSuccessPacket (Clientbound 0x02 in Login state)
type LoginSuccessPacket struct {
	UUID     [16]byte
	Username string
}

func (p *LoginSuccessPacket) PacketID() int32 { return 0x02 }
func (p *LoginSuccessPacket) Encode(w io.Writer) error {
	if _, err := w.Write(p.UUID[:]); err != nil {
		return err
	}
	if err := WriteString(w, p.Username); err != nil {
		return err
	}
	// Properties count = 0 (VarInt)
	_, err := WriteVarInt(w, 0)
	return err
}
func (p *LoginSuccessPacket) Decode(r io.Reader) error {
	if _, err := io.ReadFull(r, p.UUID[:]); err != nil {
		return err
	}
	var err error
	if p.Username, err = ReadString(r, 16); err != nil {
		return err
	}
	propCount, _, err := ReadVarInt(r)
	if err != nil {
		return err
	}
	if propCount < 0 || propCount > maxLoginProperties {
		return fmt.Errorf("invalid login property count %d (maximum %d)", propCount, maxLoginProperties)
	}
	if propCount > 0 {
		// skip properties for minimal flow
		for i := int32(0); i < propCount; i++ {
			if _, err := ReadString(r, 255); err != nil {
				return err
			}
			if _, err := ReadString(r, 32767); err != nil {
				return err
			}
			var hasSig byte
			if err := binary.Read(r, binary.BigEndian, &hasSig); err != nil {
				return err
			}
			if hasSig > 1 {
				return fmt.Errorf("invalid login property signature flag %d", hasSig)
			}
			if hasSig != 0 {
				if _, err := ReadString(r, 32767); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

// FinishConfigurationPacket (Bidirectional in modern Configuration state)
type FinishConfigurationPacket struct{}

func (p *FinishConfigurationPacket) PacketID() int32          { return 0x03 }
func (p *FinishConfigurationPacket) Encode(w io.Writer) error { return nil }
func (p *FinishConfigurationPacket) Decode(r io.Reader) error { return nil }

// PlayerPositionPacket (Clientbound/Serverbound in Play state)
type PlayerPositionPacket struct {
	X        float64
	Y        float64
	Z        float64
	Yaw      float32
	Pitch    float32
	OnGround bool
}

// HeldItemChangePacket reports the player's selected hotbar slot to the
// authoritative simulation. The project uses a custom packet ID in its
// minimal multiplayer protocol.
type HeldItemChangePacket struct {
	Slot int32
}

func (p *HeldItemChangePacket) PacketID() int32 { return 0x2D }
func (p *HeldItemChangePacket) Encode(w io.Writer) error {
	if p.Slot < 0 || p.Slot > 8 {
		return fmt.Errorf("selected hotbar slot %d is outside 0..8", p.Slot)
	}
	return binary.Write(w, binary.BigEndian, int8(p.Slot))
}
func (p *HeldItemChangePacket) Decode(r io.Reader) error {
	var slot int8
	if err := binary.Read(r, binary.BigEndian, &slot); err != nil {
		return err
	}
	if slot < 0 || slot > 8 {
		return fmt.Errorf("selected hotbar slot %d is outside 0..8", slot)
	}
	p.Slot = int32(slot)
	return nil
}

// PlayerSnapshotPacket carries a server-owned, bounded NBT snapshot of the
// joining player's saved state. The payload format is the project's existing
// gzip level.dat player codec; it is not a vanilla play packet.
type PlayerSnapshotPacket struct {
	Data []byte
}

const maxPlayerSnapshotBytes = 1 << 20

func (p *PlayerSnapshotPacket) PacketID() int32 { return 0x2E }
func (p *PlayerSnapshotPacket) Encode(w io.Writer) error {
	if len(p.Data) == 0 || len(p.Data) > maxPlayerSnapshotBytes {
		return fmt.Errorf("player snapshot length %d is outside 1..%d", len(p.Data), maxPlayerSnapshotBytes)
	}
	if _, err := WriteVarInt(w, int32(len(p.Data))); err != nil {
		return err
	}
	_, err := w.Write(p.Data)
	return err
}
func (p *PlayerSnapshotPacket) Decode(r io.Reader) error {
	n, _, err := ReadVarInt(r)
	if err != nil {
		return err
	}
	if n <= 0 || n > maxPlayerSnapshotBytes {
		return fmt.Errorf("player snapshot length %d is outside 1..%d", n, maxPlayerSnapshotBytes)
	}
	p.Data = make([]byte, n)
	_, err = io.ReadFull(r, p.Data)
	return err
}

// BlockBreakIntentPacket asks the server to break the targeted block with the
// player's authoritative selected tool. It carries no claimed result state.
type BlockBreakIntentPacket struct {
	X, Y, Z int32
}

func (p *BlockBreakIntentPacket) PacketID() int32 { return 0x2F }
func (p *BlockBreakIntentPacket) Encode(w io.Writer) error {
	if err := binary.Write(w, binary.BigEndian, p.X); err != nil {
		return err
	}
	if err := binary.Write(w, binary.BigEndian, p.Y); err != nil {
		return err
	}
	return binary.Write(w, binary.BigEndian, p.Z)
}
func (p *BlockBreakIntentPacket) Decode(r io.Reader) error {
	if err := binary.Read(r, binary.BigEndian, &p.X); err != nil {
		return err
	}
	if err := binary.Read(r, binary.BigEndian, &p.Y); err != nil {
		return err
	}
	return binary.Read(r, binary.BigEndian, &p.Z)
}

// BlockPlaceIntentPacket carries the target state and clicked-face normal.
// The server derives the item from the state and validates the selected stack.
type BlockPlaceIntentPacket struct {
	X, Y, Z             int32
	BlockState          int32
	FaceX, FaceY, FaceZ int32
}

func (p *BlockPlaceIntentPacket) PacketID() int32 { return 0x30 }
func (p *BlockPlaceIntentPacket) valid() bool {
	if p.BlockState <= 0 {
		return false
	}
	return (p.FaceX == 1 || p.FaceX == -1) && p.FaceY == 0 && p.FaceZ == 0 ||
		(p.FaceY == 1 || p.FaceY == -1) && p.FaceX == 0 && p.FaceZ == 0 ||
		(p.FaceZ == 1 || p.FaceZ == -1) && p.FaceX == 0 && p.FaceY == 0
}
func (p *BlockPlaceIntentPacket) Encode(w io.Writer) error {
	if !p.valid() {
		return fmt.Errorf("invalid block place state or clicked face")
	}
	for _, value := range []int32{p.X, p.Y, p.Z, p.BlockState, p.FaceX, p.FaceY, p.FaceZ} {
		if err := binary.Write(w, binary.BigEndian, value); err != nil {
			return err
		}
	}
	return nil
}
func (p *BlockPlaceIntentPacket) Decode(r io.Reader) error {
	for _, value := range []*int32{&p.X, &p.Y, &p.Z, &p.BlockState, &p.FaceX, &p.FaceY, &p.FaceZ} {
		if err := binary.Read(r, binary.BigEndian, value); err != nil {
			return err
		}
	}
	if !p.valid() {
		return fmt.Errorf("invalid block place state or clicked face")
	}
	return nil
}

// BedUseIntentPacket asks the server to apply the sleep or dimension-specific
// bed behavior at a position; the client does not submit a destruction result.
type BedUseIntentPacket struct {
	X, Y, Z int32
}

func (p *BedUseIntentPacket) PacketID() int32 { return 0x31 }
func (p *BedUseIntentPacket) Encode(w io.Writer) error {
	for _, value := range []int32{p.X, p.Y, p.Z} {
		if err := binary.Write(w, binary.BigEndian, value); err != nil {
			return err
		}
	}
	return nil
}
func (p *BedUseIntentPacket) Decode(r io.Reader) error {
	for _, value := range []*int32{&p.X, &p.Y, &p.Z} {
		if err := binary.Read(r, binary.BigEndian, value); err != nil {
			return err
		}
	}
	return nil
}

type BlockUseAction uint8

const (
	BlockUseToggleLever BlockUseAction = iota + 1
	BlockUsePressButton
	BlockUseToggleDoor
	BlockUseToggleTrapdoor
	BlockUseToggleFenceGate
	BlockUseCycleRepeater
	BlockUseFlowerPot
	BlockUseComposter
	BlockUseCauldron
	BlockUseRespawnAnchor
	BlockUseCampfire
	BlockUseCaveVines
	BlockUsePlantCrop
	BlockUseTillFarmland
	BlockUseShovelPath
	BlockUseBoneMeal
	BlockUseToggleDaylightDetector
	BlockUseCycleComparator
	BlockUseCandle
	BlockUseCopperInteraction
	BlockUseCocoaBeans
	BlockUseVault
	BlockUseChiseledBookshelf
	BlockUseJukebox
	BlockUsePowderSnowBucket
	BlockUseSignGlowInk
	BlockUseSignInk
	BlockUseMapBannerMarker
	BlockUseCreateMap
)

// BlockUseIntentPacket identifies a supported interaction. The server reads
// the current block state and computes the result instead of trusting a state
// supplied by the client.
type BlockUseIntentPacket struct {
	X, Y, Z int32
	Action  BlockUseAction
	Face    uint8 // cocoa use: north, east, south, west
	Slot    uint8 // chiseled bookshelf: 0..5
	FaceX   int8  // powder-snow bucket: one cardinal face normal
	FaceY   int8
	FaceZ   int8
}

func (p *BlockUseIntentPacket) PacketID() int32 { return 0x32 }
func (p *BlockUseIntentPacket) valid() bool {
	if p.Action < BlockUseToggleLever || p.Action > BlockUseCreateMap {
		return false
	}
	if p.Action == BlockUseCocoaBeans && p.Face >= 4 {
		return false
	}
	if p.Action == BlockUseChiseledBookshelf && p.Slot >= 6 {
		return false
	}
	if p.Action == BlockUsePowderSnowBucket {
		x, y, z := int(p.FaceX), int(p.FaceY), int(p.FaceZ)
		return absPacketAxis(x)+absPacketAxis(y)+absPacketAxis(z) == 1
	}
	if (p.Action == BlockUseSignGlowInk || p.Action == BlockUseSignInk) && p.Face > 1 {
		return false
	}
	return true
}

func absPacketAxis(value int) int {
	if value < 0 {
		return -value
	}
	return value
}
func (p *BlockUseIntentPacket) Encode(w io.Writer) error {
	if !p.valid() {
		return fmt.Errorf("invalid block use action %d", p.Action)
	}
	for _, value := range []int32{p.X, p.Y, p.Z} {
		if err := binary.Write(w, binary.BigEndian, value); err != nil {
			return err
		}
	}
	if err := binary.Write(w, binary.BigEndian, uint8(p.Action)); err != nil {
		return err
	}
	if p.Action == BlockUseCocoaBeans {
		return binary.Write(w, binary.BigEndian, p.Face)
	}
	if p.Action == BlockUseChiseledBookshelf {
		return binary.Write(w, binary.BigEndian, p.Slot)
	}
	if p.Action == BlockUsePowderSnowBucket {
		for _, face := range []int8{p.FaceX, p.FaceY, p.FaceZ} {
			if err := binary.Write(w, binary.BigEndian, face); err != nil {
				return err
			}
		}
	}
	if p.Action == BlockUseSignGlowInk || p.Action == BlockUseSignInk {
		return binary.Write(w, binary.BigEndian, p.Face)
	}
	return nil
}
func (p *BlockUseIntentPacket) Decode(r io.Reader) error {
	for _, value := range []*int32{&p.X, &p.Y, &p.Z} {
		if err := binary.Read(r, binary.BigEndian, value); err != nil {
			return err
		}
	}
	var action uint8
	if err := binary.Read(r, binary.BigEndian, &action); err != nil {
		return err
	}
	p.Action = BlockUseAction(action)
	if p.Action == BlockUseCocoaBeans {
		if err := binary.Read(r, binary.BigEndian, &p.Face); err != nil {
			return err
		}
	} else if p.Action == BlockUseChiseledBookshelf {
		if err := binary.Read(r, binary.BigEndian, &p.Slot); err != nil {
			return err
		}
	} else if p.Action == BlockUsePowderSnowBucket {
		for _, face := range []*int8{&p.FaceX, &p.FaceY, &p.FaceZ} {
			if err := binary.Read(r, binary.BigEndian, face); err != nil {
				return err
			}
		}
	} else if p.Action == BlockUseSignGlowInk || p.Action == BlockUseSignInk {
		if err := binary.Read(r, binary.BigEndian, &p.Face); err != nil {
			return err
		}
	}
	if !p.valid() {
		return fmt.Errorf("invalid block use action %d", p.Action)
	}
	return nil
}

func (p *PlayerPositionPacket) PacketID() int32 { return 0x1A }
func (p *PlayerPositionPacket) Encode(w io.Writer) error {
	if err := binary.Write(w, binary.BigEndian, p.X); err != nil {
		return err
	}
	if err := binary.Write(w, binary.BigEndian, p.Y); err != nil {
		return err
	}
	if err := binary.Write(w, binary.BigEndian, p.Z); err != nil {
		return err
	}
	if err := binary.Write(w, binary.BigEndian, p.Yaw); err != nil {
		return err
	}
	if err := binary.Write(w, binary.BigEndian, p.Pitch); err != nil {
		return err
	}
	var og byte
	if p.OnGround {
		og = 1
	}
	return binary.Write(w, binary.BigEndian, og)
}

func (p *PlayerPositionPacket) Decode(r io.Reader) error {
	if err := binary.Read(r, binary.BigEndian, &p.X); err != nil {
		return err
	}
	if err := binary.Read(r, binary.BigEndian, &p.Y); err != nil {
		return err
	}
	if err := binary.Read(r, binary.BigEndian, &p.Z); err != nil {
		return err
	}
	if err := binary.Read(r, binary.BigEndian, &p.Yaw); err != nil {
		return err
	}
	if err := binary.Read(r, binary.BigEndian, &p.Pitch); err != nil {
		return err
	}
	var og byte
	if err := binary.Read(r, binary.BigEndian, &og); err != nil {
		return err
	}
	p.OnGround = (og != 0)
	return nil
}

// BlockUpdatePacket (Clientbound in Play state)
type BlockUpdatePacket struct {
	X       int32
	Y       int32
	Z       int32
	BlockID int32
}

// SignTextUpdatePacket carries one edited side of a sign between a client and
// this project's lightweight multiplayer server.
type SignTextUpdatePacket struct {
	X     int32
	Y     int32
	Z     int32
	Back  bool
	Lines [4]string
}

// SignGlowUpdatePacket replicates an authoritative glow-ink interaction.
type SignGlowUpdatePacket struct {
	X, Y, Z  int32
	PlayerID int32
	Back     bool
	Glowing  bool
}

func (p *SignGlowUpdatePacket) PacketID() int32 { return 0x37 }
func (p *SignGlowUpdatePacket) Encode(w io.Writer) error {
	if err := WritePosition(w, p.X, p.Y, p.Z); err != nil {
		return err
	}
	if err := binary.Write(w, binary.BigEndian, p.PlayerID); err != nil {
		return err
	}
	var flags byte
	if p.Back {
		flags |= 1
	}
	if p.Glowing {
		flags |= 2
	}
	return binary.Write(w, binary.BigEndian, flags)
}
func (p *SignGlowUpdatePacket) Decode(r io.Reader) error {
	x, y, z, err := ReadPosition(r)
	if err != nil {
		return err
	}
	var flags byte
	var playerID int32
	if err := binary.Read(r, binary.BigEndian, &playerID); err != nil {
		return err
	}
	if err := binary.Read(r, binary.BigEndian, &flags); err != nil {
		return err
	}
	if flags&^byte(3) != 0 {
		return fmt.Errorf("invalid sign glow flags %d", flags)
	}
	p.X, p.Y, p.Z, p.PlayerID, p.Back, p.Glowing = x, y, z, playerID, flags&1 != 0, flags&2 != 0
	return nil
}

// BellRingPacket is a project-local request/event that plays a bell sound at
// one block position. The server validates player reach and block identity.
type BellRingPacket struct {
	X int32
	Y int32
	Z int32
}

// VaultBlockEntityPacket replicates a project-local vault block entity snapshot.
// The payload is bounded NBT so the server can validate it before applying it.
type VaultBlockEntityPacket struct {
	X           int32
	Y           int32
	Z           int32
	BlockEntity []byte
}

const maxVaultBlockEntityBytes = 64 * 1024

type MapBannerMarkerUpdate struct {
	X, Y, Z int32
	Color   string
	Name    string
}

// MapDataUpdatePacket carries the authoritative map raster and decorations.
type MapDataUpdatePacket struct {
	ID        int32
	Dimension uint8
	CenterX   int32
	CenterZ   int32
	Scale     uint8
	Colors    []byte
	Banners   []MapBannerMarkerUpdate
}

const (
	mapDataPacketID       = 0x39
	mapDataPacketRaster   = 128 * 128
	mapDataPacketMaxMarks = 4096
	mapDataPacketMaxName  = 32767
)

func (p *MapDataUpdatePacket) PacketID() int32 { return mapDataPacketID }
func (p *MapDataUpdatePacket) Encode(w io.Writer) error {
	if p.ID < 0 || p.Dimension > 2 || p.Scale > 4 || len(p.Colors) != mapDataPacketRaster || len(p.Banners) > mapDataPacketMaxMarks {
		return fmt.Errorf("invalid map snapshot id=%d dimension=%d scale=%d colors=%d banners=%d", p.ID, p.Dimension, p.Scale, len(p.Colors), len(p.Banners))
	}
	frameSize := 1 + 4*3 + 1 + 1 + len(p.Colors) + varIntSize(int32(len(p.Banners)))
	seen := make(map[[3]int32]struct{}, len(p.Banners))
	for _, marker := range p.Banners {
		if !validMapMarkerColor(marker.Color) || !utf8.ValidString(marker.Name) || len(marker.Name) > mapDataPacketMaxName {
			return fmt.Errorf("invalid map marker color or name")
		}
		key := [3]int32{marker.X, marker.Y, marker.Z}
		if _, exists := seen[key]; exists {
			return fmt.Errorf("duplicate map marker position")
		}
		seen[key] = struct{}{}
		frameSize += 12 + varIntSize(int32(len(marker.Color))) + len(marker.Color) + varIntSize(int32(len(marker.Name))) + len(marker.Name)
		if frameSize > maxPacketSize {
			return fmt.Errorf("map snapshot exceeds maximum packet frame size")
		}
	}
	for _, value := range []int32{p.ID, p.CenterX, p.CenterZ} {
		if err := binary.Write(w, binary.BigEndian, value); err != nil {
			return err
		}
	}
	if err := binary.Write(w, binary.BigEndian, p.Dimension); err != nil {
		return err
	}
	if err := binary.Write(w, binary.BigEndian, p.Scale); err != nil {
		return err
	}
	if _, err := w.Write(p.Colors); err != nil {
		return err
	}
	if _, err := WriteVarInt(w, int32(len(p.Banners))); err != nil {
		return err
	}
	for _, marker := range p.Banners {
		key := [3]int32{marker.X, marker.Y, marker.Z}
		for _, value := range key {
			if err := binary.Write(w, binary.BigEndian, value); err != nil {
				return err
			}
		}
		if err := WriteString(w, marker.Color); err != nil {
			return err
		}
		if err := WriteString(w, marker.Name); err != nil {
			return err
		}
	}
	return nil
}

func varIntSize(value int32) int {
	unsigned := uint32(value)
	size := 1
	for unsigned >= 0x80 {
		unsigned >>= 7
		size++
	}
	return size
}
func (p *MapDataUpdatePacket) Decode(r io.Reader) error {
	for _, value := range []*int32{&p.ID, &p.CenterX, &p.CenterZ} {
		if err := binary.Read(r, binary.BigEndian, value); err != nil {
			return err
		}
	}
	if err := binary.Read(r, binary.BigEndian, &p.Dimension); err != nil {
		return err
	}
	if err := binary.Read(r, binary.BigEndian, &p.Scale); err != nil {
		return err
	}
	if p.ID < 0 || p.Dimension > 2 || p.Scale > 4 {
		return fmt.Errorf("invalid map snapshot id=%d dimension=%d scale=%d", p.ID, p.Dimension, p.Scale)
	}
	p.Colors = make([]byte, mapDataPacketRaster)
	if _, err := io.ReadFull(r, p.Colors); err != nil {
		return fmt.Errorf("read map raster: %w", err)
	}
	count, _, err := ReadVarInt(r)
	if err != nil {
		return err
	}
	if count < 0 || count > mapDataPacketMaxMarks {
		return fmt.Errorf("invalid map marker count %d", count)
	}
	p.Banners = make([]MapBannerMarkerUpdate, 0, count)
	seen := make(map[[3]int32]struct{}, count)
	for index := int32(0); index < count; index++ {
		marker := MapBannerMarkerUpdate{}
		for _, value := range []*int32{&marker.X, &marker.Y, &marker.Z} {
			if err := binary.Read(r, binary.BigEndian, value); err != nil {
				return err
			}
		}
		marker.Color, err = ReadString(r, 32)
		if err != nil {
			return fmt.Errorf("read map marker color: %w", err)
		}
		marker.Name, err = ReadString(r, mapDataPacketMaxName)
		if err != nil {
			return fmt.Errorf("read map marker name: %w", err)
		}
		if !validMapMarkerColor(marker.Color) || !utf8.ValidString(marker.Name) {
			return fmt.Errorf("invalid map marker color %q", marker.Color)
		}
		key := [3]int32{marker.X, marker.Y, marker.Z}
		if _, exists := seen[key]; exists {
			return fmt.Errorf("duplicate map marker position")
		}
		seen[key] = struct{}{}
		p.Banners = append(p.Banners, marker)
	}
	return nil
}

func validMapMarkerColor(color string) bool {
	switch color {
	case "white", "orange", "magenta", "light_blue", "yellow", "lime", "pink", "gray", "light_gray", "cyan", "purple", "blue", "brown", "green", "red", "black":
		return true
	default:
		return false
	}
}

func (p *VaultBlockEntityPacket) PacketID() int32 { return 0x2C }
func (p *VaultBlockEntityPacket) Encode(w io.Writer) error {
	if len(p.BlockEntity) == 0 || len(p.BlockEntity) > maxVaultBlockEntityBytes {
		return fmt.Errorf("vault block entity payload length %d is outside 1..%d", len(p.BlockEntity), maxVaultBlockEntityBytes)
	}
	if err := WritePosition(w, p.X, p.Y, p.Z); err != nil {
		return err
	}
	if _, err := WriteVarInt(w, int32(len(p.BlockEntity))); err != nil {
		return err
	}
	_, err := w.Write(p.BlockEntity)
	return err
}

func (p *VaultBlockEntityPacket) Decode(r io.Reader) error {
	var err error
	p.X, p.Y, p.Z, err = ReadPosition(r)
	if err != nil {
		return err
	}
	length, _, err := ReadVarInt(r)
	if err != nil {
		return err
	}
	if length <= 0 || length > maxVaultBlockEntityBytes {
		return fmt.Errorf("vault block entity payload length %d is outside 1..%d", length, maxVaultBlockEntityBytes)
	}
	p.BlockEntity = make([]byte, int(length))
	_, err = io.ReadFull(r, p.BlockEntity)
	return err
}

// ContainerBlockEntityPacket replicates a validated project container snapshot.
type ContainerBlockEntityPacket struct {
	X, Y, Z     int32
	BlockEntity []byte
}

const maxContainerBlockEntityBytes = 64 * 1024

func (p *ContainerBlockEntityPacket) PacketID() int32 { return 0x33 }
func (p *ContainerBlockEntityPacket) Encode(w io.Writer) error {
	if len(p.BlockEntity) == 0 || len(p.BlockEntity) > maxContainerBlockEntityBytes {
		return fmt.Errorf("container block entity payload length %d is outside 1..%d", len(p.BlockEntity), maxContainerBlockEntityBytes)
	}
	for _, value := range []int32{p.X, p.Y, p.Z} {
		if err := binary.Write(w, binary.BigEndian, value); err != nil {
			return err
		}
	}
	if _, err := WriteVarInt(w, int32(len(p.BlockEntity))); err != nil {
		return err
	}
	_, err := w.Write(p.BlockEntity)
	return err
}
func (p *ContainerBlockEntityPacket) Decode(r io.Reader) error {
	for _, value := range []*int32{&p.X, &p.Y, &p.Z} {
		if err := binary.Read(r, binary.BigEndian, value); err != nil {
			return err
		}
	}
	length, _, err := ReadVarInt(r)
	if err != nil {
		return err
	}
	if length <= 0 || length > maxContainerBlockEntityBytes {
		return fmt.Errorf("container block entity payload length %d is outside 1..%d", length, maxContainerBlockEntityBytes)
	}
	p.BlockEntity = make([]byte, int(length))
	_, err = io.ReadFull(r, p.BlockEntity)
	return err
}

// InventoryClickIntentPacket requests one server-authoritative click in the
// player's personal inventory. Slot indices 0..35 address inventory, 36..39
// armor and 40 the offhand. Sequence numbers start at one for each session.
type InventoryClickIntentPacket struct {
	Sequence uint32
	Slot     uint8
	Button   uint8 // 1 left, 2 right
	Shift    bool
}

func (p *InventoryClickIntentPacket) PacketID() int32 { return 0x34 }
func (p *InventoryClickIntentPacket) valid() bool {
	return p != nil && p.Slot <= 40 && (p.Button == 1 || p.Button == 2)
}
func (p *InventoryClickIntentPacket) Encode(w io.Writer) error {
	if p == nil {
		return fmt.Errorf("missing inventory click intent")
	}
	if !p.valid() {
		return fmt.Errorf("invalid inventory click slot=%d button=%d", p.Slot, p.Button)
	}
	if err := binary.Write(w, binary.BigEndian, p.Sequence); err != nil {
		return err
	}
	if err := binary.Write(w, binary.BigEndian, p.Slot); err != nil {
		return err
	}
	if err := binary.Write(w, binary.BigEndian, p.Button); err != nil {
		return err
	}
	shift := uint8(0)
	if p.Shift {
		shift = 1
	}
	return binary.Write(w, binary.BigEndian, shift)
}
func (p *InventoryClickIntentPacket) Decode(r io.Reader) error {
	if err := binary.Read(r, binary.BigEndian, &p.Sequence); err != nil {
		return err
	}
	if err := binary.Read(r, binary.BigEndian, &p.Slot); err != nil {
		return err
	}
	if err := binary.Read(r, binary.BigEndian, &p.Button); err != nil {
		return err
	}
	var shift uint8
	if err := binary.Read(r, binary.BigEndian, &shift); err != nil {
		return err
	}
	if shift > 1 {
		return fmt.Errorf("invalid inventory click shift flag %d", shift)
	}
	p.Shift = shift == 1
	if !p.valid() {
		return fmt.Errorf("invalid inventory click slot=%d button=%d", p.Slot, p.Button)
	}
	return nil
}

// PlayerInventorySnapshotPacket returns the authoritative player NBT snapshot
// after an inventory click. Inventory slot -107 is reserved for cursor state.
type PlayerInventorySnapshotPacket struct {
	Sequence uint32
	Data     []byte
}

func (p *PlayerInventorySnapshotPacket) PacketID() int32 { return 0x35 }
func (p *PlayerInventorySnapshotPacket) Encode(w io.Writer) error {
	if p == nil {
		return fmt.Errorf("missing player inventory snapshot")
	}
	if len(p.Data) == 0 || len(p.Data) > maxPlayerSnapshotBytes {
		return fmt.Errorf("player inventory snapshot length %d is outside 1..%d", len(p.Data), maxPlayerSnapshotBytes)
	}
	if err := binary.Write(w, binary.BigEndian, p.Sequence); err != nil {
		return err
	}
	if _, err := WriteVarInt(w, int32(len(p.Data))); err != nil {
		return err
	}
	_, err := w.Write(p.Data)
	return err
}
func (p *PlayerInventorySnapshotPacket) Decode(r io.Reader) error {
	if err := binary.Read(r, binary.BigEndian, &p.Sequence); err != nil {
		return err
	}
	length, _, err := ReadVarInt(r)
	if err != nil {
		return err
	}
	if length <= 0 || length > maxPlayerSnapshotBytes {
		return fmt.Errorf("player inventory snapshot length %d is outside 1..%d", length, maxPlayerSnapshotBytes)
	}
	p.Data = make([]byte, int(length))
	_, err = io.ReadFull(r, p.Data)
	return err
}

// CreativeCatalogPickIntentPacket asks the server to create one item stack
// from the creative catalog for the session cursor. The server validates the
// authoritative game mode and catalog membership before granting the stack.
type CreativeCatalogPickIntentPacket struct {
	Sequence uint32
	ItemID   int32
	Button   uint8 // 1 full stack, 2 single item
	Shift    bool  // add the selected stack to inventory instead of the cursor
}

// DropHeldItemIntentPacket asks the server to drop one item (Count=1) or the
// entire selected stack (Count=0). Item identity and stack data are server-owned.
type DropHeldItemIntentPacket struct {
	Sequence uint32
	Count    uint8 // 1: one item, 0: full selected stack
}

func (p *DropHeldItemIntentPacket) PacketID() int32 { return 0x37 }
func (p *DropHeldItemIntentPacket) Encode(w io.Writer) error {
	if p == nil || p.Sequence == 0 || p.Count > 1 {
		return fmt.Errorf("invalid drop intent")
	}
	if err := binary.Write(w, binary.BigEndian, p.Sequence); err != nil {
		return err
	}
	return binary.Write(w, binary.BigEndian, p.Count)
}
func (p *DropHeldItemIntentPacket) Decode(r io.Reader) error {
	if err := binary.Read(r, binary.BigEndian, &p.Sequence); err != nil {
		return err
	}
	if err := binary.Read(r, binary.BigEndian, &p.Count); err != nil {
		return err
	}
	if p.Sequence == 0 || p.Count > 1 {
		return fmt.Errorf("invalid drop intent sequence=%d count=%d", p.Sequence, p.Count)
	}
	return nil
}

// ItemDropUpdatePacket carries an authoritative entity add/remove. NBT is the
// complete serialized item entity for add, and empty for remove.
type ItemDropUpdatePacket struct {
	Remove bool
	ID     int32
	Data   []byte
}

func (p *ItemDropUpdatePacket) PacketID() int32 { return 0x38 }
func (p *ItemDropUpdatePacket) Encode(w io.Writer) error {
	if p == nil || p.ID <= 0 || (p.Remove && len(p.Data) != 0) || (!p.Remove && (len(p.Data) == 0 || len(p.Data) > 64*1024)) {
		return fmt.Errorf("invalid item drop update")
	}
	flag := uint8(0)
	if p.Remove {
		flag = 1
	}
	if err := binary.Write(w, binary.BigEndian, flag); err != nil {
		return err
	}
	if err := binary.Write(w, binary.BigEndian, p.ID); err != nil {
		return err
	}
	if p.Remove {
		return nil
	}
	if _, err := WriteVarInt(w, int32(len(p.Data))); err != nil {
		return err
	}
	_, err := w.Write(p.Data)
	return err
}
func (p *ItemDropUpdatePacket) Decode(r io.Reader) error {
	var flag uint8
	if err := binary.Read(r, binary.BigEndian, &flag); err != nil {
		return err
	}
	if flag > 1 {
		return fmt.Errorf("invalid item drop update flag %d", flag)
	}
	p.Remove = flag == 1
	if err := binary.Read(r, binary.BigEndian, &p.ID); err != nil {
		return err
	}
	if p.ID <= 0 {
		return fmt.Errorf("invalid item drop id %d", p.ID)
	}
	if p.Remove {
		return nil
	}
	n, _, err := ReadVarInt(r)
	if err != nil {
		return err
	}
	if n <= 0 || n > 64*1024 {
		return fmt.Errorf("invalid item drop NBT length %d", n)
	}
	p.Data = make([]byte, int(n))
	_, err = io.ReadFull(r, p.Data)
	return err
}

func (p *CreativeCatalogPickIntentPacket) PacketID() int32 { return 0x36 }
func (p *CreativeCatalogPickIntentPacket) valid() bool {
	return p != nil && p.Sequence > 0 && p.ItemID > 0 && (p.Button == 1 || p.Button == 2)
}
func (p *CreativeCatalogPickIntentPacket) Encode(w io.Writer) error {
	if !p.valid() {
		return fmt.Errorf("invalid creative catalog pick sequence=%d item=%d button=%d", p.Sequence, p.ItemID, p.Button)
	}
	if err := binary.Write(w, binary.BigEndian, p.Sequence); err != nil {
		return err
	}
	if err := binary.Write(w, binary.BigEndian, p.ItemID); err != nil {
		return err
	}
	if err := binary.Write(w, binary.BigEndian, p.Button); err != nil {
		return err
	}
	var shift uint8
	if p.Shift {
		shift = 1
	}
	return binary.Write(w, binary.BigEndian, shift)
}
func (p *CreativeCatalogPickIntentPacket) Decode(r io.Reader) error {
	if err := binary.Read(r, binary.BigEndian, &p.Sequence); err != nil {
		return err
	}
	if err := binary.Read(r, binary.BigEndian, &p.ItemID); err != nil {
		return err
	}
	if err := binary.Read(r, binary.BigEndian, &p.Button); err != nil {
		return err
	}
	var shift uint8
	if err := binary.Read(r, binary.BigEndian, &shift); err != nil {
		return err
	}
	if shift > 1 {
		return fmt.Errorf("invalid creative catalog shift flag %d", shift)
	}
	p.Shift = shift == 1
	if !p.valid() {
		return fmt.Errorf("invalid creative catalog pick sequence=%d item=%d button=%d", p.Sequence, p.ItemID, p.Button)
	}
	return nil
}

func (p *BellRingPacket) PacketID() int32 { return 0x2B }
func (p *BellRingPacket) Encode(w io.Writer) error {
	return WritePosition(w, p.X, p.Y, p.Z)
}
func (p *BellRingPacket) Decode(r io.Reader) error {
	var err error
	p.X, p.Y, p.Z, err = ReadPosition(r)
	return err
}

func (p *SignTextUpdatePacket) PacketID() int32 { return 0x2A }
func (p *SignTextUpdatePacket) Encode(w io.Writer) error {
	if err := validateSignPacketLines(p.Lines); err != nil {
		return err
	}
	if err := WritePosition(w, p.X, p.Y, p.Z); err != nil {
		return err
	}
	back := byte(0)
	if p.Back {
		back = 1
	}
	if err := binary.Write(w, binary.BigEndian, back); err != nil {
		return err
	}
	for _, line := range p.Lines {
		if err := WriteString(w, line); err != nil {
			return err
		}
	}
	return nil
}

func (p *SignTextUpdatePacket) Decode(r io.Reader) error {
	var err error
	p.X, p.Y, p.Z, err = ReadPosition(r)
	if err != nil {
		return err
	}
	var back byte
	if err := binary.Read(r, binary.BigEndian, &back); err != nil {
		return err
	}
	if back > 1 {
		return fmt.Errorf("invalid sign side flag %d", back)
	}
	p.Back = back == 1
	for index := range p.Lines {
		p.Lines[index], err = ReadString(r, 384*utf8.UTFMax)
		if err != nil {
			return fmt.Errorf("read sign line %d: %w", index+1, err)
		}
	}
	return validateSignPacketLines(p.Lines)
}

func validateSignPacketLines(lines [4]string) error {
	for index, line := range lines {
		if !utf8.ValidString(line) || utf8.RuneCountInString(line) > 384 {
			return fmt.Errorf("sign line %d is invalid or exceeds 384 characters", index+1)
		}
	}
	return nil
}

func (p *BlockUpdatePacket) PacketID() int32 { return 0x09 }
func (p *BlockUpdatePacket) Encode(w io.Writer) error {
	if err := WritePosition(w, p.X, p.Y, p.Z); err != nil {
		return err
	}
	_, err := WriteVarInt(w, p.BlockID)
	return err
}

func (p *BlockUpdatePacket) Decode(r io.Reader) error {
	var err error
	p.X, p.Y, p.Z, err = ReadPosition(r)
	if err != nil {
		return err
	}
	p.BlockID, _, err = ReadVarInt(r)
	return err
}

// KeepAlivePacket (Bidirectional in Play state)
type KeepAlivePacket struct {
	ID int64
}

func (p *KeepAlivePacket) PacketID() int32 { return 0x26 }
func (p *KeepAlivePacket) Encode(w io.Writer) error {
	return binary.Write(w, binary.BigEndian, p.ID)
}
func (p *KeepAlivePacket) Decode(r io.Reader) error {
	return binary.Read(r, binary.BigEndian, &p.ID)
}

// DisconnectPacket (Clientbound in Play / Login state)
type DisconnectPacket struct {
	Reason string
}

func (p *DisconnectPacket) PacketID() int32 { return 0x1D }
func (p *DisconnectPacket) Encode(w io.Writer) error {
	return WriteString(w, p.Reason)
}
func (p *DisconnectPacket) Decode(r io.Reader) error {
	var err error
	p.Reason, err = ReadString(r, 32767)
	return err
}
