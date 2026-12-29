using System;
using System.Collections.Generic;
using System.IO;
using System.Linq;
using System.Text.Json;
using Google.Protobuf;
using Xunit;

namespace Thalmesh.Messaging.Tests;

public class SubjectsTests
{
    private static readonly JsonElement Cases = JsonDocument
        .Parse(File.ReadAllText(Path.Combine(RepoPaths.Root, "testdata", "subjects.json")))
        .RootElement;

    public static IEnumerable<object[]> Valid() => Rows("valid");

    public static IEnumerable<object[]> Invalid() => Rows("invalid");

    public static IEnumerable<object[]> ValidTokens() => Rows("valid_tokens");

    [Theory]
    [MemberData(nameof(Valid))]
    public void Valid_subjects_match(int index)
    {
        var entry = Cases.GetProperty("valid")[index];
        var args = entry.GetProperty("args");
        string Arg(string name) => args.GetProperty(name).GetString()!;

        switch (entry.GetProperty("fn").GetString())
        {
            case "local_out":
                Assert.Equal(Want(entry), Subjects.LocalOut(Arg("scope"), Arg("kind")));
                break;
            case "local_out_all":
                Assert.Equal(Want(entry), Subjects.LocalOutAll(Arg("scope")));
                break;
            case "local_in":
                Assert.Equal(Want(entry), Subjects.LocalIn(Arg("scope"), Arg("kind")));
                break;
            case "local_in_all":
                Assert.Equal(Want(entry), Subjects.LocalInAll(Arg("scope")));
                break;
            case "local_ctl_envelope_get":
                Assert.Equal(Subjects.LocalCtlEnvelopeGet, Want(entry));
                break;
            case "local_ctl_roster_get":
                Assert.Equal(Subjects.LocalCtlRosterGet, Want(entry));
                break;
            case "local_ctl_status":
                Assert.Equal(Subjects.LocalCtlStatus, Want(entry));
                break;
            case "local_ctl_lease_get":
                Assert.Equal(Subjects.LocalCtlLeaseGet, Want(entry));
                break;
            case "local_ctl_role_hold":
                Assert.Equal(Want(entry), Subjects.LocalCtlRoleHold(Arg("scope"), Arg("role")));
                break;
            case "local_evt_delivery":
                Assert.Equal(Want(entry), Subjects.LocalEvtDelivery(Arg("scope")));
                break;
            case "hub_roster_put":
                Assert.Equal(Want(entry), Subjects.HubRosterPut(Arg("scope")));
                break;
            case "hub_roster_get":
                Assert.Equal(Want(entry), Subjects.HubRosterGet(Arg("scope")));
                break;
            case "hub_roster_watch":
                Assert.Equal(Want(entry), Subjects.HubRosterWatch(Arg("scope")));
                break;
            case "hub_lease_put":
                Assert.Equal(Want(entry), Subjects.HubLeasePut(Arg("scope")));
                break;
            case "hub_lease_get":
                Assert.Equal(Want(entry), Subjects.HubLeaseGet(Arg("scope")));
                break;
            case "node_mailbox":
                Assert.Equal(Want(entry), Subjects.NodeMailbox(Arg("scope"), Arg("mailbox")));
                break;
            case "role_mailbox":
                Assert.Equal(Want(entry), Subjects.RoleMailbox(Arg("scope"), Arg("role")));
                break;
            case "mail_subjects":
                var want = entry.GetProperty("want_list").EnumerateArray().Select(e => e.GetString()).ToArray();
                Assert.Equal(want, Subjects.MailSubjects(Arg("scope")));
                break;
            default:
                Assert.Fail("unknown fn " + entry.GetProperty("fn"));
                break;
        }
    }

    [Theory]
    [MemberData(nameof(Invalid))]
    public void Invalid_tokens_are_rejected(int index)
    {
        var entry = Cases.GetProperty("invalid")[index];
        var value = entry.GetProperty("value").GetString();
        switch (entry.GetProperty("token").GetString())
        {
            case "scope":
                Assert.False(Subjects.IsValidScope(value));
                Assert.Throws<ArgumentException>(() => Subjects.NodeMailbox(value!, "k3q9z7m2x5w8r4t6"));
                break;
            case "mailbox":
                Assert.False(Subjects.IsValidMailbox(value));
                break;
            case "role":
                Assert.False(Subjects.IsValidRole(value));
                break;
            case "kind":
                Assert.False(Subjects.IsValidKind(value));
                break;
            default:
                Assert.Fail("unknown token " + entry.GetProperty("token"));
                break;
        }
    }

    [Theory]
    [MemberData(nameof(ValidTokens))]
    public void Valid_tokens_are_accepted(int index)
    {
        var entry = Cases.GetProperty("valid_tokens")[index];
        var value = entry.GetProperty("value").GetString();
        var ok = entry.GetProperty("token").GetString() switch
        {
            "scope" => Subjects.IsValidScope(value),
            "mailbox" => Subjects.IsValidMailbox(value),
            "role" => Subjects.IsValidRole(value),
            "kind" => Subjects.IsValidKind(value),
            _ => false,
        };
        Assert.True(ok, entry.ToString());
    }

    [Fact]
    public void Kinds_of_inverts_parse_for_every_kind()
    {
        foreach (var kind in Kinds.All)
        {
            var message = Kinds.Parse(kind, ByteString.Empty);
            Assert.NotNull(message);
            Assert.Equal(kind, Kinds.Of(message));
        }
    }

    [Fact]
    public void Unknown_kind_parses_to_null()
    {
        Assert.Null(Kinds.Parse("future.kind", ByteString.Empty));
    }

    private static IEnumerable<object[]> Rows(string section) =>
        Enumerable.Range(0, Cases.GetProperty(section).GetArrayLength()).Select(i => new object[] { i });

    private static string Want(JsonElement entry) => entry.GetProperty("want").GetString()!;
}
