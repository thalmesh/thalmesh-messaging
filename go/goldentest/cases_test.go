package goldentest

import (
	"google.golang.org/protobuf/proto"

	"github.com/thalmesh/thalmesh-messaging/go/kinds"
	appv1 "github.com/thalmesh/thalmesh-messaging/go/thalmeshappv1"
	v1 "github.com/thalmesh/thalmesh-messaging/go/thalmeshv1"
)

// seqBytes is bytes(n, s) of testdata/golden/CASES.md.
func seqBytes(n int, s int) []byte {
	out := make([]byte, n)
	for i := range out {
		out[i] = byte(s + i)
	}
	return out
}

func must[T any](v T, err error) T {
	if err != nil {
		panic(err)
	}
	return v
}

// withPayload sets b's kind and payload from m.
func withPayload(b *v1.Body, m proto.Message) *v1.Body {
	if err := kinds.Encode(b, m); err != nil {
		panic(err)
	}
	return b
}

func mailbox(m string) *v1.Destination {
	return &v1.Destination{Target: &v1.Destination_Mailbox{Mailbox: m}}
}

func envelope() *v1.Envelope {
	return &v1.Envelope{
		Header: &v1.RoutingHeader{
			SchemaMajor: 1, Scope: "private", EnvelopeId: seqBytes(16, 0x10),
			SizeBucket: v1.SizeBucket_SIZE_BUCKET_1K, Once: true, ExpiresAtUnixMs: 1798762260000,
		},
		Payload: &v1.SealedPayload{
			Suite: v1.Suite_SUITE_HPKE_P256_SHA256_AES256GCM,
			Recipients: []*v1.RecipientWrap{
				{EpochKeyId: seqBytes(2, 0xE1), Enc: seqBytes(65, 4), WrappedKey: seqBytes(48, 0xC0)},
				{EpochKeyId: seqBytes(1, 0xE3), Enc: seqBytes(1, 4), WrappedKey: seqBytes(1, 0xFF)},
			},
			Nonce:      seqBytes(12, 0),
			Ciphertext: []byte("sealed-body"),
		},
	}
}

func signedBody() *v1.SignedBody {
	return &v1.SignedBody{
		Body: must(proto.Marshal(bodyAssistantAsk())),
		Signature: &v1.Signature{
			Algorithm: v1.SignatureAlgorithm_SIGNATURE_ALGORITHM_ECDSA_P256_SHA256,
			KeyId:     seqBytes(8, 1),
			Value:     seqBytes(64, 0x80),
		},
		Padding: seqBytes(7, 0),
	}
}

func bodyAssistantAsk() *v1.Body {
	return withPayload(&v1.Body{
		EnvelopeId: seqBytes(16, 0x10), Scope: "private",
		Destination: &v1.Destination{Target: &v1.Destination_Role{Role: "assistant"}},
		Node:        "node-a", Lane: "assistant", Seq: 42,
		MessageClass: v1.MessageClass_MESSAGE_CLASS_REQUEST,
		From:         &v1.Sender{Tab: "t-1", Name: "agent-1", Kind: v1.SenderKind_SENDER_KIND_MANAGER},
		SentAtUnixMs: 1798761600123, Once: true, ExpiresAtUnixMs: 1798762200123,
	}, &appv1.AssistantAsk{
		Text: "Grüße, ready? ✓", Options: []string{"yes", "no"}, RoomEcho: true, Topic: "check",
	})
}

func bodyStateSnapshot() *v1.Body {
	return withPayload(&v1.Body{
		EnvelopeId: seqBytes(16, 0x20), Scope: "work", Destination: mailbox("k3q9z7m2x5w8r4t6"),
		Node: "node-b", Lane: "state", Seq: 7,
		MessageClass: v1.MessageClass_MESSAGE_CLASS_EVENT,
		From:         &v1.Sender{Kind: v1.SenderKind_SENDER_KIND_NODE},
		SentAtUnixMs: 1798761600000,
	}, &appv1.StateSnapshot{
		AtUnixMs: 1798761600000, TabCount: proto.Int32(2), CapsKnown: proto.Bool(false),
		LastInputUnixMs: 1798761500000,
		Tabs: []*appv1.SnapshotTab{
			{
				Id: "t-1", TabType: "manager", Name: "agent-1", Status: "busy", Cwd: "/work/p",
				Scope: "work", SinceUnixMs: 1798760000000, LongRunning: true, Lease: 5,
			},
			{Id: "t-2", TabType: "child", Name: "agent-2", Parent: "t-1", Scope: "work", Named: true},
		},
	})
}

func bodyLeaseState() *v1.Body {
	return withPayload(&v1.Body{
		EnvelopeId: seqBytes(16, 0x30), Scope: "private", Destination: mailbox("k3q9z7m2x5w8r4t6"),
		Node: "node-a", Lane: "lease", Seq: 3,
		MessageClass: v1.MessageClass_MESSAGE_CLASS_REPLY, Re: seqBytes(16, 0x40),
	}, &appv1.LeaseState{
		Nonce:     "n-9",
		Confirmed: []*appv1.LeaseHeld{{Name: "agent-1", TabId: "t-1"}},
		Moved:     []*appv1.LeaseMoved{{Name: "agent-2", TabId: "t-4", Host: "node-b", NewTab: "t-9"}},
		Home:      map[string]string{"agent-1": "node-a", "agent-2": "node-b"},
		Steady:    map[string]int64{"node-a": 3600, "node-b": 120},
	})
}

func bodyAck() *v1.Body {
	return withPayload(&v1.Body{
		EnvelopeId: seqBytes(16, 0x50), Scope: "private", Destination: mailbox("p8w2n5r7t3y6u9i4"),
		Node: "node-b", Lane: "ack", Unordered: true, MessageClass: v1.MessageClass_MESSAGE_CLASS_ACK,
	}, &v1.DeliveryAck{EnvelopeIds: [][]byte{seqBytes(16, 0x10), seqBytes(16, 0x30)}})
}

func bodyQuestionOpened() *v1.Body {
	return withPayload(&v1.Body{
		EnvelopeId: seqBytes(16, 0x60), Scope: "private",
		Destination: &v1.Destination{Target: &v1.Destination_Role{Role: "assistant"}},
		Node:        "node-a", Lane: "t-1", Seq: 4,
		MessageClass: v1.MessageClass_MESSAGE_CLASS_EVENT,
		From:         &v1.Sender{Tab: "t-1", Name: "agent-1", Kind: v1.SenderKind_SENDER_KIND_MANAGER},
		SentAtUnixMs: 1798761700000,
	}, &appv1.QuestionOpened{
		Tab: "t-1", Name: "agent-1", Scope: "private", ToolUseId: "tu-1", AtUnixMs: 1798761700000, Count: 1,
		Questions: []*appv1.QuestionItem{{
			N: 1, Header: "Merge", Question: "Merge now?",
			Options: []*appv1.QuestionOption{{N: 1, Label: "yes"}, {N: 2, Label: "no", Description: "later"}},
		}},
		Grant: &appv1.GrantPreview{May: true, Options: []*appv1.GrantOption{
			{N: 1, Option: 1, Grants: []*appv1.GrantSpec{{GrantScope: "push", Repo: "demo/widgets", Tab: "t-1", Target: "main"}}},
			{N: 1, Option: 2, Refused: "nothing to grant", Outside: true, Reason: "outside /work/p"},
		}},
	})
}

func bodyHeartbeat() *v1.Body {
	return withPayload(&v1.Body{
		EnvelopeId: seqBytes(16, 0x70), Scope: "private",
		Destination: &v1.Destination{Target: &v1.Destination_Role{Role: "assistant"}},
		Node:        "node-b", Lane: "host", Seq: 9,
		MessageClass: v1.MessageClass_MESSAGE_CLASS_EVENT,
		From:         &v1.Sender{Kind: v1.SenderKind_SENDER_KIND_NODE},
		SentAtUnixMs: 1798761800000,
	}, &appv1.StateSnapshot{
		AtUnixMs: 1798761800000, Heartbeat: true, TabCount: proto.Int32(3), CapsKnown: proto.Bool(false),
		LastInputUnixMs: 1798761790000, InputAtUnixMs: 1798761795000,
		Updating: &appv1.Updating{To: "1.2.3", UntilUnixMs: 1798762400000},
	})
}

// goldenCase is one shared case; new returns an empty message to decode into.
type goldenCase struct {
	name string
	want proto.Message
	new  func() proto.Message
}

func cases() []goldenCase {
	newBody := func() proto.Message { return &v1.Body{} }
	return []goldenCase{
		{"envelope", envelope(), func() proto.Message { return &v1.Envelope{} }},
		{"signed_body", signedBody(), func() proto.Message { return &v1.SignedBody{} }},
		{"body_assistant_ask", bodyAssistantAsk(), newBody},
		{"body_state_snapshot", bodyStateSnapshot(), newBody},
		{"body_lease_state", bodyLeaseState(), newBody},
		{"body_ack", bodyAck(), newBody},
		{"body_question_opened", bodyQuestionOpened(), newBody},
		{"body_heartbeat", bodyHeartbeat(), newBody},
	}
}
