namespace Thalmesh.Messaging.Rules;

/// <summary>An inclusive run of skipped seqs.</summary>
public readonly record struct SeqRange(ulong From, ulong To);
