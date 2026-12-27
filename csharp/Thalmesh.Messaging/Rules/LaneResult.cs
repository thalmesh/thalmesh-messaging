using System.Collections.Generic;

namespace Thalmesh.Messaging.Rules;

/// <summary>What an Offer or Tick did: Reject is set when the offered envelope is refused; Deliver lists seqs now due in order; Skip lists given-up gaps, in order, before the delivered seqs that follow them.</summary>
public sealed class LaneResult
{
    internal LaneResult(string reject)
    {
        Reject = reject;
    }

    internal LaneResult()
        : this(string.Empty)
    {
    }

    /// <summary>Empty when the offer was accepted.</summary>
    public string Reject { get; }

    /// <summary>Seqs now due, in order.</summary>
    public IReadOnlyList<ulong> Deliver => DeliverList;

    /// <summary>Gaps given up on.</summary>
    public IReadOnlyList<SeqRange> Skip => SkipList;

    internal List<ulong> DeliverList { get; } = [];

    internal List<SeqRange> SkipList { get; } = [];
}
