using System;
using System.IO;
using Google.Protobuf;
using Thalmesh.Messaging.App.V1;
using Thalmesh.Messaging.V1;

namespace Thalmesh.Messaging.Tests;

/// <summary>Golden file checks per CASES.md. Each returns null on success, else a description. Shared with the AOT smoke app.</summary>
internal static class GoldenChecks
{
    public static readonly string[] Producers = ["go", "csharp", "swift"];

    public static string GoldenPath(string root, string producer, string name) =>
        Path.Combine(root, "testdata", "golden", producer, name + ".bin");

    public static string? CheckCase(string root, string producer, string name)
    {
        var path = GoldenPath(root, producer, name);
        if (!File.Exists(path))
        {
            return "golden file missing: " + path;
        }

        try
        {
            var bytes = File.ReadAllBytes(path);
            var want = GoldenCases.Build(name);
            return want switch
            {
                Envelope => Compare(want, Envelope.Parser.ParseFrom(bytes)),
                SignedBody w => CompareSignedBody(w, SignedBody.Parser.ParseFrom(bytes)),
                Body w => CompareBody(w, Body.Parser.ParseFrom(bytes)),
                _ => "unexpected case type " + name,
            };
        }
        catch (InvalidProtocolBufferException ex)
        {
            return "decode failed: " + ex.Message;
        }
    }

    public static string? CheckUnknownKind(string root)
    {
        var bytes = File.ReadAllBytes(GoldenPath(root, "go", "body_unknown_kind"));
        var body = Body.Parser.ParseFrom(bytes);
        if (body.EnvelopeId != GoldenCases.Bytes(16, 0x60) || body.Seq != 1 || body.Kind != "future.kind")
        {
            return "fields differ: " + body;
        }

        if (Kinds.Parse(body.Kind, body.Payload) is not null)
        {
            return "Kinds.Parse should return null for an unknown kind";
        }

        return body.ToByteArray().AsSpan().SequenceEqual(bytes) ? null : "re-serialized bytes differ (unknown fields lost)";
    }

    public static string? CheckUnknownEnum(string root)
    {
        var bytes = File.ReadAllBytes(GoldenPath(root, "go", "envelope_unknown_enum"));
        var envelope = Envelope.Parser.ParseFrom(bytes);
        if (envelope.Header.SchemaMajor != 2)
        {
            return "schema_major is " + envelope.Header.SchemaMajor;
        }

        if (envelope.Header.SizeBucket != (SizeBucket)99 || envelope.Payload.Suite != (Suite)99)
        {
            return "unknown enum values not kept";
        }

        return envelope.ToByteArray().AsSpan().SequenceEqual(bytes) ? null : "re-serialized bytes differ";
    }

    private static string? Compare(IMessage want, IMessage got) =>
        want.Equals(got) ? null : $"want {want} got {got}";

    private static string? CompareSignedBody(SignedBody want, SignedBody got)
    {
        var bodyError = CompareBody(Body.Parser.ParseFrom(want.Body), Body.Parser.ParseFrom(got.Body));
        if (bodyError is not null)
        {
            return "signed body: " + bodyError;
        }

        var wantRest = want.Clone();
        var gotRest = got.Clone();
        wantRest.Body = ByteString.Empty;
        gotRest.Body = ByteString.Empty;
        return Compare(wantRest, gotRest);
    }

    private static string? CompareBody(Body want, Body got)
    {
        var wantPayload = Kinds.Parse(want.Kind, want.Payload);
        var gotPayload = Kinds.Parse(got.Kind, got.Payload);
        if (wantPayload is null || gotPayload is null)
        {
            return "kind helper returned null for " + got.Kind;
        }

        var payloadError = Compare(wantPayload, gotPayload);
        if (payloadError is not null)
        {
            return "payload: " + payloadError;
        }

        if (gotPayload is StateSnapshot snapshot && !(snapshot.HasCapsKnown && !snapshot.CapsKnown && snapshot.HasTabCount))
        {
            return "optional field presence lost";
        }

        var wantRest = want.Clone();
        var gotRest = got.Clone();
        wantRest.Payload = ByteString.Empty;
        gotRest.Payload = ByteString.Empty;
        return Compare(wantRest, gotRest);
    }
}
