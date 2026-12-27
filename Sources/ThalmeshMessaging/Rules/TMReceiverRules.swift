import Foundation

/// The receiver rules that are plain computation (see Envelope in
/// envelope.proto). No I/O and no clock: callers pass unix milliseconds.
public enum TMReceiverRules {
    /// Clock skew allowed when checking expiry.
    public static let skewMs: Int64 = 2 * 60 * 1000
    /// Lifetime applied when Body.expires_at_unix_ms is 0.
    public static let defaultLifetimeMs: Int64 = 7 * 24 * 60 * 60 * 1000
    /// How long (node, envelope_id) and lane floors are kept: the 8-day
    /// epoch-key life plus a day.
    public static let seenWindowMs: Int64 = 9 * 24 * 60 * 60 * 1000
    /// The longest an ordered lane waits for a missing seq.
    public static let gapWaitMs: Int64 = 60 * 1000

    private static let signatureContext = Data("thalmesh.v1.SignedBody".utf8) + Data([0])

    /// The moment an envelope expires: `expiresAt`, capped at `sentAt` plus
    /// the default lifetime; that cap alone when `expiresAt` is 0. A later
    /// `expiresAt` is clamped, not rejected, so every deadline stays inside
    /// the seen window. Saturates at Int64.max instead of overflowing, so a
    /// hostile sent_at cannot trap the receiver.
    public static func deadline(sentAt: Int64, expiresAt: Int64) -> Int64 {
        let (sum, overflow) = sentAt.addingReportingOverflow(defaultLifetimeMs)
        let limit = overflow ? Int64.max : sum
        if expiresAt != 0 && expiresAt < limit {
            return expiresAt
        }
        return limit
    }

    /// Whether an envelope is past its deadline plus the skew.
    public static func expired(sentAt: Int64, expiresAt: Int64, now: Int64) -> Bool {
        let (end, overflow) = deadline(sentAt: sentAt, expiresAt: expiresAt).addingReportingOverflow(skewMs)
        return !overflow && now > end
    }

    /// The INBOX dedup key: "<node>/<lowercase hex envelope_id>".
    public static func seenKey(node: String, envelopeID: Data) -> String {
        node + "/" + envelopeID.map { String(format: "%02x", $0) }.joined()
    }

    /// What the sender signs and the receiver verifies:
    /// "thalmesh.v1.SignedBody" || 0x00 || body.
    public static func signatureInput(_ body: Data) -> Data {
        signatureContext + body
    }
}
