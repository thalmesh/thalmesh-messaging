using System;
using System.Linq;
using Google.Protobuf;
using Thalmesh.Messaging.App.V1;
using Thalmesh.Messaging.V1;

namespace Thalmesh.Messaging.Tests;

/// <summary>The golden cases of testdata/golden/CASES.md, built in code. Shared with the AOT smoke app: no test framework here.</summary>
internal static class GoldenCases
{
    public static readonly string[] Names =
    [
        "envelope",
        "signed_body",
        "body_assistant_ask",
        "body_state_snapshot",
        "body_lease_state",
        "body_ack",
        "body_question_opened",
        "body_heartbeat",
    ];

    public static IMessage Build(string name) => name switch
    {
        "envelope" => Envelope(),
        "signed_body" => SignedBody(),
        "body_assistant_ask" => AssistantAskBody(),
        "body_state_snapshot" => StateSnapshotBody(),
        "body_lease_state" => LeaseStateBody(),
        "body_ack" => AckBody(),
        "body_question_opened" => QuestionOpenedBody(),
        "body_heartbeat" => HeartbeatBody(),
        _ => throw new ArgumentException(name),
    };

    public static ByteString Bytes(int count, int start) =>
        ByteString.CopyFrom(Enumerable.Range(0, count).Select(i => (byte)((start + i) & 0xFF)).ToArray());

    private static Envelope Envelope() => new()
    {
        Header = new RoutingHeader
        {
            SchemaMajor = 1,
            Scope = "private",
            EnvelopeId = Bytes(16, 0x10),
            SizeBucket = SizeBucket._1K,
            Once = true,
            ExpiresAtUnixMs = 1798762260000,
        },
        Payload = new SealedPayload
        {
            Suite = Suite.HpkeP256Sha256Aes256Gcm,
            Nonce = Bytes(12, 0),
            Ciphertext = ByteString.CopyFromUtf8("sealed-body"),
            Recipients =
            {
                new RecipientWrap { EpochKeyId = Bytes(2, 0xE1), Enc = Bytes(65, 4), WrappedKey = Bytes(48, 0xC0) },
                new RecipientWrap { EpochKeyId = Bytes(1, 0xE3), Enc = Bytes(1, 4), WrappedKey = Bytes(1, 0xFF) },
            },
        },
    };

    private static SignedBody SignedBody() => new()
    {
        Body = AssistantAskBody().ToByteString(),
        Signature = new Signature
        {
            Algorithm = SignatureAlgorithm.EcdsaP256Sha256,
            KeyId = Bytes(8, 1),
            Value = Bytes(64, 0x80),
        },
        Padding = Bytes(7, 0),
    };

    private static Body AssistantAskBody() => new()
    {
        EnvelopeId = Bytes(16, 0x10),
        Scope = "private",
        Destination = new Destination { Role = "assistant" },
        Node = "node-a",
        Lane = "assistant",
        Seq = 42,
        MessageClass = MessageClass.Request,
        From = new Sender { Tab = "t-1", Name = "agent-1", Kind = SenderKind.Manager },
        SentAtUnixMs = 1798761600123,
        Once = true,
        ExpiresAtUnixMs = 1798762200123,
        Kind = Kinds.AssistantAsk,
        Payload = new AssistantAsk
        {
            Text = "Grüße, ready? ✓",
            Options = { "yes", "no" },
            RoomEcho = true,
            Topic = "check",
        }.ToByteString(),
    };

    private static Body StateSnapshotBody() => new()
    {
        EnvelopeId = Bytes(16, 0x20),
        Scope = "work",
        Destination = new Destination { Mailbox = "k3q9z7m2x5w8r4t6" },
        Node = "node-b",
        Lane = "state",
        Seq = 7,
        MessageClass = MessageClass.Event,
        From = new Sender { Kind = SenderKind.Node },
        SentAtUnixMs = 1798761600000,
        Kind = Kinds.StateSnapshot,
        Payload = new StateSnapshot
        {
            AtUnixMs = 1798761600000,
            TabCount = 2,
            CapsKnown = false,
            LastInputUnixMs = 1798761500000,
            Tabs =
            {
                new SnapshotTab
                {
                    Id = "t-1",
                    TabType = "manager",
                    Name = "agent-1",
                    Status = "busy",
                    Cwd = "/work/p",
                    Scope = "work",
                    SinceUnixMs = 1798760000000,
                    LongRunning = true,
                    Lease = 5,
                },
                new SnapshotTab { Id = "t-2", TabType = "child", Name = "agent-2", Parent = "t-1", Scope = "work", Named = true },
            },
        }.ToByteString(),
    };

    private static Body LeaseStateBody() => new()
    {
        EnvelopeId = Bytes(16, 0x30),
        Scope = "private",
        Destination = new Destination { Mailbox = "k3q9z7m2x5w8r4t6" },
        Node = "node-a",
        Lane = "lease",
        Seq = 3,
        MessageClass = MessageClass.Reply,
        Re = Bytes(16, 0x40),
        Kind = Kinds.LeaseState,
        Payload = new LeaseState
        {
            Nonce = "n-9",
            Confirmed = { new LeaseHeld { Name = "agent-1", TabId = "t-1" } },
            Moved = { new LeaseMoved { Name = "agent-2", TabId = "t-4", Host = "node-b", NewTab = "t-9" } },
            Home = { { "agent-1", "node-a" }, { "agent-2", "node-b" } },
            Steady = { { "node-a", 3600 }, { "node-b", 120 } },
        }.ToByteString(),
    };

    private static Body QuestionOpenedBody() => new()
    {
        EnvelopeId = Bytes(16, 0x60),
        Scope = "private",
        Destination = new Destination { Role = "assistant" },
        Node = "node-a",
        Lane = "t-1",
        Seq = 4,
        MessageClass = MessageClass.Event,
        From = new Sender { Tab = "t-1", Name = "agent-1", Kind = SenderKind.Manager },
        SentAtUnixMs = 1798761700000,
        Kind = Kinds.QuestionOpened,
        Payload = new QuestionOpened
        {
            Tab = "t-1",
            Name = "agent-1",
            Scope = "private",
            ToolUseId = "tu-1",
            AtUnixMs = 1798761700000,
            Count = 1,
            Questions =
            {
                new QuestionItem
                {
                    N = 1,
                    Header = "Merge",
                    Question = "Merge now?",
                    Options =
                    {
                        new QuestionOption { N = 1, Label = "yes" },
                        new QuestionOption { N = 2, Label = "no", Description = "later" },
                    },
                },
            },
            Grant = new GrantPreview
            {
                May = true,
                Options =
                {
                    new GrantOption
                    {
                        N = 1,
                        Option = 1,
                        Grants = { new GrantSpec { GrantScope = "push", Repo = "demo/widgets", Tab = "t-1", Target = "main" } },
                    },
                    new GrantOption { N = 1, Option = 2, Refused = "nothing to grant", Outside = true, Reason = "outside /work/p" },
                },
            },
        }.ToByteString(),
    };

    private static Body HeartbeatBody() => new()
    {
        EnvelopeId = Bytes(16, 0x70),
        Scope = "private",
        Destination = new Destination { Role = "assistant" },
        Node = "node-b",
        Lane = "host",
        Seq = 9,
        MessageClass = MessageClass.Event,
        From = new Sender { Kind = SenderKind.Node },
        SentAtUnixMs = 1798761800000,
        Kind = Kinds.StateSnapshot,
        Payload = new StateSnapshot
        {
            AtUnixMs = 1798761800000,
            Heartbeat = true,
            TabCount = 3,
            CapsKnown = false,
            LastInputUnixMs = 1798761790000,
            InputAtUnixMs = 1798761795000,
            Updating = new Updating { To = "1.2.3", UntilUnixMs = 1798762400000 },
        }.ToByteString(),
    };

    private static Body AckBody() => new()
    {
        EnvelopeId = Bytes(16, 0x50),
        Scope = "private",
        Destination = new Destination { Mailbox = "p8w2n5r7t3y6u9i4" },
        Node = "node-b",
        Lane = "ack",
        Unordered = true,
        MessageClass = MessageClass.Ack,
        Kind = Kinds.Ack,
        Payload = new DeliveryAck { EnvelopeIds = { Bytes(16, 0x10), Bytes(16, 0x30) } }.ToByteString(),
    };
}
