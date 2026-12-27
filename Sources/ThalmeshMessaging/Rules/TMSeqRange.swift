/// An inclusive run of skipped seqs.
public struct TMSeqRange: Equatable, Sendable {
    public var from: UInt64
    public var to: UInt64

    public init(from: UInt64, to: UInt64) {
        self.from = from
        self.to = to
    }
}
