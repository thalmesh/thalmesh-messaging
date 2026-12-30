/// Orders the envelopes of one ordered (scope, node, lane). `floor` is the highest
/// seq delivered or skipped; persist it with the seen window and pass it back
/// to `init(floor:)` after a restart.
public struct TMLaneTracker {
    private struct Waiting {
        var arrived: Int64
        var deadline: Int64
    }

    public private(set) var floor: UInt64
    private var pending: [UInt64: Waiting] = [:]

    public init(floor: UInt64 = 0) {
        self.floor = floor
    }

    /// Hands the lane an envelope that passed the other rules. `deadline` is
    /// the envelope's deadline; `now` is the receiver's clock.
    public mutating func offer(seq: UInt64, deadline: Int64, now: Int64) -> TMLaneResult {
        if seq == 0 {
            return TMLaneResult(reject: .noSeq)
        }
        if seq <= floor {
            return TMLaneResult(reject: .belowFloor)
        }
        if pending[seq] != nil {
            return TMLaneResult(reject: .duplicate)
        }
        pending[seq] = Waiting(arrived: now, deadline: deadline)
        return tick(now: now)
    }

    /// Delivers what is due at `now` and skips gaps whose wait is over.
    public mutating func tick(now: Int64) -> TMLaneResult {
        var result = TMLaneResult()
        while true {
            // floor == UInt64.max ends the lane: nothing can follow it.
            while floor < UInt64.max, pending.removeValue(forKey: floor + 1) != nil {
                floor += 1
                result.deliver.append(floor)
            }
            guard let low = pending.keys.min(), now >= gapDeadline(low: low) else {
                return result
            }
            result.skip.append(TMSeqRange(from: floor + 1, to: low - 1))
            floor = low - 1
        }
    }

    /// When the gap below `low` is given up: gap wait after `low` arrived, or
    /// earlier when an envelope waiting behind the gap expires.
    private func gapDeadline(low: UInt64) -> Int64 {
        var d = (pending[low]?.arrived ?? 0) + TMReceiverRules.gapWaitMs
        for w in pending.values where w.deadline < d {
            d = w.deadline
        }
        return d
    }
}
