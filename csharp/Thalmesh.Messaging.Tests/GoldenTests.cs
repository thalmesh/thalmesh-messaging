using System;
using System.Collections.Generic;
using System.IO;
using System.Linq;
using Xunit;

namespace Thalmesh.Messaging.Tests;

public class GoldenTests
{
    private static readonly object WriteLock = new();

    public static IEnumerable<object[]> Rows() =>
        from producer in GoldenChecks.Producers
        from name in GoldenCases.Names
        select new object[] { producer, name };

    [Theory]
    [MemberData(nameof(Rows))]
    public void Decodes_golden_file(string producer, string name)
    {
        WriteGoldenIfRequested();
        Assert.Null(GoldenChecks.CheckCase(RepoPaths.Root, producer, name));
    }

    [Fact]
    public void Unknown_kind_is_kept()
    {
        Assert.Null(GoldenChecks.CheckUnknownKind(RepoPaths.Root));
    }

    [Fact]
    public void Unknown_enum_values_are_kept()
    {
        Assert.Null(GoldenChecks.CheckUnknownEnum(RepoPaths.Root));
    }

    private static void WriteGoldenIfRequested()
    {
        if (Environment.GetEnvironmentVariable("THALMESH_WRITE_GOLDEN") != "1")
        {
            return;
        }

        lock (WriteLock)
        {
            foreach (var name in GoldenCases.Names)
            {
                var path = GoldenChecks.GoldenPath(RepoPaths.Root, "csharp", name);
                Directory.CreateDirectory(Path.GetDirectoryName(path)!);
                File.WriteAllBytes(path, Google.Protobuf.MessageExtensions.ToByteArray(GoldenCases.Build(name)));
            }
        }
    }
}
