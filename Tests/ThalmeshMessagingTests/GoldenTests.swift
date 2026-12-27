import Foundation
import SwiftProtobuf
import XCTest
@testable import ThalmeshMessaging

final class GoldenTests: XCTestCase {
    private let producers = ["go", "csharp", "swift"]

    private func goldenURL(_ producer: String, _ name: String) -> URL {
        repoRoot().appendingPathComponent("testdata/golden/\(producer)/\(name).bin")
    }

    func testWriteGolden() throws {
        guard ProcessInfo.processInfo.environment["THALMESH_WRITE_GOLDEN"] == "1" else {
            return
        }
        let dir = repoRoot().appendingPathComponent("testdata/golden/swift")
        try FileManager.default.createDirectory(at: dir, withIntermediateDirectories: true)
        for name in GoldenCases.names {
            try GoldenCases.bytesOf(name).write(to: goldenURL("swift", name))
        }
    }

    private func read(_ producer: String, _ name: String) -> Data? {
        let url = goldenURL(producer, name)
        guard let data = try? Data(contentsOf: url) else {
            XCTFail("\(producer)/\(name): missing golden file \(url.path)")
            return nil
        }
        return data
    }

    /// Compares two Bodies: payloads decoded via TMKinds.decode, the rest with payload cleared.
    private func assertBody(_ got: TMBody, _ want: TMBody, _ label: String) throws {
        var g = got
        var w = want
        g.payload = Data()
        w.payload = Data()
        XCTAssertEqual(g, w, label)
        XCTAssertEqual(got.kind, want.kind, label)
        guard let gm = try TMKinds.decode(kind: got.kind, payload: got.payload),
              let wm = try TMKinds.decode(kind: want.kind, payload: want.payload) else {
            XCTFail("\(label): unknown kind \(got.kind)")
            return
        }
        XCTAssertTrue(gm.isEqualTo(message: wm), "\(label): payload differs")
    }

    private func forEachProducer(_ name: String, _ check: (String, Data) throws -> Void) throws {
        for p in producers {
            if let data = read(p, name) {
                try check(p, data)
            }
        }
    }

    private func checkBody(_ name: String, _ want: TMBody) throws {
        try forEachProducer(name) { p, data in
            try assertBody(try TMBody(serializedBytes: data), want, "\(p)/\(name)")
        }
    }

    func testEnvelope() throws {
        try forEachProducer("envelope") { p, data in
            XCTAssertEqual(try TMEnvelope(serializedBytes: data), GoldenCases.envelope(), "\(p)/envelope")
        }
    }

    func testSignedBody() throws {
        let want = try GoldenCases.signedBody()
        try forEachProducer("signed_body") { p, data in
            let got = try TMSignedBody(serializedBytes: data)
            XCTAssertEqual(got.signature, want.signature, "\(p)/signed_body signature")
            XCTAssertEqual(got.padding, want.padding, "\(p)/signed_body padding")
            try assertBody(try TMBody(serializedBytes: got.body),
                           try TMBody(serializedBytes: want.body), "\(p)/signed_body body")
        }
    }

    func testBodyAssistantAsk() throws {
        try checkBody("body_assistant_ask", try GoldenCases.assistantAsk())
    }

    func testBodyStateSnapshot() throws {
        try checkBody("body_state_snapshot", try GoldenCases.stateSnapshot())
        try forEachProducer("body_state_snapshot") { p, data in
            let msg = try TMKinds.decode(kind: TMKinds.stateSnapshot, payload: TMBody(serializedBytes: data).payload)
            let snap = try XCTUnwrap(msg as? TMAppStateSnapshot)
            XCTAssertTrue(snap.hasCapsKnown, "\(p): caps_known presence lost")
            XCTAssertTrue(snap.hasTabCount, "\(p): tab_count presence lost")
            XCTAssertFalse(snap.capsKnown)
        }
    }

    func testBodyLeaseState() throws {
        try checkBody("body_lease_state", try GoldenCases.leaseState())
    }

    func testBodyQuestionOpened() throws {
        try checkBody("body_question_opened", try GoldenCases.questionOpened())
    }

    func testBodyHeartbeat() throws {
        try checkBody("body_heartbeat", try GoldenCases.heartbeat())
    }

    func testBodyAck() throws {
        try checkBody("body_ack", try GoldenCases.ack())
    }

    func testBodyUnknownKind() throws {
        guard let data = read("go", "body_unknown_kind") else {
            return
        }
        let body = try TMBody(serializedBytes: data)
        XCTAssertEqual(body.envelopeID, bytes(16, 0x60))
        XCTAssertEqual(body.seq, 1)
        XCTAssertEqual(body.kind, "future.kind")
        XCTAssertNil(try TMKinds.decode(kind: body.kind, payload: body.payload))
        XCTAssertEqual(try body.serializedData(), data, "unknown fields must be kept")
    }

    func testEnvelopeUnknownEnum() throws {
        guard let data = read("go", "envelope_unknown_enum") else {
            return
        }
        let env = try TMEnvelope(serializedBytes: data)
        XCTAssertEqual(env.header.schemaMajor, 2)
        XCTAssertEqual(env.header.sizeBucket, .UNRECOGNIZED(99))
        XCTAssertEqual(env.payload.suite, .UNRECOGNIZED(99))
        XCTAssertEqual(try env.serializedData(), data)
    }
}
