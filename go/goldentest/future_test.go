package goldentest

import (
	"bytes"
	"errors"
	"os"
	"testing"

	"google.golang.org/protobuf/encoding/protowire"
	"google.golang.org/protobuf/proto"

	"github.com/thalmesh/thalmesh-messaging/go/kinds"
	v1 "github.com/thalmesh/thalmesh-messaging/go/thalmeshv1"
)

func unknownKindBytes() []byte {
	known := must(proto.Marshal(&v1.Body{
		EnvelopeId: seqBytes(16, 0x60), Scope: "private", Node: "node-a", Lane: "x", Seq: 1,
		Kind: "future.kind", Payload: []byte("opaque"),
	}))
	b := protowire.AppendTag(known, 50, protowire.BytesType)
	return protowire.AppendBytes(b, []byte("future"))
}

func unknownEnumBytes() []byte {
	return must(proto.Marshal(&v1.Envelope{
		Header: &v1.RoutingHeader{
			SchemaMajor: 2, Scope: "private", EnvelopeId: seqBytes(16, 0x70), SizeBucket: 99,
		},
		Payload: &v1.SealedPayload{Suite: 99},
	}))
}

// readFresh reads a Go-only golden file and checks it matches the code.
func readFresh(t *testing.T, name string, want []byte) []byte {
	t.Helper()
	data, err := os.ReadFile(goldenPath("go", name))
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(data, want) {
		t.Fatalf("go/%s.bin is stale; regenerate with THALMESH_WRITE_GOLDEN=1", name)
	}
	return data
}

func reencodes(t *testing.T, m proto.Message, data []byte) {
	t.Helper()
	again := must(proto.Marshal(m))
	if !bytes.Equal(again, data) {
		t.Fatalf("not kept on re-encode:\n got  %x\n want %x", again, data)
	}
}

func TestUnknownKindIsKept(t *testing.T) {
	data := readFresh(t, "body_unknown_kind", unknownKindBytes())
	body := &v1.Body{}
	if err := proto.Unmarshal(data, body); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if !bytes.Equal(body.GetEnvelopeId(), seqBytes(16, 0x60)) || body.GetSeq() != 1 || body.GetKind() != "future.kind" {
		t.Fatalf("known fields lost: %v", body)
	}
	if _, err := kinds.Decode(body); !errors.Is(err, kinds.ErrUnknownKind) {
		t.Fatalf("kinds.Decode error = %v, want ErrUnknownKind", err)
	}
	reencodes(t, body, data)
}

func TestUnknownEnumIsKept(t *testing.T) {
	data := readFresh(t, "envelope_unknown_enum", unknownEnumBytes())
	env := &v1.Envelope{}
	if err := proto.Unmarshal(data, env); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if env.GetHeader().GetSchemaMajor() != 2 {
		t.Fatalf("schema_major = %d", env.GetHeader().GetSchemaMajor())
	}
	if env.GetHeader().GetSizeBucket() != 99 || env.GetPayload().GetSuite() != 99 {
		t.Fatalf("raw enum values lost: %v", env)
	}
	reencodes(t, env, data)
}
