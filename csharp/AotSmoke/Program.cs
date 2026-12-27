using System;
using System.IO;
using Google.Protobuf;
using Thalmesh.Messaging;
using Thalmesh.Messaging.Rules;
using Thalmesh.Messaging.Tests;
using Thalmesh.Messaging.V1;

// Native-AOT smoke: decodes every golden file of every producer and exercises
// ToString (Google.Protobuf's JsonFormatter diagnostic path) and Kinds.Parse.
if (args.Length < 1)
{
    Console.WriteLine("usage: AotSmoke <repo root>");
    return 2;
}

var root = args[0];
var failures = 0;

void Report(string label, string? error)
{
    Console.WriteLine((error is null ? "ok   " : "FAIL ") + label + (error is null ? string.Empty : ": " + error));
    failures += error is null ? 0 : 1;
}

string? Guard(Func<string?> check)
{
    try
    {
        return check();
    }
    catch (Exception ex)
    {
        return ex.GetType().Name + ": " + ex.Message;
    }
}

foreach (var producer in GoldenChecks.Producers)
{
    foreach (var name in GoldenCases.Names)
    {
        var label = producer + "/" + name;
        Report(label + " compare", Guard(() => GoldenChecks.CheckCase(root, producer, name)));
        Report(label + " tostring", Guard(() => CheckToString(root, producer, name)));
    }
}

Report("go/body_unknown_kind", Guard(() => GoldenChecks.CheckUnknownKind(root)));
Report("go/envelope_unknown_enum", Guard(() => GoldenChecks.CheckUnknownEnum(root)));
Report("subject", Subjects.LocalOut("private", Kinds.AssistantAsk) == "local.v1.out.private.assistant.ask" ? null : "unexpected subject");
Report("rules/lane_gap_skip", Guard(CheckLaneGapSkip));
Report("rules/expiry", Guard(CheckExpiry));
Report("rules/signature_input", Guard(CheckSignatureInput));

Console.WriteLine(failures == 0 ? "ALL OK" : failures + " FAILED");
return failures == 0 ? 0 : 1;

static string? CheckToString(string root, string producer, string name)
{
    var bytes = File.ReadAllBytes(GoldenChecks.GoldenPath(root, producer, name));
    return GoldenCases.Build(name) switch
    {
        Envelope => Text(Envelope.Parser.ParseFrom(bytes), "private"),
        SignedBody => BodyText(Body.Parser.ParseFrom(SignedBody.Parser.ParseFrom(bytes).Body)),
        _ => BodyText(Body.Parser.ParseFrom(bytes)),
    };
}

static string? BodyText(Body body)
{
    var payload = Kinds.Parse(body.Kind, body.Payload);
    return Text(body, body.Scope) ?? (payload is null ? "Kinds.Parse null" : Text(payload, null));
}

static string? Text(IMessage message, string? expected)
{
    var text = message.ToString();
    if (string.IsNullOrEmpty(text))
    {
        return "empty ToString";
    }

    return expected is null || text.Contains(expected, StringComparison.Ordinal) ? null : "ToString lacks '" + expected + "': " + text;
}

static string? CheckLaneGapSkip()
{
    var lane = new LaneTracker(0);
    if (lane.Offer(2, 999999999, 0).Deliver.Count != 0)
    {
        return "seq 2 delivered before the gap";
    }

    var result = lane.Tick(ReceiverRules.GapWaitMs);
    var skipped = result.Skip.Count == 1 && result.Skip[0] == new SeqRange(1, 1);
    return skipped && result.Deliver.Count == 1 && result.Deliver[0] == 2 && lane.Floor == 2 ? null : "gap not skipped";
}

static string? CheckExpiry()
{
    var edge = 1000 + ReceiverRules.SkewMs;
    return !ReceiverRules.Expired(0, 1000, edge) && ReceiverRules.Expired(0, 1000, edge + 1) ? null : "expiry boundary wrong";
}

static string? CheckSignatureInput()
{
    var input = ReceiverRules.SignatureInput([0x0a, 0x0b]);
    var prefix = System.Text.Encoding.UTF8.GetBytes("thalmesh.v1.SignedBody\0");
    var ok = input.Length == prefix.Length + 2 && input.AsSpan(0, prefix.Length).SequenceEqual(prefix) && input[^2] == 0x0a && input[^1] == 0x0b;
    return ok ? null : "signature input wrong";
}
