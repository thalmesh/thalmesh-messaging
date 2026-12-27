import Foundation
import SwiftProtobuf
@testable import ThalmeshMessaging

/// bytes(n, s) from testdata/golden/CASES.md: n bytes s, s+1, ... (mod 256).
func bytes(_ n: Int, _ s: Int) -> Data {
    Data((0..<n).map { UInt8(truncatingIfNeeded: s + $0) })
}

/// The in-code messages of testdata/golden/CASES.md.
enum GoldenCases {
    static let names = ["envelope", "signed_body", "body_assistant_ask", "body_state_snapshot", "body_lease_state", "body_ack", "body_question_opened", "body_heartbeat"]

    static func envelope() -> TMEnvelope {
        var header = TMRoutingHeader()
        header.schemaMajor = 1
        header.scope = "private"
        header.envelopeID = bytes(16, 0x10)
        header.sizeBucket = .sizeBucket1K
        header.once = true
        header.expiresAtUnixMs = 1798762260000
        var w1 = TMRecipientWrap()
        w1.epochKeyID = bytes(2, 0xE1)
        w1.enc = bytes(65, 4)
        w1.wrappedKey = bytes(48, 0xC0)
        var w2 = TMRecipientWrap()
        w2.epochKeyID = bytes(1, 0xE3)
        w2.enc = bytes(1, 4)
        w2.wrappedKey = bytes(1, 0xFF)
        var payload = TMSealedPayload()
        payload.suite = .hpkeP256Sha256Aes256Gcm
        payload.nonce = bytes(12, 0)
        payload.ciphertext = Data("sealed-body".utf8)
        payload.recipients = [w1, w2]
        var env = TMEnvelope()
        env.header = header
        env.payload = payload
        return env
    }

    static func signature() -> TMSignature {
        var sig = TMSignature()
        sig.algorithm = .ecdsaP256Sha256
        sig.keyID = bytes(8, 1)
        sig.value = bytes(64, 0x80)
        return sig
    }

    static func signedBody() throws -> TMSignedBody {
        var sb = TMSignedBody()
        sb.body = try assistantAsk().serializedData()
        sb.signature = signature()
        sb.padding = bytes(7, 0)
        return sb
    }

    /// A Body whose payload is the serialized `message`.
    private static func body(
        _ id: Int, scope: String, node: String, lane: String, seq: UInt64,
        _ cls: TMMessageClass, kind: String, payload: any SwiftProtobuf.Message
    ) throws -> TMBody {
        var b = TMBody()
        b.envelopeID = bytes(16, id)
        b.scope = scope
        b.node = node
        b.lane = lane
        b.seq = seq
        b.messageClass = cls
        b.kind = kind
        b.payload = try payload.serializedData()
        return b
    }

    private static func toMailbox(_ b: inout TMBody, _ mailbox: String) {
        var d = TMDestination()
        d.mailbox = mailbox
        b.destination = d
    }

    static func assistantAsk() throws -> TMBody {
        var ask = TMAppAssistantAsk()
        ask.text = "Grüße, ready? ✓"
        ask.options = ["yes", "no"]
        ask.roomEcho = true
        ask.topic = "check"
        var b = try body(0x10, scope: "private", node: "node-a", lane: "assistant", seq: 42,
                         .request, kind: TMKinds.assistantAsk, payload: ask)
        var d = TMDestination()
        d.role = "assistant"
        b.destination = d
        var from = TMSender()
        from.tab = "t-1"
        from.name = "agent-1"
        from.kind = .manager
        b.from = from
        b.sentAtUnixMs = 1798761600123
        b.once = true
        b.expiresAtUnixMs = 1798762200123
        return b
    }

    static func stateSnapshot() throws -> TMBody {
        var t1 = TMAppSnapshotTab()
        t1.id = "t-1"
        t1.tabType = "manager"
        t1.name = "agent-1"
        t1.status = "busy"
        t1.cwd = "/work/p"
        t1.scope = "work"
        t1.sinceUnixMs = 1798760000000
        t1.longRunning = true
        t1.lease = 5
        var t2 = TMAppSnapshotTab()
        t2.id = "t-2"
        t2.tabType = "child"
        t2.name = "agent-2"
        t2.parent = "t-1"
        t2.scope = "work"
        t2.named = true
        var snap = TMAppStateSnapshot()
        snap.atUnixMs = 1798761600000
        snap.tabCount = 2
        snap.capsKnown = false
        snap.lastInputUnixMs = 1798761500000
        snap.tabs = [t1, t2]
        var b = try body(0x20, scope: "work", node: "node-b", lane: "state", seq: 7,
                         .event, kind: TMKinds.stateSnapshot, payload: snap)
        toMailbox(&b, "k3q9z7m2x5w8r4t6")
        var from = TMSender()
        from.kind = .node
        b.from = from
        b.sentAtUnixMs = 1798761600000
        return b
    }

    static func leaseState() throws -> TMBody {
        var held = TMAppLeaseHeld()
        held.name = "agent-1"
        held.tabID = "t-1"
        var moved = TMAppLeaseMoved()
        moved.name = "agent-2"
        moved.tabID = "t-4"
        moved.host = "node-b"
        moved.newTab = "t-9"
        var lease = TMAppLeaseState()
        lease.nonce = "n-9"
        lease.confirmed = [held]
        lease.moved = [moved]
        lease.home = ["agent-1": "node-a", "agent-2": "node-b"]
        lease.steady = ["node-a": 3600, "node-b": 120]
        var b = try body(0x30, scope: "private", node: "node-a", lane: "lease", seq: 3,
                         .reply, kind: TMKinds.leaseState, payload: lease)
        toMailbox(&b, "k3q9z7m2x5w8r4t6")
        b.re = bytes(16, 0x40)
        return b
    }

    static func ack() throws -> TMBody {
        var a = TMDeliveryAck()
        a.envelopeIds = [bytes(16, 0x10), bytes(16, 0x30)]
        var b = try body(0x50, scope: "private", node: "node-b", lane: "ack", seq: 0,
                         .ack, kind: TMKinds.ack, payload: a)
        b.unordered = true
        toMailbox(&b, "p8w2n5r7t3y6u9i4")
        return b
    }

    private static func toRole(_ b: inout TMBody, _ role: String) {
        var d = TMDestination()
        d.role = role
        b.destination = d
    }

    static func questionOpened() throws -> TMBody {
        var o1 = TMAppQuestionOption()
        o1.n = 1
        o1.label = "yes"
        var o2 = TMAppQuestionOption()
        o2.n = 2
        o2.label = "no"
        o2.description_p = "later"
        var item = TMAppQuestionItem()
        item.n = 1
        item.header = "Merge"
        item.question = "Merge now?"
        item.options = [o1, o2]
        var spec = TMAppGrantSpec()
        spec.grantScope = "push"
        spec.repo = "demo/widgets"
        spec.tab = "t-1"
        spec.target = "main"
        var g1 = TMAppGrantOption()
        g1.n = 1
        g1.option = 1
        g1.grants = [spec]
        var g2 = TMAppGrantOption()
        g2.n = 1
        g2.option = 2
        g2.refused = "nothing to grant"
        g2.outside = true
        g2.reason = "outside /work/p"
        var grant = TMAppGrantPreview()
        grant.may = true
        grant.options = [g1, g2]
        var q = TMAppQuestionOpened()
        q.tab = "t-1"
        q.name = "agent-1"
        q.scope = "private"
        q.toolUseID = "tu-1"
        q.atUnixMs = 1798761700000
        q.count = 1
        q.questions = [item]
        q.grant = grant
        var b = try body(0x60, scope: "private", node: "node-a", lane: "t-1", seq: 4,
                         .event, kind: TMKinds.questionOpened, payload: q)
        toRole(&b, "assistant")
        var from = TMSender()
        from.tab = "t-1"
        from.name = "agent-1"
        from.kind = .manager
        b.from = from
        b.sentAtUnixMs = 1798761700000
        return b
    }

    static func heartbeat() throws -> TMBody {
        var up = TMAppUpdating()
        up.to = "1.2.3"
        up.untilUnixMs = 1798762400000
        var snap = TMAppStateSnapshot()
        snap.atUnixMs = 1798761800000
        snap.heartbeat = true
        snap.tabCount = 3
        snap.capsKnown = false
        snap.lastInputUnixMs = 1798761790000
        snap.inputAtUnixMs = 1798761795000
        snap.updating = up
        var b = try body(0x70, scope: "private", node: "node-b", lane: "host", seq: 9,
                         .event, kind: TMKinds.stateSnapshot, payload: snap)
        toRole(&b, "assistant")
        var from = TMSender()
        from.kind = .node
        b.from = from
        b.sentAtUnixMs = 1798761800000
        return b
    }

    /// The serialized in-code message of a case.
    static func bytesOf(_ name: String) throws -> Data {
        switch name {
        case "envelope": return try envelope().serializedData()
        case "signed_body": return try signedBody().serializedData()
        case "body_assistant_ask": return try assistantAsk().serializedData()
        case "body_state_snapshot": return try stateSnapshot().serializedData()
        case "body_lease_state": return try leaseState().serializedData()
        case "body_question_opened": return try questionOpened().serializedData()
        case "body_heartbeat": return try heartbeat().serializedData()
        default: return try ack().serializedData()
        }
    }
}
