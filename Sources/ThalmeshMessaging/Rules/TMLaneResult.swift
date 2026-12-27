/// What an offer or tick did: `reject` is set when the offered envelope is
/// refused; `deliver` lists seqs now due in order; `skip` lists the gaps
/// given up on, in order, before the delivered seqs that follow them.
public struct TMLaneResult: Equatable, Sendable {
    public var reject: TMLaneReject?
    public var deliver: [UInt64]
    public var skip: [TMSeqRange]

    public init(reject: TMLaneReject? = nil, deliver: [UInt64] = [], skip: [TMSeqRange] = []) {
        self.reject = reject
        self.deliver = deliver
        self.skip = skip
    }
}
