import Foundation
import XCTest
@testable import ThalmeshMessaging

final class RulesTests: XCTestCase {
    private func vectors() throws -> [String: Any] {
        let url = repoRoot().appendingPathComponent("testdata/rules.json")
        let obj = try JSONSerialization.jsonObject(with: Data(contentsOf: url))
        return try XCTUnwrap(obj as? [String: Any])
    }

    private func rows(_ key: String) throws -> [[String: Any]] {
        try XCTUnwrap(try vectors()[key] as? [[String: Any]], key)
    }

    private func int(_ v: Any?) -> Int64 { (v as? NSNumber)?.int64Value ?? 0 }

    private func uint(_ v: Any?) -> UInt64 { (v as? NSNumber)?.uint64Value ?? 0 }

    private func hex(_ s: String) -> Data {
        var out = Data()
        var i = s.startIndex
        while i < s.endIndex {
            let j = s.index(i, offsetBy: 2)
            out.append(UInt8(s[i..<j], radix: 16)!)
            i = j
        }
        return out
    }

    func testConstants() throws {
        let c = try XCTUnwrap(try vectors()["constants"] as? [String: Any])
        XCTAssertEqual(TMReceiverRules.skewMs, int(c["skew"]))
        XCTAssertEqual(TMReceiverRules.defaultLifetimeMs, int(c["default_lifetime"]))
        XCTAssertEqual(TMReceiverRules.seenWindowMs, int(c["seen_window"]))
        XCTAssertEqual(TMReceiverRules.gapWaitMs, int(c["gap_wait"]))
    }

    func testExpiry() throws {
        for (i, r) in try rows("expiry").enumerated() {
            let got = TMReceiverRules.expired(sentAt: int(r["sent"]), expiresAt: int(r["expires"]), now: int(r["now"]))
            XCTAssertEqual(got, r["expired"] as? Bool, "expiry row \(i)")
        }
    }

    func testSeenKey() throws {
        for (i, r) in try rows("seen_key").enumerated() {
            let got = TMReceiverRules.seenKey(node: r["node"] as! String, envelopeID: hex(r["envelope_id_hex"] as! String))
            XCTAssertEqual(got, r["want"] as? String, "seen_key row \(i)")
        }
    }

    func testSignatureInput() throws {
        for (i, r) in try rows("signature_input").enumerated() {
            let got = TMReceiverRules.signatureInput(hex(r["body_hex"] as! String))
            XCTAssertEqual(got, hex(r["want_hex"] as! String), "signature_input row \(i)")
        }
    }

    func testLanes() throws {
        for lane in try rows("lanes") {
            let name = lane["name"] as! String
            var tracker = TMLaneTracker(floor: uint(lane["floor"]))
            for (n, step) in (lane["steps"] as! [[String: Any]]).enumerated() {
                let at = int(step["at"])
                let got = step["op"] as! String == "offer"
                    ? tracker.offer(seq: uint(step["seq"]), deadline: int(step["deadline"]), now: at)
                    : tracker.tick(now: at)
                XCTAssertEqual(got, want(step["want"] as! [String: Any]), "lane '\(name)' step \(n + 1)")
            }
        }
    }

    private func want(_ w: [String: Any]) -> TMLaneResult {
        let reject = w["reject"] as! String
        return TMLaneResult(
            reject: reject.isEmpty ? nil : TMLaneReject(rawValue: reject),
            deliver: (w["deliver"] as! [NSNumber]).map { $0.uint64Value },
            skip: (w["skip"] as! [[NSNumber]]).map { TMSeqRange(from: $0[0].uint64Value, to: $0[1].uint64Value) })
    }
}
