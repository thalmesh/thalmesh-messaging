using System;
using System.Collections.Generic;
using System.IO;
using System.Linq;
using System.Text.Json;
using Thalmesh.Messaging.Rules;
using Xunit;

namespace Thalmesh.Messaging.Tests;

public class RulesTests
{
    private static readonly JsonDocument Vectors = JsonDocument.Parse(File.ReadAllText(Path.Combine(RepoPaths.Root, "testdata", "rules.json")));

    public static IEnumerable<object[]> LaneNames() =>
        Vectors.RootElement.GetProperty("lanes").EnumerateArray().Select(l => new object[] { l.GetProperty("name").GetString()! });

    [Fact]
    public void Constants_match_vectors()
    {
        var c = Vectors.RootElement.GetProperty("constants");
        Assert.Equal(ReceiverRules.SkewMs, c.GetProperty("skew").GetInt64());
        Assert.Equal(ReceiverRules.DefaultLifetimeMs, c.GetProperty("default_lifetime").GetInt64());
        Assert.Equal(ReceiverRules.SeenWindowMs, c.GetProperty("seen_window").GetInt64());
        Assert.Equal(ReceiverRules.GapWaitMs, c.GetProperty("gap_wait").GetInt64());
    }

    [Fact]
    public void Expiry_matches_vectors()
    {
        foreach (var e in Vectors.RootElement.GetProperty("expiry").EnumerateArray())
        {
            var got = ReceiverRules.Expired(e.GetProperty("sent").GetInt64(), e.GetProperty("expires").GetInt64(), e.GetProperty("now").GetInt64());
            Assert.Equal(e.GetProperty("expired").GetBoolean(), got);
        }
    }

    [Fact]
    public void Seen_key_matches_vectors()
    {
        foreach (var e in Vectors.RootElement.GetProperty("seen_key").EnumerateArray())
        {
            var id = Convert.FromHexString(e.GetProperty("envelope_id_hex").GetString()!);
            Assert.Equal(e.GetProperty("want").GetString(), ReceiverRules.SeenKey(e.GetProperty("node").GetString()!, id));
        }
    }

    [Fact]
    public void Signature_input_matches_vectors()
    {
        foreach (var e in Vectors.RootElement.GetProperty("signature_input").EnumerateArray())
        {
            var body = Convert.FromHexString(e.GetProperty("body_hex").GetString()!);
            Assert.Equal(e.GetProperty("want_hex").GetString(), Convert.ToHexStringLower(ReceiverRules.SignatureInput(body)));
        }
    }

    [Theory]
    [MemberData(nameof(LaneNames))]
    public void Lane_scenario(string name)
    {
        var lane = Vectors.RootElement.GetProperty("lanes").EnumerateArray().Single(l => l.GetProperty("name").GetString() == name);
        var tracker = new LaneTracker(lane.GetProperty("floor").GetUInt64());
        var index = 0;
        foreach (var step in lane.GetProperty("steps").EnumerateArray())
        {
            var now = step.GetProperty("at").GetInt64();
            var result = step.GetProperty("op").GetString() == "offer"
                ? tracker.Offer(step.GetProperty("seq").GetUInt64(), step.GetProperty("deadline").GetInt64(), now)
                : tracker.Tick(now);
            AssertWant(step.GetProperty("want"), result, name + " step " + index++);
        }
    }

    private static void AssertWant(JsonElement want, LaneResult got, string label)
    {
        Assert.True(want.GetProperty("reject").GetString() == got.Reject, label + ": reject " + got.Reject);
        Assert.True(want.GetProperty("deliver").EnumerateArray().Select(d => d.GetUInt64()).SequenceEqual(got.Deliver), label + ": deliver");
        var skip = want.GetProperty("skip").EnumerateArray().Select(s => new SeqRange(s[0].GetUInt64(), s[1].GetUInt64()));
        Assert.True(skip.SequenceEqual(got.Skip), label + ": skip");
    }
}
