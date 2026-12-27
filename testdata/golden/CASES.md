# Golden cases

Every language builds the cases below in code, writes them as
`testdata/golden/<lang>/<case>.bin` (`<lang>` is `go`, `csharp` or `swift`)
when `THALMESH_WRITE_GOLDEN=1` is set, and in every run decodes the files of
**all three** languages and checks them against its own in-code messages.
A missing file of any language is a test failure.

Comparison rules:
- Messages are compared with message equality, not bytes (map order may
  differ between encoders).
- A `bytes` field that holds a serialized message (`Body.payload`,
  `SignedBody.body`) is compared by decoding it and comparing the message,
  never by its bytes. `Body.payload` is decoded with the generated kind
  helper (Go `kinds.Decode`, C# `Kinds.Parse`, Swift `TMKinds.decode`), so
  the helper is tested too. The rest of the Body is compared with `payload`
  cleared.

Notation: `bytes(n, s)` is the n bytes `s, s+1, …, s+n-1` (mod 256).
Fields not listed keep their default. Times are unix milliseconds. Names are
made up: no host, person or company names in test data.

## envelope

Envelope { header: { schema_major: 1, scope: "private", envelope_id: `bytes(16, 0x10)`,
size_bucket: `SIZE_BUCKET_1K`, once: true, expires_at_unix_ms: 1798762260000 },
payload: { suite: `SUITE_HPKE_P256_SHA256_AES256GCM`, nonce: `bytes(12, 0)`,
ciphertext: UTF-8 "sealed-body", recipients: [
{ epoch_key_id: `bytes(2, 0xE1)`, enc: `bytes(65, 4)`, wrapped_key: `bytes(48, 0xC0)` },
{ epoch_key_id: `bytes(1, 0xE3)`, enc: `bytes(1, 4)`, wrapped_key: `bytes(1, 0xFF)` } ] } }

## signed_body

SignedBody { body: the serialized Body of **body_assistant_ask**,
signature: { algorithm: `SIGNATURE_ALGORITHM_ECDSA_P256_SHA256`, key_id: `bytes(8, 1)`,
value: `bytes(64, 0x80)` }, padding: `bytes(7, 0)` }

## body_assistant_ask

Body { envelope_id: `bytes(16, 0x10)`, scope: "private", destination: { role: "assistant" },
node: "node-a", lane: "assistant", seq: 42, message_class: `MESSAGE_CLASS_REQUEST`,
from: { tab: "t-1", name: "agent-1", kind: `SENDER_KIND_MANAGER` },
sent_at_unix_ms: 1798761600123, once: true, expires_at_unix_ms: 1798762200123,
kind: "assistant.ask", payload: thalmesh.app.v1.AssistantAsk { text: "Grüße, ready? ✓",
options: ["yes", "no"], room_echo: true, topic: "check" } }

## body_state_snapshot

Body { envelope_id: `bytes(16, 0x20)`, scope: "work", destination: { mailbox: "k3q9z7m2x5w8r4t6" },
node: "node-b", lane: "state", seq: 7, message_class: `MESSAGE_CLASS_EVENT`,
from: { kind: `SENDER_KIND_NODE` }, sent_at_unix_ms: 1798761600000, kind: "state.snapshot",
payload: thalmesh.app.v1.StateSnapshot { at_unix_ms: 1798761600000, tab_count: 2 (set),
caps_known: false (**set**, presence must survive), last_input_unix_ms: 1798761500000,
tabs: [
{ id: "t-1", tab_type: "manager", name: "agent-1", status: "busy", cwd: "/work/p",
scope: "work", since_unix_ms: 1798760000000, long_running: true, lease: 5 },
{ id: "t-2", tab_type: "child", name: "agent-2", parent: "t-1", scope: "work", named: true } ] } }

## body_lease_state

Body { envelope_id: `bytes(16, 0x30)`, scope: "private", destination: { mailbox: "k3q9z7m2x5w8r4t6" },
node: "node-a", lane: "lease", seq: 3, message_class: `MESSAGE_CLASS_REPLY`,
re: `bytes(16, 0x40)`, kind: "lease.state",
payload: thalmesh.app.v1.LeaseState { nonce: "n-9",
confirmed: [ { name: "agent-1", tab_id: "t-1" } ],
moved: [ { name: "agent-2", tab_id: "t-4", host: "node-b", new_tab: "t-9" } ],
home: { "agent-1": "node-a", "agent-2": "node-b" }, steady: { "node-a": 3600, "node-b": 120 } } }

## body_ack

Body { envelope_id: `bytes(16, 0x50)`, scope: "private", destination: { mailbox: "p8w2n5r7t3y6u9i4" },
node: "node-b", lane: "ack", unordered: true (seq stays 0), message_class: `MESSAGE_CLASS_ACK`, kind: "ack",
payload: thalmesh.v1.DeliveryAck { envelope_ids: [`bytes(16, 0x10)`, `bytes(16, 0x30)`] } }

## body_unknown_kind (written by Go only)

A Body from a newer sender: { envelope_id: `bytes(16, 0x60)`, scope: "private",
node: "node-a", lane: "x", seq: 1, kind: "future.kind", payload: UTF-8 "opaque" },
followed by field 50, wire type 2 (length-delimited), value UTF-8 "future".
Every language checks, for `go/body_unknown_kind.bin`:
- it decodes without error; envelope_id, seq (1) and kind are as above;
- the kind helper reports an unknown kind (Go `kinds.ErrUnknownKind`,
  C# `Kinds.Parse` returns null, Swift `TMKinds.decode` returns nil);
- re-serializing the decoded Body gives exactly the file's bytes (unknown
  fields are kept).

## envelope_unknown_enum (written by Go only)

An Envelope from a newer sender: { header: { schema_major: 2, scope: "private",
envelope_id: `bytes(16, 0x70)`, size_bucket: 99 }, payload: { suite: 99 } }.
Every language checks, for `go/envelope_unknown_enum.bin`:
- it decodes without error and schema_major is 2 (a receiver would drop it;
  decoding must still work so it can be counted);
- size_bucket and suite keep the raw value 99 (Go `SizeBucket(99)`, C#
  `(SizeBucket)99`, Swift `.UNRECOGNIZED(99)`);
- re-serializing gives exactly the file's bytes.

## body_question_opened

Body { envelope_id: `bytes(16, 0x60)`, scope: "private", destination: { role: "assistant" },
node: "node-a", lane: "t-1", seq: 4, message_class: `MESSAGE_CLASS_EVENT`,
from: { tab: "t-1", name: "agent-1", kind: `SENDER_KIND_MANAGER` }, sent_at_unix_ms: 1798761700000,
kind: "question.opened",
payload: thalmesh.app.v1.QuestionOpened { tab: "t-1", name: "agent-1", scope: "private",
tool_use_id: "tu-1", at_unix_ms: 1798761700000, count: 1,
questions: [ { n: 1, header: "Merge", question: "Merge now?",
options: [ { n: 1, label: "yes" }, { n: 2, label: "no", description: "later" } ] } ],
grant: { may: true, options: [
{ n: 1, option: 1, grants: [ { grant_scope: "push", repo: "demo/widgets", tab: "t-1", target: "main" } ] },
{ n: 1, option: 2, refused: "nothing to grant", outside: true, reason: "outside /work/p" } ] } } }

## body_heartbeat

Body { envelope_id: `bytes(16, 0x70)`, scope: "private", destination: { role: "assistant" },
node: "node-b", lane: "host", seq: 9, message_class: `MESSAGE_CLASS_EVENT`,
from: { kind: `SENDER_KIND_NODE` }, sent_at_unix_ms: 1798761800000, kind: "state.snapshot",
payload: thalmesh.app.v1.StateSnapshot { at_unix_ms: 1798761800000, heartbeat: true,
tab_count: 3 (set), caps_known: false (**set**), last_input_unix_ms: 1798761790000,
input_at_unix_ms: 1798761795000, updating: { to: "1.2.3", until_unix_ms: 1798762400000 } } }
