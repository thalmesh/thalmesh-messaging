namespace Thalmesh.Messaging.Rules;

/// <summary>Reject reasons returned by <see cref="LaneTracker.Offer"/>.</summary>
public static class LaneReject
{
    /// <summary>Seq 0 on an ordered lane.</summary>
    public const string NoSeq = "no_seq";

    /// <summary>Seq at or below the floor.</summary>
    public const string BelowFloor = "below_floor";

    /// <summary>Seq already waiting in the lane.</summary>
    public const string Duplicate = "duplicate";
}
