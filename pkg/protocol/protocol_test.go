package protocol

import (
	"bytes"
	"errors"
	"fmt"
	"strings"
	"testing"
)

func TestProtocolVersionTracksMinecraft2641(t *testing.T) {
	if ProtocolVersion != 779 {
		t.Fatalf("protocol version = %d, want Java Edition 26.4.1 protocol 779", ProtocolVersion)
	}
}

func TestVarIntRoundTrip(t *testing.T) {
	testCases := []int32{
		0, 1, 2, 127, 128, 255, 25565, 2097151, 2147483647, -1, -2147483648,
	}

	for _, tc := range testCases {
		var buf bytes.Buffer
		n, err := WriteVarInt(&buf, tc)
		if err != nil {
			t.Fatalf("WriteVarInt failed for %d: %v", tc, err)
		}
		if n != buf.Len() {
			t.Fatalf("byte count mismatch for %d: got %d, expected %d", tc, n, buf.Len())
		}

		decoded, readN, err := ReadVarInt(&buf)
		if err != nil {
			t.Fatalf("ReadVarInt failed for %d: %v", tc, err)
		}
		if decoded != tc {
			t.Fatalf("value mismatch: got %d, expected %d", decoded, tc)
		}
		if readN != n {
			t.Fatalf("bytes read mismatch: got %d, expected %d", readN, n)
		}
	}
}

func TestLoginSuccessRejectsInvalidPropertyCounts(t *testing.T) {
	for _, propertyCount := range []int32{-1, maxLoginProperties + 1} {
		t.Run(strings.ReplaceAll(fmt.Sprint(propertyCount), "-", "negative_"), func(t *testing.T) {
			var payload bytes.Buffer
			payload.Write(make([]byte, 16))
			if err := WriteString(&payload, "player"); err != nil {
				t.Fatal(err)
			}
			if _, err := WriteVarInt(&payload, propertyCount); err != nil {
				t.Fatal(err)
			}
			var packet LoginSuccessPacket
			if err := packet.Decode(&payload); err == nil {
				t.Fatalf("LoginSuccessPacket.Decode accepted property count %d", propertyCount)
			}
		})
	}
}

func TestLoginSuccessRejectsInvalidPropertySignatureFlag(t *testing.T) {
	var payload bytes.Buffer
	payload.Write(make([]byte, 16))
	if err := WriteString(&payload, "player"); err != nil {
		t.Fatal(err)
	}
	if _, err := WriteVarInt(&payload, 1); err != nil {
		t.Fatal(err)
	}
	if err := WriteString(&payload, "textures"); err != nil {
		t.Fatal(err)
	}
	if err := WriteString(&payload, "value"); err != nil {
		t.Fatal(err)
	}
	payload.WriteByte(2)
	var packet LoginSuccessPacket
	if err := packet.Decode(&payload); err == nil {
		t.Fatal("LoginSuccessPacket.Decode accepted invalid signature flag 2")
	}
}

func TestVarLongRoundTrip(t *testing.T) {
	testCases := []int64{
		0, 1, 127, 128, 255, 2147483647, 9223372036854775807, -1, -9223372036854775808,
	}

	for _, tc := range testCases {
		var buf bytes.Buffer
		n, err := WriteVarLong(&buf, tc)
		if err != nil {
			t.Fatalf("WriteVarLong failed for %d: %v", tc, err)
		}

		decoded, readN, err := ReadVarLong(&buf)
		if err != nil {
			t.Fatalf("ReadVarLong failed for %d: %v", tc, err)
		}
		if decoded != tc {
			t.Fatalf("value mismatch: got %d, expected %d", decoded, tc)
		}
		if readN != n {
			t.Fatalf("bytes read mismatch: got %d, expected %d", readN, n)
		}
	}
}

func TestReadVarIntRejectsOverflowBitsInFifthByte(t *testing.T) {
	for _, final := range []byte{0x10, 0x70, 0x80, 0xFF} {
		input := []byte{0x80, 0x80, 0x80, 0x80, final}
		_, count, err := ReadVarInt(bytes.NewReader(input))
		if !errors.Is(err, ErrVarIntOverflow) || count != 5 {
			t.Errorf("ReadVarInt(% x) = count %d, err %v; want overflow after 5 bytes", input, count, err)
		}
	}
	valid := bytes.NewReader([]byte{0xFF, 0xFF, 0xFF, 0xFF, 0x0F})
	if got, count, err := ReadVarInt(valid); err != nil || got != -1 || count != 5 {
		t.Fatalf("valid negative VarInt = %d, %d, %v; want -1, 5, nil", got, count, err)
	}
}

func TestReadVarLongRejectsOverflowBitsInTenthByte(t *testing.T) {
	for _, final := range []byte{0x02, 0x7F, 0x80, 0xFF} {
		input := bytes.Repeat([]byte{0x80}, 9)
		input = append(input, final)
		_, count, err := ReadVarLong(bytes.NewReader(input))
		if !errors.Is(err, ErrVarLongOverflow) || count != 10 {
			t.Errorf("ReadVarLong(% x) = count %d, err %v; want overflow after 10 bytes", input, count, err)
		}
	}
	valid := bytes.NewReader([]byte{0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0x01})
	if got, count, err := ReadVarLong(valid); err != nil || got != -1 || count != 10 {
		t.Fatalf("valid negative VarLong = %d, %d, %v; want -1, 10, nil", got, count, err)
	}
}

func TestPositionPacking(t *testing.T) {
	coords := [][3]int32{
		{0, 0, 0},
		{100, 64, -200},
		{-1500, -64, 3000},
		{30000000, 319, -30000000},
		{-30000000, -64, 30000000},
	}

	for _, c := range coords {
		var buf bytes.Buffer
		if err := WritePosition(&buf, c[0], c[1], c[2]); err != nil {
			t.Fatalf("WritePosition failed: %v", err)
		}
		x, y, z, err := ReadPosition(&buf)
		if err != nil {
			t.Fatalf("ReadPosition failed: %v", err)
		}
		if x != c[0] || y != c[1] || z != c[2] {
			t.Fatalf("coordinate mismatch: got (%d, %d, %d), expected (%d, %d, %d)", x, y, z, c[0], c[1], c[2])
		}
	}
}

func TestHandshakeRoundTrip(t *testing.T) {
	orig := &HandshakePacket{
		ProtocolVersion: ProtocolVersion,
		ServerAddress:   "127.0.0.1",
		ServerPort:      25565,
		NextState:       2,
	}

	var buf bytes.Buffer
	if err := SendPacket(&buf, orig); err != nil {
		t.Fatalf("SendPacket failed: %v", err)
	}

	raw, err := ReadRawPacket(&buf)
	if err != nil {
		t.Fatalf("ReadRawPacket failed: %v", err)
	}
	if raw.ID != 0x00 {
		t.Fatalf("unexpected packet ID: %d", raw.ID)
	}

	decoded := &HandshakePacket{}
	if err := decoded.Decode(bytes.NewReader(raw.Data)); err != nil {
		t.Fatalf("Decode failed: %v", err)
	}

	if decoded.ProtocolVersion != orig.ProtocolVersion ||
		decoded.ServerAddress != orig.ServerAddress ||
		decoded.ServerPort != orig.ServerPort ||
		decoded.NextState != orig.NextState {
		t.Fatalf("handshake mismatch: %+v vs %+v", decoded, orig)
	}
}

func TestPlayerPositionRoundTrip(t *testing.T) {
	orig := &PlayerPositionPacket{
		X:        128.5,
		Y:        72.0,
		Z:        -64.25,
		Yaw:      90.0,
		Pitch:    -15.5,
		OnGround: true,
	}

	var buf bytes.Buffer
	if err := SendPacket(&buf, orig); err != nil {
		t.Fatalf("SendPacket failed: %v", err)
	}

	raw, err := ReadRawPacket(&buf)
	if err != nil {
		t.Fatalf("ReadRawPacket failed: %v", err)
	}

	decoded := &PlayerPositionPacket{}
	if err := decoded.Decode(bytes.NewReader(raw.Data)); err != nil {
		t.Fatalf("Decode failed: %v", err)
	}

	if decoded.X != orig.X || decoded.Y != orig.Y || decoded.Z != orig.Z ||
		decoded.Yaw != orig.Yaw || decoded.Pitch != orig.Pitch || decoded.OnGround != orig.OnGround {
		t.Fatalf("player position mismatch: %+v vs %+v", decoded, orig)
	}
}

func TestHeldItemChangePacketRoundTripAndBounds(t *testing.T) {
	orig := &HeldItemChangePacket{Slot: 7}
	var buf bytes.Buffer
	if err := SendPacket(&buf, orig); err != nil {
		t.Fatalf("SendPacket failed: %v", err)
	}
	raw, err := ReadRawPacket(&buf)
	if err != nil {
		t.Fatal(err)
	}
	var decoded HeldItemChangePacket
	if err := decoded.Decode(bytes.NewReader(raw.Data)); err != nil {
		t.Fatalf("Decode failed: %v", err)
	}
	if decoded.Slot != orig.Slot {
		t.Fatalf("held slot = %d, want %d", decoded.Slot, orig.Slot)
	}
	for _, slot := range []int32{-1, 9} {
		if err := (&HeldItemChangePacket{Slot: slot}).Encode(&bytes.Buffer{}); err == nil {
			t.Fatalf("encoded invalid slot %d", slot)
		}
		if err := (&HeldItemChangePacket{}).Decode(bytes.NewReader([]byte{byte(int8(slot))})); err == nil {
			t.Fatalf("decoded invalid slot %d", slot)
		}
	}
}

func TestPlayerSnapshotPacketRoundTripAndBounds(t *testing.T) {
	orig := &PlayerSnapshotPacket{Data: []byte{0x1f, 0x8b, 0x08, 0x00, 0x01, 0x02}}
	var buf bytes.Buffer
	if err := SendPacket(&buf, orig); err != nil {
		t.Fatalf("SendPacket failed: %v", err)
	}
	raw, err := ReadRawPacket(&buf)
	if err != nil {
		t.Fatal(err)
	}
	if raw.ID != orig.PacketID() {
		t.Fatalf("packet ID = 0x%X, want 0x%X", raw.ID, orig.PacketID())
	}
	var decoded PlayerSnapshotPacket
	if err := decoded.Decode(raw.Reader()); err != nil {
		t.Fatalf("Decode failed: %v", err)
	}
	if !bytes.Equal(decoded.Data, orig.Data) {
		t.Fatalf("snapshot payload mismatch: %v vs %v", decoded.Data, orig.Data)
	}
	for _, payload := range [][]byte{nil, make([]byte, maxPlayerSnapshotBytes+1)} {
		if err := (&PlayerSnapshotPacket{Data: payload}).Encode(&bytes.Buffer{}); err == nil {
			t.Fatalf("encoded snapshot with payload length %d", len(payload))
		}
	}
	for _, length := range []int32{0, -1, maxPlayerSnapshotBytes + 1} {
		var malformed bytes.Buffer
		if _, err := WriteVarInt(&malformed, length); err != nil {
			t.Fatal(err)
		}
		if err := (&PlayerSnapshotPacket{}).Decode(&malformed); err == nil {
			t.Fatalf("decoded snapshot with length %d", length)
		}
	}
}

func TestBlockBreakIntentPacketRoundTrip(t *testing.T) {
	want := &BlockBreakIntentPacket{X: -42, Y: 71, Z: 103}
	var buf bytes.Buffer
	if err := SendPacket(&buf, want); err != nil {
		t.Fatalf("SendPacket failed: %v", err)
	}
	raw, err := ReadRawPacket(&buf)
	if err != nil {
		t.Fatal(err)
	}
	if raw.ID != want.PacketID() {
		t.Fatalf("packet ID = 0x%X, want 0x%X", raw.ID, want.PacketID())
	}
	var got BlockBreakIntentPacket
	if err := got.Decode(raw.Reader()); err != nil {
		t.Fatalf("Decode failed: %v", err)
	}
	if got != *want {
		t.Fatalf("decoded intent = %+v, want %+v", got, *want)
	}
}

func TestBlockPlaceIntentPacketRoundTripAndValidation(t *testing.T) {
	want := &BlockPlaceIntentPacket{X: -3, Y: 64, Z: 8, BlockState: 5, FaceX: 0, FaceY: 1, FaceZ: 0}
	var buf bytes.Buffer
	if err := SendPacket(&buf, want); err != nil {
		t.Fatalf("SendPacket failed: %v", err)
	}
	raw, err := ReadRawPacket(&buf)
	if err != nil {
		t.Fatal(err)
	}
	if raw.ID != want.PacketID() {
		t.Fatalf("packet ID = 0x%X, want 0x%X", raw.ID, want.PacketID())
	}
	var got BlockPlaceIntentPacket
	if err := got.Decode(raw.Reader()); err != nil {
		t.Fatalf("Decode failed: %v", err)
	}
	if got != *want {
		t.Fatalf("decoded intent = %+v, want %+v", got, *want)
	}
	for _, invalid := range []*BlockPlaceIntentPacket{
		{X: 1, Y: 64, Z: 1, BlockState: 0, FaceY: 1},
		{X: 1, Y: 64, Z: 1, BlockState: 5, FaceY: 2},
		{X: 1, Y: 64, Z: 1, BlockState: 5, FaceX: 1, FaceY: 1},
	} {
		if err := invalid.Encode(&bytes.Buffer{}); err == nil {
			t.Fatalf("encoded invalid place intent %+v", invalid)
		}
	}
}

func TestBedUseIntentPacketRoundTrip(t *testing.T) {
	want := &BedUseIntentPacket{X: -12, Y: 64, Z: 48}
	var buf bytes.Buffer
	if err := SendPacket(&buf, want); err != nil {
		t.Fatalf("SendPacket failed: %v", err)
	}
	raw, err := ReadRawPacket(&buf)
	if err != nil {
		t.Fatal(err)
	}
	if raw.ID != want.PacketID() {
		t.Fatalf("packet ID = 0x%X, want 0x%X", raw.ID, want.PacketID())
	}
	var got BedUseIntentPacket
	if err := got.Decode(raw.Reader()); err != nil {
		t.Fatalf("Decode failed: %v", err)
	}
	if got != *want {
		t.Fatalf("decoded intent = %+v, want %+v", got, *want)
	}
}

func TestBlockUseIntentPacketRoundTripAndActionBounds(t *testing.T) {
	want := &BlockUseIntentPacket{X: 3, Y: 65, Z: -7, Action: BlockUseCocoaBeans, Face: 2}
	var buf bytes.Buffer
	if err := SendPacket(&buf, want); err != nil {
		t.Fatalf("SendPacket failed: %v", err)
	}
	raw, err := ReadRawPacket(&buf)
	if err != nil {
		t.Fatal(err)
	}
	var got BlockUseIntentPacket
	if err := got.Decode(raw.Reader()); err != nil {
		t.Fatalf("Decode failed: %v", err)
	}
	if raw.ID != want.PacketID() || got != *want {
		t.Fatalf("round trip packet ID=%X value=%+v, want ID=%X value=%+v", raw.ID, got, want.PacketID(), *want)
	}
	for _, action := range []BlockUseAction{0, BlockUseCreateMap + 1} {
		if err := (&BlockUseIntentPacket{Action: action}).Encode(&bytes.Buffer{}); err == nil {
			t.Fatalf("encoded invalid action %d", action)
		}
	}
	if err := (&BlockUseIntentPacket{Action: BlockUseCocoaBeans, Face: 4}).Encode(&bytes.Buffer{}); err == nil {
		t.Fatal("encoded cocoa intent with invalid face")
	}
	if err := (&BlockUseIntentPacket{Action: BlockUseChiseledBookshelf, Slot: 6}).Encode(&bytes.Buffer{}); err == nil {
		t.Fatal("encoded bookshelf intent with invalid slot")
	}
	powderSnowWant := &BlockUseIntentPacket{X: -3, Y: 65, Z: 8, Action: BlockUsePowderSnowBucket, FaceY: 1}
	var powderSnowPayload bytes.Buffer
	if err := SendPacket(&powderSnowPayload, powderSnowWant); err != nil {
		t.Fatalf("encode powder-snow bucket intent: %v", err)
	}
	powderSnowRaw, err := ReadRawPacket(&powderSnowPayload)
	if err != nil {
		t.Fatal(err)
	}
	var powderSnowGot BlockUseIntentPacket
	if err := powderSnowGot.Decode(powderSnowRaw.Reader()); err != nil {
		t.Fatalf("decode powder-snow bucket intent: %v", err)
	}
	if powderSnowGot != *powderSnowWant {
		t.Fatalf("powder-snow intent = %+v, want %+v", powderSnowGot, *powderSnowWant)
	}
	for _, invalidFace := range [][3]int8{{0, 0, 0}, {1, 1, 0}, {0, 0, 2}} {
		if err := (&BlockUseIntentPacket{Action: BlockUsePowderSnowBucket, FaceX: invalidFace[0], FaceY: invalidFace[1], FaceZ: invalidFace[2]}).Encode(&bytes.Buffer{}); err == nil {
			t.Fatalf("encoded powder-snow bucket intent with invalid face %+v", invalidFace)
		}
	}
}

func TestMapDataUpdateRoundTripAndBounds(t *testing.T) {
	want := &MapDataUpdatePacket{ID: 17, Dimension: 1, CenterX: -128, CenterZ: 256, Scale: 3, Colors: make([]byte, mapDataPacketRaster), Banners: []MapBannerMarkerUpdate{{X: 9, Y: 70, Z: -4, Color: "cyan", Name: "outpost"}}}
	want.Colors[127] = 42
	var buffer bytes.Buffer
	if err := SendPacket(&buffer, want); err != nil {
		t.Fatal(err)
	}
	raw, err := ReadRawPacket(&buffer)
	if err != nil {
		t.Fatal(err)
	}
	var got MapDataUpdatePacket
	if err := got.Decode(raw.Reader()); err != nil {
		t.Fatal(err)
	}
	if raw.ID != want.PacketID() || got.ID != want.ID || got.Dimension != want.Dimension || got.CenterX != want.CenterX || got.CenterZ != want.CenterZ || got.Scale != want.Scale || !bytes.Equal(got.Colors, want.Colors) || len(got.Banners) != 1 || got.Banners[0] != want.Banners[0] {
		t.Fatalf("map snapshot round trip mismatch: got=%+v", got)
	}
	invalid := *want
	invalid.Colors = invalid.Colors[:len(invalid.Colors)-1]
	if err := invalid.Encode(&bytes.Buffer{}); err == nil {
		t.Fatal("encoded map snapshot with truncated color raster")
	}
	invalid = *want
	invalid.Banners = []MapBannerMarkerUpdate{{Color: "not-a-dye"}}
	if err := invalid.Encode(&bytes.Buffer{}); err == nil {
		t.Fatal("encoded map snapshot with invalid marker color")
	}
	invalid = *want
	invalid.Banners = []MapBannerMarkerUpdate{{Color: "red", Name: string([]byte{0xff})}}
	if err := invalid.Encode(&bytes.Buffer{}); err == nil {
		t.Fatal("encoded map snapshot with invalid UTF-8 name")
	}
	oversized := &MapDataUpdatePacket{ID: 18, Colors: make([]byte, mapDataPacketRaster), Banners: make([]MapBannerMarkerUpdate, 65)}
	for index := range oversized.Banners {
		oversized.Banners[index] = MapBannerMarkerUpdate{X: int32(index), Color: "red", Name: strings.Repeat("x", mapDataPacketMaxName)}
	}
	if err := oversized.Encode(&bytes.Buffer{}); err == nil {
		t.Fatal("encoded map snapshot larger than the packet frame limit")
	}
}

func TestMapDataUpdateMaximumMarkersStayWithinFrameLimit(t *testing.T) {
	packet := &MapDataUpdatePacket{ID: 1, Colors: make([]byte, mapDataPacketRaster), Banners: make([]MapBannerMarkerUpdate, mapDataPacketMaxMarks)}
	for index := range packet.Banners {
		packet.Banners[index] = MapBannerMarkerUpdate{X: int32(index), Y: 70, Z: -1, Color: "light_blue", Name: strings.Repeat("n", 256)}
	}
	var buffer bytes.Buffer
	if err := SendPacket(&buffer, packet); err != nil {
		t.Fatalf("maximum map snapshot exceeded protocol frame bound: %v", err)
	}
	raw, err := ReadRawPacket(&buffer)
	if err != nil {
		t.Fatal(err)
	}
	var decoded MapDataUpdatePacket
	if err := decoded.Decode(raw.Reader()); err != nil {
		t.Fatal(err)
	}
	if len(decoded.Banners) != mapDataPacketMaxMarks || decoded.Banners[mapDataPacketMaxMarks-1] != packet.Banners[mapDataPacketMaxMarks-1] {
		t.Fatalf("decoded maximum marker snapshot count=%d", len(decoded.Banners))
	}
}

func TestSignGlowUpdateRoundTripAndFlags(t *testing.T) {
	want := &SignGlowUpdatePacket{X: -8, Y: 71, Z: 12, Back: true, Glowing: true}
	var buf bytes.Buffer
	if err := SendPacket(&buf, want); err != nil {
		t.Fatal(err)
	}
	raw, err := ReadRawPacket(&buf)
	if err != nil {
		t.Fatal(err)
	}
	var got SignGlowUpdatePacket
	if raw.ID != want.PacketID() || got.Decode(raw.Reader()) != nil || got != *want {
		t.Fatalf("sign glow round trip: id=%x got=%+v want=%+v", raw.ID, got, *want)
	}
	if err := got.Decode(bytes.NewReader([]byte{0x04})); err == nil {
		t.Fatal("accepted invalid sign glow flags")
	}
}

func FuzzBlockUseIntentDecodeMalformedInput(f *testing.F) {
	f.Add([]byte{})
	f.Add([]byte{0, 0, 0, 1, 0, 0, 0, 2, 0, 0, 0, 3, byte(BlockUseCreateMap)})
	var seed bytes.Buffer
	if err := (&BlockUseIntentPacket{X: -1, Y: 65, Z: 8, Action: BlockUsePowderSnowBucket, FaceZ: -1}).Encode(&seed); err == nil {
		f.Add(seed.Bytes())
	}
	f.Fuzz(func(t *testing.T, data []byte) {
		if len(data) > maxPacketSize {
			t.Skip()
		}
		var packet BlockUseIntentPacket
		_ = packet.Decode(bytes.NewReader(data))
	})
}

func FuzzMapDataUpdateDecodeMalformedInput(f *testing.F) {
	f.Add([]byte{})
	f.Add(make([]byte, 16390))
	want := &MapDataUpdatePacket{ID: 0, Colors: make([]byte, mapDataPacketRaster)}
	var seed bytes.Buffer
	if err := want.Encode(&seed); err == nil {
		f.Add(seed.Bytes())
	}
	f.Fuzz(func(t *testing.T, data []byte) {
		if len(data) > maxPacketSize {
			t.Skip()
		}
		var packet MapDataUpdatePacket
		_ = packet.Decode(bytes.NewReader(data))
	})
}

func BenchmarkMapDataUpdateDecodeNearMaximumFrame(b *testing.B) {
	packet := &MapDataUpdatePacket{ID: 1, Colors: make([]byte, mapDataPacketRaster), Banners: make([]MapBannerMarkerUpdate, 63)}
	for index := range packet.Banners {
		packet.Banners[index] = MapBannerMarkerUpdate{X: int32(index), Color: "red", Name: strings.Repeat("x", mapDataPacketMaxName)}
	}
	var encoded bytes.Buffer
	if err := SendPacket(&encoded, packet); err != nil {
		b.Fatal(err)
	}
	raw, err := ReadRawPacket(bytes.NewReader(encoded.Bytes()))
	if err != nil {
		b.Fatal(err)
	}
	payload := raw.Data
	b.SetBytes(int64(len(payload)))
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		var decoded MapDataUpdatePacket
		if err := decoded.Decode(bytes.NewReader(payload)); err != nil {
			b.Fatal(err)
		}
	}
}

func TestBlockUpdateRoundTrip(t *testing.T) {
	orig := &BlockUpdatePacket{
		X:       -15,
		Y:       64,
		Z:       200,
		BlockID: 15, // redstone wire
	}

	var buf bytes.Buffer
	if err := SendPacket(&buf, orig); err != nil {
		t.Fatalf("SendPacket failed: %v", err)
	}

	raw, err := ReadRawPacket(&buf)
	if err != nil {
		t.Fatalf("ReadRawPacket failed: %v", err)
	}

	decoded := &BlockUpdatePacket{}
	if err := decoded.Decode(bytes.NewReader(raw.Data)); err != nil {
		t.Fatalf("Decode failed: %v", err)
	}

	if decoded.X != orig.X || decoded.Y != orig.Y || decoded.Z != orig.Z || decoded.BlockID != orig.BlockID {
		t.Fatalf("block update mismatch: %+v vs %+v", decoded, orig)
	}
}

func TestInventoryClickIntentPacketRoundTripAndBounds(t *testing.T) {
	want := &InventoryClickIntentPacket{Sequence: 0x01020304, Slot: 40, Button: 2, Shift: true}
	var wire bytes.Buffer
	if err := SendPacket(&wire, want); err != nil {
		t.Fatalf("encode inventory click: %v", err)
	}
	encoded := append([]byte(nil), wire.Bytes()...)
	raw, err := ReadRawPacket(&wire)
	if err != nil {
		t.Fatal(err)
	}
	if raw.ID != 0x34 {
		t.Fatalf("packet id = %#x, want 0x34", raw.ID)
	}
	var got InventoryClickIntentPacket
	if err := got.Decode(raw.Reader()); err != nil {
		t.Fatalf("decode inventory click: %v", err)
	}
	if got != *want {
		t.Fatalf("round trip = %+v, want %+v", got, *want)
	}
	for _, invalid := range []InventoryClickIntentPacket{{Slot: 41, Button: 1}, {Slot: 0, Button: 0}, {Slot: 0, Button: 3}} {
		if err := invalid.Encode(&bytes.Buffer{}); err == nil {
			t.Errorf("encoded invalid inventory click %+v", invalid)
		}
	}
	badWire := encoded
	badWire[len(badWire)-1] = 2
	rawBad, err := ReadRawPacket(bytes.NewReader(badWire))
	if err != nil {
		t.Fatal(err)
	}
	if err := got.Decode(rawBad.Reader()); err == nil {
		t.Fatal("decoded noncanonical shift flag")
	}
}

func TestPlayerInventorySnapshotPacketRoundTripAndBounds(t *testing.T) {
	want := &PlayerInventorySnapshotPacket{Sequence: 99, Data: []byte{1, 2, 3, 4}}
	var wire bytes.Buffer
	if err := SendPacket(&wire, want); err != nil {
		t.Fatalf("encode inventory snapshot: %v", err)
	}
	raw, err := ReadRawPacket(&wire)
	if err != nil {
		t.Fatal(err)
	}
	if raw.ID != 0x35 {
		t.Fatalf("packet id = %#x, want 0x35", raw.ID)
	}
	var got PlayerInventorySnapshotPacket
	if err := got.Decode(raw.Reader()); err != nil {
		t.Fatalf("decode inventory snapshot: %v", err)
	}
	if got.Sequence != want.Sequence || !bytes.Equal(got.Data, want.Data) {
		t.Fatalf("round trip = %+v, want %+v", got, *want)
	}
	for _, invalid := range []*PlayerInventorySnapshotPacket{{}, {Data: make([]byte, maxPlayerSnapshotBytes+1)}} {
		if err := invalid.Encode(&bytes.Buffer{}); err == nil {
			t.Errorf("encoded invalid inventory snapshot length %d", len(invalid.Data))
		}
	}
}

func TestCreativeCatalogPickIntentPacketRoundTripAndBounds(t *testing.T) {
	want := &CreativeCatalogPickIntentPacket{Sequence: 12, ItemID: 1, Button: 2, Shift: true}
	var wire bytes.Buffer
	if err := SendPacket(&wire, want); err != nil {
		t.Fatalf("encode creative catalog pick: %v", err)
	}
	raw, err := ReadRawPacket(&wire)
	if err != nil {
		t.Fatal(err)
	}
	if raw.ID != 0x36 {
		t.Fatalf("packet id = %#x, want 0x36", raw.ID)
	}
	var got CreativeCatalogPickIntentPacket
	if err := got.Decode(raw.Reader()); err != nil {
		t.Fatalf("decode creative catalog pick: %v", err)
	}
	if got != *want {
		t.Fatalf("round trip = %+v, want %+v", got, *want)
	}
	for _, invalid := range []*CreativeCatalogPickIntentPacket{
		{}, {Sequence: 1, ItemID: 0, Button: 1}, {Sequence: 1, ItemID: 1, Button: 0},
		{Sequence: 1, ItemID: 1, Button: 3},
	} {
		if err := invalid.Encode(&bytes.Buffer{}); err == nil {
			t.Errorf("encoded invalid creative catalog pick %+v", invalid)
		}
	}
}

func TestSignTextUpdateRoundTripAndBounds(t *testing.T) {
	orig := &SignTextUpdatePacket{X: -1024, Y: 319, Z: 17, Back: true, Lines: [4]string{"Hello", "世界", "", "line 4"}}
	var buf bytes.Buffer
	if err := SendPacket(&buf, orig); err != nil {
		t.Fatal(err)
	}
	raw, err := ReadRawPacket(&buf)
	if err != nil {
		t.Fatal(err)
	}
	if raw.ID != orig.PacketID() {
		t.Fatalf("packet ID = %#x, want %#x", raw.ID, orig.PacketID())
	}
	var decoded SignTextUpdatePacket
	if err := decoded.Decode(bytes.NewReader(raw.Data)); err != nil {
		t.Fatal(err)
	}
	if decoded != *orig {
		t.Fatalf("sign text packet mismatch: %+v != %+v", decoded, *orig)
	}

	tooLong := *orig
	tooLong.Lines[0] = strings.Repeat("界", 385)
	if err := tooLong.Encode(&bytes.Buffer{}); err == nil {
		t.Fatal("expected overlong sign line to be rejected")
	}
}

func TestVaultBlockEntityPacketRoundTripAndBounds(t *testing.T) {
	orig := &VaultBlockEntityPacket{X: -14, Y: 82, Z: 309, BlockEntity: []byte{10, 0, 0, 0}}
	var buf bytes.Buffer
	if err := SendPacket(&buf, orig); err != nil {
		t.Fatal(err)
	}
	raw, err := ReadRawPacket(&buf)
	if err != nil {
		t.Fatal(err)
	}
	if raw.ID != orig.PacketID() {
		t.Fatalf("packet ID = %#x, want %#x", raw.ID, orig.PacketID())
	}
	var decoded VaultBlockEntityPacket
	if err := decoded.Decode(bytes.NewReader(raw.Data)); err != nil {
		t.Fatal(err)
	}
	if decoded.X != orig.X || decoded.Y != orig.Y || decoded.Z != orig.Z || !bytes.Equal(decoded.BlockEntity, orig.BlockEntity) {
		t.Fatalf("vault packet mismatch: %+v != %+v", decoded, orig)
	}
	if err := (&VaultBlockEntityPacket{BlockEntity: make([]byte, maxVaultBlockEntityBytes+1)}).Encode(&bytes.Buffer{}); err == nil {
		t.Fatal("accepted over-sized vault block entity payload")
	}
}

func TestContainerBlockEntityPacketRoundTripAndBounds(t *testing.T) {
	original := &ContainerBlockEntityPacket{X: -8, Y: 64, Z: 11, BlockEntity: []byte{10, 0, 0, 0}}
	var payload bytes.Buffer
	if err := SendPacket(&payload, original); err != nil {
		t.Fatalf("send container entity packet: %v", err)
	}
	raw, err := ReadRawPacket(&payload)
	if err != nil {
		t.Fatal(err)
	}
	var decoded ContainerBlockEntityPacket
	if err := decoded.Decode(raw.Reader()); err != nil {
		t.Fatalf("decode container entity packet: %v", err)
	}
	if raw.ID != original.PacketID() || decoded.X != original.X || decoded.Y != original.Y || decoded.Z != original.Z || !bytes.Equal(decoded.BlockEntity, original.BlockEntity) {
		t.Fatalf("decoded container packet = %+v, want %+v", decoded, original)
	}
	if err := (&ContainerBlockEntityPacket{}).Encode(&bytes.Buffer{}); err == nil {
		t.Fatal("encoded empty container entity packet")
	}
	if err := (&ContainerBlockEntityPacket{BlockEntity: make([]byte, maxContainerBlockEntityBytes+1)}).Encode(&bytes.Buffer{}); err == nil {
		t.Fatal("encoded oversized container entity packet")
	}
}

func TestBellRingPacketRoundTrip(t *testing.T) {
	original := &BellRingPacket{X: -301, Y: 64, Z: 987}
	var encoded bytes.Buffer
	if err := SendPacket(&encoded, original); err != nil {
		t.Fatal(err)
	}
	raw, err := ReadRawPacket(&encoded)
	if err != nil {
		t.Fatal(err)
	}
	if raw.ID != original.PacketID() {
		t.Fatalf("packet ID = %#x, want %#x", raw.ID, original.PacketID())
	}
	var decoded BellRingPacket
	if err := decoded.Decode(bytes.NewReader(raw.Data)); err != nil {
		t.Fatal(err)
	}
	if decoded != *original {
		t.Fatalf("bell packet mismatch: %+v != %+v", decoded, *original)
	}
}

func TestDropHeldItemIntentAndItemDropUpdatePackets(t *testing.T) {
	for _, count := range []uint8{0, 1} {
		want := &DropHeldItemIntentPacket{Sequence: 7, Count: count}
		var buf bytes.Buffer
		if err := SendPacket(&buf, want); err != nil {
			t.Fatal(err)
		}
		raw, err := ReadRawPacket(&buf)
		if err != nil {
			t.Fatal(err)
		}
		var got DropHeldItemIntentPacket
		if raw.ID != 0x37 || got.Decode(raw.Reader()) != nil || got != *want {
			t.Fatalf("drop intent got=%+v raw=%x", got, raw.ID)
		}
	}
	for _, bad := range []*DropHeldItemIntentPacket{{}, {Sequence: 1, Count: 2}} {
		if err := bad.Encode(&bytes.Buffer{}); err == nil {
			t.Fatalf("accepted invalid drop intent %+v", bad)
		}
	}
	for _, want := range []*ItemDropUpdatePacket{{ID: 12, Data: []byte{1, 2, 3}}, {ID: 13, Remove: true}} {
		var buf bytes.Buffer
		if err := SendPacket(&buf, want); err != nil {
			t.Fatal(err)
		}
		raw, err := ReadRawPacket(&buf)
		if err != nil {
			t.Fatal(err)
		}
		var got ItemDropUpdatePacket
		if raw.ID != 0x38 {
			t.Fatalf("drop update id=%x", raw.ID)
		}
		if err := got.Decode(raw.Reader()); err != nil || got.Remove != want.Remove || got.ID != want.ID || !bytes.Equal(got.Data, want.Data) {
			t.Fatalf("drop update got=%+v err=%v", got, err)
		}
	}
	for _, bad := range []*ItemDropUpdatePacket{{}, {ID: 1}, {ID: 1, Remove: true, Data: []byte{1}}} {
		if err := bad.Encode(&bytes.Buffer{}); err == nil {
			t.Fatalf("accepted invalid item drop update %+v", bad)
		}
	}
}
