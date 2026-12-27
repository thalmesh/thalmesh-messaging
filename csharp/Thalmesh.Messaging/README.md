# Thalmesh.Messaging

Thalmesh envelope, message kinds and NATS subject scheme for .NET.

- Binary protobuf codec only (`Envelope.Parser.ParseFrom`, `ToByteArray`).
- Do not use `JsonFormatter`, `JsonParser`, `Any`, or the `Descriptor` /
  reflection APIs: they are not AOT/trim-safe.
- `Subjects` builds and validates subjects; `Kinds` maps a `Body` to its kind.
