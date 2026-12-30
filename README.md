# thalmesh-messaging

The messages and NATS subjects of thalmesh, with packages for Go, C# and Swift.

- `proto/thalmesh/v1/`: the core wire types. `Envelope` is what travels
  between nodes, hubs and the phone: a routing header that hubs may read and
  a sealed payload. Inside the seal is a `SignedBody`: the serialized `Body`
  and the sender's signature. `Body` names its `kind` and carries the message
  of that kind as `payload`. The receiver rules (expiry, dedup, replay
  floor, lane order and gap skip, signature context) are at the top of
  `envelope.proto`. An envelope has one destination; fan-out to several
  nodes means several envelopes. `roster.proto` holds the signed roster
  records of a scope (scope, admins, nodes, epoch keys, revocations, role
  leases) and the two pairing messages; their verification rules live with
  the identity library in thalmesh/thalmesh `identity/`.
- `proto/thalmesh/app/v1/`: the application kinds (assistant, reports,
  questions, state, leases, inbox, tabs, DMs, room). The core does not
  depend on them.
- `proto/thalmesh/dispatch/v1/`: the task dispatch kinds (heartbeat, order,
  order result, result ack, cancel, query, answer) and the rules hosts and
  schedulers follow. DRAFT: field numbers may still change.
- `subjects.yaml`: the subject scheme (tokens, subjects, streams and buckets,
  and the kind table that maps each kind to its payload type). Subject
  builders and kind helpers in all three languages are generated from it.
- `testdata/`: shared fixtures. `golden/` holds the same messages encoded by
  each language; every language's tests decode the files of all three
  (`golden/CASES.md`). `subjects.json` holds the expected builder results,
  `rules.json` the receiver-rule vectors, `dispatch.json` the vectors for a
  job id derived from a key outside the mesh (Go only so far: `rules.DerivedJobID`).

## Packages

| Language | Package | Generated types | Subjects and kinds | Receiver rules |
|---|---|---|---|---|
| Go | `github.com/thalmesh/thalmesh-messaging` | `go/thalmeshv1`, `go/thalmeshappv1`, `go/thalmeshdispatchv1` | `go/subjects`, `go/kinds` | `go/rules` |
| C# | NuGet `Thalmesh.Messaging` (net10.0, AOT-compatible) | `Thalmesh.Messaging.V1`, `Thalmesh.Messaging.App.V1`, `Thalmesh.Messaging.Dispatch.V1` | `Thalmesh.Messaging.Subjects`, `Kinds` | `Thalmesh.Messaging.Rules` |
| Swift | SwiftPM `ThalmeshMessaging` (Package.swift at the root) | `TMEnvelope`, `TMBody`, `TMAppAssistantAsk`, … | `TMSubjects`, `TMKinds` | `TMReceiverRules`, `TMLaneTracker` |

The receiver rules that are plain computation (expiry, the
signature input, the ordered-lane tracker) are implemented in all three
languages and tested against the shared vectors in `testdata/rules.json`.

C# uses Google.Protobuf's binary codec only. Do not use its JSON
formatter or parser, `Any`, or the descriptor and reflection APIs. The
AOT smoke test (`csharp/AotSmoke`) parses, compares and prints every golden
case as a native AOT binary.

## Working on it

```sh
scripts/tools.sh   # pinned, checksum-verified buf, protoc, protoc-gen-go, protoc-gen-swift and the official .NET SDK into .tools/
scripts/gen.sh     # regenerate everything; generated code is committed
scripts/ci.sh      # the full check (see the script header for its needs)
```

To refresh the golden files of one language, run its tests with
`THALMESH_WRITE_GOLDEN=1`. Only do that when a case in `CASES.md` changed.

`.github/workflows/ci.yml` runs on GitHub-hosted runners for every pull request
and every push to `main`: `scripts/ci.sh` without its Swift step on Linux, and
`swift test` on macOS.

`scripts/ci.sh` compares the protos with `origin/main` (`buf breaking`) and
fails if that ref does not resolve. Until the first push, run it with
`THALMESH_SKIP=breaking`.

## Compatibility

Within `thalmesh.v1` and `thalmesh.app.v1` changes are additive only: never
reuse or renumber a field, never change a field's type, keep unknown fields.
A receiver drops and counts an envelope whose `schema_major` it does not
know, and files, acks and counts a `Body` whose kind it does not know.
Local subjects carry their version (`local.v1.…`), so a new major gets new
subjects. A breaking change means a new `v2` package. Subjects follow the
same rule: add, never change.

All three packages are released together from one semver tag `vX.Y.Z`.
