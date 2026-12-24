package bc

import "testing"

func TestRoundTripJump(t *testing.T) {
	var b Buf
	b.Op(OpUnit)
	at := b.Len()
	b.I16(OpJump, 0)
	b.Op(OpHalt)
	b.PatchI16(at, b.Len())
	in, err := Decode(b.Code, at)
	if err != nil {
		t.Fatal(err)
	}
	if in.Op != OpJump {
		t.Fatalf("op %s", Lookup(in.Op).Name)
	}
	if in.Next+in.A != b.Len() {
		t.Fatalf("target %d want %d", in.Next+in.A, b.Len())
	}
	if err := Walk(b.Code, func(Inst) {}); err != nil {
		t.Fatal(err)
	}
}

func TestDecodeRejectsUndefinedOpcodes(t *testing.T) {
	for value := len(Catalog); value < 256; value++ {
		code := []byte{byte(OpNop), byte(value), byte(OpHalt)}
		if _, err := Decode(code, 1); err == nil {
			t.Errorf("accepted undefined opcode %#x", value)
		}
		visited := 0
		if err := Walk(code, func(Inst) { visited++ }); err == nil || visited != 1 {
			t.Errorf("walk undefined opcode %#x: err=%v, visited=%d", value, err, visited)
		}
	}
}
