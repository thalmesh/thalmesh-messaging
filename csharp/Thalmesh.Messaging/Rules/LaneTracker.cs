using System.Collections.Generic;

namespace Thalmesh.Messaging.Rules;

/// <summary>
/// Orders the envelopes of one ordered (scope, node, lane). The floor is the highest seq delivered or skipped;
/// callers persist it with the seen window and pass it back after a restart. Not safe for concurrent use.
/// </summary>
public sealed class LaneTracker
{
    private readonly SortedDictionary<ulong, Waiting> pending = [];

    /// <summary>Starts a lane whose floor is the persisted floor (0 for a new lane).</summary>
    public LaneTracker(ulong floor)
    {
        Floor = floor;
    }

    /// <summary>The highest seq delivered or skipped.</summary>
    public ulong Floor { get; private set; }

    /// <summary>Hands the lane an envelope that passed the other rules; deadline is its Deadline, now the receiver's clock.</summary>
    public LaneResult Offer(ulong seq, long deadline, long now)
    {
        if (seq == 0)
        {
            return new LaneResult(LaneReject.NoSeq);
        }

        if (seq <= Floor)
        {
            return new LaneResult(LaneReject.BelowFloor);
        }

        if (!pending.TryAdd(seq, new Waiting(now, deadline)))
        {
            return new LaneResult(LaneReject.Duplicate);
        }

        return Tick(now);
    }

    /// <summary>Delivers what is due at now and skips gaps whose wait is over.</summary>
    public LaneResult Tick(long now)
    {
        var result = new LaneResult();
        while (true)
        {
            // Floor == ulong.MaxValue ends the lane: nothing can follow it.
            while (Floor < ulong.MaxValue && pending.Remove(Floor + 1))
            {
                Floor++;
                result.DeliverList.Add(Floor);
            }

            if (!TryLowest(out var low) || now < GapDeadline(low))
            {
                return result;
            }

            result.SkipList.Add(new SeqRange(Floor + 1, low - 1));
            Floor = low - 1;
        }
    }

    // When the gap below low is given up: GapWait after low arrived, or earlier when an envelope behind the gap expires.
    private long GapDeadline(ulong low)
    {
        var deadline = pending[low].Arrived + ReceiverRules.GapWaitMs;
        foreach (var waiting in pending.Values)
        {
            if (waiting.Deadline < deadline)
            {
                deadline = waiting.Deadline;
            }
        }

        return deadline;
    }

    private bool TryLowest(out ulong low)
    {
        foreach (var seq in pending.Keys)
        {
            low = seq;
            return true;
        }

        low = 0;
        return false;
    }

    private readonly record struct Waiting(long Arrived, long Deadline);
}
