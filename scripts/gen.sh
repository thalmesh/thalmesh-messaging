#!/usr/bin/env bash
# Regenerates all generated code: protobuf types for Go, C# and Swift (buf),
# and the subject builders and kind tables from subjects.yaml
# (tools/subjectgen). Run scripts/tools.sh once first. Generated files are
# committed.
set -euo pipefail

root="$(cd "$(dirname "$0")/.." && pwd)"
cd "$root"
export PATH="$root/.tools/bin:$PATH"

buf lint

# Stale generated files (a proto renamed or moved) must not survive.
find go -name '*.pb.go' -type f -delete
find csharp/Thalmesh.Messaging/Generated -name '*.g.cs' -type f -delete 2>/dev/null || true
find Sources/ThalmeshMessaging/Generated -name '*.pb.swift' -type f -delete 2>/dev/null || true

buf generate

(cd tools/subjectgen && go run . -in "$root/subjects.yaml" -root "$root")

if [ -n "$(gofmt -l go)" ]; then
  gofmt -l go
  echo "gen.sh: gofmt differences" >&2
  exit 1
fi
echo "generated"
