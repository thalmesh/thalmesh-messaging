using System;
using System.Text;

namespace Thalmesh.Messaging.Rules;

/// <summary>Receiver rules that are plain computation (see Envelope in envelope.proto). No I/O, no clock: callers pass unix milliseconds.</summary>
public static class ReceiverRules
{
    /// <summary>Clock skew allowed when checking expiry.</summary>
    public const long SkewMs = 2 * 60 * 1000;

    /// <summary>Lifetime that applies when Body.expires_at_unix_ms is 0.</summary>
    public const long DefaultLifetimeMs = 7L * 24 * 60 * 60 * 1000;

    /// <summary>How long (node, envelope_id) and lane floors are kept: the 8-day epoch-key life plus a day.</summary>
    public const long SeenWindowMs = 9L * 24 * 60 * 60 * 1000;

    /// <summary>The longest an ordered lane waits for a missing seq.</summary>
    public const long GapWaitMs = 60 * 1000;

    private static readonly byte[] SignatureContext = Encoding.UTF8.GetBytes("thalmesh.v1.SignedBody\0");

    /// <summary>The moment an envelope expires: expiresAt, or sentAt plus the default lifetime when expiresAt is 0.</summary>
    public static long Deadline(long sentAt, long expiresAt)
    {
        // Saturate: a hostile sent_at must not wrap (or throw in a checked build).
        var limit = sentAt > long.MaxValue - DefaultLifetimeMs ? long.MaxValue : sentAt + DefaultLifetimeMs;
        if (expiresAt != 0 && expiresAt < limit)
        {
            return expiresAt;
        }

        return limit;
    }

    /// <summary>True when an envelope is past its deadline plus the skew.</summary>
    public static bool Expired(long sentAt, long expiresAt, long now)
    {
        var deadline = Deadline(sentAt, expiresAt);
        return deadline <= long.MaxValue - SkewMs && now > deadline + SkewMs;
    }

    /// <summary>The INBOX dedup key: "node/lowercase hex envelope_id".</summary>
    public static string SeenKey(string node, ReadOnlySpan<byte> envelopeId) => node + "/" + Convert.ToHexStringLower(envelopeId);

    /// <summary>What the sender signs and the receiver verifies: "thalmesh.v1.SignedBody" 0x00 body.</summary>
    public static byte[] SignatureInput(ReadOnlySpan<byte> body)
    {
        var output = new byte[SignatureContext.Length + body.Length];
        SignatureContext.CopyTo(output, 0);
        body.CopyTo(output.AsSpan(SignatureContext.Length));
        return output;
    }
}
