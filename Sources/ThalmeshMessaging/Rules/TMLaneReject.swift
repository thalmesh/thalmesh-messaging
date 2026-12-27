/// Why a lane refused an offered envelope.
public enum TMLaneReject: String, Sendable {
    /// seq 0 on an ordered lane.
    case noSeq = "no_seq"
    /// seq at or below the lane floor.
    case belowFloor = "below_floor"
    /// seq already waiting in the lane.
    case duplicate = "duplicate"
}
