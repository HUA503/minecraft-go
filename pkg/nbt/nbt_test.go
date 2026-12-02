package nbt

import (
	"bytes"
	"compress/gzip"
	"compress/zlib"
	"encoding/binary"
	"strings"
	"testing"
)

func TestUnmarshalRejectsDuplicateCompoundNames(t *testing.T) {
	var encoded bytes.Buffer
	encoded.WriteByte(byte(TagCompound))
	_ = binary.Write(&encoded, binary.BigEndian, uint16(0)) // root name
	for _, value := range []int32{1, 2} {
		encoded.WriteByte(byte(TagInt))
		_ = binary.Write(&encoded, binary.BigEndian, uint16(4))
		encoded.WriteString("Data")
		_ = binary.Write(&encoded, binary.BigEndian, value)
	}
	encoded.WriteByte(byte(TagEnd))

	if _, _, err := Unmarshal(encoded.Bytes()); err == nil || !strings.Contains(err.Error(), `duplicate NBT compound tag "Data"`) {
		t.Fatalf("duplicate-name decode error = %v, want duplicate Data error", err)
	}
}

func TestUnmarshalRejectsTrailingBytes(t *testing.T) {
	data, err := Marshal("", NewCompound())
	if err != nil {
		t.Fatal(err)
	}
	data = append(data, 0xff, 0x00)
	if _, _, err := Unmarshal(data); err == nil || !strings.Contains(err.Error(), "2 trailing bytes after root tag") {
		t.Fatalf("trailing-data decode error = %v, want exact trailing-byte error", err)
	}
}

func TestCompressedReadersRejectTrailingNBTPayload(t *testing.T) {
	raw, err := Marshal("", NewCompound())
	if err != nil {
		t.Fatal(err)
	}
	raw = append(raw, 0xff)

	t.Run("gzip", func(t *testing.T) {
		var encoded bytes.Buffer
		writer := gzip.NewWriter(&encoded)
		if _, err := writer.Write(raw); err != nil {
			t.Fatal(err)
		}
		if err := writer.Close(); err != nil {
			t.Fatal(err)
		}
		if _, _, err := ReadGzipped(bytes.NewReader(encoded.Bytes())); err == nil || !strings.Contains(err.Error(), "trailing bytes after root tag") {
			t.Fatalf("gzip trailing payload error = %v, want trailing-data error", err)
		}
	})

	t.Run("zlib", func(t *testing.T) {
		var encoded bytes.Buffer
		writer := zlib.NewWriter(&encoded)
		if _, err := writer.Write(raw); err != nil {
			t.Fatal(err)
		}
		if err := writer.Close(); err != nil {
			t.Fatal(err)
		}
		if _, _, err := ReadZlib(bytes.NewReader(encoded.Bytes())); err == nil || !strings.Contains(err.Error(), "trailing bytes after root tag") {
			t.Fatalf("zlib trailing payload error = %v, want trailing-data error", err)
		}
	})
}

func TestUnmarshalRejectsExcessiveNestedLists(t *testing.T) {
	var nested Tag = &ByteTag{Value: 1}
	for i := 0; i < maxNBTDepth+1; i++ {
		nested = &ListTag{ElementType: nested.Type(), Elements: []Tag{nested}}
	}
	root := NewCompound()
	root.Put("nested", nested)
	data, err := Marshal("", root)
	if err != nil {
		t.Fatalf("encode nested-list fixture: %v", err)
	}
	if _, _, err := Unmarshal(data); err == nil || !strings.Contains(err.Error(), "NBT nesting depth exceeds maximum") {
		t.Fatalf("nested-list decode error = %v, want depth-limit error", err)
	}
}

func FuzzUnmarshalMalformedInput(f *testing.F) {
	valid, err := Marshal("root", NewCompound())
	if err != nil {
		f.Fatalf("encode valid NBT seed: %v", err)
	}
	f.Add(valid)
	f.Add([]byte{})
	f.Add([]byte{byte(TagCompound), 0, 0, byte(TagEnd)})
	f.Add([]byte{byte(TagCompound), 0, 0, byte(TagList), 0, 1, 'x', byte(TagEnd), 0xff, 0xff, 0xff, 0xff})
	f.Fuzz(func(t *testing.T, data []byte) {
		if len(data) > maxNBTBytes+1 {
			t.Skip()
		}
		_, _, _ = Unmarshal(data)
	})
}

func FuzzReadZlibMalformedInput(f *testing.F) {
	var valid bytes.Buffer
	if err := WriteZlib(&valid, "root", NewCompound()); err != nil {
		f.Fatalf("encode valid zlib NBT seed: %v", err)
	}
	f.Add(valid.Bytes())
	f.Add([]byte{})
	f.Add([]byte{0x78, 0x9c, 0x00, 0xff, 0xff})
	f.Fuzz(func(t *testing.T, data []byte) {
		if len(data) > maxNBTBytes+1024 {
			t.Skip()
		}
		_, _, _ = ReadZlib(bytes.NewReader(data))
	})
}

func TestNBTRoundTripAllTypes(t *testing.T) {
	root := NewCompound()
	root.Put("byteVal", &ByteTag{Value: -42})
	root.Put("shortVal", &ShortTag{Value: 12345})
	root.Put("intVal", &IntTag{Value: 987654321})
	root.Put("longVal", &LongTag{Value: 1234567890123456789})
	root.Put("floatVal", &FloatTag{Value: 3.14159})
	root.Put("doubleVal", &DoubleTag{Value: 2.718281828459})
	root.Put("stringVal", &StringTag{Value: "Minecraft in Go!"})
	root.Put("byteArray", &ByteArrayTag{Value: []byte{1, 2, 3, 4, 5, 255}})
	root.Put("intArray", &IntArrayTag{Value: []int32{10, 20, 30, -40, 50}})
	root.Put("longArray", &LongArrayTag{Value: []int64{100, 200, 300, -400, 500}})

	list := &ListTag{
		ElementType: TagString,
		Elements: []Tag{
			&StringTag{Value: "item1"},
			&StringTag{Value: "item2"},
			&StringTag{Value: "item3"},
		},
	}
	root.Put("stringList", list)

	subCompound := NewCompound()
	subCompound.Put("nestedKey", &StringTag{Value: "nestedValue"})
	root.Put("nested", subCompound)

	// Test 1: Direct Marshal / Unmarshal
	data, err := Marshal("Level", root)
	if err != nil {
		t.Fatalf("Marshal failed: %v", err)
	}

	name, decoded, err := Unmarshal(data)
	if err != nil {
		t.Fatalf("Unmarshal failed: %v", err)
	}
	if name != "Level" {
		t.Fatalf("root name mismatch: got %q, expected %q", name, "Level")
	}

	if decoded.GetString("stringVal") != "Minecraft in Go!" {
		t.Fatalf("stringVal mismatch: got %s", decoded.GetString("stringVal"))
	}
	if decoded.GetInt("intVal") != 987654321 {
		t.Fatalf("intVal mismatch: got %d", decoded.GetInt("intVal"))
	}
	if decoded.GetLong("longVal") != 1234567890123456789 {
		t.Fatalf("longVal mismatch: got %d", decoded.GetLong("longVal"))
	}

	// Test 2: Gzip compression roundtrip
	var gzBuf bytes.Buffer
	if err := WriteGzipped(&gzBuf, "LevelGz", root); err != nil {
		t.Fatalf("WriteGzipped failed: %v", err)
	}

	gzName, gzDecoded, err := ReadGzipped(&gzBuf)
	if err != nil {
		t.Fatalf("ReadGzipped failed: %v", err)
	}
	if gzName != "LevelGz" {
		t.Fatalf("gzip name mismatch: %s", gzName)
	}
	if gzDecoded.GetString("stringVal") != "Minecraft in Go!" {
		t.Fatalf("gzip stringVal mismatch: %s", gzDecoded.GetString("stringVal"))
	}

	// Test 3: Zlib compression roundtrip (MCA chunk format)
	var zlibBuf bytes.Buffer
	if err := WriteZlib(&zlibBuf, "Chunk", root); err != nil {
		t.Fatalf("WriteZlib failed: %v", err)
	}

	zlibName, zlibDecoded, err := ReadZlib(&zlibBuf)
	if err != nil {
		t.Fatalf("ReadZlib failed: %v", err)
	}
	if zlibName != "Chunk" {
		t.Fatalf("zlib name mismatch: %s", zlibName)
	}
	if zlibDecoded.GetString("stringVal") != "Minecraft in Go!" {
		t.Fatalf("zlib stringVal mismatch: %s", zlibDecoded.GetString("stringVal"))
	}
}
