import Foundation
import XCTest
@testable import ThalmeshMessaging

final class SubjectsTests: XCTestCase {
    private struct Case: Decodable {
        var fn: String?
        var args: [String: String]?
        var want: String?
        var wantList: [String]?
        var token: String?
        var value: String?

        enum CodingKeys: String, CodingKey {
            case fn, args, want, token, value
            case wantList = "want_list"
        }
    }

    private struct File: Decodable {
        var valid: [Case]
        var invalid: [Case]
        var validTokens: [Case]

        enum CodingKeys: String, CodingKey {
            case valid, invalid
            case validTokens = "valid_tokens"
        }
    }

    private func load() throws -> File {
        let url = repoRoot().appendingPathComponent("testdata/subjects.json")
        return try JSONDecoder().decode(File.self, from: Data(contentsOf: url))
    }

    private func build(_ c: Case) throws -> String {
        let a = c.args ?? [:]
        switch c.fn {
        case "local_out": return try TMSubjects.localOut(scope: a["scope"]!, kind: a["kind"]!)
        case "local_out_all": return try TMSubjects.localOutAll(scope: a["scope"]!)
        case "local_in": return try TMSubjects.localIn(scope: a["scope"]!, kind: a["kind"]!)
        case "local_in_all": return try TMSubjects.localInAll(scope: a["scope"]!)
        case "local_ctl_envelope_get": return TMSubjects.localCtlEnvelopeGet
        case "local_ctl_roster_get": return TMSubjects.localCtlRosterGet
        case "local_ctl_status": return TMSubjects.localCtlStatus
        case "local_ctl_lease_get": return TMSubjects.localCtlLeaseGet
        case "local_ctl_role_hold": return try TMSubjects.localCtlRoleHold(scope: a["scope"]!, role: a["role"]!)
        case "local_evt_delivery": return try TMSubjects.localEvtDelivery(scope: a["scope"]!)
        case "hub_roster_put": return try TMSubjects.hubRosterPut(scope: a["scope"]!)
        case "hub_roster_get": return try TMSubjects.hubRosterGet(scope: a["scope"]!)
        case "hub_roster_watch": return try TMSubjects.hubRosterWatch(scope: a["scope"]!)
        case "hub_lease_put": return try TMSubjects.hubLeasePut(scope: a["scope"]!)
        case "hub_lease_get": return try TMSubjects.hubLeaseGet(scope: a["scope"]!)
        case "node_mailbox": return try TMSubjects.nodeMailbox(scope: a["scope"]!, mailbox: a["mailbox"]!)
        case "role_mailbox": return try TMSubjects.roleMailbox(scope: a["scope"]!, role: a["role"]!)
        default:
            XCTFail("unknown fn \(c.fn ?? "nil")")
            return ""
        }
    }

    private func isValid(_ token: String, _ value: String) -> Bool {
        switch token {
        case "scope": return TMSubjects.isValidScope(value)
        case "mailbox": return TMSubjects.isValidMailbox(value)
        case "role": return TMSubjects.isValidRole(value)
        case "kind": return TMSubjects.isValidKind(value)
        default:
            XCTFail("unknown token \(token)")
            return false
        }
    }

    func testValidBuilders() throws {
        for c in try load().valid {
            if c.fn == "mail_subjects" {
                XCTAssertEqual(try TMSubjects.mailSubjects(scope: c.args!["scope"]!), c.wantList)
            } else {
                XCTAssertEqual(try build(c), c.want, "fn \(c.fn ?? "")")
            }
        }
    }

    func testInvalidTokens() throws {
        for c in try load().invalid {
            let (token, value) = (c.token!, c.value!)
            XCTAssertFalse(isValid(token, value), "\(token) \(value.debugDescription)")
            if token == "scope" {
                XCTAssertThrowsError(try TMSubjects.nodeMailbox(scope: value, mailbox: "k3q9z7m2x5w8r4t6")) {
                    XCTAssertTrue($0 is TMSubjectError)
                }
            }
        }
    }

    func testValidTokens() throws {
        for c in try load().validTokens {
            XCTAssertTrue(isValid(c.token!, c.value!), "\(c.token!) \(c.value!)")
        }
    }

    func testKinds() throws {
        for k in TMKinds.all {
            let msg = try XCTUnwrap(TMKinds.decode(kind: k, payload: Data()), k)
            XCTAssertEqual(TMKinds.of(msg), k)
        }
        XCTAssertNil(try TMKinds.decode(kind: "future.kind", payload: Data()))
    }
}
